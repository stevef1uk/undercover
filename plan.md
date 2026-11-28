# Implementation plan: full-api phase

Active phase: full-api. Required paths: accountable/internal/api/handlers.go, accountable/internal/store/store.go. Verify with `cd accountable && go test ./...`.

## Bead map

### crm-jii: accountable/internal/store/store.go
- Scope: package-level `var DB *sql.DB`; List, Create, Update and Delete functions for Organizations, Contacts, Deals and Activities, using the exact signatures in SPEC.md and architecture.md. No CREATE TABLE in this file.
- Architecture: architecture.md "Module / bead ownership" and "Stage probability rule".
- Acceptance: `UpdateDeal` sets probability to the stage default (New 10, Qualified 25, Proposal 50, Negotiation 75, Won 100, Lost 0) when the stage changes, and ignores the supplied probability in that case.
- Acceptance: when the stage is unchanged, `UpdateDeal` stores the supplied probability.
- Acceptance: `CreateDeal` defaults stage to "New" when empty, and stores the probability for that stage.
- Acceptance: `ListActivities` returns rows newest first and filters by contactID and dealID when given.
- Acceptance: `UpdateActivity` stores the done flag as supplied.
- Acceptance: validation returns clear errors: deal name non-empty and at most 200 runes; stage in {New, Qualified, Proposal, Negotiation, Won, Lost}; valueCents >= 0; probability 0-100; activity type in {note, call, email}; activity description non-empty.
- Acceptance: deleting a contact, deal or organization cascades to linked records, as SPEC allows.
- Verify: `cd accountable && go test ./...`

### crm-d4j: accountable/internal/api/handlers.go
- Scope: HTTP handlers and `RegisterRoutes` on `http.DefaultServeMux` for Deals and Activities, plus the existing Organizations and Contacts routes. Static serving for `/` and `/static/{file}`.
- Architecture: architecture.md "HTTP + entrypoint integration" and the SPEC HTTP table.
- Acceptance: GET /api/deals returns 200 with a JSON array; POST /api/deals returns 201 with the deal, or 400 on validation failure; PUT /api/deals/{id} returns 200, or 400/404; DELETE /api/deals/{id} returns 204, or 404.
- Acceptance: GET /api/activities with optional contact_id and deal_id returns 200 with a JSON array; POST /api/activities returns 201, or 400; PUT /api/activities/{id} returns 200, or 400/404; DELETE /api/activities/{id} returns 204, or 404.
- Acceptance: every error body is `{"error":"..."}`.
- Acceptance: static serving returns 404 for missing files and rejects any path containing `..`.
- Acceptance: tests use net/http/httptest against a temporary SQLite database initialised with InitSchema, covering each route above.
- Verify: `cd accountable && go test ./...`

## Notes
- No Integration contract is required in this phase. The server entrypoint accountable/cmd/server/main.go belongs to the foundation phase and is not in scope here.
- Future-phase paths (accountable/web/*, accountable/e2e/*, accountable/package.json) are out of scope for this phase and get their own beads later.
