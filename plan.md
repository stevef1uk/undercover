# Implementation plan

## Integration contract

**Entrypoint:** `accountable/cmd/server/main.go` (bead `crm-8x8`)

**Startup / dependency order (SPEC + architecture):**

- Open `accountable.db` via `database/sql` with the `github.com/mattn/go-sqlite3` driver
- Call `store.InitSchema(db)` from `accountable/internal/store/schema.go`
- Set package variable `store.DB = db` (declared in `accountable/internal/store/store.go`)
- Register SPEC routes on `http.DefaultServeMux` via the `api.RegisterRoutes` helper in `accountable/internal/api/handlers.go`
- Listen on `:8080`

**HTTP routes (SPEC verbatim):**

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

**Per-file exports:** use only the names in the architecture.md "Module / bead ownership" table.

## Bead map

### crm-yjz: accountable/go.mod
- Scope: Module `accountable`, Go 1.22, requires `github.com/mattn/go-sqlite3`. No ORM, router or frontend dependencies.
- Architecture: Planned file layout; Constraints (no ORM, router library).
- Interfaces: module path `accountable`.
- Depends on: `<none>`
- Consumed by: accountable/internal/store/schema.go, accountable/internal/store/store.go, accountable/internal/api/handlers.go, accountable/cmd/server/main.go
- Verify: `cd accountable && go mod tidy`
- Acceptance:
  - File exists at `accountable/go.mod` declaring module `accountable` and Go 1.22.
  - Requires `github.com/mattn/go-sqlite3` and nothing that adds an ORM, router library or bundler.
  - `go mod tidy` succeeds with no errors.
  - Bead `crm-yjz` is closed only after verification passes.

### crm-22e: accountable/internal/store/schema.go
- Scope: Structs Organization, Contact, Deal, Activity; `func InitSchema(db *sql.DB) error`. All CREATE TABLE DDL lives only in this file.
- Architecture: Schema component; Module / bead ownership table.
- Interfaces: `type Organization`, `type Contact`, `type Deal`, `type Activity`, `func InitSchema(db *sql.DB) error`.
- Depends on: accountable/go.mod
- Consumed by: accountable/internal/store/store.go, accountable/cmd/server/main.go
- Verify: `cd accountable && go mod tidy && go test -timeout 30s -count=1 ./internal/store/...`
- Acceptance:
  - `InitSchema` creates organizations, contacts, deals and activities tables using `CREATE TABLE IF NOT EXISTS` DDL from architecture.md.
  - Money columns are integer cents; dates are YYYY-MM-DD; timestamps are RFC3339 UTC.
  - Calling `InitSchema` twice on the same database returns no error.
  - Contains no query functions and no `DB` variable.
  - Bead `crm-22e` is closed only after verification passes.

### crm-jii: accountable/internal/store/store.go
- Scope: `var DB *sql.DB` and package-level List, Create, Update and Delete functions for organizations, contacts, deals and activities. Validation lives here.
- Architecture: Store component; Module / bead ownership table; signatures consumed across files.
- Interfaces: `ListOrganizations`, `CreateOrganization`, `UpdateOrganization`, `DeleteOrganization`, `ListContacts`, `CreateContact`, `UpdateContact`, `DeleteContact`, plus deal and activity equivalents exactly as listed in architecture.md.
- Depends on: accountable/internal/store/schema.go
- Consumed by: accountable/internal/api/handlers.go, accountable/cmd/server/main.go
- Verify: `cd accountable && go mod tidy && go test -timeout 30s -count=1 ./internal/store/...`
- Acceptance:
  - Every function takes `context.Context` as its first argument and uses the signatures from architecture.md.
  - `UpdateDeal` derives probability from stage.
  - Contains no CREATE TABLE text and no struct declarations.
  - Tests use an isolated database (`t.TempDir()` or `:memory:`), not a shared file.
  - Bead `crm-jii` is closed only after verification passes.

### crm-d4j: accountable/internal/api/handlers.go
- Scope: Handlers for every SPEC route, JSON responses, `{"error":"..."}` error bodies, static serving that rejects paths containing `..`, and `RegisterRoutes` on `http.DefaultServeMux`.
- Architecture: HTTP layer; Module / bead ownership table.
- Interfaces: `func RegisterRoutes()` plus handler functions for each route in the Integration contract table.
- Depends on: accountable/internal/store/store.go
- Consumed by: accountable/cmd/server/main.go
- Verify: `cd accountable && go mod tidy && go test -timeout 30s -count=1 ./internal/api/...`
- Acceptance:
  - Every route in the Integration contract table is registered.
  - Error responses use the `{"error":"..."}` JSON body.
  - Static handler returns 404 for any path containing `..`.
  - Contains no SQL text and no package-level `DB` variable.
  - Bead `crm-d4j` is closed only after verification passes.

### crm-8x8: accountable/cmd/server/main.go
- Scope: `func main()` only. Opens `accountable.db`, calls `InitSchema`, sets `store.DB`, registers routes, listens on `:8080`.
- Architecture: Entrypoint component; Module / bead ownership table.
- Interfaces: `func main()`.
- Depends on: accountable/internal/store/schema.go, accountable/internal/store/store.go, accountable/internal/api/handlers.go
- Consumed by: `<none>`
- Verify: `cd accountable && go mod tidy && go build ./cmd/server/...`
- Acceptance:
  - Runs with `cd accountable && go run ./cmd/server`.
  - Calls `store.InitSchema` before serving and listens on `:8080`.
  - Contains no handler bodies and no store queries.
  - Bead `crm-8x8` is closed only after verification passes.

## Phase context

Active delivery phase `foundation` only. Later phases (web frontend, Playwright e2e) get their own beads when they become active.

- Phase verification: `cd accountable && go mod tidy && go test ./...`
