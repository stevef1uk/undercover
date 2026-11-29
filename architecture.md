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
- accountable/internal/api/search_test.go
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
| accountable/internal/api/handlers_test.go | Auth-route and auth-guard handler tests (owned by auth-and-attribution); search and dashboard handler tests live in accountable/internal/api/search_test.go, owned by search-and-dashboard-api | Store-level validation tests; search SQL |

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
- Organization, contact, deal and activity CRUD families (list, create, update, delete per resource) are defined in docs/specs/backend.md HTTP API Summary, linked from SPEC.md. List returns 200 JSON array; create returns 201 or 400; update of an item returns 200 or 400/404; delete of an item returns 204 or 404. The contact list accepts a `status` filter; the activity list accepts `contact_id` and `deal_id` filters.
- GET `/api/health` returns 200 `{"status":"ok"}` (public)
- Sign-in (POST, path listed in docs/specs/backend.md HTTP API Summary) returns 200 `{"id","email","name","initials"}` and sets cookie `accountable_session`, or 401 `{"error":"invalid email or password"}`
- Sign-out (POST, path listed in docs/specs/backend.md HTTP API Summary) returns 204 and clears the session cookie
- GET `/api/auth/me` returns 200 current teammate, or 401
- GET `/api/search?q=` returns 200 `{"organizations":[],"contacts":[],"deals":[]}` (non-null arrays, max 10 each)
- GET `/api/dashboard` returns 200 KPI object (expected revenue, won this month, stage breakdown, overdue and upcoming follow-ups)
- All other `/api/*` routes require a valid session and return 401 otherwise

CRUD route families for organizations, contacts, deals and activities are sourced from docs/specs/backend.md HTTP API Summary; literal path strings are omitted here because root SPEC.md does not list them.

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
      - accountable/internal/api/search_test.go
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
      - accountable/package.json
      - accountable/playwright.config.ts
    qa_verify_command: 'cd accountable && go test ./... && cd .. && node --check accountable/web/app.js'
    depends_on: [search-and-dashboard-api]
    file_dependencies:
      accountable/playwright.config.ts: [accountable/package.json]
  - id: week1-e2e
    title: week1-e2e
    spec_focus: week1-e2e
    required_files:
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
    qa_verify_command: 'cd accountable && go test ./... && npx playwright test'
    depends_on: [week1-ui]
    file_dependencies:
      accountable/e2e/harness.spec.ts: [accountable/playwright.config.ts]
      accountable/e2e/auth.spec.ts: [accountable/playwright.config.ts]
```

## Requirements
Requirement IDs come from SPEC.md and docs/specs/*.md (N1-N7, U1-U8, K1-K6, T1-T6, P1-P6, H1-H6, Q1-Q4). The rig has no REQUIREMENTS.md, so these area files are the sole source of IDs.

Each heading below is a delivery phase ID from the canonical `delivery_phases` block above.

### auth-and-attribution

Extend the schema in `accountable/internal/store/schema.go` with `users`, `sessions` and idempotent `created_by`/`updated_by` columns. Implement salted password hashing, opaque session cookies and `UserFromContext` in `accountable/internal/auth/auth.go`. Implement the auth route family (sign-in, sign-out, current teammate; paths in docs/specs/backend.md HTTP API Summary), the auth guard and `/api/health` in `accountable/internal/api/handlers.go`. Seed four demo teammates in `accountable/cmd/server/main.go` when `users` is empty. Set stage probabilities to 5/20/40/70/100/0 in `accountable/internal/store/store.go`. Covers U1–U8. Verified by `cd accountable && go mod tidy && go test ./...`.

### search-and-dashboard-api

Implement `GET /api/search?q=` in `accountable/internal/api/search.go`: case-insensitive substring match across organizations, contacts and deals, capped at 10 per category with non-null arrays. Enrich `GET /api/dashboard` in `accountable/internal/store/store.go` and `accountable/internal/api/handlers.go` with expected revenue, won this month, stage totals and overdue/upcoming follow-ups. Handler tests live in `accountable/internal/api/search_test.go`. Covers K1–K3 and H1–H3. Verified by `cd accountable && go test ./...`.

### week1-ui
Test-carrying status: setup-only, NOT test-carrying. week1-ui is excluded from the test-carrying phase list in TEST_PLAN, owns no test files and assigns no test IDs. Its browser behaviour is verified by week1-e2e.

Setup-only phase, NOT test-carrying: week1-ui owns zero test files (test ownership: none). Its delivery_phases entry declares no spec, unit-test or harness file, so TEST_PLAN must give week1-ui no test-carrying section and no test IDs. The ui-level browser tests for its pages (sign-in, theme toggle, initials menu, navigation, global search) are owned by week1-e2e, which is the designated UI test owner for this phase. week1-ui is not test-carrying: its required_files (`accountable/web/index.html`, `accountable/web/app.js`, `accountable/web/style.css`, `accountable/package.json`, `accountable/playwright.config.ts`) contain no test, spec or unit-test file, and it owns no Playwright spec and no `accountable/web/app.test.js`. Update `accountable/web/index.html`, `accountable/web/app.js` and `accountable/web/style.css` with the sign-in view, user initials menu, light/dark theme toggle, top-bar global search, attribution display, and enriched dashboard and pipeline. This phase also creates `accountable/package.json` (Playwright dependency manifest) and `accountable/playwright.config.ts` (`baseURL` `http://localhost:8080`, and a `webServer` entry running `cd accountable && go run ./cmd/server`). Verified by `cd accountable && go test ./... && cd .. && node --check accountable/web/app.js`. The `go test` step only re-runs the existing Go packages as a regression gate; it creates no test file. The test plan assigns zero unit or spec files to week1-ui. All browser behaviour for this phase (sign-in, theme toggle, initials menu, navigation, global search) is exercised by week1-e2e specs, and `accountable/e2e/harness.spec.ts` (owned by week1-e2e) asserts the served page returns 200 for `GET /`.

