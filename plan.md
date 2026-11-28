# Implementation plan (phase: foundation)

Scope: the seven `required_files` for the foundation phase only. Source of truth: SPEC.md and architecture.md. Phase verification: `cd accountable && go mod tidy && go test ./...`.

## Bead map

### crm-yjz: accountable/go.mod
- Scope: `module accountable`, `go 1.22`, require `github.com/mattn/go-sqlite3 v1.14.22`.
- Architecture: Module section of SPEC.md; Planned file layout in architecture.md.
- Interfaces: none (manifest only).
- Depends on: `<none>`
- Consumed by: accountable/internal/store/schema.go, accountable/internal/store/store.go, accountable/internal/api/handlers.go, accountable/cmd/server/main.go
- Acceptance: `go mod tidy` succeeds from `accountable/`; module path is `accountable`; sqlite3 driver is required.
- Verify: `cd accountable && go mod tidy && go test ./...`

### crm-22e: accountable/internal/store/schema.go
- Scope: structs Organization, Contact, Deal, Activity with the JSON tags from SPEC; `func InitSchema(db *sql.DB) error` with all CREATE TABLE DDL. No query functions and no `DB` variable.
- Architecture: Module / bead ownership table and Data model in SPEC.md.
- Interfaces: `type Organization`, `type Contact`, `type Deal`, `type Activity`, `func InitSchema(db *sql.DB) error`
- Depends on: accountable/go.mod
- Consumed by: accountable/internal/store/store.go, accountable/internal/store/store_test.go
- Acceptance: InitSchema creates the four tables on a fresh SQLite file; running it twice does not fail.
- Verify: `cd accountable && go test ./internal/store/...`

### crm-jii: accountable/internal/store/store.go
- Scope: `var DB *sql.DB`; package-level List, Create, Update, Delete functions for Organizations and Contacts in this phase. Validation: organization name non-empty, max 200 runes; contact name non-empty, max 200 runes; contact status in {lead, qualified, customer}. No CREATE TABLE and no struct declarations.
- Architecture: Store API in SPEC.md; Module / bead ownership table in architecture.md.
- Interfaces: `var DB *sql.DB`; `ListOrganizations`, `CreateOrganization`, `UpdateOrganization`, `DeleteOrganization`; `ListContacts`, `CreateContact`, `UpdateContact`, `DeleteContact` (signatures verbatim from SPEC).
- Depends on: accountable/internal/store/schema.go
- Consumed by: accountable/internal/api/handlers.go, accountable/internal/store/store_test.go, accountable/cmd/server/main.go
- Acceptance: validation errors carry clear messages; `ListContacts` with empty status returns all contacts; unknown id on update or delete maps to 404 in the API.
- Verify: `cd accountable && go test ./internal/store/...`

### crm-lcc: accountable/internal/store/store_test.go
- Scope: tests for store.go validation (organization and contact name length, contact status set) and CRUD round-trips. Each test opens a temporary SQLite file, calls InitSchema, and assigns `store.DB`.
- Architecture: Unit test structure in architecture.md.
- Interfaces: none (test file).
- Depends on: accountable/internal/store/store.go, accountable/internal/store/schema.go
- Consumed by: none
- Acceptance: create then list returns the record; empty name is rejected; 201-character name is rejected; invalid contact status is rejected; delete then list omits the record.
- Verify: `cd accountable && go test ./internal/store/...`

### crm-avf: accountable/internal/api/handlers_test.go
- Scope: httptest tests for Organizations and Contacts routes plus static serving. Covers list, create, update, delete; 201/200/204 on success; 400 on validation failure; 404 on unknown id; `{"error":"..."}` bodies; 404 for a missing static file; rejection of paths containing `..`.
- Architecture: Requirements / foundation and Unit test structure in architecture.md.
- Interfaces: none (test file).
- Depends on: accountable/internal/api/handlers.go, accountable/internal/store/store.go
- Consumed by: none
- Acceptance: each foundation route is exercised with its success and error status codes; static traversal attempts are rejected.
- Verify: `cd accountable && go test ./internal/api/...`

