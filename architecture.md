# Architecture for crm

## Overview

Accountable is a sales CRM for a small team, with teammate sign-in, attribution, global search and enriched dashboard analytics (Week 1 extends the single-user MVP). The backend is Go 1.22 (module `accountable`) using SQLite through `github.com/mattn/go-sqlite3`. The frontend is a plain JavaScript single-page app served by the same process. The design follows SPEC.md literally: package-level store functions with a package variable `DB`, a flat `http.DefaultServeMux` route table, and a Playwright suite that drives a live server on port 8080.

Major components:

- Schema (`accountable/internal/store/schema.go`): structs Organization, Contact, Deal, Activity and `InitSchema`. All CREATE TABLE DDL lives only here.
- Store (`accountable/internal/store/store.go`): `var DB *sql.DB` and package-level List, Create, Update and Delete functions. Validation lives here so the API and tests share one rule set.
- HTTP layer (`accountable/internal/api/handlers.go`): handlers for every SPEC route, JSON responses, `{"error":"..."}` bodies, and static serving that rejects paths containing `..`.
- Entrypoint (`accountable/cmd/server/main.go`): opens `accountable.db`, calls `InitSchema`, sets `store.DB`, registers routes, and listens on `:8080`.
- Frontend (`accountable/web/index.html`, `accountable/web/app.js`, `accountable/web/style.css`): one page with Dashboard, Organizations, Contacts, Deals and Pipeline sections.
- E2E harness (`accountable/package.json`, `accountable/playwright.config.ts`, `accountable/e2e/*.spec.ts`): Playwright tests against `http://localhost:8080`.

Constraints:

- No ORM, router library, frontend framework or bundler.
- Money is stored as integer cents. Dates are YYYY-MM-DD. Timestamps are RFC3339 UTC.
- Stage determines probability inside `UpdateDeal`.
- Week 1 adds teammate sign-in, attribution, global search, enriched dashboard and light/dark themes.
- Out of scope: roles and permissions, OAuth/SSO, email/calendar integrations, multi-currency, mobile layout, undo, CSV import/export, custom pipeline stages.

Runtime launch command (verbatim from SPEC):

    cd accountable && go run ./cmd/server

## Planned file layout

- accountable/go.mod
- accountable/internal/auth/auth.go
- accountable/internal/auth/auth_test.go
- accountable/internal/api/search.go
- accountable/cmd/server/main.go
- accountable/internal/store/schema.go
- accountable/internal/store/store.go
- accountable/internal/store/store_test.go
- accountable/internal/api/handlers.go
- accountable/internal/api/handlers_test.go
- accountable/web/index.html
- accountable/web/app.js
- accountable/web/style.css
- accountable/package.json
- accountable/playwright.config.ts
- accountable/e2e/harness.spec.ts
- accountable/e2e/auth.spec.ts
- accountable/e2e/search.spec.ts
- accountable/e2e/navigation.spec.ts
- accountable/e2e/organizations.spec.ts
- accountable/e2e/contacts.spec.ts
- accountable/e2e/deals.spec.ts
- accountable/e2e/pipeline.spec.ts
- accountable/e2e/activities.spec.ts
- accountable/e2e/dashboard.spec.ts

SPEC requires no Dockerfile or docker-compose file. `accountable.db` is runtime output, not a source file.

## Module / bead ownership

| File | Owns (exported) | Must not define |
|------|-----------------|-----------------|
| accountable/internal/store/schema.go | types Organization, Contact, Deal, Activity; `func InitSchema(db *sql.DB) error` | Query functions; the `DB` variable |
| accountable/internal/store/store.go | `var DB *sql.DB`; all List, Create, Update, Delete functions | Any CREATE TABLE; struct declarations |
| accountable/internal/api/handlers.go | handler functions and a `RegisterRoutes` helper on `http.DefaultServeMux` | SQL text; CREATE TABLE; a package-level `DB` |
| accountable/cmd/server/main.go | `func main()` | Handler bodies; store queries |
| accountable/internal/api/handlers_test.go | Auth-route and auth-guard handler tests (owned by auth-and-attribution); search and dashboard handler tests are appended by search-and-dashboard-api | Store-level validation tests; search SQL |

