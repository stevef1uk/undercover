# Implementation plan: search-and-dashboard-api

## Bead map

### crm-w9y: accountable/internal/api/search.go
- Scope: GET /api/search?q= handler in package api.
- Architecture: search.go owns searchHandler; reads through store.ListOrganizations, store.ListContacts, store.ListDeals.
- Interfaces: func searchHandler(w http.ResponseWriter, r *http.Request)
- Depends on: accountable/internal/store/store.go
- Consumed by: accountable/internal/api/handlers.go (RegisterRoutes)
- Acceptance: case-insensitive substring match on org name, contact name/email, deal name (K1).
- Acceptance: at most 10 results per category; arrays never null (K2).
- Verify: cd accountable && go test ./internal/api/...

### crm-kqr: accountable/internal/store/store.go
- Scope: dashboard metrics added to the store package alongside existing List/Create/Update/Delete.
- Architecture: expected revenue = round(value_cents * probability / 100) over open deals (not Won/Lost); won this month; stage totals; overdue and upcoming follow-up counts.
- Interfaces: dashboard query functions consumed by handlers.go.
- Depends on: accountable/internal/store/schema.go
- Consumed by: accountable/internal/api/search.go, accountable/internal/api/handlers.go
- Acceptance: expected revenue uses whole-number half-up rounding (H1).
- Acceptance: overdue means done=false and follow_up strictly before today; upcoming means done=false and follow_up today or later (H2, H3).
- Verify: cd accountable && go test ./internal/store/...

### crm-hi7: accountable/internal/api/handlers.go
- Scope: route table and GET /api/dashboard handler wiring.
- Architecture: RegisterRoutes adds GET /api/search and GET /api/dashboard behind requireAuth; handlers return JSON with {"error":"..."} on failure.
- Interfaces: RegisterRoutes(mux *http.ServeMux); dashboardHandler(w, r)
- Depends on: accountable/internal/api/search.go, accountable/internal/store/store.go
- Consumed by: accountable/cmd/server/main.go
- Acceptance: GET /api/dashboard returns 200 KPI object with expected revenue, won this month, stage breakdown, overdue and upcoming follow-ups (H1-H3).
- Acceptance: unauthenticated requests to /api/dashboard and /api/search return 401 for non-public routes.
- Verify: cd accountable && go test ./internal/api/...

### crm-x4u: accountable/internal/api/search_test.go
- Scope: httptest coverage for search and dashboard handlers.
- Architecture: tests live beside handlers; use in-memory SQLite with InitSchema and store.DB assignment.
- Interfaces: test helpers only; exports nothing.
- Depends on: accountable/internal/api/handlers.go, accountable/internal/api/search.go
- Consumed by: none
- Acceptance: K1 case-insensitive match and K2 cap at 10 per category (already covered).
- Acceptance: H1 expected revenue, H2 won this month, H3 stage breakdown and follow-up counts via GET /api/dashboard.
- Verify: cd accountable && go test ./internal/api/...

## Future considerations
- None for this phase.
