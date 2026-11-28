# Implementation plan

Active delivery phase: `full-api`. Required files: `accountable/internal/store/store.go`, `accountable/internal/api/handlers.go`. Phase verification: `cd accountable && go test ./...`.

## Bead map

### crm-jii: accountable/internal/store/store.go
- Scope: Package-level store functions for Deals and Activities in addition to the Organizations and Contacts functions from foundation. Stage changes in `UpdateDeal` set probability per the SPEC stage-to-probability rule.
- Architecture: architecture.md, store layer (`var DB *sql.DB`; all List, Create, Update, Delete functions; validation lives here).
- Interfaces: `func ListOrganizations(ctx context.Context) ([]Organization, error)`, `func CreateOrganization(ctx context.Context, name, website, industry, notes string) (Organization, error)`, `func UpdateOrganization(ctx context.Context, id int64, name, website, industry, notes string) (Organization, error)`, `func DeleteOrganization(ctx context.Context, id int64) error`, `func ListContacts(ctx context.Context, status string) ([]Contact, error)`, `func CreateContact(ctx context.Context, name, email, phone, jobTitle string, orgID *int64, status string) (Contact, error)`, `func UpdateContact(ctx context.Context, id int64, name, email, phone, jobTitle string, orgID *int64, status string) (Contact, error)`, `func DeleteContact(ctx context.Context, id int64) error`, plus the Deals and Activities functions with the signatures listed in SPEC.md.
- Depends on: accountable/internal/store/schema.go (`InitSchema`, tables).
- Consumed by: accountable/internal/api/handlers.go.
- Acceptance:
  - File exists at `accountable/internal/store/store.go` and has no stub bodies.
  - Validation rules: name length, stage set, status set, `valueCents >= 0`, probability 0-100, activity type set.
  - `UpdateDeal` applies the stage-to-probability rule.
  - Each store test opens a temporary SQLite file (`t.TempDir()`), calls `InitSchema`, and assigns `store.DB`.
- Verify: `cd accountable && go mod tidy && go test -timeout 30s -count=1 ./internal/store/...`
- Bead `crm-jii` is closed only after verification passes.

### crm-d4j: accountable/internal/api/handlers.go
- Scope: Full CRUD HTTP handlers for Deals and Activities, with `PUT /api/deals/{id}` applying the stage rule. Organizations and Contacts handlers from foundation stay unchanged.
- Architecture: architecture.md, HTTP layer (handlers, `RegisterRoutes` on `http.DefaultServeMux`, `{"error":"..."}` bodies, static serving that rejects `..`).
- Interfaces: handler functions for every SPEC route in the HTTP table; status codes 201/200 on success, 400 on validation failure, 404 on unknown id, 204 on delete.
- Depends on: accountable/internal/store/store.go (store functions above).
- Consumed by: accountable/cmd/server/main.go (route registration and `:8080` listen).
- Acceptance:
  - File exists at `accountable/internal/api/handlers.go` and has no stub handlers.
  - Every deal and activity route in the SPEC HTTP table is registered and tested with `net/http/httptest`.
  - Static serving returns 404 for missing files and rejects paths containing `..`.
- Verify: `cd accountable && go mod tidy && go test -timeout 30s -count=1 ./internal/api/... && go build ./cmd/server/...`
- Bead `crm-d4j` is closed only after verification passes.

## Phase context

- Phase `full-api` completes when `cd accountable && go test ./...` passes. Later phases (core-ui, pipeline-activities, hardening-e2e) get their own beads.
- Out of scope for this phase: web files, Playwright tests, sign-in, multi-user, charts.
- Integration contract: not required for this phase (no `accountable/cmd/.../main` in required_files).

## Future considerations

- None recorded in SPEC for this phase.