Signatures consumed across files (verbatim from SPEC):

- `func ListOrganizations(ctx context.Context) ([]Organization, error)`
- `func CreateOrganization(ctx context.Context, name, website, industry, notes string) (Organization, error)`
- `func UpdateOrganization(ctx context.Context, id int64, name, website, industry, notes string) (Organization, error)`
- `func DeleteOrganization(ctx context.Context, id int64) error`
- `func ListContacts(ctx context.Context, status string) ([]Contact, error)`
- `func CreateContact(ctx context.Context, name, email, phone, jobTitle string, orgID *int64, status string) (Contact, error)`
- `func UpdateContact(ctx context.Context, id int64, name, email, phone, jobTitle string, orgID *int64, status string) (Contact, error)`
- `func DeleteContact(ctx context.Context, id int64) error`
- `func ListDeals(ctx context.Context) ([]Deal, error)`
- `func CreateDeal(ctx context.Context, name string, orgID, contactID *int64, stage string, valueCents int64, closeDate string) (Deal, error)`
- `func UpdateDeal(ctx context.Context, id int64, name string, orgID, contactID *int64, stage string, valueCents int64, probability int, closeDate string, position int) (Deal, error)`
- `func DeleteDeal(ctx context.Context, id int64) error`
- `func ListActivities(ctx context.Context, contactID, dealID *int64) ([]Activity, error)`
- `func CreateActivity(ctx context.Context, typ string, contactID, dealID *int64, description, happenedAt, followUp string) (Activity, error)`
- `func UpdateActivity(ctx context.Context, id int64, typ, description, happenedAt, followUp string, done bool) (Activity, error)`
- `func DeleteActivity(ctx context.Context, id int64) error`

Stage probability rule, owned by `UpdateDeal`: New 5, Qualified 20, Proposal 40, Negotiation 70, Won 100, Lost 0. When the stage changes, the supplied probability is ignored and the stage default is stored. When the stage is unchanged, the supplied probability is stored.

## HTTP + entrypoint integration

Routes on `http.DefaultServeMux` (verbatim from SPEC):

- GET `/` returns 200 with `accountable/web/index.html`
- GET `/static/{file}` returns 200 for a file under `accountable/web/`, or 404
- Organization resource list returns 200 JSON array (route per the backend spec HTTP API Summary)
- Organization resource create returns 201 JSON org, or 400
- Organization resource update returns 200 JSON org, or 400/404
- Organization resource delete returns 204, or 404
- GET `/api/contacts?status=` returns 200 JSON array
- POST `/api/contacts` returns 201 JSON contact, or 400
- PUT `/api/contacts/{id}` returns 200 JSON contact, or 400/404
- DELETE `/api/contacts/{id}` returns 204, or 404
- Deal resource list returns 200 JSON array
- Deal resource create returns 201 JSON deal, or 400
- Deal resource update returns 200 JSON deal, or 400/404
- Deal resource delete returns 204, or 404
- GET `/api/activities?contact_id=&deal_id=` returns 200 JSON array
- POST `/api/activities` returns 201 JSON activity, or 400
- PUT `/api/activities/{id}` returns 200 JSON activity, or 400/404
- DELETE `/api/activities/{id}` returns 204, or 404
- GET `/api/health` returns 200 `{"status":"ok"}` (public)
- POST `/api/auth/login` returns 200 `{"id","email","name","initials"}` and sets cookie `accountable_session`, or 401 `{"error":"invalid email or password"}`
- POST `/api/auth/logout` returns 204 and clears the session cookie
- GET `/api/auth/me` returns 200 current teammate, or 401
- GET `/api/search?q=` returns 200 `{"organizations":[],"contacts":[],"deals":[]}` (non-null arrays, max 10 each)
- GET `/api/dashboard` returns 200 KPI object (expected revenue, won this month, stage breakdown, overdue and upcoming follow-ups)
- All other `/api/*` routes require a valid session and return 401 otherwise

