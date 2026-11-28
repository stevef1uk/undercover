# Implementation plan: search-and-dashboard-api

Active phase: search-and-dashboard-api. Only the four paths in required_files are in scope for this phase. Later phases (week1-ui, week1-e2e-harness, week1-e2e) get their own beads and are not planned here.

Bead IDs below come from `bd list --limit=0 ` in this session. Existing beads are reused; no duplicates are created.

## Bead map

### crm-w9y: accountable/internal/api/search.go
- Scope: implement `GET /api/search?q=` as a case-insensitive substring match across organizations, contacts and deals, capped at 10 results per category.
- Architecture: search-and-dashboard-api requirement; HTTP + entrypoint integration section (`/api/search` returns `{"organizations":[],"contacts":[],"deals":[]}` with non-null arrays, max 10 each).
- Interfaces: HTTP route `GET /api/search?q=`. Any exported handler symbol must match the handlers.go ownership table; do not invent names beyond the route.
- Depends on: accountable/internal/store/store.go (crm-kqr), using the package-level List functions for organizations, contacts and deals.
- Consumed by: accountable/internal/api/handlers.go (crm-4kp), which registers the route.
- Acceptance: an empty or missing `q` returns all three arrays as `[]`, never `null`; matching is case-insensitive; each category is capped at 10; non-matching queries return empty arrays with status 200.
- Verify: `cd accountable && go test ./...`

### crm-kqr: accountable/internal/store/store.go
- Scope: `var DB *sql.DB` and package-level List, Create, Update and Delete functions for organizations, contacts, deals and activities. Dashboard enrichment for expected revenue, won this month, stage totals and overdue or upcoming follow-ups.
- Architecture: store.go is listed in the module ownership table. It must not define CREATE TABLE, which belongs to schema.go.
- Interfaces: `func ListOrganizations(ctx context.Context) ([]Organization, error)`, `func ListContacts(ctx context.Context, status string) ([]Contact, error)`, `func ListDeals(ctx context.Context) ([]Deal, error)`, `func ListActivities(ctx context.Context, contactID, dealID *int64) ([]Activity, error)`, plus the Create, Update and Delete functions from the architecture signature list.
- Depends on: accountable/internal/store/schema.go (ik9) for the types and `InitSchema`.
- Consumed by: accountable/internal/api/search.go (crm-w9y) and accountable/internal/api/handlers.go (crm-4kp).
- Acceptance: stage probability is 5/20/40/70/100/0; when the stage changes, the stored probability is the stage default; when unchanged, the supplied probability is stored. Validation rules: name length, stage set, status set, `valueCents >= 0`, probability 0-100, activity type set.
- Verify: `cd accountable && go test ./...`

### crm-4kp: accountable/internal/api/handlers.go
- Scope: handlers for every SPEC route in the active phase, JSON responses, `{"error":"..."}` bodies, and static serving that rejects paths containing `..`.
- Architecture: HTTP layer ownership row; `RegisterRoutes` helper on `http.DefaultServeMux`; no SQL text and no package-level `DB` in this file.
- Interfaces: handler functions and `RegisterRoutes`, registering the search and dashboard routes alongside existing routes.
- Depends on: accountable/internal/store/store.go (crm-kqr) for all data access; accountable/internal/api/search.go (crm-w9y) for the search handler.
- Consumed by: accountable/cmd/server/main.go, which calls `RegisterRoutes`; accountable/internal/api/handlers_test.go (crm-5za).
- Acceptance: `GET /api/dashboard` returns 200 with expected revenue, won this month, stage breakdown and overdue and upcoming follow-ups; `GET /api/search?q=` returns 200 with non-null arrays; unknown ids return 404; validation failures return 400; delete returns 204.
- Verify: `cd accountable && go test ./...`

### crm-5za: accountable/internal/api/handlers_test.go
- Scope: `net/http/httptest` tests covering every route in the HTTP table, using a temporary SQLite database initialised with `InitSchema`.
- Architecture: Unit test structure section; integration coverage section; this file is the only test file in the active phase.
- Interfaces: test functions only; no exported symbols.
- Depends on: accountable/internal/api/handlers.go (crm-4kp), accountable/internal/api/search.go (crm-w9y), accountable/internal/store/store.go (crm-kqr), accountable/internal/store/schema.go (ik9).
- Consumed by: none (test-only file).
- Acceptance: 201 or 200 on success, 400 on validation failure, 404 on unknown id, 204 on delete, `{"error":"..."}` bodies; search returns non-null arrays capped at 10; dashboard returns the KPI keys; static serving returns 404 for missing files and rejects paths containing `..`.
- Verify: `cd accountable && go test ./...`

## Ordering

1. crm-kqr (store.go) first, then crm-w9y (search.go).
2. crm-4kp (handlers.go) after both.
3. crm-5za (handlers_test.go) last.

## Future considerations

- Week1-ui, week1-e2e-harness and week1-e2e beads are created in their own phases and are not part of this plan.
