package auth

import (
	"context"
	"crypto/pbkdf2"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"database/sql"
	"encoding/base64"
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"
)

// SessionCookieName is the cookie that carries the opaque session token.
const SessionCookieName = "accountable_session"

// sessionTTL is how long a session remains valid after creation.
const sessionTTL = 30 * 24 * time.Hour

// pbkdf2Iterations is the PBKDF2-SHA256 work factor for new hashes.
const pbkdf2Iterations = 310000

// saltBytes is the number of random bytes in each password salt.
const saltBytes = 16

// keyBytes is the derived key length for password hashes.
const keyBytes = 32

// ErrInvalidCredentials is returned when email/password do not match a user.
var ErrInvalidCredentials = errors.New("invalid credentials")

// ErrNoSession is returned when a request has no valid session.
var ErrNoSession = errors.New("no valid session")

// User is an authenticated teammate.
type User struct {
	ID       int64  `json:"id"`
	Name     string `json:"name"`
	Email    string `json:"email"`
	Initials string `json:"initials"`
}

type ctxKey struct{}

// WithUser returns a copy of ctx that carries u.
func WithUser(ctx context.Context, u User) context.Context {
	return context.WithValue(ctx, ctxKey{}, u)
}

// UserFromContext returns the authenticated user stored in ctx, if any.
func UserFromContext(ctx context.Context) (User, bool) {
	u, ok := ctx.Value(ctxKey{}).(User)
	return u, ok
}

// HashPassword returns a salted PBKDF2-SHA256 hash encoded as
// "pbkdf2-sha256$<iterations>$<salt>$<key>" (salt and key base64 raw-std).
func HashPassword(password string) (string, error) {
	salt := make([]byte, saltBytes)
	if _, err := rand.Read(salt); err != nil {
		return "", fmt.Errorf("generate salt: %w", err)
	}
	key, err := pbkdf2.Key(sha256.New, password, salt, pbkdf2Iterations, keyBytes)
	if err != nil {
		return "", fmt.Errorf("derive key: %w", err)
	}
	return fmt.Sprintf("pbkdf2-sha256$%d$%s$%s",
		pbkdf2Iterations,
		base64.RawStdEncoding.EncodeToString(salt),
		base64.RawStdEncoding.EncodeToString(key),
	), nil
}

// VerifyPassword reports whether password matches an encoded hash from HashPassword.
func VerifyPassword(password, encoded string) bool {
	parts := strings.Split(encoded, "$")
	if len(parts) != 4 || parts[0] != "pbkdf2-sha256" {
		return false
	}
	iter, err := strconv.Atoi(parts[1])
	if err != nil || iter <= 0 {
		return false
	}
	salt, err := base64.RawStdEncoding.DecodeString(parts[2])
	if err != nil {
		return false
	}
	want, err := base64.RawStdEncoding.DecodeString(parts[3])
	if err != nil || len(want) == 0 {
		return false
	}
	got, err := pbkdf2.Key(sha256.New, password, salt, iter, len(want))
	if err != nil {
		return false
	}
	return subtle.ConstantTimeCompare(got, want) == 1
}

// Initials derives display initials from a name. Two or more words give the
// first letters of the first and last word; one word gives its first letter.
// An empty name falls back to the first letter of the email.
func Initials(name, email string) string {
	words := strings.Fields(name)
	switch {
	case len(words) >= 2:
		return upperFirst(words[0]) + upperFirst(words[len(words)-1])
	case len(words) == 1:
		return upperFirst(words[0])
	}
	return upperFirst(strings.TrimSpace(email))
}

func upperFirst(s string) string {
	for _, r := range s {
		return strings.ToUpper(string(r))
	}
	return ""
}

// NewSessionToken returns a random opaque session token (256 bits, hex encoded).
func NewSessionToken() (string, error) {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return "", fmt.Errorf("generate token: %w", err)
	}
	return fmt.Sprintf("%x", b), nil
}

