package auth_test

import (
	"testing"

	"accountable/internal/auth"
)

func TestVerifyPasswordCorrectAndWrong(t *testing.T) {
	hash, err := auth.HashPassword("correct horse")
	if err != nil {
		t.Fatalf("HashPassword: %v", err)
	}
	tests := []struct {
		name     string
		password string
		want     bool
	}{
		{"correct password verifies", "correct horse", true},
		{"wrong password rejected", "wrong horse", false},
		{"empty password rejected", "", false},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := auth.VerifyPassword(tc.password, hash); got != tc.want {
				t.Fatalf("VerifyPassword(%q) = %v, want %v", tc.password, got, tc.want)
			}
		})
	}
}

func TestVerifyPasswordMalformedHash(t *testing.T) {
	for _, bad := range []string{"", "plain", "pbkdf2-sha256$x$y$z", "other$1$a$b"} {
		if auth.VerifyPassword("anything", bad) {
			t.Fatalf("VerifyPassword accepted malformed hash %q", bad)
		}
	}
}

func TestHashPasswordSaltedDiffers(t *testing.T) {
	a, err := auth.HashPassword("same")
	if err != nil {
		t.Fatalf("HashPassword: %v", err)
	}
	b, err := auth.HashPassword("same")
	if err != nil {
		t.Fatalf("HashPassword: %v", err)
	}
	if a == b {
		t.Fatal("two hashes of the same password were identical; salt not applied")
	}
}

func TestNewSessionTokenRandom(t *testing.T) {
	seen := map[string]bool{}
	for i := 0; i < 20; i++ {
		tok, err := auth.NewSessionToken()
		if err != nil {
			t.Fatalf("NewSessionToken: %v", err)
		}
		if len(tok) < 32 {
			t.Fatalf("token too short: %q", tok)
		}
		if seen[tok] {
			t.Fatalf("duplicate token %q", tok)
		}
		seen[tok] = true
	}
}

func TestInitials(t *testing.T) {
	tests := []struct {
		name, email, want string
	}{
		{"Ada Lovelace", "ada@example.com", "AL"},
		{"Grace", "grace@example.com", "G"},
		{"", "zed@example.com", "Z"},
		{"  ", "bob@example.com", "B"},
	}
	for _, tc := range tests {
		t.Run(tc.want, func(t *testing.T) {
			if got := auth.Initials(tc.name, tc.email); got != tc.want {
				t.Fatalf("Initials(%q, %q) = %q, want %q", tc.name, tc.email, got, tc.want)
			}
		})
	}
}