### week1-e2e

This is the test-carrying phase (test ownership: all ten Playwright specs). It owns the ten Playwright spec files under `accountable/e2e/`. It adds `accountable/e2e/harness.spec.ts`, a real Playwright test that asserts the baseURL and webServer configuration from the week1-ui config, plus `accountable/e2e/auth.spec.ts` and `accountable/e2e/search.spec.ts`. It updates the existing specs (`navigation`, `organizations`, `contacts`, `deals`, `pipeline`, `activities`, `dashboard`) to sign in and verify Week 1 requirements with real click/type actions followed by DOM or API state checks. Dependencies come from `accountable/package.json` (delivered in week1-ui). Verified by `cd accountable && go test ./... && npx playwright test`.

Per-spec ownership for week1-e2e (every file in its required_files has a row):
- `accountable/e2e/harness.spec.ts`: asserts baseURL `http://localhost:8080` and the webServer entry `cd accountable && go run ./cmd/server` from `accountable/playwright.config.ts`, and that `GET /` returns 200 in the browser.
- `accountable/e2e/auth.spec.ts`: sign-in form, invalid password error, valid sign-in with `alex@accountable.local` / `password123`, initials menu, theme toggle persistence, sign-out (N1–N5, U1–U3).
- `accountable/e2e/search.spec.ts`: top-bar search finds a created organization, contact and deal; clicking a result navigates (K4–K6).
- `accountable/e2e/navigation.spec.ts`: five nav items visible, each switches section, active item marked.
- `accountable/e2e/organizations.spec.ts`: create, list, edit and delete an organization; empty state after last delete (T1, T5).
- `accountable/e2e/contacts.spec.ts`: status filter All/Lead/Qualified/Customer; create, edit and delete a contact (T1, T3, T5).
- `accountable/e2e/deals.spec.ts`: create, edit and delete a deal; USD currency rendering; late open deals highlighted (T4).
- `accountable/e2e/pipeline.spec.ts`: six stage columns; card appears in its stage column; UI stage change moves the card and is confirmed by the deal list route (P1–P6).
- `accountable/e2e/activities.spec.ts`: log an activity against a contact or deal, see it in the timeline, see the follow-up on the Dashboard, mark it done (T6).
- `accountable/e2e/dashboard.spec.ts`: KPIs, follow-ups and recent activity shown; numbers change after a deal or activity is created (H4–H6).
Each spec uses real click, submit or type actions followed by a DOM or API state check, and zero console or page errors (Q2).

## E2E / integration testing

