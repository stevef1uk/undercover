# Implementation plan: search-and-dashboard-api

Active phase: search-and-dashboard-api. Verification: `cd accountable && go test ./...`.
Scope is limited to the four required_files below. Later phases (week1-ui, week1-e2e) are deferred.

## Bead map

### crm-w9y: accountable/internal/api/search.go
- Scope: Implement `GET /api/search?q=` as a case-insensitive substring match across organizations, contacts and deals.
- Architecture: search.go owns the search handler; it is the only file that owns search SQL-level matching.
- Interfaces: HTTP handler for GET /api/search returning `{"organizations":[],"contacts":[],"deals":[]}` with non-null arrays, max 10 per category.
- Depends on: accountable/internal/store/store.go (store reads used for matching).
- Consumed by: accountable/internal/api/handlers.go (route registration), accountable/internal/api/search_test.go.
- Acceptance: empty query returns non-null empty arrays; matching is case-insensitive; each category is capped at 10; organizations match on name, industry and website; contacts match on name and job title; deals match on name and stage.
- Verify: `cd accountable && go test ./...`

### crm-kqr: accountable/internal/store/store.go
- Scope: Enrich dashboard metrics with expected revenue, won this month, stage totals, and overdue and upcoming follow-ups, alongside the existing List, Create, Update and Delete functions.
- Architecture: store.go owns `var DB *sql.DB` and all query functions. Expected revenue is `round(value_cents * probability / 100)` summed across open deals (stages other than Won and Lost), using half-up rounding.
- Interfaces: existing signatures from architecture (ListOrganizations, ListContacts, ListDeals, ListActivities, and the Create/Update/Delete set) remain unchanged. Dashboard KPI accessor is exported and returns expected revenue, won this month, stage totals, overdue follow-up count and upcoming follow-up count.
- Depends on: accountable/internal/store/schema.go (types and InitSchema).
- Consumed by: accountable/internal/api/handlers.go (dashboard route), accountable/internal/api/search_test.go.
- Acceptance: overdue follow-up means done = false and follow_up non-empty and strictly before today (YYYY-MM-DD); upcoming follow-up means done = false and follow_up non-empty and today or later; stages Won and Lost are excluded from expected revenue; won this month counts Won deals by close date in the current month.
- Verify: `cd accountable && go test ./...`

### crm-hi7: accountable/internal/api/handlers.go
- Scope: Add the `GET /api/dashboard` route, returning a 200 KPI object with expected revenue, won this month, stage breakdown, and overdue and upcoming follow-ups. Register the search route from search.go on the same mux.
- Architecture: handlers.go owns handler functions and route registration on `http.DefaultServeMux`. It must not contain SQL text.
- Interfaces: handler for GET /api/dashboard; handler for GET /api/search (delegates to search.go).
- Depends on: accountable/internal/store/store.go (dashboard KPI accessor), accountable/internal/api/search.go (search handler).
- Consumed by: accountable/cmd/server/main.go (route registration), accountable/internal/api/search_test.go.
- Acceptance: GET /api/dashboard returns 200 JSON with the KPI fields; unknown routes are not affected; route is registered and reachable on the mux; no SQL in this file.
- Verify: `cd accountable && go test ./...`

### crm-x4u: accountable/internal/api/search_test.go
- Scope: httptest tests for search and dashboard handlers. Existing search tests remain. Add dashboard tests that prove the enriched KPI fields.
- Architecture: search_test.go holds search and dashboard handler tests, owned by search-and-dashboard-api.
- Interfaces: test functions only; no production exports.
- Depends on: accountable/internal/api/handlers.go, accountable/internal/api/search.go, accountable/internal/store/store.go.
- Consumed by: none.
- Acceptance: a dashboard test seeds deals and activities and asserts expected revenue uses round-half-up on open deals only; a test asserts won this month counts only Won deals closed in the current month; a test asserts overdue and upcoming follow-up counts respect done flag and dates; a test asserts stage totals; existing search tests still pass.
- Verify: `cd accountable && go test ./...`

## Ordering
1. crm-kqr (store.go) first, because handlers and tests depend on it.
2. crm-w9y (search.go) next.
3. crm-hi7 (handlers.go) after store and search.
4. crm-x4u (search_test.go) last.

## Future considerations
- Phase week1-ui updates the frontend dashboard; out of scope here.
