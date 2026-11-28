# Implementation plan

Active phase: full-api. Required files: accountable/internal/store/store.go, accountable/internal/api/handlers.go, accountable/internal/api/handlers_test.go.

Phase verification: `cd accountable && go test ./...`

Scope rule: only the three files above belong to this phase. Core-ui, pipeline-activities and hardening-e2e files are deferred to their own phases.

## Bead map

### crm-jii: accountable/internal/store/store.go
- Scope: declare `var DB *sql.DB` and the package-level List, Create, Update and Delete functions for organizations, contacts, deals and activities. Validation lives here. No CREATE TABLE and no struct declarations in this file.
- Architecture: Store section and Module / bead ownership table, accountable/internal/store/store.go.
- Interfaces: `var DB *sql.DB`; ListOrganizations, CreateOrganization, UpdateOrganization, DeleteOrganization, ListContacts, CreateContact, UpdateContact, DeleteContact, ListDeals, CreateDeal, UpdateDeal, DeleteDeal, ListActivities, CreateActivity, UpdateActivity, DeleteActivity. Signatures are verbatim from architecture.md.
- Depends on: accountable/internal/store/schema.go (foundation phase, already on disk) for the types and InitSchema.
- Consumed by: accountable/internal/api/handlers.go, accountable/internal/api/handlers_test.go.
- Acceptance: validation rules return clear errors (name non-empty and max 200 runes; contact status in {lead, qualified, customer}; deal stage in the six stages; valueCents >= 0; probability 0-100; activity type in {note, call, email}; description non-empty).
- Acceptance: UpdateDeal sets probability from the stage default when the stage changes (New 10, Qualified 25, Proposal 50, Negotiation 75, Won 100, Lost 0) and stores the supplied probability when the stage is unchanged.
- Acceptance: ListActivities returns newest first.
- Verify: `cd accountable && go test ./...`

### crm-d4j: accountable/internal/api/handlers.go
- Scope: handler functions and a RegisterRoutes helper on http.DefaultServeMux for every route in the SPEC HTTP table, plus the deals and activities CRUD added in this phase.
- Architecture: HTTP + entrypoint integration section and Module / bead ownership table, accountable/internal/api/handlers.go.
- Interfaces: handler functions for /api/deals, /api/activities and their /{id} forms; RegisterRoutes helper. Must not define the `DB` variable or contain SQL text.
- Depends on: accountable/internal/store/store.go (crm-jii) for every List, Create, Update and Delete call.
- Consumed by: accountable/internal/api/handlers_test.go (crm-avf), accountable/cmd/server/main.go (later phase).
- Acceptance: POST returns 201 with JSON on success and 400 on validation failure; PUT returns 200 or 400/404; DELETE returns 204 or 404; errors use the body `{"error":"..."}`.
- Acceptance: GET /api/activities accepts contact_id and deal_id query parameters.
- Acceptance: PUT /api/deals/{id} with a changed stage returns the stage-default probability.
- Verify: `cd accountable && go test ./...`

### crm-avf: accountable/internal/api/handlers_test.go
- Scope: Go net/http/httptest tests for every route in the HTTP table, run against a temporary SQLite file initialised with InitSchema and assigned to store.DB.
- Architecture: Integration coverage and Unit test structure sections, accountable/internal/api/handlers_test.go.
- Interfaces: test functions only; no exported symbols.
- Depends on: accountable/internal/api/handlers.go (crm-d4j) and accountable/internal/store/store.go (crm-jii).
- Consumed by: none.
- Acceptance: each route returns 201 or 200 on success, 400 on validation failure, 404 on unknown id, and 204 on delete.
- Acceptance: error bodies match `{"error":"..."}`.
- Acceptance: static serving returns 404 for a missing file and rejects paths containing `..`.
- Verify: `cd accountable && go test ./...`

## Future considerations
- None for this phase. Browser behaviour is owned by hardening-e2e.
