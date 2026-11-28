# Implementation plan: auth-and-attribution

Active phase `auth-and-attribution` covers only the nine `required_files` below. Search, dashboard, UI and E2E files belong to later phases and get their own beads.

Source of truth: SPEC.md (teammate auth, attribution, stage probabilities, HTTP table) and architecture.md (module ownership, signatures, wiring order). Phase verification: `cd accountable && go mod tidy && go test ./...`.

## Bead map

### crm-04d: accountable/go.mod
- Scope: Go module `accountable`, Go 1.22, with `github.com/mattn/go-sqlite3` as the only third-party dependency. No ORM, router or framework.
- Architecture: Overview and Constraints in architecture.md.
- Interfaces: module path `accountable`; no exported symbols.
- Depends on: `<none>`
- Consumed by: accountable/internal/store/schema.go, accountable/internal/store/store.go, accountable/internal/auth/auth.go, accountable/internal/api/handlers.go, accountable/cmd/server/main.go
- Acceptance:
  - `go mod tidy` succeeds with all phase imports resolved.
  - `go.mod` declares module `accountable` and the sqlite driver.
- Verify: `cd accountable && go mod tidy && go test ./...`

### crm-ik9: accountable/internal/store/schema.go
- Scope: Structs Organization, Contact, Deal, Activity; `users` and `sessions` tables; idempotent `created_by` and `updated_by` columns on the four entity tables. All CREATE TABLE DDL lives only here.
- Architecture: Schema bullet and Module / bead ownership table in architecture.md.
- Interfaces: `func InitSchema(db *sql.DB) error`. Must not declare `var DB` or query functions.
- Depends on: accountable/go.mod (crm-04d)
- Consumed by: accountable/internal/store/store.go, accountable/internal/store/store_test.go, accountable/internal/auth/auth.go, accountable/cmd/server/main.go
- Acceptance:
  - Calling `InitSchema` twice on the same file returns nil both times.
  - After `InitSchema`, tables `users` and `sessions` exist and the entity tables have `created_by` and `updated_by`.
  - Money is stored as integer cents; dates as TEXT in YYYY-MM-DD.
- Verify: `cd accountable && go test ./internal/store/...`

### crm-kqr: accountable/internal/store/store.go
- Scope: `var DB *sql.DB` and the package-level List, Create, Update and Delete functions for organizations, contacts, deals and activities, with the exact signatures in architecture.md. Validation lives here: name length, stage set, status set, `valueCents >= 0`, probability 0-100, activity type set.
- Stage rule in `UpdateDeal`: New 5, Qualified 20, Proposal 40, Negotiation 70, Won 100, Lost 0. When the stage changes, the supplied probability is ignored and the stage default is stored; when unchanged, the supplied probability is stored.
- Attribution: create and update record `created_by` / `updated_by` from the caller.
- Architecture: Store bullet and signature list in architecture.md.
- Interfaces: `var DB *sql.DB`; ListOrganizations, CreateOrganization, UpdateOrganization, DeleteOrganization, ListContacts, CreateContact, UpdateContact, DeleteContact, ListDeals, CreateDeal, UpdateDeal, DeleteDeal, ListActivities, CreateActivity, UpdateActivity, DeleteActivity. Must not contain CREATE TABLE.
- Depends on: accountable/internal/store/schema.go (crm-ik9)
- Consumed by: accountable/internal/store/store_test.go, accountable/internal/api/handlers.go, accountable/internal/api/handlers_test.go, accountable/cmd/server/main.go
- Acceptance:
  - Invalid name, stage, status, negative `valueCents`, probability outside 0-100, or activity type returns an error.
  - Creating a deal with stage `Won` stores probability 100 regardless of the supplied value.
  - Changing a deal's stage overwrites the supplied probability with the stage default.
  - Updating a deal without a stage change keeps the supplied probability.
- Verify: `cd accountable && go test ./internal/store/...`

### crm-45o: accountable/internal/store/store_test.go
- Scope: Unit tests for store validation and the stage-to-probability rule. Each test opens a temporary SQLite file, calls `InitSchema`, and assigns `store.DB`.
- Architecture: Unit test structure in the Integration and testing section of architecture.md.
- Interfaces: test functions only.
- Depends on: accountable/internal/store/store.go (crm-kqr), accountable/internal/store/schema.go (crm-ik9)
- Consumed by: `<none>`
- Acceptance:
  - Each invalid input class (name length, stage, status, negative value, probability range, activity type) is rejected with an error.
  - Won defaults to 100 and Lost to 0 on stage change.
  - Each test uses its own temporary database file.
- Verify: `cd accountable && go test ./internal/store/...`

