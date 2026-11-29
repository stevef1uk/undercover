# Implementation plan

Active phase: week1-e2e. Phase verification: `cd accountable && go test ./... && npx playwright test`.
Scope: the ten Playwright spec files under `accountable/e2e/` only. No Go, web or config files change in this phase.

## Route references

Canonical routes come from SPEC.md: `/`, `/api/health`, `/api/auth/me`, `/api/search?q=`, `/api/dashboard`. Organization, contact, deal and activity CRUD routes are referenced only by their family name in docs/specs/backend.md (HTTP API Summary). Specs must take the exact path from that table, not from memory.

## Rework focus (QA failure on crm-vnm verify run)

The last phase verify run exited 1 with 14 failing specs:

1. Unauthenticated writes: CRUD create calls returned 401 `not signed in`. Every spec that calls a CRUD create route must sign in first so the session cookie is set before `page.request` is used.
2. Nav clicks before sign-in: nav items were hidden because the app shell was not shown. Each spec signs in and waits for the app shell before its first nav click.
3. Empty search query: `#search-results` stayed visible. The search spec asserts the list is hidden after the input is cleared. A remaining app.js defect is recorded for week1-ui, not patched here.
4. Activities dashboard follow-up: `#dash-upcoming` was empty. The activities spec creates a follow-up inside the upcoming window, reloads the dashboard and asserts the entry.

Do not add tests for other phases. Do not change the phase verify command.

## Bead map

### crm-mks: accountable/e2e/harness.spec.ts
- Scope: assert the Playwright config baseURL is `http://localhost:8080` and the webServer command is `cd accountable && go run ./cmd/server`.
- Architecture: E2E / integration testing; config delivered in week1-ui.
- Interfaces: none exported; imports the default config from `accountable/playwright.config.ts`.
- Depends on: accountable/playwright.config.ts (week1-ui).
- Consumed by: none.
- Acceptance: GET `/` returns 200 in the browser; config values match the architecture.
- Verify: `cd accountable && npx playwright test e2e/harness.spec.ts`

### crm-bjw: accountable/e2e/auth.spec.ts
- Scope: sign-in form, invalid password error, valid sign-in with `alex@accountable.local` / `password123`, initials menu, theme toggle persistence, sign-out.
- Architecture: N1–N5, U1–U3; sign-in and sign-out routes in backend.md.
- Interfaces: none exported.
- Depends on: accountable/playwright.config.ts (week1-ui); ids `#login-view`, `#app-shell`, `#login-error`, `#user-menu-button`, `#signout-button`.
- Consumed by: all other week1-e2e specs (sign-in pattern).
- Acceptance: a real click on `#login-submit` followed by a visible `#app-shell`; sign-out returns to `#login-view`.
- Verify: `cd accountable && npx playwright test e2e/auth.spec.ts`

### crm-edf: accountable/e2e/search.spec.ts
- Scope: top-bar search finds a created organization, contact and deal; clicking a result navigates; an empty query shows no results.
- Architecture: K4–K6; `GET /api/search?q=`.
- Interfaces: none exported.
- Depends on: accountable/e2e/auth.spec.ts sign-in pattern; ids `#global-search`, `#search-results`.
- Consumed by: none.
- Acceptance: an empty query leaves zero `#search-results li`; `#search-results` is hidden after the input is cleared.
- Verify: `cd accountable && npx playwright test e2e/search.spec.ts`

### crm-684: accountable/e2e/navigation.spec.ts
- Scope: five nav items visible; each switches the visible section; the active item is marked.
- Architecture: navigation requirements in the E2E section.
- Interfaces: none exported.
- Depends on: accountable/e2e/auth.spec.ts sign-in pattern; `#nav-*` and `#section-*` ids.
- Consumed by: none.
- Acceptance: sign in first, then click each nav item and assert the matching `#section-*` has class `active`.
- Verify: `cd accountable && npx playwright test e2e/navigation.spec.ts`

