# Implementation plan

Phase: foundation. Five beads cover the required_files for this phase. Bead IDs come from `bd list --limit=0 --status=open` in this session. Closed superseded duplicates (crm-3ri, crm-qa9, crm-s8c, crm-z1x) are not referenced.

## Bead map

### crm-yjz: accountable/go.mod
- Scope: Module declaration `accountable` on Go 1.22 with the `github.com/mattn/go-sqlite3` requirement. No other dependencies.
- Architecture: Overview and Planned file layout. Backend is Go 1.22, module `accountable`, SQLite via mattn/go-sqlite3.
- Interfaces: module path `accountable`; go directive `1.22`.
- Depends on: <none>
- Consumed by: accountable/internal/store/schema.go, accountable/internal/store/store.go, accountable/internal/api/handlers.go, accountable/cmd/server/main.go
- Acceptance: go.mod declares module `accountable` and go 1.22; the sqlite3 driver resolves after `go mod tidy`.
- Verify: cd accountable && go mod tidy && go test ./...

### crm-22e: accountable/internal/store/schema.go
- Scope: Structs Organization, Contact, Deal, Activity and `func InitSchema(db *sql.DB) error`. All CREATE TABLE DDL lives only in this file.
- Architecture: Module / bead ownership table. No query functions and no `DB` variable in this file.
- Interfaces: `type Organization`, `type Contact`, `type Deal`, `type Activity`, `func InitSchema(db *sql.DB) error`.
- Depends on: accountable/go.mod
- Consumed by: accountable/internal/store/store.go, accountable/cmd/server/main.go
- Acceptance: InitSchema creates organizations, contacts, deals and activities tables on a fresh SQLite file; calling it twice succeeds; money is stored as integer cents; dates are YYYY-MM-DD; timestamps are RFC3339 UTC.
- Verify: cd accountable && go mod tidy && go test ./...

### crm-jii: accountable/internal/store/store.go
- Scope: `var DB *sql.DB` and package-level List, Create, Update and Delete functions for organizations and contacts in this phase. Validation lives here.
- Architecture: Module / bead ownership table; Signatures consumed across files.
- Interfaces: `var DB *sql.DB`; `ListOrganizations(ctx) ([]Organization, error)`; `CreateOrganization(ctx, name, website, industry, notes string) (Organization, error)`; `UpdateOrganization(ctx, id int64, name, website, industry, notes string) (Organization, error)`; `DeleteOrganization(ctx, id int64) error`; `ListContacts(ctx, status string) ([]Contact, error)`; `CreateContact(ctx, name, email, phone, jobTitle string, orgID *int64, status string) (Contact, error)`; `UpdateContact(ctx, id int64, name, email, phone, jobTitle string, orgID *int64, status string) (Contact, error)`; `DeleteContact(ctx, id int64) error`.
- Depends on: accountable/internal/store/schema.go
- Consumed by: accountable/internal/api/handlers.go
- Acceptance: name length, status set and `valueCents >= 0` validation returns errors on violation; organization and contact CRUD round-trips against a temporary SQLite database initialised with InitSchema; ListContacts with an empty status returns all contacts. Deal and activity functions are full-api phase work.
- Verify: cd accountable && go mod tidy && go test ./...

### crm-d4j: accountable/internal/api/handlers.go
- Scope: Handlers for the Organizations and Contacts routes, JSON responses, `{"error":"..."}` bodies, static serving that rejects `..`, and a `RegisterRoutes` helper on `http.DefaultServeMux`.
- Architecture: HTTP + entrypoint integration; Module / bead ownership table.
- Interfaces: `func RegisterRoutes()`; handlers for GET/POST `/api/organizations`, PUT/DELETE `/api/organizations/{id}`, GET/POST `/api/contacts`, PUT/DELETE `/api/contacts/{id}`, GET `/` and GET `/static/{file}`.
- Depends on: accountable/internal/store/store.go
- Consumed by: accountable/cmd/server/main.go
- Acceptance: POST organizations returns 201 with the org JSON, or 400 on validation failure; PUT returns 200 or 400/404; DELETE returns 204 or 404; GET list returns 200 JSON array; GET `/static/{file}` returns 404 for a missing file and rejects paths containing `..`; error bodies have the shape `{"error":"..."}`.
- Verify: cd accountable && go mod tidy && go test ./...

### crm-8x8: accountable/cmd/server/main.go
- Scope: `func main()` only. Opens `accountable.db`, calls InitSchema, sets `store.DB`, registers routes and listens on :8080.
- Architecture: Entrypoint in Overview; Wiring order in HTTP + entrypoint integration.
- Interfaces: `func main()`.
- Depends on: accountable/internal/store/schema.go, accountable/internal/store/store.go, accountable/internal/api/handlers.go
- Consumed by: <none>
- Acceptance: main opens accountable.db, calls InitSchema, assigns store.DB, calls RegisterRoutes, then http.ListenAndServe(":8080", nil); the server logs `listening on :8080`; GET `/` and GET `/api/organizations` return 200 on a running server.
- Verify: cd accountable && go mod tidy && go test ./...

## Integration contract

Full SPEC HTTP table, registered on `http.DefaultServeMux`:

- GET `/` returns 200 with `accountable/web/index.html`
- GET `/static/{file}` returns 200 for a file under `accountable/web/`, or 404
- GET `/api/organizations` returns 200 JSON array
- POST `/api/organizations` returns 201 JSON org, or 400
- PUT `/api/organizations/{id}` returns 200 JSON org, or 400/404
- DELETE `/api/organizations/{id}` returns 204, or 404
- GET `/api/contacts?status=` returns 200 JSON array
- POST `/api/contacts` returns 201 JSON contact, or 400
- PUT `/api/contacts/{id}` returns 200 JSON contact, or 400/404
- DELETE `/api/contacts/{id}` returns 204, or 404
- GET `/api/deals` returns 200 JSON array
- POST `/api/deals` returns 201 JSON deal, or 400
- PUT `/api/deals/{id}` returns 200 JSON deal, or 400/404
- DELETE `/api/deals/{id}` returns 204, or 404
- GET `/api/activities?contact_id=&deal_id=` returns 200 JSON array
- POST `/api/activities` returns 201 JSON activity, or 400
- PUT `/api/activities/{id}` returns 200 JSON activity, or 400/404
- DELETE `/api/activities/{id}` returns 204, or 404

Phase ownership: the foundation phase implements the `/`, `/static/{file}`, `/api/organizations*` and `/api/contacts*` routes. The `/api/deals*` and `/api/activities*` routes are full-api phase work and are listed here only so the contract matches SPEC. They are not beads in this phase.

Wiring order in main: open accountable.db, InitSchema(db), store.DB = db, RegisterRoutes(), http.ListenAndServe(":8080", nil).

Exported symbols per file are listed in the Interfaces fields above. handlers.go must not define SQL text and store.go must not define CREATE TABLE.

## Dependency order

1. accountable/go.mod (crm-yjz)
2. accountable/internal/store/schema.go (crm-22e)
3. accountable/internal/store/store.go (crm-jii)
4. accountable/internal/api/handlers.go (crm-d4j)
5. accountable/cmd/server/main.go (crm-8x8)

## Future considerations

- Deal and activity routes, stage probability rule and the web UI belong to later phases and are not planned as beads here.