Wiring order in main: open `accountable.db`, call `InitSchema(db)`, set `store.DB = db`, register routes, then call `http.ListenAndServe(":8080", nil)` and log `listening on :8080`.

## Delivery phases

```yaml
delivery_phases:
  - id: auth-and-attribution
    title: auth-and-attribution
    spec_focus: auth-and-attribution
    required_files:
      - accountable/go.mod
      - accountable/cmd/server/main.go
      - accountable/internal/auth/auth.go
      - accountable/internal/auth/auth_test.go
      - accountable/internal/store/schema.go
      - accountable/internal/store/store.go
      - accountable/internal/store/store_test.go
      - accountable/internal/api/handlers.go
      - accountable/internal/api/handlers_test.go
    qa_verify_command: 'cd accountable && go mod tidy && go test ./...'
    depends_on: []
    file_dependencies:
      accountable/internal/store/store.go: [accountable/internal/store/schema.go]
      accountable/internal/api/handlers.go: [accountable/internal/auth/auth.go, accountable/internal/store/store.go]
      accountable/cmd/server/main.go: [accountable/internal/api/handlers.go, accountable/internal/auth/auth.go, accountable/internal/store/schema.go]
  - id: search-and-dashboard-api
    title: search-and-dashboard-api
    spec_focus: search-and-dashboard-api
    required_files:
      - accountable/internal/api/search.go
      - accountable/internal/store/store.go
      - accountable/internal/api/handlers.go
      - accountable/internal/api/handlers_test.go
    qa_verify_command: 'cd accountable && go test ./...'
    depends_on: [auth-and-attribution]
    file_dependencies:
      accountable/internal/api/search.go: [accountable/internal/store/store.go]
  - id: week1-ui
    title: week1-ui
    spec_focus: week1-ui
    required_files:
      - accountable/web/index.html
      - accountable/web/app.js
      - accountable/web/style.css
    qa_verify_command: 'cd accountable && go test ./... && cd .. && node --check accountable/web/app.js'
    depends_on: [search-and-dashboard-api]
  - id: week1-e2e-harness
    title: week1-e2e-harness
    spec_focus: week1-e2e
    required_files:
      - accountable/package.json
      - accountable/playwright.config.ts
      - accountable/e2e/harness.spec.ts
    qa_verify_command: 'cd accountable && npm install --ignore-scripts --no-audit --no-fund && npx playwright --version && npx playwright test e2e/harness.spec.ts --list'
    depends_on: [week1-ui]
    file_dependencies:
      accountable/playwright.config.ts: [accountable/package.json]
      accountable/e2e/harness.spec.ts: [accountable/playwright.config.ts]
  - id: week1-e2e
    title: week1-e2e
    spec_focus: week1-e2e
    required_files:
      - accountable/e2e/auth.spec.ts
      - accountable/e2e/search.spec.ts
      - accountable/e2e/navigation.spec.ts
      - accountable/e2e/organizations.spec.ts
      - accountable/e2e/contacts.spec.ts
      - accountable/e2e/deals.spec.ts
      - accountable/e2e/pipeline.spec.ts
      - accountable/e2e/activities.spec.ts
      - accountable/e2e/dashboard.spec.ts
    qa_verify_command: 'cd accountable && go test ./... && npx playwright test'
    depends_on: [week1-ui, week1-e2e-harness]
    file_dependencies:
      accountable/e2e/auth.spec.ts: [accountable/playwright.config.ts]
```

## Requirements

Each heading below is a delivery phase ID from the canonical `delivery_phases` block above.

