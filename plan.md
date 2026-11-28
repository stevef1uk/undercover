# Implementation plan

Phase: foundation. Five required_files: accountable/go.mod, accountable/internal/store/schema.go, accountable/internal/store/store.go, accountable/internal/api/handlers.go, accountable/cmd/server/main.go. Bead IDs from `bd list --limit=0 ` this session: crm-yjz (go.mod), crm-22e (schema.go), crm-jii (store.go, in_progress), crm-d4j (handlers.go), crm-8x8 (main.go). No new beads are created.

Rework note: the on-disk accountable/go.mod (go 1.26.1, modernc.org/sqlite), schema.go and store.go (AmountCents, Subject/Notes/DueDate, struct-based Create/Update, no status argument on ListContacts) do NOT match SPEC.md. The polecat must rewrite all three to the SPEC shapes below.

## Bead map

### crm-yjz: accountable/go.mod
- Scope: module `accountable`, `go 1.22`, `require github.com/mattn/go-sqlite3 v1.14.22`. No modernc.org/sqlite.
- Architecture: Module section of SPEC.md; backend line of architecture.md Overview.
- Interfaces: module path `accountable`; go directive `1.22`; require `github.com/mattn/go-sqlite3`.
- Depends on: <none>
- Consumed by: accountable/internal/store/schema.go, accountable/internal/store/store.go, accountable/internal/api/handlers.go, accountable/cmd/server/main.go
- Acceptance: first line `module accountable`; go directive 1.22; mattn/go-sqlite3 resolves after `go mod tidy`; no modernc.org entries.
- Verify: cd accountable && go mod tidy && go test ./...

### crm-22e: accountable/internal/store/schema.go
- Scope: structs Organization, Contact, Deal, Activity with exact SPEC field names, JSON tags and types, plus `func InitSchema(db *sql.DB) error`. All CREATE TABLE DDL lives here only.
- Architecture: Data model section of SPEC.md; Module / bead ownership table in architecture.md.
- Interfaces: `type Organization struct{ID int64; Name, Website, Industry, Notes, CreatedAt string}`; `type Contact struct{ID int64; Name, Email, Phone, JobTitle string; OrganizationID *int64; Status, CreatedAt string}`; `type Deal struct{ID int64; Name string; OrganizationID, ContactID *int64; Stage string; ValueCents int64; Probability int; CloseDate string; Position int; CreatedAt string}`; `type Activity struct{ID int64; Type string; ContactID, DealID *int64; Description, HappenedAt, FollowUp string; Done bool; CreatedAt string}`; `func InitSchema(db *sql.DB) error`.
- Depends on: accountable/go.mod
- Consumed by: accountable/internal/store/store.go, accountable/internal/api/handlers.go, accountable/cmd/server/main.go
- Acceptance: Deal has Stage, ValueCents, Probability, Position and no AmountCents; Activity has Type, Description, HappenedAt, FollowUp, Done and no Subject, Notes, DueDate, OrganizationID; JSON tags match SPEC; InitSchema uses CREATE TABLE IF NOT EXISTS for all four tables.
- Verify: cd accountable && go mod tidy && go test ./...

### crm-jii: accountable/internal/store/store.go
- Scope: `var DB *sql.DB` and package-level Organization and Contact functions only. Validation lives here. No CREATE TABLE, no struct declarations. Deal and Activity functions are deferred to full-api.
- Architecture: Module / bead ownership table and Signatures consumed across files in architecture.md; Store API section of SPEC.md.
- Interfaces (exact SPEC signatures):
  - `var DB *sql.DB`
  - `func ListOrganizations(ctx context.Context) ([]Organization, error)`
  - `func CreateOrganization(ctx context.Context, name, website, industry, notes string) (Organization, error)`
  - `func UpdateOrganization(ctx context.Context, id int64, name, website, industry, notes string) (Organization, error)`
  - `func DeleteOrganization(ctx context.Context, id int64) error`
  - `func ListContacts(ctx context.Context, status string) ([]Contact, error)`
  - `func CreateContact(ctx context.Context, name, email, phone, jobTitle string, orgID *int64, status string) (Contact, error)`
  - `func UpdateContact(ctx context.Context, id int64, name, email, phone, jobTitle string, orgID *int64, status string) (Contact, error)`
  - `func DeleteContact(ctx context.Context, id int64) error`
- Depends on: accountable/internal/store/schema.go
- Consumed by: accountable/internal/api/handlers.go, accountable/cmd/server/main.go
- Acceptance: organization name non-empty, at most 200 runes; contact name non-empty, at most 200 runes; contact status one of `lead`, `qualified`, `customer`; empty status on ListContacts returns all; Update returns the record or a not-found error mapped to 404; Delete returns not-found when no row matches.
- Verify: cd accountable && go mod tidy && go test ./...

### crm-d4j: accountable/internal/api/handlers.go
- Scope: HTTP handlers and a `RegisterRoutes` helper for the foundation routes only: `/`, `/static/{file}`, and the Organizations and Contacts routes. Deals and Activities are full-api. No SQL text and no `DB` variable.
- Architecture: HTTP + entrypoint integration in architecture.md; HTTP API table in SPEC.md.
- Interfaces: handlers for the foundation routes plus `RegisterRoutes`, calling the store functions above with the exact SPEC signatures.
- Depends on: accountable/internal/store/store.go
- Consumed by: accountable/cmd/server/main.go
- Acceptance: POST returns 201 with the JSON entity; PUT returns 200, 400 on validation failure, or 404 on unknown id; DELETE returns 204, or 404 on unknown id; validation failures return 400 with `{"error":"..."}`; static paths containing `..` are rejected; missing static files return 404.
- Verify: cd accountable && go mod tidy && go test ./...

### crm-8x8: accountable/cmd/server/main.go
- Scope: `func main()` only. Open `accountable.db`, call `InitSchema(db)`, set `store.DB = db`, call `RegisterRoutes`, then `http.ListenAndServe(":8080", nil)`.
- Architecture: HTTP + entrypoint integration and wiring order in architecture.md.
- Interfaces: `func main()`.
- Depends on: accountable/internal/api/handlers.go, accountable/internal/store/schema.go, accountable/internal/store/store.go
- Consumed by: none
- Acceptance: logs `listening on :8080`; `GET /` returns 200 once running; `GET /api/organizations` returns 200.
- Verify: cd accountable && go mod tidy && go build ./cmd/server

## Integration contract

- Dependency order: accountable/go.mod, accountable/internal/store/schema.go, accountable/internal/store/store.go, accountable/internal/api/handlers.go, accountable/cmd/server/main.go.
- Exported symbols: schema.go exports the four structs and `InitSchema`; store.go exports `DB` and the Organization and Contact functions; handlers.go exports `RegisterRoutes`; main.go exports `main` only.
- Wiring: open accountable.db, InitSchema, set store.DB, RegisterRoutes on http.DefaultServeMux, then http.ListenAndServe(":8080", nil).

### SPEC HTTP routes (full paths)

Foundation registers these routes:
- GET /
- GET /static/{file}
- GET /api/organizations
- POST /api/organizations
- PUT /api/organizations/{id}
- DELETE /api/organizations/{id}
- GET /api/contacts?status=
- POST /api/contacts
- PUT /api/contacts/{id}
- DELETE /api/contacts/{id}

Full-api contract only (not implemented in this phase):
- GET /api/deals, POST /api/deals, PUT /api/deals/{id}, DELETE /api/deals/{id}
- GET /api/activities?contact_id=&deal_id=, POST /api/activities, PUT /api/activities/{id}, DELETE /api/activities/{id}
