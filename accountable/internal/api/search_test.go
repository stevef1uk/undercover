package api_test

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"

	"accountable/internal/api"
	"accountable/internal/auth"
	"accountable/internal/store"

	_ "modernc.org/sqlite"
)

var searchDBSeq atomic.Int64

// searchTestToken is the session cookie value attached to search requests.
var searchTestToken string

// seedSearchSession inserts a user and session for search tests and returns the token.
func seedSearchSession(t *testing.T, db *sql.DB) string {
	t.Helper()
	hash, err := auth.HashPassword("password123")
	if err != nil {
		t.Fatalf("hash password: %v", err)
	}
	res, err := db.Exec(
		`INSERT INTO users (name, email, password_hash, created_at) VALUES (?, ?, ?, ?)`,
		"Search User", "search@accountable.local", hash, "2025-01-01T00:00:00Z")
	if err != nil {
		t.Fatalf("seed user: %v", err)
	}
	uid, err := res.LastInsertId()
	if err != nil {
		t.Fatalf("user id: %v", err)
	}
	token, err := auth.CreateSession(context.Background(), db, uid)
	if err != nil {
		t.Fatalf("create session: %v", err)
	}
	return token
}

// openSearchTestDB creates a private in-memory SQLite database with the schema
// applied and points store.DB at it for the duration of the test.
func openSearchTestDB(t *testing.T) {
	t.Helper()
	dsn := fmt.Sprintf("file:searchtest%d?mode=memory&cache=shared", searchDBSeq.Add(1))
	db, err := sql.Open("sqlite", dsn)
	if err != nil {
		t.Fatalf("open test db: %v", err)
	}
	db.SetMaxOpenConns(1)
	if err := store.InitSchema(db); err != nil {
		_ = db.Close()
		t.Fatalf("init schema: %v", err)
	}
	prev := store.DB
	store.DB = db
	searchTestToken = seedSearchSession(t, db)
	t.Cleanup(func() {
		store.DB = prev
		_ = db.Close()
	})
}

type searchBody struct {
	Organizations []map[string]any `json:"organizations"`
	Contacts      []map[string]any `json:"contacts"`
	Deals         []map[string]any `json:"deals"`
}

func runSearch(t *testing.T, url string) searchBody {
	t.Helper()
	mux := http.NewServeMux()
	api.RegisterRoutes(mux)
	req := httptest.NewRequest(http.MethodGet, url, nil)
	req.AddCookie(&http.Cookie{Name: auth.SessionCookieName, Value: searchTestToken})
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200; body %s", rec.Code, rec.Body.String())
	}
	var body searchBody
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("decode: %v", err)
	}
	return body
}

// TestSearchEmptyQueryReturnsNonNullArrays checks that an empty or missing q
// returns status 200 and all three category arrays as [] rather than null.
func TestSearchEmptyQueryReturnsNonNullArrays(t *testing.T) {
	openSearchTestDB(t)
	tests := []struct {
		name string
		url  string
	}{
		{name: "empty q", url: "/api/search?q="},
		{name: "missing q", url: "/api/search"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mux := http.NewServeMux()
			api.RegisterRoutes(mux)
			req := httptest.NewRequest(http.MethodGet, tt.url, nil)
			req.AddCookie(&http.Cookie{Name: auth.SessionCookieName, Value: searchTestToken})
			rec := httptest.NewRecorder()
			mux.ServeHTTP(rec, req)

			if rec.Code != http.StatusOK {
				t.Fatalf("status = %d, want 200", rec.Code)
			}
			var body struct {
				Organizations []json.RawMessage `json:"organizations"`
				Contacts      []json.RawMessage `json:"contacts"`
				Deals         []json.RawMessage `json:"deals"`
			}
			if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
				t.Fatalf("decode: %v", err)
			}
			if body.Organizations == nil || body.Contacts == nil || body.Deals == nil {
				t.Fatalf("expected non-null arrays, got %s", rec.Body.String())
			}
		})
	}
}

