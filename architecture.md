# Architecture for crm

## Overview

Accountable is a single-user sales CRM. The backend is Go 1.22 (module `accountable`) using SQLite through `github.com/mattn/go-sqlite3`. The frontend is a plain JavaScript single-page app served by the same process. The design follows SPEC.md literally: package-level store functions with a package variable `DB`, a flat `http.DefaultServeMux` route table, and a Playwright suite that drives a live server on port 8080.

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
- Out of scope: sign-in, multi-user, dark mode, mobile layout, charts, import/export, tags, custom fields.

Runtime launch command (verbatim from SPEC):

    cd accountable && go run ./cmd/server

## Planned file layout

- accountable/go.mod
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

Stage probability rule, owned by `UpdateDeal`: New 10, Qualified 25, Proposal 50, Negotiation 75, Won 100, Lost 0. When the stage changes, the supplied probability is ignored and the stage default is stored. When the stage is unchanged, the supplied probability is stored.

## HTTP + entrypoint integration

Routes on `http.DefaultServeMux` (verbatim from SPEC):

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

Wiring order in main: open `accountable.db`, call `InitSchema(db)`, set `store.DB = db`, register routes, then call `http.ListenAndServe(":8080", nil)` and log `listening on :8080`.

## Delivery phases

```yaml
delivery_phases:
  - id: foundation
    title: foundation
    spec_focus: foundation
    required_files:
      - accountable/go.mod
      - accountable/internal/store/schema.go
      - accountable/internal/store/store.go
      - accountable/internal/store/store_test.go
      - accountable/internal/api/handlers_test.go
      - accountable/internal/api/handlers.go
      - accountable/cmd/server/main.go
    qa_verify_command: 'cd accountable && go mod tidy && go test ./...'
    depends_on: []
    file_dependencies:
      accountable/internal/store/store.go: [accountable/internal/store/schema.go]
      accountable/internal/api/handlers.go: [accountable/internal/store/store.go]
      accountable/cmd/server/main.go: [accountable/internal/api/handlers.go, accountable/internal/store/store.go]
      accountable/internal/store/store_test.go: [accountable/internal/store/store.go, accountable/internal/store/schema.go]
      accountable/internal/api/handlers_test.go: [accountable/internal/api/handlers.go, accountable/internal/store/store.go]
  - id: full-api
    title: full-api
    spec_focus: full-api
    required_files:
      - accountable/internal/api/handlers.go
      - accountable/internal/api/handlers_test.go
      - accountable/internal/store/store.go
    qa_verify_command: 'cd accountable && go test ./...'
    depends_on: [foundation]
    file_dependencies:
      accountable/internal/api/handlers_test.go: [accountable/internal/api/handlers.go]
  - id: core-ui
    title: core-ui
    spec_focus: core-ui
    required_files:
      - accountable/web/index.html
      - accountable/web/app.js
      - accountable/web/style.css
    qa_verify_command: 'cd accountable && go test ./... && cd .. && node --check accountable/web/app.js && grep -qi dashboard accountable/web/index.html && grep -qi organizations accountable/web/index.html && grep -qi contacts accountable/web/index.html && grep -qi deals accountable/web/index.html && grep -qi pipeline accountable/web/index.html'
    depends_on: [full-api]
  - id: pipeline-activities
    title: pipeline-activities
    spec_focus: pipeline-activities
    required_files:
      - accountable/web/index.html
      - accountable/web/app.js
      - accountable/web/style.css
    qa_verify_command: 'cd accountable && go test ./... && cd .. && node --check accountable/web/app.js'
    depends_on: [core-ui]
  - id: hardening-e2e
    title: hardening-e2e
    spec_focus: hardening-e2e
    required_files:
      - accountable/package.json
      - accountable/playwright.config.ts
      - accountable/e2e/navigation.spec.ts
      - accountable/e2e/organizations.spec.ts
      - accountable/e2e/contacts.spec.ts
      - accountable/e2e/deals.spec.ts
      - accountable/e2e/pipeline.spec.ts
      - accountable/e2e/activities.spec.ts
      - accountable/e2e/dashboard.spec.ts
    qa_verify_command: 'cd accountable && go test ./... && npx playwright test'
    depends_on: [pipeline-activities]
    file_dependencies:
      accountable/playwright.config.ts: [accountable/package.json]
      accountable/e2e/navigation.spec.ts: [accountable/playwright.config.ts]

## Requirements

Each heading below is a delivery phase ID from the canonical `delivery_phases` block above. Requirement text mirrors the SPEC phase definitions.

### foundation

Module `accountable/go.mod`, schema `accountable/internal/store/schema.go`, package-level store functions in `accountable/internal/store/store.go`, the Organizations and Contacts HTTP API (list, create, update, delete, including `PUT /api/organizations/{id}` and `PUT /api/contacts/{id}`) in `accountable/internal/api/handlers.go`, and the server in `accountable/cmd/server/main.go` serving `/` and `/static/{file}`. Verified by `cd accountable && go mod tidy && go test ./...`.

Route tests for this phase live in `accountable/internal/api/handlers_test.go`. They cover the Organizations and Contacts list, create, update and delete routes, their status codes and `error` JSON bodies, and static serving of `/static/{file}` with 404 for missing files and rejection of paths containing `..`. The full-api phase extends the same shared file with Deals and Activities tests. The file is not duplicated.

### full-api

Complete CRUD for Deals and Activities in `accountable/internal/api/handlers.go`. Stage changes update probability per the `UpdateDeal` rule. All API endpoints return the status codes and JSON bodies in the HTTP table. Verified by `cd accountable && go test ./...`.

### core-ui

Core single-page app in `accountable/web/index.html`, `accountable/web/app.js` and `accountable/web/style.css`: navigation between the five sections, Organizations and Contacts tables with list, create, edit and delete, the Deals table, and Dashboard summary numbers. Verified by `cd accountable && go test ./... && cd .. && node --check accountable/web/app.js`, plus a grep contract confirming that `accountable/web/index.html` contains the dashboard, organizations, contacts, deals and pipeline section markers. Browser behaviour for this phase is verified by the hardening-e2e Playwright suite; core-ui requirements are mapped to explicit gates and browser owners in the "UI requirement test ownership" section.

### pipeline-activities

Pipeline board with six stage columns and drag-and-drop stage changes via `PUT /api/deals/{id}`, deal creation from a pipeline column, activity logging, follow-up display on the Dashboard, and visual highlighting of late open deals in `accountable/web/index.html`, `accountable/web/app.js` and `accountable/web/style.css`. Verified by `cd accountable && go test ./... && cd .. && node --check accountable/web/app.js`.

### hardening-e2e

Full Playwright suite in `accountable/package.json`, `accountable/playwright.config.ts` and `accountable/e2e/*.spec.ts` (navigation, organizations, contacts, deals, pipeline, activities, dashboard), plus empty states, error handling and polish. Verified by `cd accountable && go test ./... && npx playwright test`.

## E2E / integration testing

The Playwright suite lives in `accountable/e2e/` and is configured by `accountable/playwright.config.ts` with `baseURL: 'http://localhost:8080'`. The config assumes the Go server is running from `cd accountable && go run ./cmd/server`, or starts it through a `webServer` entry that runs the same command. Each spec file maps to one row of the SPEC Playwright coverage table:

- `accountable/e2e/navigation.spec.ts`: all five nav items are visible, each switches the visible section, and the active nav item is marked.
- `accountable/e2e/organizations.spec.ts`: create, see in list, edit and delete an organization; the empty state appears after the last delete.
- `accountable/e2e/contacts.spec.ts`: the status filter (All, Lead, Qualified, Customer) shows the correct subset; create, edit and delete a contact.
- `accountable/e2e/deals.spec.ts`: create, edit and delete a deal; value is rendered as USD currency; late open deals carry a distinct highlight.
- `accountable/e2e/pipeline.spec.ts`: six stage columns are visible; a deal card appears in its stage column; a UI stage change moves the card and is confirmed by `GET /api/deals`.
- `accountable/e2e/activities.spec.ts`: log an activity against a contact or deal, see it in the timeline, see a follow-up on the Dashboard, and mark it done.
- `accountable/e2e/dashboard.spec.ts`: the Dashboard shows pipeline value, open deal count, follow-ups and recent activity, and the numbers change after a deal or activity is created.

Selectors use `getByRole`, `getByText` and `getByLabel`. Interactive assertions require a real click, submit or type action followed by a DOM or API state check. At least one test fails if a major section is absent from the DOM.

Integration coverage: `accountable/internal/api/handlers_test.go` exercises `accountable/internal/api/handlers.go` through Go `net/http/httptest` tests against an in-memory or temporary SQLite database initialised with `InitSchema`. The full verification command is `cd accountable && go test ./... && npx playwright test`.

## Integration and testing

Test strategy: three layers. Go unit and handler tests run with `cd accountable && go test ./...`. Syntax checks of the browser script run with `cd accountable && go test ./... && cd .. && node --check accountable/web/app.js`. Playwright end-to-end tests run last, against a live server, with `cd accountable && go test ./... && npx playwright test`.

Unit test structure: tests live beside the code they cover. `accountable/internal/store/store_test.go` tests `accountable/internal/store/store.go` for validation rules (name length, stage set, status set, `valueCents >= 0`, probability 0-100, activity type set) and for the stage-to-probability rule in `UpdateDeal`. Each test opens a temporary SQLite file, calls `InitSchema`, and assigns `store.DB`. `accountable/internal/api/handlers_test.go` tests `accountable/internal/api/handlers.go` with `net/http/httptest`, covering every route in the HTTP table: 201 or 200 on success, 400 on validation failure, 404 on unknown id, 204 on delete, and `{"error":"..."}` bodies. Static serving is tested for a 404 on missing files and rejection of paths containing `..`.

Runtime smoke test: start the server with `cd accountable && go run ./cmd/server`, confirm the log line `listening on :8080`, then request `GET /` and `GET /api/organizations` and expect 200. The Playwright suite in `accountable/e2e/` repeats this path through the browser.


## UI requirement test ownership

This section resolves the core-ui test-ownership gap. The core-ui phase owns only the files in its `required_files`: `accountable/web/index.html`, `accountable/web/app.js` and `accountable/web/style.css`. It owns no Playwright spec. The browser specs under `accountable/e2e/` belong to the hardening-e2e phase and must not be cited as core-ui test files.

Gates owned by core-ui (these are the test files and commands for core-ui UI rows):

| Requirement | Test file (owned by core-ui) | Gate command |
|-------------|------------------------------|--------------|
| Navigation between five sections | `accountable/web/index.html` | `grep -qi dashboard accountable/web/index.html` plus the organizations, contacts, deals and pipeline markers |
| Organizations and Contacts tables | `accountable/web/app.js` | `node --check accountable/web/app.js` |
| Deals table | `accountable/web/app.js` | `node --check accountable/web/app.js` |
| Dashboard summary numbers | `accountable/web/app.js` | `node --check accountable/web/app.js` |
| Backend contract used by the UI | Go handler tests in `accountable/internal/api/handlers_test.go` (owned by full-api; core-ui owns no test file) | `cd accountable && go test ./...` (backend gate only) |

Browser behaviour for these rows is verified in the hardening-e2e phase. The owning specs are:

- `accountable/e2e/navigation.spec.ts` for the five nav items and the active state.
- `accountable/e2e/organizations.spec.ts` for organization create, edit, delete and the empty state.
- `accountable/e2e/contacts.spec.ts` for the status filter and contact CRUD.
- `accountable/e2e/deals.spec.ts` for deal CRUD and currency formatting.
- `accountable/e2e/dashboard.spec.ts` for dashboard numbers.

Those specs run with `cd accountable && go test ./... && npx playwright test` in the hardening-e2e phase, after core-ui has delivered. Core-ui acceptance is complete when its gate commands pass. Hardening-e2e acceptance is complete when the cross-phase browser rows pass.
