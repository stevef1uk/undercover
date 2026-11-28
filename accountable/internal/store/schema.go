package store

import (
	"database/sql"
	"fmt"
	"strings"
)

// Organization is a company tracked in the CRM.
type Organization struct {
	ID        int64  `json:"id"`
	Name      string `json:"name"`
	Website   string `json:"website"`
	Industry  string `json:"industry"`
	Notes     string `json:"notes"`
	CreatedAt string `json:"created_at"` // RFC3339 UTC
}

// Contact is a person, optionally linked to an organization.
type Contact struct {
	ID             int64  `json:"id"`
	Name           string `json:"name"`
	Email          string `json:"email"`
	Phone          string `json:"phone"`
	JobTitle       string `json:"job_title"`
	OrganizationID *int64 `json:"organization_id"` // nullable
	Status         string `json:"status"`          // "lead" | "qualified" | "customer"
	CreatedAt      string `json:"created_at"`      // RFC3339 UTC
}

// Deal is a sales opportunity. Money is stored as integer cents.
type Deal struct {
	ID             int64  `json:"id"`
	Name           string `json:"name"`
	OrganizationID *int64 `json:"organization_id"` // nullable
	ContactID      *int64 `json:"contact_id"`      // nullable
	Stage          string `json:"stage"`
	ValueCents     int64  `json:"value_cents"`
	Probability    int    `json:"probability"`
	Position       int    `json:"position"`
	CloseDate      string `json:"close_date"` // YYYY-MM-DD
	CreatedAt      string `json:"created_at"` // RFC3339 UTC
}

// Activity is a logged interaction: note, call or email.
type Activity struct {
	ID          int64  `json:"id"`
	Type        string `json:"type"` // "note" | "call" | "email"
	Description string `json:"description"`
	HappenedAt  string `json:"happened_at"` // RFC3339 UTC
	FollowUp    string `json:"follow_up"`   // YYYY-MM-DD, may be empty
	Done        bool   `json:"done"`
	ContactID   *int64 `json:"contact_id"`
	DealID      *int64 `json:"deal_id"`
	CreatedAt   string `json:"created_at"` // RFC3339 UTC
}

// schemaStatements holds all CREATE TABLE DDL. This is the only place DDL lives.
var schemaStatements = []string{
	`CREATE TABLE IF NOT EXISTS organizations (
		id         INTEGER PRIMARY KEY AUTOINCREMENT,
		name       TEXT NOT NULL,
		website    TEXT NOT NULL DEFAULT '',
		industry   TEXT NOT NULL DEFAULT '',
		notes      TEXT NOT NULL DEFAULT '',
		created_at TEXT NOT NULL
	)`,
	`CREATE TABLE IF NOT EXISTS contacts (
		id              INTEGER PRIMARY KEY AUTOINCREMENT,
		name            TEXT NOT NULL,
		email           TEXT NOT NULL DEFAULT '',
		phone           TEXT NOT NULL DEFAULT '',
		job_title       TEXT NOT NULL DEFAULT '',
		organization_id INTEGER REFERENCES organizations(id) ON DELETE SET NULL,
		status          TEXT NOT NULL DEFAULT 'lead',
		created_at      TEXT NOT NULL
	)`,
	`CREATE TABLE IF NOT EXISTS deals (
		id              INTEGER PRIMARY KEY AUTOINCREMENT,
		name            TEXT NOT NULL,
		organization_id INTEGER REFERENCES organizations(id) ON DELETE SET NULL,
		contact_id      INTEGER REFERENCES contacts(id) ON DELETE SET NULL,
		stage           TEXT NOT NULL DEFAULT '',
		value_cents     INTEGER NOT NULL DEFAULT 0,
		probability     INTEGER NOT NULL DEFAULT 0,
		position        INTEGER NOT NULL DEFAULT 0,
		close_date      TEXT NOT NULL DEFAULT '',
		created_at      TEXT NOT NULL
	)`,
	`CREATE TABLE IF NOT EXISTS activities (
		id          INTEGER PRIMARY KEY AUTOINCREMENT,
		type        TEXT NOT NULL,
		description TEXT NOT NULL DEFAULT '',
		happened_at TEXT NOT NULL,
		follow_up   TEXT NOT NULL DEFAULT '',
		done        INTEGER NOT NULL DEFAULT 0,
		contact_id  INTEGER REFERENCES contacts(id) ON DELETE SET NULL,
		deal_id     INTEGER REFERENCES deals(id) ON DELETE SET NULL,
		created_at  TEXT NOT NULL
	)`,
}

// extraStatements adds the Week 1 teammate and session tables.
var extraStatements = []string{
	`CREATE TABLE IF NOT EXISTS users (
		id            INTEGER PRIMARY KEY AUTOINCREMENT,
		name          TEXT NOT NULL,
		email         TEXT NOT NULL UNIQUE,
		password_hash TEXT NOT NULL,
		created_at    TEXT NOT NULL
	)`,
	`CREATE TABLE IF NOT EXISTS sessions (
		token      TEXT PRIMARY KEY,
		user_id    INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
		created_at TEXT NOT NULL,
		expires_at TEXT NOT NULL
	)`,
}

// attributionAlters adds created_by/updated_by columns. SQLite has no
// ADD COLUMN IF NOT EXISTS, so InitSchema ignores "duplicate column" errors.
var attributionAlters = []string{
	`ALTER TABLE organizations ADD COLUMN created_by INTEGER REFERENCES users(id)`,
	`ALTER TABLE organizations ADD COLUMN updated_by INTEGER REFERENCES users(id)`,
	`ALTER TABLE contacts ADD COLUMN created_by INTEGER REFERENCES users(id)`,
	`ALTER TABLE contacts ADD COLUMN updated_by INTEGER REFERENCES users(id)`,
	`ALTER TABLE deals ADD COLUMN created_by INTEGER REFERENCES users(id)`,
	`ALTER TABLE deals ADD COLUMN updated_by INTEGER REFERENCES users(id)`,
	`ALTER TABLE activities ADD COLUMN created_by INTEGER REFERENCES users(id)`,
	`ALTER TABLE activities ADD COLUMN updated_by INTEGER REFERENCES users(id)`,
}

// InitSchema creates all tables if they do not already exist. It is safe to call repeatedly.
func InitSchema(db *sql.DB) error {
	if db == nil {
		return fmt.Errorf("init schema: nil database")
	}
	all := append(append([]string{}, schemaStatements...), extraStatements...)
	for _, stmt := range all {
		if _, err := db.Exec(stmt); err != nil {
			return fmt.Errorf("init schema: %w", err)
		}
	}
	for _, stmt := range attributionAlters {
		if _, err := db.Exec(stmt); err != nil && !strings.Contains(err.Error(), "duplicate column name") {
			return fmt.Errorf("init schema: %w", err)
		}
	}
	return nil
}