### crm-oxy: accountable/internal/auth/auth.go
- Scope: Salted password hashing, opaque random session tokens stored in `sessions`, cookie `accountable_session`, login, logout, current-user lookup, and `UserFromContext`. Initials are derived from the name, or from the first letter of email when the name is empty.
- Architecture: Planned file layout and the auth-and-attribution requirement in architecture.md; Terms (Initials, Teammate) in SPEC.md.
- Interfaces: `func UserFromContext(ctx context.Context) (User, bool)` plus the login and session helpers used by handlers.go.
- Depends on: accountable/go.mod (crm-04d), accountable/internal/store/schema.go (crm-ik9)
- Consumed by: accountable/internal/auth/auth_test.go, accountable/internal/api/handlers.go, accountable/cmd/server/main.go
- Acceptance:
  - A correct password verifies; a wrong password does not.
  - Two hashes of the same password differ (salt applied).
  - Session tokens are random, not user IDs.
  - Initials: two-word name gives two letters, one-word name gives one, empty name uses the email's first letter.
- Verify: `cd accountable && go test ./internal/auth/...`

### crm-6h4: accountable/internal/auth/auth_test.go
- Scope: Unit tests for hashing, session tokens, initials and `UserFromContext`.
- Architecture: Auth ownership and Integration and testing sections in architecture.md.
- Interfaces: test functions only.
- Depends on: accountable/internal/auth/auth.go (crm-oxy)
- Consumed by: `<none>`
- Acceptance:
  - Hash round-trip accepts the right password and rejects a wrong one.
  - Two sessions for one user get different tokens.
  - "Alex Rivera" gives AR, "Sam" gives S, empty name with "pat@x.com" gives P.
  - `UserFromContext` returns false on a context with no user.
- Verify: `cd accountable && go test ./internal/auth/...`

### crm-4kp: accountable/internal/api/handlers.go
- Scope: Handlers for every auth-and-attribution route in the SPEC HTTP table: `/api/health` (public), `/api/auth/login`, `/api/auth/logout`, `/api/auth/me`, and the organization, contact, deal and activity CRUD routes. Auth guard: every other `/api/*` route returns 401 without a valid session. JSON bodies and `{"error":"..."}` on failure. Static serving under `accountable/web/` rejects paths containing `..`. `RegisterRoutes` registers on `http.DefaultServeMux`. No SQL text and no package-level `DB`.
- Architecture: HTTP layer bullet and HTTP + entrypoint integration section in architecture.md.
- Interfaces: `func RegisterRoutes()` on `http.DefaultServeMux`; handler functions per route.
- Depends on: accountable/internal/auth/auth.go (crm-oxy), accountable/internal/store/store.go (crm-kqr)
- Consumed by: accountable/internal/api/handlers_test.go, accountable/cmd/server/main.go
- Acceptance:
  - Login returns 200 with id, email, name, initials and sets `accountable_session`, or 401 `{"error":"invalid email or password"}`.
  - Logout returns 204 and clears the cookie.
  - Create returns 201, validation failure 400, unknown id 404, delete 204.
  - Unauthenticated `/api/contacts` returns 401; `/api/health` returns 200 `{"status":"ok"}`.
- Verify: `cd accountable && go test ./internal/api/...`

### crm-5za: accountable/internal/api/handlers_test.go
- Scope: `net/http/httptest` tests for every route in the HTTP table, using a temporary SQLite database initialised with `InitSchema`.
- Architecture: Unit test structure and Integration coverage in architecture.md.
- Interfaces: test functions only.
- Depends on: accountable/internal/api/handlers.go (crm-4kp), accountable/internal/store/store.go (crm-kqr)
- Consumed by: `<none>`
- Acceptance:
  - Success routes return 200 or 201; validation returns 400; unknown id returns 404; delete returns 204; error bodies are `{"error":"..."}`.
  - Static serving returns 404 for missing files and rejects `..` paths.
- Verify: `cd accountable && go test ./internal/api/...`

### crm-48b: accountable/cmd/server/main.go
- Scope: `func main()`: open `accountable.db`, call `InitSchema`, set `store.DB`, seed four demo teammates when `users` is empty, register routes, log `listening on :8080`, and call `http.ListenAndServe(":8080", nil)`. No handler bodies and no store queries.
- Architecture: Entrypoint bullet and HTTP + entrypoint integration section in architecture.md.
- Interfaces: `func main()` only.
- Depends on: accountable/internal/store/schema.go (crm-ik9), accountable/internal/store/store.go (crm-kqr), accountable/internal/auth/auth.go (crm-oxy), accountable/internal/api/handlers.go (crm-4kp)
- Consumed by: `<none>`
- Acceptance:
  - Wiring order is open DB, InitSchema, set DB, seed, register routes, listen.
  - Startup logs `listening on :8080`.
- Verify: `cd accountable && go build ./cmd/server`

## Integration contract

- Entrypoint dependency order: accountable/internal/store/schema.go, accountable/internal/store/store.go, accountable/internal/auth/auth.go, accountable/internal/api/handlers.go, then accountable/cmd/server/main.go.
- Routes are the SPEC HTTP table for this phase, registered on `http.DefaultServeMux`.
- Exported symbols per file are listed in each bead's Interfaces field and match architecture.md.