### crm-3ce: accountable/e2e/organizations.spec.ts
- Scope: create, list, edit and delete an organization; empty state after the last delete.
- Architecture: T1, T5; organization CRUD family in backend.md.
- Interfaces: none exported.
- Depends on: accountable/e2e/auth.spec.ts sign-in pattern.
- Consumed by: accountable/e2e/search.spec.ts (organization result).
- Acceptance: sign in before the organization create call; the created row appears in the organizations table.
- Verify: `cd accountable && npx playwright test e2e/organizations.spec.ts`

### crm-ce2: accountable/e2e/contacts.spec.ts
- Scope: status filter All/Lead/Qualified/Customer; create, edit and delete a contact.
- Architecture: T1, T3, T5; contact CRUD family in backend.md.
- Interfaces: none exported.
- Depends on: accountable/e2e/auth.spec.ts sign-in pattern; ids `#contact-filter`, `#contact-table-body`.
- Consumed by: accountable/e2e/search.spec.ts (contact result).
- Acceptance: sign in before the contact create call; the contact name is found after applying the filter.
- Verify: `cd accountable && npx playwright test e2e/contacts.spec.ts`

### crm-yi8: accountable/e2e/deals.spec.ts
- Scope: create, edit and delete a deal; USD currency rendering; late open deals highlighted.
- Architecture: T4; deal CRUD family in backend.md.
- Interfaces: none exported.
- Depends on: accountable/e2e/auth.spec.ts sign-in pattern; accountable/e2e/organizations.spec.ts.
- Consumed by: accountable/e2e/pipeline.spec.ts, accountable/e2e/activities.spec.ts, accountable/e2e/dashboard.spec.ts.
- Acceptance: sign in before the deal create call (must return 201); the Deals nav click happens only after the app shell is visible.
- Verify: `cd accountable && npx playwright test e2e/deals.spec.ts`

### crm-u4r: accountable/e2e/pipeline.spec.ts
- Scope: six stage columns; card in its stage column; a UI stage change moves the card and is confirmed by the deal list route in backend.md.
- Architecture: P1–P6.
- Interfaces: none exported.
- Depends on: accountable/e2e/deals.spec.ts deal creation pattern; ids `#nav-pipeline`, `#pipeline-board`.
- Consumed by: none.
- Acceptance: sign in before any nav click or API call; six stage columns after sign-in.
- Verify: `cd accountable && npx playwright test e2e/pipeline.spec.ts`

### crm-48q: accountable/e2e/activities.spec.ts
- Scope: log an activity against a contact or deal; see it in the timeline; see the follow-up on the Dashboard; mark it done.
- Architecture: T6; dashboard follow-ups per H4–H6; activity CRUD family in backend.md.
- Interfaces: none exported.
- Depends on: accountable/e2e/contacts.spec.ts; accountable/e2e/auth.spec.ts sign-in pattern; `#dash-upcoming`.
- Consumed by: accountable/e2e/dashboard.spec.ts.
- Acceptance: the follow-up is created with a due date inside the upcoming window; after reloading the dashboard, `#dash-upcoming` contains the activity description.
- Verify: `cd accountable && npx playwright test e2e/activities.spec.ts`

### crm-vnm: accountable/e2e/dashboard.spec.ts
- Scope: KPI numbers, follow-ups and recent activity shown; numbers change after a deal or activity is created.
- Architecture: H4–H6; `GET /api/dashboard`.
- Interfaces: none exported.
- Depends on: accountable/e2e/activities.spec.ts; accountable/e2e/auth.spec.ts sign-in pattern.
- Consumed by: none.
- Acceptance: the existing two tests stay green; each KPI id has non-empty, currency-formatted text.
- Verify: `cd accountable && npx playwright test e2e/dashboard.spec.ts`

## Shared sign-in contract

Every spec except auth.spec.ts and harness.spec.ts signs in through the form before its first nav click or API call:
- fill `#login-email` with `alex@accountable.local`
- fill `#login-password` with `password123`
- click `#login-submit`
- wait for `#app-shell` to be visible

Specs do not hard-code session cookies.

## Ordering

harness, auth, then organizations and contacts, then deals, pipeline, activities, dashboard. Search and navigation depend only on auth.

## Future considerations

- Possible app.js defect: search empty-query visibility. Record for week1-ui if search still fails after the spec change.
