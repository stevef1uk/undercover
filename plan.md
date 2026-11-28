# Implementation plan

Active phase: search-and-dashboard-api. Scope is limited to the four paths in required_files. Verification: `cd accountable && go test ./...`.

## Bead map

### crm-w9y: accountable/internal/api/search.go
- Scope: GET /api/search?q= handler in package api.
- Architecture: search.go is listed in the planned file layout and in the search-and-dashboard-api phase.
- Acceptance: case-insensitive substring match across organizations, contacts and deals; max 10 per category; empty arrays never null; empty query returns empty arrays.
- Verify: cd accountable && go test ./internal/api/...

### crm-kqr: accountable/internal/store/store.go
- Scope: dashboard metrics queries added to the existing package-level store functions; validation unchanged.
- Architecture: expected revenue is round(value_cents * probability / 100) summed over open deals (stages other than Won and Lost), whole-number half-up rounding.
- Acceptance (H1): expected revenue equals the SPEC formula over open deals only.
- Acceptance (H2): won-this-month sums value of Won deals whose close date falls in the current calendar month.
- Acceptance (H3): stage totals cover all six stages; overdue follow-ups are activities with done = false and follow_up strictly before today; upcoming follow-ups are done = false and follow_up today or later.
- Verify: cd accountable && go test ./internal/store/...

### crm-hi7: accountable/internal/api/handlers.go
- Scope: GET /api/dashboard handler returning the KPI object and registration of the route on http.DefaultServeMux.
- Architecture: returns 200 with expected revenue, won this month, stage breakdown, overdue and upcoming follow-ups; /api/* requires a session.
- Acceptance: response contains every KPI field from crm-kqr; unauthenticated request returns 401; no SQL text in this file.
- Depends on: crm-kqr (store dashboard functions).
- Verify: cd accountable && go test ./internal/api/...

### crm-x4u: accountable/internal/api/search_test.go
- Scope: handler tests for search and dashboard routes.
- Acceptance: TestSearchCaseInsensitiveOrgMatch and TestSearchCapsOrganizationsAtTen cover search; dashboard tests assert H1, H2 and H3 against seeded data once crm-hi7 is delivered.
- Depends on: crm-w9y, crm-hi7.
- Verify: cd accountable && go test ./internal/api/...

## Future considerations
- Dashboard tests for H1–H3 remain blocked until crm-kqr and crm-hi7 land on disk.
