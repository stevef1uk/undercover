# Implementation plan

Phase: foundation. Five beads cover the five required_files for this phase. Bead IDs come from `bd list --limit=0 ` in this session. Closed superseded duplicates (crm-3ri, crm-qa9, crm-s8c, crm-z1x) are not referenced.

## Bead map

### crm-yjz: accountable/go.mod
- Scope: Module declaration `accountable` on Go 1.22 with the `github.com/mattn/go-sqlite3` requirement. No other direct dependencies.
- Architecture: Overview and Planned file layout. Backend is Go 1.22, module `accountable`, SQLite via mattn/go-sqlite3.
- Interfaces: module path `accountable`; go directive `1.22`; require `github.com/mattn/go-sqlite3`.
- Depends on: <none>
- Consumed by: accountable/internal/store/schema.go, accountable/internal/store/store.go, accountable/internal/api/handlers.go, accountable/cmd/server/main.go
- Acceptance: go.mod declares module `accountable` and go 1.22; the sqlite3 driver resolves after `go mod tidy`.
- Verify: cd accountable && go mod tidy && go test ./...

### crm-22e: accountable/internal/store/schema.go
- Scope: Structs Organization, Contact, Deal, Activity and `func InitSchema(db *sql.DB) error`. All CREATE TABLE DDL lives only in this file.
- Architecture: Module / bead ownership table. No query functions and no `DB` variable in this file.
- Interfaces: `type Organization`, `type Contact`, `type Deal`, `type Activity`, `func InitSchema(db *sql.DB) error`.
- Depends on: accountable/go.mod
- Consumed by: accountable/internal/store/store.go, accountable/internal/api/handlers.go, accountable/cmd/server/main.go
- Acceptance: InitSchema creates organizations and contacts tables idempotently; struct JSON tags match SPEC field names exactly.
- Verify: cd accountable && go mod tidy && go test ./...

### crm-jii: accountable/internal/store/store.go
- Scope: `var DB *sql.DB` and package-level Organization and Contact List, Create, Update, Delete functions for the foundation phase. Validation lives here. No CREATE TABLE and no struct declarations.
- Architecture: Module / bead ownership table; Signatures consumed across files.
- Interfaces: `var DB *sql.DB`; `ListOrganizations(ctx) ([]Organization, error)`; `CreateOrganization(ctx, name, website, industry, notes string) (Organization, error)`; `UpdateOrganization(ctx, id int64, name, website, industry, notes string) (Organization, error)`; `DeleteOrganization(ctx, id int64) error`; `ListContacts(ctx, status string) ([]Contact, error)`; `CreateContact(ctx, name, email, phone, jobTitle string, orgID *int64, status string) (Contact, error)`; `UpdateContact(ctx, id int64, name, email, phone, jobTitle string, orgID *int64, status string) (Contact, error)`; `DeleteContact(ctx, id int64) error`.
- Depends on: accountable/internal/store/schema.go
- Consumed by: accountable/internal/api/handlers.go, accountable/cmd/server/main.go
- Acceptance: Organization name is non-empty and at most 200 runes; contact name is non-empty and at most 200 runes; contact status is one of lead, qualified, customer; empty status filter returns all contacts.
- Verify: cd accountable && go mod tidy && go test ./...

### crm-d4j: accountable/internal/api/handlers.go
- Scope: HTTP handlers and a `RegisterRoutes` helper on `http.DefaultServeMux` for the foundation routes only: `/`, `/static/{file}`, and Organizations and Contacts list, create, update, delete. Deals and Activities are deferred to full-api.
- Architecture: HTTP + entrypoint integration; Module / bead ownership table.
- Interfaces: handler functions for the foundation routes; `RegisterRoutes`. No SQL text and no `DB` variable.
- Depends on: accountable/internal/store/store.go
- Consumed by: accountable/cmd/server/main.go
- Acceptance: POST returns 201 with the JSON entity; PUT returns 200 or 404; DELETE returns 204 or 404; validation failures return 400 with `{"error":"..."}`; static paths containing `..` are rejected; missing static files return 404.
- Verify: cd accountable && go mod tidy && go test ./...

### crm-8x8: accountable/cmd/server/main.go
- Scope: `func main()` only. Open `accountable.db`, call `InitSchema(db)`, set `store.DB = db`, register routes, listen on `:8080`.
- Architecture: HTTP + entrypoint integration; Wiring order in main.
- Interfaces: `func main()`.
- Depends on: accountable/internal/api/handlers.go, accountable/internal/store/schema.go, accountable/internal/store/store.go
- Consumed by: none
- Acceptance: the server logs `listening on :8080`; `GET /` returns 200 once running.
- Verify: cd accountable && go mod tidy && go build ./cmd/server

## Integration contract

- Entrypoint obtains dependencies by opening `accountable.db` in the working directory, calling `InitSchema(db)` from accountable/internal/store/schema.go, and assigning `store.DB = db`.
- Dependency order: accountable/go.mod, then accountable/internal/store/schema.go, then accountable/internal/store/store.go, then accountable/internal/api/handlers.go, then accountable/cmd/server/main.go.
- Exported symbols per file: schema.go exports the four structs and `InitSchema`; store.go exports `DB` and the List, Create, Update, Delete functions; handlers.go exports `RegisterRoutes` and its handlers; main.go exports `main` only.

### SPEC HTTP routes (full table, registered on http.DefaultServeMux)

Foundation registers the rows marked foundation. The remaining rows are contract-only and belong to full-api; they must not be implemented in this phase.

| Method | Path | Success | Error | Phase |
|--------|------|---------|-------|-------|
| GET | `/` | 200, `accountable/web/index.html` | — | foundation |
| GET | `/static/{file}` | 200, file under `accountable/web/` | 404 | foundation |
| GET | `/api/organizations` | 200 JSON array | — | foundation |
| POST | `/api/organizations` | 201 JSON org | 400 | foundation |
| PUT | `/api/organizations/{id}` | 200 JSON org | 400/404 | foundation |
| DELETE | `/api/organizations/{id}` | 204 | 404 | foundation |
| GET | `/api/contacts?status=` | 200 JSON array | — | foundation |
| POST | `/api/contacts` | 201 JSON contact | 400 | foundation |
| PUT | `/api/contacts/{id}` | 200 JSON contact | 400/404 | foundation |
| DELETE | `/api/contacts/{id}` | 204 | 404 | foundation |
| GET | `/api/deals` | 200 JSON array | — | full-api |
| POST | `/api/deals` | 201 JSON deal | 400 | full-api |
| PUT | `/api/deals/{id}` | 200 JSON deal | 400/404 | full-api |
| DELETE | `/api/deals/{id}` | 204 | 404 | full-api |
| GET | `/api/activities?contact_id=&deal_id=` | 200 JSON array | — | full-api |
| POST | `/api/activities` | 201 JSON activity | 400 | full-api |
| PUT | `/api/activities/{id}` | 200 JSON activity | 400/404 | full-api |
| DELETE | `/api/activities/{id}` | 204 | 404 | full-api |

Error bodies for every route: `{"error":"..."}`. Static paths containing `..` are rejected.

## Acceptance summary

Foundation is complete when `cd accountable && go mod tidy && go test ./...` passes and the server starts, logs `listening on :8080`, and serves the foundation routes. Deals and Activities routes are out of scope for this phase and belong to full-api.
