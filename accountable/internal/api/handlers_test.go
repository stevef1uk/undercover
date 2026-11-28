package api

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"

	_ "modernc.org/sqlite"

	"accountable/internal/auth"
	"accountable/internal/store"
)

// testToken is the session cookie value attached by doRequest. openTestDB sets it.
var testToken string

var dbSeq atomic.Int64

// seedTestSession inserts a teammate and a session, storing the token in testToken.
func seedTestSession(t *testing.T, db *sql.DB) {
	t.Helper()
	hash, err := auth.HashPassword("password123")
	if err != nil {
		t.Fatalf("hash password: %v", err)
	}
	res, err := db.Exec(
		`INSERT INTO users (name, email, password_hash, created_at) VALUES (?, ?, ?, ?)`,
		"Test User", "test@accountable.local", hash, "2025-01-01T00:00:00Z")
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
	testToken = token
}

// chdirModuleRoot moves the working directory to the module root (accountable/)
// so the default webDir ("web") resolves. Tests run in internal/api, so climb two levels.
func chdirModuleRoot(t *testing.T) {
	t.Helper()
	prev, err := os.Getwd()
	if err != nil {
		t.Fatalf("getwd: %v", err)
	}
	if err := os.Chdir(filepath.Join("..", "..")); err != nil {
		t.Fatalf("chdir to module root: %v", err)
	}
	t.Cleanup(func() { _ = os.Chdir(prev) })
}

func newTestMux() *http.ServeMux {
	mux := http.NewServeMux()
	RegisterRoutes(mux)
	return mux
}

// openTestDB creates a private in-memory SQLite database with the schema applied
// and points store.DB at it for the duration of the test.
func openTestDB(t *testing.T) {
	t.Helper()
	dsn := fmt.Sprintf("file:apitest%d?mode=memory&cache=shared", dbSeq.Add(1))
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
	seedTestSession(t, db)
	t.Cleanup(func() {
		store.DB = prev
		_ = db.Close()
	})
}

func doRequest(mux *http.ServeMux, method, path, body string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	if testToken != "" {
		req.AddCookie(&http.Cookie{Name: auth.SessionCookieName, Value: testToken})
	}
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	return rec
}

type searchPayload struct {
	Organizations []map[string]any `json:"organizations"`
	Contacts      []map[string]any `json:"contacts"`
	Deals         []map[string]any `json:"deals"`
}

// searchGet calls GET /api/search?q=<q>, asserts status 200 and returns the decoded body.
func searchGet(t *testing.T, mux *http.ServeMux, q string) searchPayload {
	t.Helper()
	rec := doRequest(mux, http.MethodGet, "/api/search?q="+url.QueryEscape(q), "")
	if rec.Code != http.StatusOK {
		t.Fatalf("GET /api/search?q=%s: status = %d, want 200 (body: %s)", q, rec.Code, rec.Body.String())
	}
	var body searchPayload
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("decode search body: %v (body: %s)", err, rec.Body.String())
	}
	return body
}

// namesOf returns the "name" field of each item in a search category.
func namesOf(items []map[string]any) []string {
	out := make([]string, 0, len(items))
	for _, it := range items {
		s, _ := it["name"].(string)
		out = append(out, s)
	}
	return out
}

// TestSearchMatchesAcrossCategories covers K1: a query matching an organization,
// a contact and a deal returns each in its own category.
func TestSearchMatchesAcrossCategories(t *testing.T) {
	chdirModuleRoot(t)
	openTestDB(t)
	mux := newTestMux()
	ctx := context.Background()

	if _, err := store.CreateOrganization(ctx, "Zephyr Corp", "", "", ""); err != nil {
		t.Fatalf("seed org: %v", err)
	}
	if _, err := store.CreateContact(ctx, "Zephyr Person", "p@zephyr.test", "", "", nil, "lead"); err != nil {
		t.Fatalf("seed contact: %v", err)
	}
	if _, err := store.CreateDeal(ctx, "Zephyr Deal", nil, nil, "New", 1000, ""); err != nil {
		t.Fatalf("seed deal: %v", err)
	}

	body := searchGet(t, mux, "zephyr")
	if len(body.Organizations) != 1 || len(body.Contacts) != 1 || len(body.Deals) != 1 {
		t.Fatalf("category counts = %d/%d/%d, want 1/1/1",
			len(body.Organizations), len(body.Contacts), len(body.Deals))
	}
	if got := namesOf(body.Organizations)[0]; got != "Zephyr Corp" {
		t.Fatalf("organization name = %q, want %q", got, "Zephyr Corp")
	}
	if got := namesOf(body.Contacts)[0]; got != "Zephyr Person" {
		t.Fatalf("contact name = %q, want %q", got, "Zephyr Person")
	}
	if got := namesOf(body.Deals)[0]; got != "Zephyr Deal" {
		t.Fatalf("deal name = %q, want %q", got, "Zephyr Deal")
	}
}