### crm-d4j: accountable/internal/api/handlers.go
- Scope: handler functions and a `RegisterRoutes` helper on `http.DefaultServeMux`. Registers only the foundation rows of the route table below. Serves the page at `/` from `accountable/web/index.html` and static files from `accountable/web/`. JSON responses, `{"error":"..."}` bodies, `..` rejection for static paths. No SQL text.
- Architecture: HTTP + entrypoint integration in architecture.md; HTTP API table in SPEC.md.
- Interfaces: `RegisterRoutes()`; handlers for `/`, `/static/{file}`, `/api/organizations`, `/api/organizations/{id}`, `/api/contacts`, `/api/contacts/{id}`.
- Depends on: accountable/internal/store/store.go
- Consumed by: accountable/cmd/server/main.go, accountable/internal/api/handlers_test.go
- Acceptance: each foundation route returns the status codes in the table; no Deals or Activities route is registered in this phase.
- Verify: `cd accountable && go test ./internal/api/...`

### crm-1ah: accountable/cmd/server/main.go
- Scope: `func main()` only. Open `accountable.db` in the working directory; call `store.InitSchema(db)`; set `store.DB = db`; call `api.RegisterRoutes()`; call `http.ListenAndServe(":8080", nil)` and log `listening on :8080`.
- Architecture: Entrypoint in architecture.md; `accountable/cmd/server/main.go` in SPEC.md.
- Interfaces: `func main()`
- Depends on: accountable/internal/store/store.go, accountable/internal/store/schema.go, accountable/internal/api/handlers.go
- Consumed by: none
- Acceptance: `cd accountable && go run ./cmd/server` starts and logs `listening on :8080`.
- Verify: `cd accountable && go build ./cmd/server`

## Integration contract

Entrypoint wiring for accountable/cmd/server/main.go (foundation, matches SPEC):
1. Open `accountable.db` with the sqlite3 driver.
2. Call `store.InitSchema(db)`.
3. Set `store.DB = db`.
4. Register handlers and static routes on `http.DefaultServeMux`.
5. Call `http.ListenAndServe(":8080", nil)` and log `listening on :8080`.

Dependency order: accountable/internal/store/schema.go, then accountable/internal/store/store.go, then accountable/internal/api/handlers.go, then accountable/cmd/server/main.go. Test files follow the code they cover.

Exported symbols per file: schema.go exports the four structs and `InitSchema`; store.go exports `DB` and the List/Create/Update/Delete functions; handlers.go exports `RegisterRoutes`; accountable/cmd/server/main.go exports `main` only.

Full SPEC HTTP route table. Rows marked **foundation** are registered by accountable/internal/api/handlers.go in this phase. Rows marked **later-phase** are context only and must NOT be registered in this phase; the full-api phase owns them.

| Method | Path | Phase | Success | Error |
|--------|------|-------|---------|-------|
| GET | `/` | foundation | 200, accountable/web/index.html | — |
| GET | `/static/{file}` | foundation | 200, file under accountable/web/ | 404 |
| GET | `/api/organizations` | foundation | 200 JSON array | — |
| POST | `/api/organizations` | foundation | 201 JSON org | 400 |
| PUT | `/api/organizations/{id}` | foundation | 200 JSON org | 400/404 |
| DELETE | `/api/organizations/{id}` | foundation | 204 | 404 |
| GET | `/api/contacts?status=` | foundation | 200 JSON array | — |
| POST | `/api/contacts` | foundation | 201 JSON contact | 400 |
| PUT | `/api/contacts/{id}` | foundation | 200 JSON contact | 400/404 |
| DELETE | `/api/contacts/{id}` | foundation | 204 | 404 |
| GET | `/api/deals` | later-phase (full-api) | 200 JSON array | — |
| POST | `/api/deals` | later-phase (full-api) | 201 JSON deal | 400 |
| PUT | `/api/deals/{id}` | later-phase (full-api) | 200 JSON deal | 400/404 |
| DELETE | `/api/deals/{id}` | later-phase (full-api) | 204 | 404 |
| GET | `/api/activities?contact_id=&deal_id=` | later-phase (full-api) | 200 JSON array | — |
| POST | `/api/activities` | later-phase (full-api) | 201 JSON activity | 400 |
| PUT | `/api/activities/{id}` | later-phase (full-api) | 200 JSON activity | 400/404 |
| DELETE | `/api/activities/{id}` | later-phase (full-api) | 204 | 404 |

The entrypoint adds no config files, environment settings or shutdown handling; SPEC does not require them.

## Future considerations
- Deals and Activities routes, store functions, and their tests belong to full-api.
- Web UI files under accountable/web/ belong to core-ui and pipeline-activities; Playwright files under accountable/e2e/ belong to hardening-e2e.