Tooling note: `npx playwright test` is the SPEC-mandated E2E command (SPEC.md Q4; docs/TECH_STACK.md; docs/specs/testing.md). The week1-e2e verify command therefore remains `cd accountable && go test ./... && npx playwright test`. The rig polecat scope guard must permit the Node/Playwright toolchain (npx, @playwright/test, accountable/package.json) for week1-ui and week1-e2e; this is a rig-policy decision for the mayor/orchestrator and does not change the architecture.

The Playwright suite lives in `accountable/e2e/` and is configured by `accountable/playwright.config.ts` with `baseURL: 'http://localhost:8080'`. The config assumes the Go server is running from `cd accountable && go run ./cmd/server`, or starts it through a `webServer` entry that runs the same command. Each spec file maps to one row of the SPEC Playwright coverage table:

- `accountable/e2e/navigation.spec.ts`: all five nav items are visible, each switches the visible section, and the active nav item is marked.
- `accountable/e2e/organizations.spec.ts`: create, see in list, edit and delete an organization; the empty state appears after the last delete.
- `accountable/e2e/contacts.spec.ts`: the status filter (All, Lead, Qualified, Customer) shows the correct subset; create, edit and delete a contact.
- `accountable/e2e/deals.spec.ts`: create, edit and delete a deal; value is rendered as USD currency; late open deals carry a distinct highlight.
- `accountable/e2e/pipeline.spec.ts`: six stage columns are visible; a deal card appears in its stage column; a UI stage change moves the card and is confirmed by the deal list route.
- `accountable/e2e/activities.spec.ts`: log an activity against a contact or deal, see it in the timeline, see a follow-up on the Dashboard, and mark it done.
- `accountable/e2e/dashboard.spec.ts`: the Dashboard shows pipeline value, open deal count, follow-ups and recent activity, and the numbers change after a deal or activity is created.

Selectors use `getByRole`, `getByText` and `getByLabel`. Interactive assertions require a real click, submit or type action followed by a DOM or API state check. At least one test fails if a major section is absent from the DOM.

Sign-in contract: accountable/e2e/auth.spec.ts signs in through the real UI sign-in form (fill email and password, submit, then assert the initials menu). Other regression specs may use the sign-in helper request (path in docs/specs/backend.md) to obtain the session cookie. This reconciles the backend.md wording that allows either path.
Integration coverage: `accountable/internal/api/handlers_test.go` exercises `accountable/internal/api/handlers.go` through Go `net/http/httptest` tests against an in-memory or temporary SQLite database initialised with `InitSchema`. The full verification command is `cd accountable && go test ./... && npx playwright test`.

## Integration and testing

Test strategy: three layers. Go unit and handler tests run with `cd accountable && go test ./...`. Syntax checks of the browser script run with `cd accountable && go test ./... && cd .. && node --check accountable/web/app.js`. Playwright end-to-end tests run last, against a live server, with `cd accountable && go test ./... && npx playwright test`.

Unit test structure: tests live beside the code they cover. `accountable/internal/store/store_test.go` tests `accountable/internal/store/store.go` for validation rules (name length, stage set, status set, `valueCents >= 0`, probability 0-100, activity type set) and for the stage-to-probability rule in `UpdateDeal`. Each test opens a temporary SQLite file, calls `InitSchema`, and assigns `store.DB`. `accountable/internal/api/handlers_test.go` tests `accountable/internal/api/handlers.go` with `net/http/httptest`, covering every route in the HTTP table: 201 or 200 on success, 400 on validation failure, 404 on unknown id, 204 on delete, and `{"error":"..."}` bodies. Static serving is tested for a 404 on missing files and rejection of paths containing `..`.
Frontend unit tests: none. Frontend UI behaviour is tested only in week1-e2e, which owns the Playwright specs that drive the week1-ui pages. accountable/web/app.js has no helper-level unit test file, because week1-ui declares no test file and the planned app.js helper test is removed from scope. Its correctness is checked by node --check accountable/web/app.js in week1-ui and by the Playwright specs in week1-e2e.

Runtime smoke test: start the server with `cd accountable && go run ./cmd/server`, confirm the log line `listening on :8080`, then request `GET /` and the organization list route and expect 200. The Playwright suite in `accountable/e2e/` repeats this path through the browser.


