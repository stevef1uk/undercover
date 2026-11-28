package store

import (
	"database/sql"
	"path/filepath"
	"testing"

	_ "modernc.org/sqlite"
)

func openTestDB(t *testing.T) *sql.DB {
	t.Helper()
	path := filepath.Join(t.TempDir(), "test.db")
	db, err := sql.Open("sqlite", path)
	if err != nil {
		t.Fatalf("open sqlite: %v", err)
	}
	t.Cleanup(func() { db.Close() })
	return db
}

func TestInitSchema(t *testing.T) {
	tests := []struct {
		name  string
		table string
	}{
		{name: "organizations table", table: "organizations"},
		{name: "contacts table", table: "contacts"},
		{name: "deals table", table: "deals"},
		{name: "activities table", table: "activities"},
	}

	db := openTestDB(t)
	if err := InitSchema(db); err != nil {
		t.Fatalf("InitSchema first call: %v", err)
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			var name string
			err := db.QueryRow(
				"SELECT name FROM sqlite_master WHERE type='table' AND name=?", tc.table,
			).Scan(&name)
			if err != nil {
				t.Fatalf("table %s not created: %v", tc.table, err)
			}
		})
	}
}

func TestInitSchemaIdempotent(t *testing.T) {
	db := openTestDB(t)
	if err := InitSchema(db); err != nil {
		t.Fatalf("first InitSchema: %v", err)
	}
	if err := InitSchema(db); err != nil {
		t.Fatalf("second InitSchema should succeed: %v", err)
	}
}

func TestInitSchemaNilDB(t *testing.T) {
	if err := InitSchema(nil); err == nil {
		t.Fatal("expected error for nil database")
	}
}

func TestDealAmountStoredAsInteger(t *testing.T) {
	db := openTestDB(t)
	if err := InitSchema(db); err != nil {
		t.Fatalf("InitSchema: %v", err)
	}
	if _, err := db.Exec(
		"INSERT INTO deals (name, amount_cents, close_date, created_at) VALUES (?, ?, ?, ?)",
		"Big deal", 1250050, "2025-03-31", "2025-01-01T00:00:00Z",
	); err != nil {
		t.Fatalf("insert deal: %v", err)
	}
	var typ string
	if err := db.QueryRow("SELECT typeof(amount_cents) FROM deals LIMIT 1").Scan(&typ); err != nil {
		t.Fatalf("typeof query: %v", err)
	}
	if typ != "integer" {
		t.Fatalf("amount_cents type = %q, want integer", typ)
	}
}