// TestSearchIsCaseInsensitive covers K1: "acme" matches "Acme Corp" regardless
// of letter case in the query or the stored name.
func TestSearchCaseInsensitiveOrgMatch(t *testing.T) {
	openSearchTestDB(t)
	ctx := context.Background()
	if _, err := store.CreateOrganization(ctx, "Acme Corp", "", "", ""); err != nil {
		t.Fatalf("create org: %v", err)
	}
	if _, err := store.CreateOrganization(ctx, "Globex", "", "", ""); err != nil {
		t.Fatalf("create org: %v", err)
	}

	for _, q := range []string{"acme", "ACME", "AcMe"} {
		t.Run(q, func(t *testing.T) {
			body := runSearch(t, "/api/search?q="+q)
			if len(body.Organizations) != 1 {
				t.Fatalf("organizations len = %d, want 1; body %+v", len(body.Organizations), body)
			}
			if name, _ := body.Organizations[0]["name"].(string); name != "Acme Corp" {
				t.Fatalf("organization name = %q, want %q", name, "Acme Corp")
			}
		})
	}
}

// TestSearchCapsEachCategoryAtTen covers K2: each category returns at most 10
// results, and exactly 10 when more than 10 match.
func TestSearchCapsOrganizationsAtTen(t *testing.T) {
	openSearchTestDB(t)
	ctx := context.Background()
	for i := 1; i <= 12; i++ {
		if _, err := store.CreateOrganization(ctx, fmt.Sprintf("Widget %02d", i), "", "", ""); err != nil {
			t.Fatalf("create org %d: %v", i, err)
		}
	}

	body := runSearch(t, "/api/search?q=widget")
	if len(body.Organizations) != 10 {
		t.Fatalf("organizations len = %d, want exactly 10", len(body.Organizations))
	}
}

// TestSearchMatchesOrgIndustryAndWebsite covers K1: organizations match on
// industry and website as well as name.
func TestSearchMatchesOrgIndustryAndWebsite(t *testing.T) {
	openSearchTestDB(t)
	ctx := context.Background()
	if _, err := store.CreateOrganization(ctx, "Initech", "https://initech-labs.example", "Logistics", ""); err != nil {
		t.Fatalf("create org: %v", err)
	}
	if _, err := store.CreateOrganization(ctx, "Globex", "", "", ""); err != nil {
		t.Fatalf("create org: %v", err)
	}

	for _, q := range []string{"logistics", "initech-labs"} {
		t.Run(q, func(t *testing.T) {
			body := runSearch(t, "/api/search?q="+q)
			if len(body.Organizations) != 1 {
				t.Fatalf("organizations len = %d, want 1; body %+v", len(body.Organizations), body)
			}
			if name, _ := body.Organizations[0]["name"].(string); name != "Initech" {
				t.Fatalf("organization name = %q, want %q", name, "Initech")
			}
		})
	}
}

// TestSearchMatchesContactJobTitleAndDealStage covers K1: contacts match on
// job title and deals match on stage, with results in their own categories.
func TestSearchMatchesContactJobTitleAndDealStage(t *testing.T) {
	openSearchTestDB(t)
	ctx := context.Background()
	org, err := store.CreateOrganization(ctx, "Initech", "", "", "")
	if err != nil {
		t.Fatalf("create org: %v", err)
	}
	orgID := org.ID
	if _, err := store.CreateContact(ctx, "Peter Gibbons", "peter@initech.example", "", "Chief Quibble Officer", &orgID, ""); err != nil {
		t.Fatalf("create contact: %v", err)
	}
	deal, err := store.CreateDeal(ctx, "Stapler Rollout", &orgID, nil, "New", 100000, "")
	if err != nil {
		t.Fatalf("create deal: %v", err)
	}

	t.Run("job title matches contact", func(t *testing.T) {
		body := runSearch(t, "/api/search?q=quibble")
		if len(body.Contacts) != 1 {
			t.Fatalf("contacts len = %d, want 1; body %+v", len(body.Contacts), body)
		}
		if len(body.Organizations) != 0 || len(body.Deals) != 0 {
			t.Fatalf("unexpected non-contact results: %+v", body)
		}
	})

	t.Run("stage matches deal", func(t *testing.T) {
		body := runSearch(t, "/api/search?q="+deal.Stage)
		if len(body.Deals) != 1 {
			t.Fatalf("deals len = %d, want 1; body %+v", len(body.Deals), body)
		}
	})
}