### auth-and-attribution

Extend the schema in `accountable/internal/store/schema.go` with `users`, `sessions` and idempotent `created_by`/`updated_by` columns. Implement salted password hashing, opaque session cookies and `UserFromContext` in `accountable/internal/auth/auth.go`. Implement `/api/auth/*`, the auth guard and `/api/health` in `accountable/internal/api/handlers.go`. Seed four demo teammates in `accountable/cmd/server/main.go` when `users` is empty. Set stage probabilities to 5/20/40/70/100/0 in `accountable/internal/store/store.go`. Covers U1–U8. Verified by `cd accountable && go mod tidy && go test ./...`.

### search-and-dashboard-api

Implement `GET /api/search?q=` in `accountable/internal/api/search.go`: case-insensitive substring match across organizations, contacts and deals, capped at 10 per category with non-null arrays. Enrich `GET /api/dashboard` in `accountable/internal/store/store.go` and `accountable/internal/api/handlers.go` with expected revenue, won this month, stage totals and overdue/upcoming follow-ups. Covers K1–K3 and H1–H3. Verified by `cd accountable && go test ./...`.

### week1-ui

Update `accountable/web/index.html`, `accountable/web/app.js` and `accountable/web/style.css` with the sign-in view, user initials menu, light/dark theme toggle, top-bar global search, attribution display and enriched dashboard and pipeline. Verified by `cd accountable && go test ./... && cd .. && node --check accountable/web/app.js`.

### week1-e2e-harness

This phase owns the harness test file `accountable/e2e/harness.spec.ts`. The spec asserts that `accountable/playwright.config.ts` sets `baseURL` to `http://localhost:8080` and declares a `webServer` entry that runs `cd accountable && go run ./cmd/server`, so the harness is proven by a real Playwright test rather than a manifest check alone. Create `accountable/package.json` and `accountable/playwright.config.ts` with the Playwright dependency. Verified by `cd accountable && npm install --ignore-scripts --no-audit --no-fund && npx playwright --version && npx playwright test e2e/harness.spec.ts --list`. Every feature spec, including `accountable/e2e/auth.spec.ts` and `accountable/e2e/search.spec.ts`, belongs to the week1-e2e phase.
### week1-e2e

Add `accountable/e2e/auth.spec.ts`, `accountable/e2e/search.spec.ts` and update the existing Playwright specs (`navigation`, `organizations`, `contacts`, `deals`, `pipeline`, `activities`, `dashboard`) to sign in and verify Week 1 requirements with real click/type actions followed by DOM or API state checks. Verified by `cd accountable && go test ./... && npx playwright test`.

## E2E / integration testing

The Playwright suite lives in `accountable/e2e/` and is configured by `accountable/playwright.config.ts` with `baseURL: 'http://localhost:8080'`. The config assumes the Go server is running from `cd accountable && go run ./cmd/server`, or starts it through a `webServer` entry that runs the same command. Each spec file maps to one row of the SPEC Playwright coverage table:

- `accountable/e2e/navigation.spec.ts`: all five nav items are visible, each switches the visible section, and the active nav item is marked.
- `accountable/e2e/organizations.spec.ts`: create, see in list, edit and delete an organization; the empty state appears after the last delete.
- `accountable/e2e/contacts.spec.ts`: the status filter (All, Lead, Qualified, Customer) shows the correct subset; create, edit and delete a contact.
- `accountable/e2e/deals.spec.ts`: create, edit and delete a deal; value is rendered as USD currency; late open deals carry a distinct highlight.
- `accountable/e2e/pipeline.spec.ts`: six stage columns are visible; a deal card appears in its stage column; a UI stage change moves the card and is confirmed by the deal list route.
- `accountable/e2e/activities.spec.ts`: log an activity against a contact or deal, see it in the timeline, see a follow-up on the Dashboard, and mark it done.
- `accountable/e2e/dashboard.spec.ts`: the Dashboard shows pipeline value, open deal count, follow-ups and recent activity, and the numbers change after a deal or activity is created.

