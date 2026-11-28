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
