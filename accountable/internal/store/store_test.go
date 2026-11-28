package store

import (
	"context"
	"database/sql"
	"errors"
	"path/filepath"
	"testing"
)

// newTestDB opens an isolated SQLite file for one test, initializes the schema,
// and points the package-level DB at it for the duration of the test.
func newTestDB(t *testing.T) *sql.DB {
	t.Helper()
	db, err := sql.Open("sqlite", filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatalf("open db: %v", err)
	}
	t.Cleanup(func() { db.Close() })
	if err := InitSchema(db); err != nil {
		t.Fatalf("init schema: %v", err)
	}
	prev := DB
	DB = db
	t.Cleanup(func() { DB = prev })
	return db
}

func TestDBNotInitialized(t *testing.T) {
	prev := DB
	DB = nil
	t.Cleanup(func() { DB = prev })
	if _, err := ListOrganizations(context.Background()); err == nil {
		t.Fatal("expected error when DB is nil")
	}
}

func TestListOrganizationsEmptyNotNil(t *testing.T) {
	newTestDB(t)
	got, err := ListOrganizations(context.Background())
	if err != nil {
		t.Fatalf("list: %v", err)
	}
	if got == nil {
		t.Fatal("expected empty slice, got nil")
	}
	if len(got) != 0 {
		t.Fatalf("expected 0 orgs, got %d", len(got))
	}
}

func TestCreateOrganizationRoundTrip(t *testing.T) {
	newTestDB(t)
	ctx := context.Background()
	o, err := CreateOrganization(ctx, "Acme", "https://acme.test", "Tools", "notes")
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	if o.ID == 0 {
		t.Fatal("expected non-zero ID")
	}
	if o.CreatedAt == "" {
		t.Fatal("expected CreatedAt set")
	}
	if o.Name != "Acme" || o.Website != "https://acme.test" || o.Industry != "Tools" || o.Notes != "notes" {
		t.Fatalf("unexpected org: %+v", o)
	}
	list, err := ListOrganizations(ctx)
	if err != nil {
		t.Fatalf("list: %v", err)
	}
	if len(list) != 1 || list[0].ID != o.ID {
		t.Fatalf("expected one org with ID %d, got %+v", o.ID, list)
	}
}

func TestCreateOrganizationValidation(t *testing.T) {
	newTestDB(t)
	tests := []struct {
		name    string
		orgName string
	}{
		{"empty name", ""},
		{"whitespace name", "   "},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			_, err := CreateOrganization(context.Background(), tc.orgName, "", "", "")
			if !errors.Is(err, ErrInvalid) {
				t.Fatalf("expected ErrInvalid, got %v", err)
			}
		})
	}
}

func TestUpdateOrganization(t *testing.T) {
	newTestDB(t)
	ctx := context.Background()
	o, err := CreateOrganization(ctx, "Old", "", "", "")
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	updated, err := UpdateOrganization(ctx, o.ID, "New", "https://new.test", "Retail", "x")
	if err != nil {
		t.Fatalf("update: %v", err)
	}
	if updated.ID != o.ID || updated.Name != "New" || updated.Industry != "Retail" {
		t.Fatalf("unexpected updated org: %+v", updated)
	}
}

func TestUpdateOrganizationNotFound(t *testing.T) {
	newTestDB(t)
	_, err := UpdateOrganization(context.Background(), 999, "X", "", "", "")
	if !errors.Is(err, ErrNotFound) {
		t.Fatalf("expected ErrNotFound, got %v", err)
	}
}

func TestDeleteOrganization(t *testing.T) {
	newTestDB(t)
	ctx := context.Background()
	o, err := CreateOrganization(ctx, "Gone", "", "", "")
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	if err := DeleteOrganization(ctx, o.ID); err != nil {
		t.Fatalf("delete: %v", err)
	}
	if err := DeleteOrganization(ctx, o.ID); !errors.Is(err, ErrNotFound) {
		t.Fatalf("second delete: expected ErrNotFound, got %v", err)
	}
}

