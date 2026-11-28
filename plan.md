# Implementation plan

Phase: foundation. Required files: accountable/go.mod, accountable/internal/store/schema.go, accountable/internal/store/store.go, accountable/internal/api/handlers.go, accountable/cmd/server/main.go.

Bead IDs come from bd list --limit=0 in this session: crm-yjz (accountable/go.mod), crm-22e (accountable/internal/store/schema.go), crm-jii (accountable/internal/store/store.go), crm-d4j (accountable/internal/api/handlers.go), crm-8x8 (accountable/cmd/server/main.go). No new beads are created. Each polecat must overwrite any existing file that contradicts the shapes below.

## Review fixes (go.mod drift and missing main.go)

- The go.mod on disk declares `go 1.26.1` and `modernc.org/sqlite`. That contradicts SPEC.md. The crm-yjz polecat must replace the whole file with `module accountable`, `go 1.22`, and `require github.com/mattn/go-sqlite3 v1.14.22`, with no modernc.org entries.
- accountable/cmd/server/main.go does not exist on disk. crm-8x8 creates it per the wiring order in architecture.md.

## Bead map

### crm-yjz: accountable/go.mod
- Scope: module `accountable`, `go 1.22`, `require github.com/mattn/go-sqlite3 v1.14.22`. No modernc.org/sqlite entries and no go 1.26 directive.
- Architecture: Module section of SPEC.md.
- Interfaces: module path `accountable`; go directive `1.22`.
- Depends on: <none>
- Consumed by: accountable/internal/store/schema.go, accountable/internal/store/store.go, accountable/internal/api/handlers.go, accountable/cmd/server/main.go
- Acceptance: first line is `module accountable`; go directive is 1.22; sqlite driver resolves after `go mod tidy`.
- Verify: cd accountable && go mod tidy && go test ./...

### crm-22e: accountable/internal/store/schema.go
- Scope: structs Organization, Contact, Deal, Activity with exact SPEC field names and JSON tags, plus `func InitSchema(db *sql.DB) error`. All CREATE TABLE DDL lives here only.
- Architecture: Data model section of SPEC.md.
- Interfaces: the four structs as declared in SPEC.md; `func InitSchema(db *sql.DB) error`.
- Depends on: accountable/go.mod
- Consumed by: accountable/internal/store/store.go, accountable/internal/api/handlers.go, accountable/cmd/server/main.go
- Acceptance: Deal has Stage, ValueCents, Probability, Position; Activity has Type, Description, HappenedAt, FollowUp, Done; InitSchema creates all four tables with IF NOT EXISTS.
- Verify: cd accountable && go mod tidy && go test ./...

### crm-jii: accountable/internal/store/store.go
- Scope: `var DB *sql.DB` plus the Organization and Contact functions only, with validation. No CREATE TABLE and no struct declarations.
- Architecture: Store API section of SPEC.md; signatures in architecture.md.
- Interfaces: ListOrganizations, CreateOrganization, UpdateOrganization, DeleteOrganization, ListContacts(ctx, status), CreateContact, UpdateContact, DeleteContact, with the exact SPEC signatures.
- Depends on: accountable/internal/store/schema.go
- Consumed by: accountable/internal/api/handlers.go, accountable/cmd/server/main.go
- Acceptance: organization and contact names are non-empty and at most 200 runes; contact status is lead, qualified or customer; empty status lists all; missing rows return a not-found error.
- Verify: cd accountable && go mod tidy && go test ./...

### crm-d4j: accountable/internal/api/handlers.go
- Scope: handlers and a `RegisterRoutes` helper for the foundation routes. Declares `var WebDir = "web"`. No SQL text and no DB variable.
- Architecture: HTTP table in SPEC.md; HTTP and entrypoint integration in architecture.md.
- Interfaces: foundation handlers plus `RegisterRoutes`.
- Depends on: accountable/internal/store/store.go
- Consumed by: accountable/cmd/server/main.go
- Acceptance: POST returns 201; PUT returns 200, 400 or 404; DELETE returns 204 or 404; errors return `{"error":"..."}`; paths containing `..` are rejected; missing static files return 404.
- Test file (same bead): accountable/internal/api/handlers_test.go uses httptest with WebDir set to a t.TempDir() fixture. It never calls os.Chdir.
- Verify: cd accountable && go mod tidy && go test ./...

### crm-8x8: accountable/cmd/server/main.go
- Scope: `func main()` only. Open accountable.db, call InitSchema, set store.DB, call RegisterRoutes, then http.ListenAndServe(":8080", nil).
- Architecture: wiring order in architecture.md.
- Interfaces: `func main()`.
- Depends on: accountable/internal/api/handlers.go, accountable/internal/store/schema.go, accountable/internal/store/store.go
- Consumed by: none
- Acceptance: logs `listening on :8080`; GET / and GET /api/organizations return 200 when running.
- Verify: cd accountable && go mod tidy && go build ./cmd/server

## Integration contract

- Dependency order: go.mod, schema.go, store.go, handlers.go, main.go.
- Exported symbols: schema.go exports the four structs and InitSchema; store.go exports DB and the Organization and Contact functions; handlers.go exports RegisterRoutes and WebDir; main.go exports main.
- Wiring: open accountable.db, InitSchema, set store.DB, RegisterRoutes on http.DefaultServeMux, then http.ListenAndServe(":8080", nil).

### SPEC HTTP routes (full paths, verbatim from SPEC.md)

Foundation (phase foundation, handled by crm-d4j and wired by crm-8x8):
- GET `/` returns 200 with accountable/web/index.html
- GET `/static/{file}` returns 200 or 404
- GET `/api/organizations` returns 200
- POST `/api/organizations` returns 201 or 400
- PUT `/api/organizations/{id}` returns 200, 400 or 404
- DELETE `/api/organizations/{id}` returns 204 or 404
- GET `/api/contacts?status=` returns 200
- POST `/api/contacts` returns 201 or 400
- PUT `/api/contacts/{id}` returns 200, 400 or 404
- DELETE `/api/contacts/{id}` returns 204 or 404

Full-api (deferred to phase full-api, not implemented here):
- GET `/api/deals`, POST `/api/deals`, PUT `/api/deals/{id}`, DELETE `/api/deals/{id}`
- GET `/api/activities?contact_id=&deal_id=`, POST `/api/activities`, PUT `/api/activities/{id}`, DELETE `/api/activities/{id}`