// TestSearchIsCaseInsensitive covers K2: upper and mixed case queries match the same rows.
func TestSearchIsCaseInsensitive(t *testing.T) {
	chdirModuleRoot(t)
	openTestDB(t)
	mux := newTestMux()

	if _, err := store.CreateOrganization(context.Background(), "Acme Widgets", "", "", ""); err != nil {
		t.Fatalf("seed org: %v", err)
	}
	for _, q := range []string{"ACME", "aCmE", "widgets"} {
		body := searchGet(t, mux, q)
		if len(body.Organizations) != 1 {
			t.Fatalf("query %q: organizations = %d, want 1", q, len(body.Organizations))
		}
	}
}

// TestSearchNoMatchReturnsEmptyArrays covers K3: a non-matching query returns 200
// with three empty, non-null arrays.
func TestSearchNoMatchReturnsEmptyArrays(t *testing.T) {
	chdirModuleRoot(t)
	openTestDB(t)
	mux := newTestMux()

	if _, err := store.CreateOrganization(context.Background(), "Acme Widgets", "", "", ""); err != nil {
		t.Fatalf("seed org: %v", err)
	}
	rec := doRequest(mux, http.MethodGet, "/api/search?q=nomatchxyz", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", rec.Code)
	}
	var raw map[string]json.RawMessage
	if err := json.Unmarshal(rec.Body.Bytes(), &raw); err != nil {
		t.Fatalf("decode: %v", err)
	}
	for _, key := range []string{"organizations", "contacts", "deals"} {
		if string(raw[key]) != "[]" {
			t.Fatalf("%s = %s, want []", key, raw[key])
		}
	}
}

// TestSearchCapsEachCategoryAtTen covers the 10-per-category cap.
func TestSearchCapsEachCategoryAtTen(t *testing.T) {
	chdirModuleRoot(t)
	openTestDB(t)
	mux := newTestMux()
	ctx := context.Background()

	for i := 0; i < 12; i++ {
		if _, err := store.CreateOrganization(ctx, fmt.Sprintf("Capco %02d", i), "", "", ""); err != nil {
			t.Fatalf("seed org %d: %v", i, err)
		}
	}
	body := searchGet(t, mux, "capco")
	if len(body.Organizations) != 10 {
		t.Fatalf("organizations = %d, want 10 (cap)", len(body.Organizations))
	}
}

// expectedStatus returns 200 when web/<relPath> exists and 404 otherwise.
func expectedStatus(relPath string) int {
	if _, err := os.Stat(filepath.Join("web", relPath)); err == nil {
		return http.StatusOK
	}
	return http.StatusNotFound
}

// assertErrorBody checks that body is a JSON object with a non-empty "error" string.
func assertErrorBody(t *testing.T, body string) {
	t.Helper()
	var m map[string]any
	if err := json.Unmarshal([]byte(body), &m); err != nil {
		t.Fatalf("error body is not JSON: %v (body: %s)", err, body)
	}
	msg, ok := m["error"].(string)
	if !ok || msg == "" {
		t.Fatalf("error body = %s, want non-empty \"error\" string", body)
	}
}

func TestIndexAndStaticRoutes(t *testing.T) {
	chdirModuleRoot(t)
	mux := newTestMux()

	tests := []struct {
		name       string
		path       string
		wantStatus int
	}{
		{name: "index serves page or 404 when absent", path: "/", wantStatus: expectedStatus("index.html")},
		{name: "static existing-or-absent file", path: "/static/style.css", wantStatus: expectedStatus("style.css")},
		{name: "static missing file is 404", path: "/static/does-not-exist.css", wantStatus: http.StatusNotFound},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			rec := doRequest(mux, http.MethodGet, tc.path, "")
			if rec.Code != tc.wantStatus {
				t.Fatalf("GET %s: status = %d, want %d", tc.path, rec.Code, tc.wantStatus)
			}
		})
	}
}