func TestCreateContactDefaultsStatus(t *testing.T) {
	newTestDB(t)
	c, err := CreateContact(context.Background(), "Ada", "ada@x.test", "", "CTO", nil, "")
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	if c.Status != "lead" {
		t.Fatalf("expected default status lead, got %q", c.Status)
	}
	if c.OrganizationID != nil {
		t.Fatalf("expected nil organization, got %v", *c.OrganizationID)
	}
}

func TestCreateContactInvalidStatus(t *testing.T) {
	newTestDB(t)
	_, err := CreateContact(context.Background(), "Ada", "", "", "", nil, "bogus")
	if !errors.Is(err, ErrInvalid) {
		t.Fatalf("expected ErrInvalid, got %v", err)
	}
}

func TestCreateContactWithOrganization(t *testing.T) {
	newTestDB(t)
	ctx := context.Background()
	o, err := CreateOrganization(ctx, "Acme", "", "", "")
	if err != nil {
		t.Fatalf("create org: %v", err)
	}
	orgID := o.ID
	c, err := CreateContact(ctx, "Bob", "", "", "", &orgID, "customer")
	if err != nil {
		t.Fatalf("create contact: %v", err)
	}
	if c.OrganizationID == nil || *c.OrganizationID != orgID {
		t.Fatalf("expected organization %d, got %v", orgID, c.OrganizationID)
	}
	if c.Status != "customer" {
		t.Fatalf("expected status customer, got %q", c.Status)
	}
}

func TestListContactsFilterByStatus(t *testing.T) {
	newTestDB(t)
	ctx := context.Background()
	if _, err := CreateContact(ctx, "A", "", "", "", nil, "lead"); err != nil {
		t.Fatal(err)
	}
	if _, err := CreateContact(ctx, "B", "", "", "", nil, "customer"); err != nil {
		t.Fatal(err)
	}
	all, err := ListContacts(ctx, "")
	if err != nil || len(all) != 2 {
		t.Fatalf("list all: len=%d err=%v", len(all), err)
	}
	cust, err := ListContacts(ctx, "customer")
	if err != nil || len(cust) != 1 || cust[0].Name != "B" {
		t.Fatalf("list customer: %+v err=%v", cust, err)
	}
	if _, err := ListContacts(ctx, "bogus"); !errors.Is(err, ErrInvalid) {
		t.Fatalf("list bogus: expected ErrInvalid, got %v", err)
	}
}

func TestDeleteContact(t *testing.T) {
	newTestDB(t)
	ctx := context.Background()
	c, err := CreateContact(ctx, "Del", "", "", "", nil, "lead")
	if err != nil {
		t.Fatal(err)
	}
	if err := DeleteContact(ctx, c.ID); err != nil {
		t.Fatalf("delete: %v", err)
	}
	if err := DeleteContact(ctx, c.ID); !errors.Is(err, ErrNotFound) {
		t.Fatalf("second delete: expected ErrNotFound, got %v", err)
	}
}

func tableExists(t *testing.T, db *sql.DB, name string) bool {
	t.Helper()
	var n int
	if err := db.QueryRow(`SELECT COUNT(*) FROM sqlite_master WHERE type = 'table' AND name = ?`, name).Scan(&n); err != nil {
		t.Fatalf("table lookup %s: %v", name, err)
	}
	return n == 1
}

func columnExists(t *testing.T, db *sql.DB, table, col string) bool {
	t.Helper()
	var n int
	if err := db.QueryRow(`SELECT COUNT(*) FROM pragma_table_info(?) WHERE name = ?`, table, col).Scan(&n); err != nil {
		t.Fatalf("column lookup %s.%s: %v", table, col, err)
	}
	return n == 1
}

func TestInitSchemaCreatesUsersAndSessions(t *testing.T) {
	db := newTestDB(t)
	for _, name := range []string{"users", "sessions"} {
		if !tableExists(t, db, name) {
			t.Fatalf("expected table %s to exist", name)
		}
	}
}

