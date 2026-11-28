# Implementation plan

Active phase: foundation. This plan covers only the five required files for this phase. Deals and Activities CRUD, the full-api phase, and the web UI belong to later phases and have no beads here.

Phase verification: `cd accountable && go mod tidy && go test ./...`

## Bead map

### crm-yjz: accountable/go.mod
- Scope: module `accountable`, go 1.22, require github.com/mattn/go-sqlite3 v1.14.22.
- Architecture: Module section of SPEC.md; planned file layout in architecture.md.
- Interfaces: `module accountable`.
- Depends on: <none>
- Consumed by: accountable/internal/store/schema.go, accountable/internal/store/store.go, accountable/internal/api/handlers.go, accountable/cmd/server/main.go
- Acceptance: `go mod tidy` succeeds; sqlite3 driver is a direct requirement; module path is exactly `accountable`.
- Verify: `cd accountable && go mod tidy && go test ./...`

### crm-22e: accountable/internal/store/schema.go
- Scope: structs Organization, Contact, Deal, Activity with the SPEC JSON tags; `func InitSchema(db *sql.DB) error`. All CREATE TABLE DDL lives here.
- Architecture: Data model section of SPEC.md; schema row of the ownership table in architecture.md.
- Interfaces: types Organization, Contact, Deal, Activity; `func InitSchema(db *sql.DB) error`.
- Depends on: accountable/go.mod
- Consumed by: accountable/internal/store/store.go, accountable/cmd/server/main.go
- Acceptance: InitSchema is idempotent (CREATE TABLE IF NOT EXISTS); on a fresh temp SQLite file it creates the organizations and contacts tables without error; field names and JSON tags match SPEC; no query functions here.
- Verify: `cd accountable && go test ./...`

### crm-jii: accountable/internal/store/store.go
- Scope: `var DB *sql.DB`; package-level Organization and Contact list, create, update, delete functions. Validation lives here.
- Architecture: Store API section of SPEC.md; store.go row of the ownership table in architecture.md.
- Interfaces: `ListOrganizations`, `CreateOrganization`, `UpdateOrganization`, `DeleteOrganization`, `ListContacts(ctx, status string)`, `CreateContact`, `UpdateContact`, `DeleteContact`, all with the SPEC signatures.
- Depends on: accountable/internal/store/schema.go
- Consumed by: accountable/internal/api/handlers.go, accountable/cmd/server/main.go
- Acceptance: organization name required, max 200 runes; contact name required, max 200 runes; contact status must be lead, qualified or customer; ListContacts with status "" returns all; deleting a missing id returns a not-found error the handler maps to 404; no CREATE TABLE in this file.
- Verify: `cd accountable && go test ./...`

### crm-d4j: accountable/internal/api/handlers.go
- Scope: handlers for Organizations and Contacts only; `RegisterRoutes()` on http.DefaultServeMux; GET `/` serves index.html; GET `/static/{file}` serves files under the web directory, returns 404 for missing files, and rejects paths containing `..`. Error bodies are `{"error":"..."}`.
- Architecture: HTTP API section of SPEC.md; HTTP layer row and HTTP + entrypoint integration section of architecture.md.
- Interfaces: `func RegisterRoutes()`; `var WebDir string` (default "web", relative to the working directory the server runs from, which is accountable/).
- Depends on: accountable/internal/store/store.go
- Consumed by: accountable/cmd/server/main.go
- Acceptance: POST organization returns 201 with JSON; empty name returns 400; PUT organization returns 200 or 404; DELETE returns 204 or 404; GET `/api/contacts?status=` filters by status; POST/PUT contact return 201/200 or 400/404; DELETE contact returns 204 or 404; `/static/` paths containing `..` are rejected; unknown static file returns 404.
- Testing note: tests must not call os.Chdir. A test sets `WebDir` to `filepath.Join("..", "..", "web")` instead, so web/ is found without changing the working directory.
- Verify: `cd accountable && go test ./...`

### crm-8x8: accountable/cmd/server/main.go
- Scope: `func main()` only. Open `accountable.db`, call `store.InitSchema(db)`, set `store.DB = db`, call `api.RegisterRoutes()`, log `listening on :8080`, then `http.ListenAndServe(":8080", nil)`.
- Architecture: Entrypoint section of SPEC.md; entrypoint row of the ownership table in architecture.md.
- Interfaces: `func main()`.
- Depends on: accountable/internal/store/schema.go, accountable/internal/store/store.go, accountable/internal/api/handlers.go
- Consumed by: none
- Acceptance: wiring order is open, InitSchema, set DB, register routes, listen; log line is exactly `listening on :8080`; no handler bodies and no SQL in main.
- Verify: `cd accountable && go build ./cmd/server && go test ./...`

## Integration contract

Dependency order: go.mod, schema.go, store.go, handlers.go, main.go.

SPEC HTTP routes (full table; routes marked later-phase are not implemented in foundation and have no beads in this phase):
- GET `/` returns 200 with index.html (foundation)
- GET `/static/{file}` returns 200 or 404 (foundation)
- GET `/api/organizations` returns 200 JSON array (foundation)
- POST `/api/organizations` returns 201, or 400 (foundation)
- PUT `/api/organizations/{id}` returns 200, or 400/404 (foundation)
- DELETE `/api/organizations/{id}` returns 204, or 404 (foundation)
- GET `/api/contacts?status=` returns 200 JSON array (foundation)
- POST `/api/contacts` returns 201, or 400 (foundation)
- PUT `/api/contacts/{id}` returns 200, or 400/404 (foundation)
- DELETE `/api/contacts/{id}` returns 204, or 404 (foundation)
- GET `/api/deals` returns 200 JSON array (later phase: full-api)
- POST `/api/deals` returns 201, or 400 (later phase: full-api)
- PUT `/api/deals/{id}` returns 200, or 400/404 (later phase: full-api)
- DELETE `/api/deals/{id}` returns 204, or 404 (later phase: full-api)
- GET `/api/activities?contact_id=&deal_id=` returns 200 JSON array (later phase: full-api)
- POST `/api/activities` returns 201, or 400 (later phase: full-api)
- PUT `/api/activities/{id}` returns 200, or 400/404 (later phase: full-api)
- DELETE `/api/activities/{id}` returns 204, or 404 (later phase: full-api)

Exported symbols per file:
- schema.go: Organization, Contact, Deal, Activity, InitSchema
- store.go: DB and the eight Organization and Contact functions
- handlers.go: RegisterRoutes, WebDir
- main.go: main

## Future considerations

Deals and Activities CRUD, the pipeline, and the web UI belong to later phases.