func TestStaticRejectsDotDot(t *testing.T) {
	chdirModuleRoot(t)
	mux := newTestMux()

	for _, p := range []string{"/static/../go.mod", "/static/..%2Fgo.mod", "/static/..%2F..%2Fetc%2Fpasswd"} {
		rec := doRequest(mux, http.MethodGet, p, "")
		if rec.Code == http.StatusOK {
			t.Fatalf("GET %s returned 200; traversal must be rejected", p)
		}
		if strings.Contains(rec.Body.String(), "module accountable") || strings.Contains(rec.Body.String(), "root:") {
			t.Fatalf("GET %s leaked file contents", p)
		}
	}
}

func TestInvalidJSONReturnsJSONError(t *testing.T) {
	chdirModuleRoot(t)
	openTestDB(t)
	mux := newTestMux()

	rec := doRequest(mux, http.MethodPost, "/api/organizations", "{not-json")
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("invalid JSON: status = %d, want 400 (body: %s)", rec.Code, rec.Body.String())
	}
	if ct := rec.Header().Get("Content-Type"); !strings.Contains(ct, "application/json") {
		t.Fatalf("Content-Type = %q, want application/json", ct)
	}
	assertErrorBody(t, rec.Body.String())
}

func TestCreateOrganizationReturns201(t *testing.T) {
	chdirModuleRoot(t)
	openTestDB(t)
	mux := newTestMux()

	body := `{"name":"Acme","website":"https://acme.example","industry":"Tools","notes":"key account"}`
	rec := doRequest(mux, http.MethodPost, "/api/organizations", body)
	if rec.Code != http.StatusCreated {
		t.Fatalf("POST /api/organizations: status = %d, want 201 (body: %s)", rec.Code, rec.Body.String())
	}
	if ct := rec.Header().Get("Content-Type"); !strings.Contains(ct, "application/json") {
		t.Fatalf("Content-Type = %q, want application/json", ct)
	}
	var org store.Organization
	if err := json.Unmarshal(rec.Body.Bytes(), &org); err != nil {
		t.Fatalf("response is not an Organization JSON: %v (body: %s)", err, rec.Body.String())
	}
	if org.ID == 0 || org.Name != "Acme" {
		t.Fatalf("created org = %+v, want non-zero ID and name Acme", org)
	}
}

func TestUpdateAndDeleteUnknownOrganizationReturn404(t *testing.T) {
	chdirModuleRoot(t)
	openTestDB(t)
	mux := newTestMux()

	tests := []struct {
		name   string
		method string
		path   string
		body   string
	}{
		{name: "PUT unknown id", method: http.MethodPut, path: "/api/organizations/999999",
			body: `{"name":"Ghost","website":"","industry":"","notes":""}`},
		{name: "DELETE unknown id", method: http.MethodDelete, path: "/api/organizations/999999"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			rec := doRequest(mux, tc.method, tc.path, tc.body)
			if rec.Code != http.StatusNotFound {
				t.Fatalf("%s %s: status = %d, want 404 (body: %s)", tc.method, tc.path, rec.Code, rec.Body.String())
			}
			assertErrorBody(t, rec.Body.String())
		})
	}
}

func TestDeleteExistingOrganizationReturns204(t *testing.T) {
	chdirModuleRoot(t)
	openTestDB(t)
	mux := newTestMux()

	org, err := store.CreateOrganization(context.Background(), "Doomed", "", "", "")
	if err != nil {
		t.Fatalf("seed organization: %v", err)
	}
	path := fmt.Sprintf("/api/organizations/%d", org.ID)
	rec := doRequest(mux, http.MethodDelete, path, "")
	if rec.Code != http.StatusNoContent {
		t.Fatalf("DELETE %s: status = %d, want 204 (body: %s)", path, rec.Code, rec.Body.String())
	}
}

func decodeMap(t *testing.T, body string) map[string]any {
	t.Helper()
	var m map[string]any
	if err := json.Unmarshal([]byte(body), &m); err != nil {
		t.Fatalf("not a JSON object: %v (body: %s)", err, body)
	}
	return m
}

func idFrom(t *testing.T, body string) int64 {
	t.Helper()
	id, ok := decodeMap(t, body)["id"].(float64)
	if !ok || id == 0 {
		t.Fatalf("no numeric id in: %s", body)
	}
	return int64(id)
}

