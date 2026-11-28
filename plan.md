# Implementation plan

Active phase: full-api. Required files: accountable/internal/api/handlers.go, accountable/internal/api/handlers_test.go, accountable/internal/store/store.go.

Phase verification: `cd accountable && go mod tidy && go test ./...`

## Bead map

### crm-jii: accountable/internal/store/store.go
- Scope: declare `var DB *sql.DB` and package-level List, Create, Update and Delete functions for organizations, contacts, deals and activities. Validation lives here.
- Architecture: Store section and Module / bead ownership table, accountable/internal/store/store.go.
- Interfaces: `var DB *sql.DB`; ListOrganizations, CreateOrganization, UpdateOrganization, DeleteOrganization, ListContacts, CreateContact, UpdateContact, DeleteContact, ListDeals, CreateDeal, UpdateDeal, DeleteDeal, ListActivities, CreateActivity, UpdateActivity, DeleteActivity (signatures verbatim from architecture.md).
- Depends on: accountable/internal/store/schema.go (crm-22e) for the types and InitSchema.
- Consumed by: accountable/internal/api/handlers.go (crm-d4j), accountable/internal/store/store_test.go (crm-lcc).
- Acceptance: store.go contains no CREATE TABLE and no struct declarations.
- Acceptance: a new deal defaults to stage "New".
- Acceptance: UpdateDeal with a changed stage stores the stage default probability (New 10, Qualified 25, Proposal 50, Negotiation 75, Won 100, Lost 0) and ignores the supplied probability.
- Acceptance: UpdateDeal with an unchanged stage stores the supplied probability.
- Verify: cd accountable && go test ./internal/store/...

### crm-d4j: accountable/internal/api/handlers.go
- Scope: HTTP handlers for every SPEC route on http.DefaultServeMux, JSON responses, `{"error":"..."}` bodies, and static serving that rejects paths containing "..".
- Architecture: HTTP layer section, accountable/internal/api/handlers.go.
- Interfaces: handler functions and a RegisterRoutes helper on http.DefaultServeMux. No SQL text, no CREATE TABLE, no package-level DB variable.
- Depends on: accountable/internal/store/store.go (crm-jii) and accountable/internal/store/schema.go (crm-22e).
- Consumed by: accountable/cmd/server/main.go (crm-1ah), accountable/internal/api/handlers_test.go (crm-avf).
- Acceptance: GET / returns 200 with index.html.
- Acceptance: GET /static/{file} returns 200 for a file under accountable/web/, otherwise 404; any path containing ".." is rejected.
- Acceptance: GET /api/organizations returns 200 with a JSON array; POST returns 201 with the org or 400; PUT returns 200 or 400/404; DELETE returns 204 or 404.
- Acceptance: the same CRUD status codes apply to /api/contacts (GET accepts ?status=), /api/deals and /api/activities.
- Acceptance: error bodies are JSON of the form {"error":"..."}.
- Verify: cd accountable && go test ./internal/api/...

### crm-avf: accountable/internal/api/handlers_test.go
- Scope: HTTP-level tests for the handlers in handlers.go, covering every SPEC route.
- Architecture: planned file layout, accountable/internal/api/handlers_test.go.
- Interfaces: none exported; tests use only the handlers and RegisterRoutes from handlers.go.
- Depends on: accountable/internal/api/handlers.go (crm-d4j) and accountable/internal/store/store.go (crm-jii).
- Consumed by: none.
- Acceptance: each SPEC route is exercised with its success status code and at least one error status code (400 or 404) where SPEC lists one.
- Acceptance: static serving returns 404 for a missing file and rejects a ".." path.
- Acceptance: DELETE returns 204 on success and 404 for an unknown id.
- Verify: cd accountable && go test ./internal/api/...

## Future considerations

- Dashboard, pipeline and frontend behavior belong to later phases and are not in this plan.
