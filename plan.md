# Implementation plan

Delivery phase: `foundation`. Only the five paths in `required_files` get beads in this phase. Later phases (`full-api`, `core-ui`, `pipeline-activities`, `hardening-e2e`) get their own beads when they become active.

## Integration contract

**Entrypoint:** `accountable/cmd/server/main.go` (bead `crm-8x8`, built last).

**Wiring order (SPEC and architecture):**

1. Open `accountable.db` with the SQLite driver (`github.com/mattn/go-sqlite3`, declared in `accountable/go.mod`).
2. Call `InitSchema(db)` from `accountable/internal/store/schema.go`; exit on error.
3. Set `store.DB = db` (package variable in `accountable/internal/store/store.go`).
4. Register routes on `http.DefaultServeMux` via `RegisterRoutes` in `accountable/internal/api/handlers.go`.
5. Call `http.ListenAndServe(":8080", nil)` and log `listening on :8080`.

**Full SPEC route table (verbatim; every row is part of the contract):**

| Method | Path |
|--------|------|
| GET | `/` |
| GET | `/static/{file}` |
| GET | `/api/organizations` |
| POST | `/api/organizations` |
| PUT | `/api/organizations/{id}` |
| DELETE | `/api/organizations/{id}` |
| GET | `/api/contacts?status=` |
| POST | `/api/contacts` |
| PUT | `/api/contacts/{id}` |
| DELETE | `/api/contacts/{id}` |
| GET | `/api/deals` |
| POST | `/api/deals` |
| PUT | `/api/deals/{id}` |
| DELETE | `/api/deals/{id}` |
| GET | `/api/activities?contact_id=&deal_id=` |
| POST | `/api/activities` |
| PUT | `/api/activities/{id}` |
| DELETE | `/api/activities/{id}` |

**Phase scope of routes:** this phase implements `/`, `/static/{file}`, and the Organizations and Contacts rows. The Deals and Activities rows are implemented in `full-api` and are not built in `foundation`.

**Exported symbols per file (architecture.md module ownership):**

- `accountable/internal/store/schema.go` (`crm-22e`): types `Organization`, `Contact`, `Deal`, `Activity`; `func InitSchema(db *sql.DB) error`.
- `accountable/internal/store/store.go` (`crm-jii`): `var DB *sql.DB`; Organization and Contact List, Create, Update, Delete functions with the signatures in architecture.md (all take `context.Context`).
- `accountable/internal/api/handlers.go` (`crm-d4j`): handler functions and `RegisterRoutes`; no SQL text, no `CREATE TABLE`, no package-level `DB`.
- `accountable/cmd/server/main.go` (`crm-8x8`): `func main()` only.

## Bead map

### crm-yjz: accountable/go.mod
- Scope: module `accountable`, Go directive, require `github.com/mattn/go-sqlite3`. No ORM, router or frontend dependency.
- Architecture: Overview and Constraints sections.
- Interfaces: module path `accountable`.
- Depends on: `<none>`.
- Consumed by: `accountable/internal/store/schema.go`, `accountable/internal/store/store.go`, `accountable/internal/api/handlers.go`, `accountable/cmd/server/main.go`.
- Acceptance:
  - File exists at `accountable/go.mod` with module `accountable`.
  - `cd accountable && go mod tidy` succeeds.
  - `github.com/mattn/go-sqlite3` is the only SQLite driver required.
- Verify: `cd accountable && go mod tidy`

### crm-22e: accountable/internal/store/schema.go
- Scope: structs `Organization`, `Contact`, `Deal`, `Activity`; `InitSchema(db *sql.DB) error` running every `CREATE TABLE IF NOT EXISTS` statement.
- Architecture: schema ownership row; money as integer cents; dates YYYY-MM-DD; timestamps RFC3339 UTC.
- Interfaces: `func InitSchema(db *sql.DB) error`.
- Depends on: `accountable/go.mod`.
- Consumed by: `accountable/internal/store/store.go`, `accountable/cmd/server/main.go`.
- Acceptance:
  - `InitSchema` is idempotent: a second call on the same database returns nil.
  - `InitSchema(nil)` returns an error and does not panic.
  - All CREATE TABLE DDL lives only in this file.
- Verify: `cd accountable && go mod tidy && go test -timeout 30s -count=1 ./internal/store/... -run 'TestInitSchema'`

### crm-jii: accountable/internal/store/store.go
- Scope: `var DB *sql.DB` and package-level List, Create, Update, Delete functions for Organizations and Contacts in this phase. Validation lives here.
- Architecture: store ownership row and signature list.
- Interfaces: `ListOrganizations`, `CreateOrganization`, `UpdateOrganization`, `DeleteOrganization`, `ListContacts`, `CreateContact`, `UpdateContact`, `DeleteContact`.
- Depends on: `accountable/internal/store/schema.go`.
- Consumed by: `accountable/internal/api/handlers.go`.
- Acceptance:
  - Empty names are rejected; contact status must be Lead, Qualified or Customer.
  - Update or delete of an unknown id returns a not-found error that the handler maps to 404.
  - Tests use a temporary SQLite file (`t.TempDir()`) and call `InitSchema` on it.
- Verify: `cd accountable && go mod tidy && go build ./internal/store/...`

### crm-d4j: accountable/internal/api/handlers.go
- Scope: Organization and Contact handlers, static serving of `/` and `/static/{file}` from `accountable/web/`, JSON responses, `{"error":"..."}` bodies, `RegisterRoutes` on `http.DefaultServeMux`.
- Architecture: HTTP layer ownership row and HTTP + entrypoint integration section.
- Interfaces: `RegisterRoutes()` registering the routes in the Integration contract for this phase.
- Depends on: `accountable/internal/store/store.go`.
- Consumed by: `accountable/cmd/server/main.go`.
- Acceptance:
  - Success returns 201 for create, 200 for update and list, 204 for delete; validation failure returns 400; unknown id returns 404.
  - Static serving returns 404 for missing files and rejects paths containing `..`.
  - No SQL text in this file.
- Verify: `cd accountable && go mod tidy && go test -timeout 30s -count=1 ./internal/api/...`

### crm-8x8: accountable/cmd/server/main.go
- Scope: `func main()` implementing the wiring order in the Integration contract.
- Architecture: Entrypoint and HTTP + entrypoint integration sections.
- Interfaces: `func main()`.
- Depends on: `accountable/internal/store/schema.go`, `accountable/internal/store/store.go`, `accountable/internal/api/handlers.go`.
- Consumed by: none.
- Acceptance:
  - Runs `InitSchema` before setting `store.DB` and before listening.
  - Serves on `:8080` and logs `listening on :8080`.
  - Contains no handler bodies and no store queries.
- Verify: `cd accountable && go mod tidy && go build ./cmd/server/...`

## Phase context

Active delivery phase `foundation`. Phase verification: `cd accountable && go mod tidy && go test ./...`.