func TestDealsRoutesStatusCodes(t *testing.T) {
	chdirModuleRoot(t)
	openTestDB(t)
	mux := newTestMux()

	if rec := doRequest(mux, http.MethodGet, "/api/deals", ""); rec.Code != http.StatusOK {
		t.Fatalf("GET /api/deals: status = %d, want 200", rec.Code)
	}
	rec := doRequest(mux, http.MethodPost, "/api/deals", `{"name":"Big","stage":"New","value_cents":1000}`)
	if rec.Code != http.StatusCreated {
		t.Fatalf("POST /api/deals: status = %d, want 201 (body: %s)", rec.Code, rec.Body.String())
	}
	path := fmt.Sprintf("/api/deals/%d", idFrom(t, rec.Body.String()))

	rec = doRequest(mux, http.MethodPut, path, `{"name":"Bigger","stage":"New","value_cents":2000,"probability":10}`)
	if rec.Code != http.StatusOK {
		t.Fatalf("PUT %s: status = %d, want 200 (body: %s)", path, rec.Code, rec.Body.String())
	}
	rec = doRequest(mux, http.MethodPut, "/api/deals/999999", `{"name":"Ghost","stage":"New","value_cents":0,"probability":0}`)
	if rec.Code != http.StatusNotFound {
		t.Fatalf("PUT unknown deal: status = %d, want 404 (body: %s)", rec.Code, rec.Body.String())
	}
	assertErrorBody(t, rec.Body.String())

	rec = doRequest(mux, http.MethodDelete, path, "")
	if rec.Code != http.StatusNoContent {
		t.Fatalf("DELETE %s: status = %d, want 204", path, rec.Code)
	}
}

func TestUpdateDealStageChangeSetsStageProbability(t *testing.T) {
	chdirModuleRoot(t)
	openTestDB(t)
	mux := newTestMux()

	rec := doRequest(mux, http.MethodPost, "/api/deals", `{"name":"Stage","stage":"New","value_cents":500}`)
	if rec.Code != http.StatusCreated {
		t.Fatalf("seed deal: status = %d (body: %s)", rec.Code, rec.Body.String())
	}
	path := fmt.Sprintf("/api/deals/%d", idFrom(t, rec.Body.String()))

	rec = doRequest(mux, http.MethodPut, path, `{"name":"Stage","stage":"Proposal","value_cents":500,"probability":10}`)
	if rec.Code != http.StatusOK {
		t.Fatalf("PUT %s: status = %d (body: %s)", path, rec.Code, rec.Body.String())
	}
	if p, _ := decodeMap(t, rec.Body.String())["probability"].(float64); p != 40 {
		t.Fatalf("probability after stage Proposal = %v, want 40", p)
	}
}

func TestUpdateDealUnchangedStageKeepsSuppliedProbability(t *testing.T) {
	chdirModuleRoot(t)
	openTestDB(t)
	mux := newTestMux()

	rec := doRequest(mux, http.MethodPost, "/api/deals", `{"name":"Same","stage":"New","value_cents":500}`)
	if rec.Code != http.StatusCreated {
		t.Fatalf("seed deal: status = %d (body: %s)", rec.Code, rec.Body.String())
	}
	path := fmt.Sprintf("/api/deals/%d", idFrom(t, rec.Body.String()))

	rec = doRequest(mux, http.MethodPut, path, `{"name":"Same","stage":"New","value_cents":500,"probability":33}`)
	if rec.Code != http.StatusOK {
		t.Fatalf("PUT %s: status = %d (body: %s)", path, rec.Code, rec.Body.String())
	}
	if p, _ := decodeMap(t, rec.Body.String())["probability"].(float64); p != 33 {
		t.Fatalf("probability with unchanged stage = %v, want 33", p)
	}
}

func TestCreateDealRejectsNegativeValueAndProbability(t *testing.T) {
	chdirModuleRoot(t)
	openTestDB(t)
	mux := newTestMux()

	rec := doRequest(mux, http.MethodPost, "/api/deals", `{"name":"Neg","stage":"New","value_cents":-1}`)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("negative value: status = %d, want 400 (body: %s)", rec.Code, rec.Body.String())
	}
	assertErrorBody(t, rec.Body.String())

	rec = doRequest(mux, http.MethodPost, "/api/deals", `{"name":"Ok","stage":"New","value_cents":100}`)
	if rec.Code != http.StatusCreated {
		t.Fatalf("seed deal: status = %d (body: %s)", rec.Code, rec.Body.String())
	}
	path := fmt.Sprintf("/api/deals/%d", idFrom(t, rec.Body.String()))
	rec = doRequest(mux, http.MethodPut, path, `{"name":"Ok","stage":"New","value_cents":100,"probability":150}`)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("probability 150: status = %d, want 400 (body: %s)", rec.Code, rec.Body.String())
	}
	assertErrorBody(t, rec.Body.String())
}