func TestInitSchemaAddsAttributionColumns(t *testing.T) {
	db := newTestDB(t)
	for _, table := range []string{"organizations", "contacts", "deals", "activities"} {
		for _, col := range []string{"created_by", "updated_by"} {
			if !columnExists(t, db, table, col) {
				t.Fatalf("expected column %s.%s to exist", table, col)
			}
		}
	}
}

func TestInitSchemaAttributionIdempotent(t *testing.T) {
	db := newTestDB(t)
	if err := InitSchema(db); err != nil {
		t.Fatalf("second init schema: %v", err)
	}
}

func TestUserAndSessionRoundTrip(t *testing.T) {
	db := newTestDB(t)
	res, err := db.Exec(`INSERT INTO users (name, email, password_hash, created_at) VALUES (?, ?, ?, ?)`,
		"Alex Rivera", "alex@example.test", "hash", nowRFC3339())
	if err != nil {
		t.Fatalf("insert user: %v", err)
	}
	uid, err := res.LastInsertId()
	if err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`INSERT INTO sessions (token, user_id, created_at, expires_at) VALUES (?, ?, ?, ?)`,
		"tok-123", uid, nowRFC3339(), nowRFC3339()); err != nil {
		t.Fatalf("insert session: %v", err)
	}
	var gotUser int64
	var gotEmail string
	if err := db.QueryRow(`SELECT u.id, u.email FROM sessions s JOIN users u ON u.id = s.user_id WHERE s.token = ?`, "tok-123").Scan(&gotUser, &gotEmail); err != nil {
		t.Fatalf("join session: %v", err)
	}
	if gotUser != uid || gotEmail != "alex@example.test" {
		t.Fatalf("unexpected session owner: id=%d email=%q", gotUser, gotEmail)
	}
	if _, err := db.Exec(`INSERT INTO users (name, email, password_hash, created_at) VALUES (?, ?, ?, ?)`,
		"Dup", "alex@example.test", "hash", nowRFC3339()); err == nil {
		t.Fatal("expected unique email constraint to reject duplicate")
	}
}

func TestCreateOrganizationRecordsActor(t *testing.T) {
	db := newTestDB(t)
	ctx := WithActor(context.Background(), 7)
	o, err := CreateOrganization(ctx, "Attributed", "", "", "")
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	var createdBy, updatedBy sql.NullInt64
	if err := db.QueryRow(`SELECT created_by, updated_by FROM organizations WHERE id = ?`, o.ID).Scan(&createdBy, &updatedBy); err != nil {
		t.Fatalf("read attribution: %v", err)
	}
	if !createdBy.Valid || createdBy.Int64 != 7 || !updatedBy.Valid || updatedBy.Int64 != 7 {
		t.Fatalf("expected created_by=7 updated_by=7, got %+v %+v", createdBy, updatedBy)
	}
}

func TestUpdateOrganizationChangesUpdatedBy(t *testing.T) {
	db := newTestDB(t)
	o, err := CreateOrganization(WithActor(context.Background(), 1), "Original", "", "", "")
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	if _, err := UpdateOrganization(WithActor(context.Background(), 2), o.ID, "Renamed", "", "", ""); err != nil {
		t.Fatalf("update: %v", err)
	}
	var createdBy, updatedBy int64
	if err := db.QueryRow(`SELECT created_by, updated_by FROM organizations WHERE id = ?`, o.ID).Scan(&createdBy, &updatedBy); err != nil {
		t.Fatalf("read attribution: %v", err)
	}
	if createdBy != 1 || updatedBy != 2 {
		t.Fatalf("expected created_by=1 updated_by=2, got %d %d", createdBy, updatedBy)
	}
}

func TestCreateWithoutActorLeavesAttributionNull(t *testing.T) {
	db := newTestDB(t)
	o, err := CreateOrganization(context.Background(), "Anonymous", "", "", "")
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	var createdBy sql.NullInt64
	if err := db.QueryRow(`SELECT created_by FROM organizations WHERE id = ?`, o.ID).Scan(&createdBy); err != nil {
		t.Fatalf("read attribution: %v", err)
	}
	if createdBy.Valid {
		t.Fatalf("expected NULL created_by without actor, got %d", createdBy.Int64)
	}
}