// CreateSession stores a new random session token for userID and returns it.
func CreateSession(ctx context.Context, db *sql.DB, userID int64) (string, error) {
	token, err := NewSessionToken()
	if err != nil {
		return "", err
	}
	now := time.Now().UTC()
	_, err = db.ExecContext(ctx,
		`INSERT INTO sessions (token, user_id, created_at, expires_at) VALUES (?, ?, ?, ?)`,
		token, userID, now.Format(time.RFC3339), now.Add(sessionTTL).Format(time.RFC3339))
	if err != nil {
		return "", fmt.Errorf("create session: %w", err)
	}
	return token, nil
}

// Login verifies email/password and, on success, creates a session and returns
// the user together with the session token.
func Login(ctx context.Context, db *sql.DB, email, password string) (User, string, error) {
	var (
		u      User
		hashed string
	)
	err := db.QueryRowContext(ctx,
		`SELECT id, name, email, password_hash FROM users WHERE email = ?`,
		strings.TrimSpace(email)).Scan(&u.ID, &u.Name, &u.Email, &hashed)
	if errors.Is(err, sql.ErrNoRows) {
		return User{}, "", ErrInvalidCredentials
	}
	if err != nil {
		return User{}, "", fmt.Errorf("lookup user: %w", err)
	}
	if !VerifyPassword(password, hashed) {
		return User{}, "", ErrInvalidCredentials
	}
	u.Initials = Initials(u.Name, u.Email)
	token, err := CreateSession(ctx, db, u.ID)
	if err != nil {
		return User{}, "", err
	}
	return u, token, nil
}

// UserBySession resolves a session token to its user. Unknown or expired
// tokens return ErrNoSession.
func UserBySession(ctx context.Context, db *sql.DB, token string) (User, error) {
	if token == "" {
		return User{}, ErrNoSession
	}
	var (
		u         User
		expiresAt string
	)
	err := db.QueryRowContext(ctx,
		`SELECT u.id, u.name, u.email, s.expires_at
		   FROM sessions s JOIN users u ON u.id = s.user_id
		  WHERE s.token = ?`, token).Scan(&u.ID, &u.Name, &u.Email, &expiresAt)
	if errors.Is(err, sql.ErrNoRows) {
		return User{}, ErrNoSession
	}
	if err != nil {
		return User{}, fmt.Errorf("lookup session: %w", err)
	}
	exp, err := time.Parse(time.RFC3339, expiresAt)
	if err != nil {
		return User{}, fmt.Errorf("parse session expiry: %w", err)
	}
	if time.Now().UTC().After(exp) {
		return User{}, ErrNoSession
	}
	u.Initials = Initials(u.Name, u.Email)
	return u, nil
}

// DeleteSession removes the session identified by token. Unknown tokens are not an error.
func DeleteSession(ctx context.Context, db *sql.DB, token string) error {
	if token == "" {
		return nil
	}
	if _, err := db.ExecContext(ctx, `DELETE FROM sessions WHERE token = ?`, token); err != nil {
		return fmt.Errorf("delete session: %w", err)
	}
	return nil
}

// SetSessionCookie writes the session cookie for token to w.
func SetSessionCookie(w http.ResponseWriter, token string) {
	http.SetCookie(w, &http.Cookie{
		Name:     SessionCookieName,
		Value:    token,
		Path:     "/",
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
		MaxAge:   int(sessionTTL / time.Second),
	})
}

// ClearSessionCookie expires the session cookie on the client.
func ClearSessionCookie(w http.ResponseWriter) {
	http.SetCookie(w, &http.Cookie{
		Name:     SessionCookieName,
		Value:    "",
		Path:     "/",
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
		MaxAge:   -1,
	})
}

// SessionToken returns the session token carried by r, or "" if absent.
func SessionToken(r *http.Request) string {
	c, err := r.Cookie(SessionCookieName)
	if err != nil {
		return ""
	}
	return c.Value
}