func TestActivitiesRoutesStatusCodes(t *testing.T) {
	chdirModuleRoot(t)
	openTestDB(t)
	mux := newTestMux()

	if rec := doRequest(mux, http.MethodGet, "/api/activities", ""); rec.Code != http.StatusOK {
		t.Fatalf("GET /api/activities: status = %d, want 200", rec.Code)
	}
	rec := doRequest(mux, http.MethodPost, "/api/activities", `{"type":"call","description":"Intro","happened_at":"2024-01-02T10:00:00Z"}`)
	if rec.Code != http.StatusCreated {
		t.Fatalf("POST /api/activities: status = %d, want 201 (body: %s)", rec.Code, rec.Body.String())
	}
	path := fmt.Sprintf("/api/activities/%d", idFrom(t, rec.Body.String()))

	rec = doRequest(mux, http.MethodPut, path, `{"type":"call","description":"Intro done","happened_at":"2024-01-02T10:00:00Z","done":true}`)
	if rec.Code != http.StatusOK {
		t.Fatalf("PUT %s: status = %d (body: %s)", path, rec.Code, rec.Body.String())
	}
	rec = doRequest(mux, http.MethodPut, "/api/activities/999999", `{"type":"call","description":"Ghost"}`)
	if rec.Code != http.StatusNotFound {
		t.Fatalf("PUT unknown activity: status = %d, want 404 (body: %s)", rec.Code, rec.Body.String())
	}
	assertErrorBody(t, rec.Body.String())

	rec = doRequest(mux, http.MethodDelete, path, "")
	if rec.Code != http.StatusNoContent {
		t.Fatalf("DELETE %s: status = %d, want 204", path, rec.Code)
	}
}

func TestCreateActivityRejectsUnknownType(t *testing.T) {
	chdirModuleRoot(t)
	openTestDB(t)
	mux := newTestMux()

	rec := doRequest(mux, http.MethodPost, "/api/activities", `{"type":"bogus","description":"x"}`)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("unknown type: status = %d, want 400 (body: %s)", rec.Code, rec.Body.String())
	}
	assertErrorBody(t, rec.Body.String())
}

func TestListActivitiesNewestFirst(t *testing.T) {
	chdirModuleRoot(t)
	openTestDB(t)
	mux := newTestMux()

	// Seed the older activity first so it has the lower id and earlier happened_at.
	older := doRequest(mux, http.MethodPost, "/api/activities", `{"type":"note","description":"old","happened_at":"2024-01-01T09:00:00Z"}`)
	if older.Code != http.StatusCreated {
		t.Fatalf("seed older activity: status = %d (body: %s)", older.Code, older.Body.String())
	}
	newer := doRequest(mux, http.MethodPost, "/api/activities", `{"type":"note","description":"new","happened_at":"2024-06-01T09:00:00Z"}`)
	if newer.Code != http.StatusCreated {
		t.Fatalf("seed newer activity: status = %d (body: %s)", newer.Code, newer.Body.String())
	}

	rec := doRequest(mux, http.MethodGet, "/api/activities", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("GET /api/activities: status = %d, want 200 (body: %s)", rec.Code, rec.Body.String())
	}
	var rows []map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &rows); err != nil {
		t.Fatalf("list is not a JSON array: %v (body: %s)", err, rec.Body.String())
	}
	if len(rows) < 2 {
		t.Fatalf("list length = %d, want at least 2", len(rows))
	}
	// Collect descriptions and happened_at values in the order the API returned them.
	descs := make([]string, 0, len(rows))
	times := make([]string, 0, len(rows))
	for _, r := range rows {
		d, _ := r["description"].(string)
		h, _ := r["happened_at"].(string)
		descs = append(descs, d)
		times = append(times, h)
	}

	// Timestamps must be non-increasing (newest first). All values use the same
	// RFC3339 UTC format, so lexical comparison matches chronological order.
	for i := 1; i < len(times); i++ {
		if times[i-1] < times[i] {
			t.Fatalf("activities not newest first: happened_at[%d]=%q before happened_at[%d]=%q (descriptions: %v)",
				i-1, times[i-1], i, times[i], descs)
		}
	}

	// Independently of insertion order or ids, the seeded "new" activity must precede "old".
	idxNew, idxOld := -1, -1
	for i, d := range descs {
		switch d {
		case "new":
			idxNew = i
		case "old":
			idxOld = i
		}
	}
	if idxNew < 0 || idxOld < 0 {
		t.Fatalf("seeded activities missing from list: descriptions = %v", descs)
	}
	if idxNew > idxOld {
		t.Fatalf("newest activity %q at index %d, after older %q at index %d", "new", idxNew, "old", idxOld)
	}
}