Selectors use `getByRole`, `getByText` and `getByLabel`. Interactive assertions require a real click, submit or type action followed by a DOM or API state check. At least one test fails if a major section is absent from the DOM.

Integration coverage: `accountable/internal/api/handlers_test.go` exercises `accountable/internal/api/handlers.go` through Go `net/http/httptest` tests against an in-memory or temporary SQLite database initialised with `InitSchema`. The full verification command is `cd accountable && go test ./... && npx playwright test`.

## Integration and testing

Test strategy: three layers. Go unit and handler tests run with `cd accountable && go test ./...`. Syntax checks of the browser script run with `cd accountable && go test ./... && cd .. && node --check accountable/web/app.js`. Playwright end-to-end tests run last, against a live server, with `cd accountable && go test ./... && npx playwright test`.

Unit test structure: tests live beside the code they cover. `accountable/internal/store/store_test.go` tests `accountable/internal/store/store.go` for validation rules (name length, stage set, status set, `valueCents >= 0`, probability 0-100, activity type set) and for the stage-to-probability rule in `UpdateDeal`. Each test opens a temporary SQLite file, calls `InitSchema`, and assigns `store.DB`. `accountable/internal/api/handlers_test.go` tests `accountable/internal/api/handlers.go` with `net/http/httptest`, covering every route in the HTTP table: 201 or 200 on success, 400 on validation failure, 404 on unknown id, 204 on delete, and `{"error":"..."}` bodies. Static serving is tested for a 404 on missing files and rejection of paths containing `..`.

Runtime smoke test: start the server with `cd accountable && go run ./cmd/server`, confirm the log line `listening on :8080`, then request `GET /` and the organization list route and expect 200. The Playwright suite in `accountable/e2e/` repeats this path through the browser.


## UI requirement test ownership

This section resolves the week1-ui test-ownership gap. The week1-ui phase owns only the files in its `required_files`: `accountable/web/index.html`, `accountable/web/app.js` and `accountable/web/style.css`. It owns no Playwright spec. The browser specs under `accountable/e2e/` belong to the week1-e2e phase and must not be cited as week1-ui test files.

Gates owned by week1-ui (these are the test files and commands for week1-ui UI rows):

| Requirement | Test file (owned by week1-ui) | Gate command |
|-------------|------------------------------|--------------|
| Navigation between five sections | `accountable/web/index.html` | `grep -qi dashboard accountable/web/index.html` plus the organizations, contacts, deals and pipeline markers |
| Organizations and Contacts tables | `accountable/web/app.js` | `node --check accountable/web/app.js` |
| Deals table | `accountable/web/app.js` | `node --check accountable/web/app.js` |
| Dashboard summary numbers | `accountable/web/app.js` | `node --check accountable/web/app.js` |
| Backend contract used by the UI | Go handler tests in `accountable/internal/api/handlers_test.go` (owned by search-and-dashboard-api; week1-ui owns no test file) | `cd accountable && go test ./...` (backend gate only) |

Browser behaviour for these rows is verified in the week1-e2e phase. The owning specs are:

- `accountable/e2e/navigation.spec.ts` for the five nav items and the active state.
- `accountable/e2e/organizations.spec.ts` for organization create, edit, delete and the empty state.
- `accountable/e2e/contacts.spec.ts` for the status filter and contact CRUD.
- `accountable/e2e/deals.spec.ts` for deal CRUD and currency formatting.
- `accountable/e2e/dashboard.spec.ts` for dashboard numbers.

Those specs run with `cd accountable && go test ./... && npx playwright test` in the week1-e2e phase, after week1-ui has delivered. week1-ui acceptance is complete when its gate commands pass. week1-e2e acceptance is complete when the cross-phase browser rows pass.
