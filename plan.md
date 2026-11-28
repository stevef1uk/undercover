# Implementation plan: search-and-dashboard-api

## Rework note
QA found that GET /api/dashboard is not implemented: RegisterRoutes has no /api/dashboard route and store.go has no dashboard query function. The H1-H3 dashboard work belongs to the owning source beads: crm-kqr (store.go) adds the query, and crm-hi7 (handlers.go) adds the route and handler. If either bead is closed without dashboard code, reopen it with `bd update` rather than creating new beads. Do not invent new bead IDs.

Dependency edges in this plan name only files inside the search-and-dashboard-api required_files list. Test files are not listed as consumers of source beads, which avoids the dependency_blocked validation error.

## Bead map

### crm-w9y: accountable/internal/api/search.go
- Scope: GET /api/search?q= handler in package api (searchHandler).
- Architecture: search.go owns searchHandler and reads through store.ListOrganizations, store.ListContacts and store.ListDeals.
- Interfaces: func searchHandler(w http.ResponseWriter, r *http.Request)
- Depends on: accountable/internal/store/store.go
- Consumed by: accountable/internal/api/handlers.go
- Acceptance: case-insensitive substring match on organization name, contact name and email, and deal name (K1).
- Acceptance: at most 10 results per category; arrays are never null (K2).
- Verify: cd accountable && go test ./internal/api/...

### crm-kqr: accountable/internal/store/store.go
- Scope: dashboard metrics added alongside the existing List, Create, Update and Delete functions.
- Architecture: expected revenue is round(value_cents * probability / 100) over open deals (not Won or Lost); won this month is the sum of Won deals closed in the current month; stage totals are grouped by stage; overdue and upcoming follow-up counts come from activities.
- Interfaces: dashboard query function(s) returning open_pipeline_cents, expected_revenue_cents, won_this_month_cents, open_deal_count, stage_breakdown, overdue_follow_ups and upcoming_follow_ups.
- Depends on: accountable/internal/store/schema.go
- Consumed by: accountable/internal/api/handlers.go
- Acceptance: expected revenue uses whole-number half-up rounding (H1).
- Acceptance: overdue means done=false and follow_up strictly before today; upcoming means done=false and follow_up today or later (H2, H3).
- Verify: cd accountable && go test ./internal/store/...

### crm-hi7: accountable/internal/api/handlers.go
- Scope: route table, GET /api/dashboard handler and GET /api/search wiring.
- Architecture: RegisterRoutes adds GET /api/search and GET /api/dashboard behind requireAuth; handlers return JSON and {"error":"..."} bodies on failure.
- Interfaces: func RegisterRoutes(mux *http.ServeMux); func dashboardHandler(w http.ResponseWriter, r *http.Request)
- Depends on: accountable/internal/api/search.go, accountable/internal/store/store.go
- Consumed by: none within this phase
- Acceptance: GET /api/dashboard returns 200 with the KPI object, including expected revenue, won this month, stage breakdown, overdue and upcoming follow-ups (H1-H3).
- Acceptance: unauthenticated requests to /api/dashboard and /api/search return 401 (U4).
- Verify: cd accountable && go test ./internal/api/...

### crm-x4u: accountable/internal/api/search_test.go
- Scope: httptest coverage for the search and dashboard handlers.
- Architecture: tests live beside handlers and use in-memory SQLite with InitSchema and store.DB assignment.
- Interfaces: test helpers only; exports nothing.
- Depends on: accountable/internal/api/handlers.go, accountable/internal/api/search.go, accountable/internal/store/store.go
- Consumed by: none
- Acceptance: K1 case-insensitive match and K2 cap at 10 per category.
- Acceptance: H1 expected revenue, H2 won this month and H3 stage breakdown and follow-up split via GET /api/dashboard, once crm-kqr and crm-hi7 deliver the endpoint.
- Verify: cd accountable && go test ./internal/api/...

## Future considerations
- None for this phase.
