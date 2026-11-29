# Implementation plan

Active phase: week1-e2e. Phase verification: `cd accountable && go test ./... && npx playwright test`.
Scope: the ten Playwright spec files under `accountable/e2e/` only. No Go, web or config files change in this phase.

## Route references

Canonical routes come from SPEC.md: `/`, `/api/health`, `/api/auth/me`, `/api/search?q=`, `/api/dashboard`. Organization, contact, deal and activity CRUD routes are taken from the HTTP API Summary in docs/specs/backend.md. Specs must use the exact paths from that table.

## Rework focus (QA failure on phase verify)

The last phase verify run exited 1 with 14 failing specs:

1. Unauthenticated writes: CRUD create calls returned 401 `not signed in`. Every spec that calls a CRUD route signs in first so the session cookie is set before `page.request` is used.
2. Nav clicks before sign-in: nav items were hidden because the app shell was not shown. Each spec signs in and waits for `#app-shell` before its first nav click.
3. Empty search query: `#search-results` stayed visible. The search spec asserts the list is hidden after the input is cleared. Any remaining app.js defect belongs to week1-ui and is not patched here.
4. Activities dashboard follow-up: `#dash-upcoming` was empty. The activities spec creates a follow-up inside the upcoming window, reloads the dashboard and asserts the entry.

Do not add tests for other phases. Do not change the phase verify command.

## Bead map

### crm-mks: accountable/e2e/harness.spec.ts
- Scope: assert the Playwright config baseURL is `http://localhost:8080` and the webServer command starts the Go server.
- Architecture: E2E harness configuration.
- Interfaces: none exported.
- Depends on: accountable/playwright.config.ts.
- Consumed by: none.
- Acceptance: config baseURL equals `http://localhost:8080`; webServer url equals `http://localhost:8080`.
- Verify: `cd accountable && npx playwright test e2e/harness.spec.ts`

### crm-bjw: accountable/e2e/auth.spec.ts
- Scope: invalid password error, valid sign-in with `alex@accountable.local` / `password123`, sign-out returns to login.
- Architecture: sign-in and sign-out routes in backend.md.
- Interfaces: none exported.
- Depends on: ids `#login-view`, `#app-shell`, `#login-error`, `#user-menu-button`, `#signout-button`.
- Consumed by: navigation, organizations, contacts, deals, pipeline, search, activities and dashboard specs (sign-in pattern).
- Acceptance: a click on `#login-submit` followed by a visible `#app-shell`; sign-out returns to `#login-view`.
- Verify: `cd accountable && npx playwright test e2e/auth.spec.ts`

### crm-edf: accountable/e2e/search.spec.ts
- Scope: top-bar search finds a created organization, contact and deal; an empty query shows no results.
- Architecture: `GET /api/search?q=`.
- Interfaces: none exported.
- Depends on: accountable/e2e/auth.spec.ts sign-in pattern; ids `#global-search`, `#search-results`.
- Consumed by: none.
- Acceptance: sign in first; an empty query leaves zero `#search-results li`; `#search-results` is hidden after the input is cleared.
- Verify: `cd accountable && npx playwright test e2e/search.spec.ts`

### crm-684: accountable/e2e/navigation.spec.ts
- Scope: nav items switch the visible section and mark the active item.
- Architecture: navigation requirements in the E2E section.
- Interfaces: none exported.
- Depends on: accountable/e2e/auth.spec.ts sign-in pattern; `#nav-*` and `#section-*` ids.
- Consumed by: none.
- Acceptance: sign in first, then click each nav item and assert the matching `#section-*` has class `active`.
- Verify: `cd accountable && npx playwright test e2e/navigation.spec.ts`

### crm-3ce: accountable/e2e/organizations.spec.ts
- Scope: create, list, edit and delete an organization; empty state after the last delete.
- Architecture: organization CRUD family in backend.md.
- Interfaces: none exported.
- Depends on: accountable/e2e/auth.spec.ts sign-in pattern.
- Consumed by: accountable/e2e/search.spec.ts (organization result).
- Acceptance: sign in before the create call; the created row appears in the organizations table.
- Verify: `cd accountable && npx playwright test e2e/organizations.spec.ts`

### crm-ce2: accountable/e2e/contacts.spec.ts
- Scope: create a contact and find it through the contacts filter.
- Architecture: contact CRUD family in backend.md.
- Interfaces: none exported.
- Depends on: accountable/e2e/auth.spec.ts sign-in pattern; ids `#contact-filter`, `#contact-table-body`.
- Consumed by: accountable/e2e/search.spec.ts (contact result).
- Acceptance: sign in before the create call; the contact name is found after applying the filter.
- Verify: `cd accountable && npx playwright test e2e/contacts.spec.ts`

### crm-yi8: accountable/e2e/deals.spec.ts
- Scope: create, edit and delete a deal; USD currency rendering; late open deals highlighted.
- Architecture: deal CRUD family in backend.md.
- Interfaces: none exported.
- Depends on: accountable/e2e/auth.spec.ts sign-in pattern.
- Consumed by: accountable/e2e/pipeline.spec.ts, accountable/e2e/search.spec.ts (deal result).
- Acceptance: sign in before each create call; created and edited deals appear in the deals table.
- Verify: `cd accountable && npx playwright test e2e/deals.spec.ts`

### crm-u4r: accountable/e2e/pipeline.spec.ts
- Scope: pipeline board shows six stage columns; a stage change moves the card and is confirmed by GET `/api/deals`.
- Architecture: pipeline section and deal CRUD family in backend.md.
- Interfaces: none exported.
- Depends on: accountable/e2e/auth.spec.ts and accountable/e2e/deals.spec.ts patterns.
- Consumed by: none.
- Acceptance: sign in before the POST `/api/deals` call; nav click to `#nav-pipeline` happens after sign-in.
- Verify: `cd accountable && npx playwright test e2e/pipeline.spec.ts`

### crm-48q: accountable/e2e/activities.spec.ts
- Scope: a follow-up activity within the upcoming window appears in `#dash-upcoming` and can be marked done.
- Architecture: activity CRUD family in backend.md; dashboard upcoming follow-ups.
- Interfaces: none exported.
- Depends on: accountable/e2e/auth.spec.ts sign-in pattern; `#dash-upcoming`.
- Consumed by: accountable/e2e/dashboard.spec.ts.
- Acceptance: sign in first; the created follow-up is listed in `#dash-upcoming` after reload.
- Verify: `cd accountable && npx playwright test e2e/activities.spec.ts`

### crm-vnm: accountable/e2e/dashboard.spec.ts
- Scope: dashboard KPIs render with content; currency KPIs are formatted as USD.
- Architecture: dashboard KPI section and `GET /api/dashboard`.
- Interfaces: none exported.
- Depends on: accountable/e2e/auth.spec.ts sign-in pattern; ids `#dash-expected-revenue`, `#dash-won-month`, `#dash-open-value`, `#dash-open-count`, `#dash-stage-totals`.
- Consumed by: none.
- Acceptance: sign in first; KPI ids are visible and non-empty; currency KPIs match `^$[\d,]+\.\d{2}$`.
- Verify: `cd accountable && npx playwright test e2e/dashboard.spec.ts`

Covers the ten required_files paths only. Later phases add their own beads.