func TestAuthFlowAndGuard(t *testing.T) {
	chdirModuleRoot(t)
	openTestDB(t)
	mux := newTestMux()
	session := testToken
	defer func() { testToken = session }()

	t.Run("health is public", func(t *testing.T) {
		testToken = ""
		rec := doRequest(mux, http.MethodGet, "/api/health", "")
		if rec.Code != http.StatusOK {
			t.Fatalf("GET /api/health without session: status = %d, want 200", rec.Code)
		}
	})

	t.Run("protected route without session is 401", func(t *testing.T) {
		testToken = ""
		rec := doRequest(mux, http.MethodGet, "/api/organizations", "")
		if rec.Code != http.StatusUnauthorized {
			t.Fatalf("GET /api/organizations without session: status = %d, want 401", rec.Code)
		}
		assertErrorBody(t, rec.Body.String())
	})

	t.Run("login rejects wrong password", func(t *testing.T) {
		testToken = ""
		rec := doRequest(mux, http.MethodPost, "/api/auth/login", `{"email":"test@accountable.local","password":"wrong"}`)
		if rec.Code != http.StatusUnauthorized {
			t.Fatalf("login with wrong password: status = %d, want 401 (body: %s)", rec.Code, rec.Body.String())
		}
		assertErrorBody(t, rec.Body.String())
	})

	t.Run("login issues session cookie", func(t *testing.T) {
		testToken = ""
		rec := doRequest(mux, http.MethodPost, "/api/auth/login", `{"email":"test@accountable.local","password":"password123"}`)
		if rec.Code != http.StatusOK {
			t.Fatalf("login: status = %d, want 200 (body: %s)", rec.Code, rec.Body.String())
		}
		token := ""
		for _, c := range rec.Result().Cookies() {
			if c.Name == auth.SessionCookieName {
				token = c.Value
			}
		}
		if token == "" {
			t.Fatalf("login did not set %s cookie", auth.SessionCookieName)
		}
		if email, _ := decodeMap(t, rec.Body.String())["email"].(string); email != "test@accountable.local" {
			t.Fatalf("login email = %q, want test@accountable.local", email)
		}
	})

	t.Run("me returns current user with session", func(t *testing.T) {
		testToken = session
		rec := doRequest(mux, http.MethodGet, "/api/auth/me", "")
		if rec.Code != http.StatusOK {
			t.Fatalf("GET /api/auth/me with session: status = %d, want 200 (body: %s)", rec.Code, rec.Body.String())
		}
		if email, _ := decodeMap(t, rec.Body.String())["email"].(string); email != "test@accountable.local" {
			t.Fatalf("me email = %q, want test@accountable.local", email)
		}
	})

	t.Run("me without session is 401", func(t *testing.T) {
		testToken = ""
		rec := doRequest(mux, http.MethodGet, "/api/auth/me", "")
		if rec.Code != http.StatusUnauthorized {
			t.Fatalf("GET /api/auth/me without session: status = %d, want 401", rec.Code)
		}
	})

	// Logout invalidates the session, so it runs last.
	t.Run("logout ends session", func(t *testing.T) {
		testToken = session
		rec := doRequest(mux, http.MethodPost, "/api/auth/logout", "")
		if rec.Code != http.StatusNoContent {
			t.Fatalf("logout: status = %d, want 204 (body: %s)", rec.Code, rec.Body.String())
		}
		rec = doRequest(mux, http.MethodGet, "/api/organizations", "")
		if rec.Code != http.StatusUnauthorized {
			t.Fatalf("GET /api/organizations after logout: status = %d, want 401", rec.Code)
		}
	})
}
