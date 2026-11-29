# Implementation plan

Active phase: week1-e2e. Test-carrying phase. Verification: `cd accountable && go test ./... && npx playwright test`.

Scope for this phase is the ten Playwright spec files under `accountable/e2e/`. No production source, no Dockerfile, no docker-compose file. Playwright runs against a live server on http://localhost:8080 started by `cd accountable && go run ./cmd/server` (config from accountable/playwright.config.ts, delivered in week1-ui).

Route discipline: specs use only the canonical SPEC routes (GET /api/health, POST sign-in and sign-out paths and GET /api/auth/me as listed in docs/specs/backend.md, GET /api/search?q=, GET /api/dashboard). Deal, organization, contact and activity CRUD goes through the resource routes in docs/specs/backend.md HTTP API Summary. Specs must not invent route strings.

Queue order: unresolved beads first (deals, pipeline, organizations, navigation, search, activities, dashboard), then the already-closed green beads (harness, auth, contacts). The phase gate cannot go green until the open specs pass, so the open beads are listed first.

## Bead map

### crm-yi8: accountable/e2e/deals.spec.ts
- Scope: create, edit and delete a deal; value rendered as USD currency; late open deals carry a distinct highlight.
- Architecture: week1-e2e per-spec ownership; E2E section deals row (T4).
- Interfaces: none (spec file exports nothing).
- Depends on: accountable/playwright.config.ts (week1-ui); accountable/package.json (week1-ui).
- Consumed by: <none>.
- Acceptance: sign in through the UI form with alex@accountable.local / password123; create a deal through the form and see it in the deals table; value cell is formatted as currency; a late open deal row has the highlight class; edit a deal through the deal resource route from backend.md and confirm the table reflects the new stage; delete a deal and confirm the row is gone; zero console or page errors.
- Verify: cd accountable && npx playwright test e2e/deals.spec.ts

### crm-u4r: accountable/e2e/pipeline.spec.ts
- Scope: six stage columns visible; a deal card appears in its stage column; a UI stage change moves the card and is confirmed by the deal list read.
- Architecture: week1-e2e per-spec ownership (P1-P6).
- Interfaces: none.
- Depends on: accountable/playwright.config.ts (week1-ui).
- Consumed by: <none>.
- Acceptance: navigate to pipeline via `#nav-pipeline` click; six stage columns present; create a deal with a stage through the deal resource route with an authenticated session and see its card in the matching column; move the card to another stage in the UI and confirm through the deal list read that the stage changed; zero console or page errors.
- Verify: cd accountable && npx playwright test e2e/pipeline.spec.ts

### crm-3ce: accountable/e2e/organizations.spec.ts
- Scope: create, list, edit and delete an organization; empty state after the last delete.
- Architecture: week1-e2e per-spec ownership (T1, T5).
- Interfaces: none.
- Depends on: accountable/playwright.config.ts (week1-ui).
- Consumed by: <none>.
- Acceptance: sign in through the UI form; create an organization through the form and see the row in the organizations table; edit the name and see the updated row; delete it and confirm the row is removed; after the last organization is deleted the empty state element is visible; zero console or page errors.
- Verify: cd accountable && npx playwright test e2e/organizations.spec.ts

### crm-684: accountable/e2e/navigation.spec.ts
- Scope: five nav items visible; each switches the visible section; the active nav item is marked.
- Architecture: week1-e2e per-spec ownership; E2E section navigation row.
- Interfaces: none.
- Depends on: accountable/playwright.config.ts (week1-ui).
- Consumed by: <none>.
- Acceptance: all five nav buttons (`#nav-dashboard`, `#nav-organizations`, `#nav-contacts`, `#nav-deals`, `#nav-pipeline`) are visible after sign-in; clicking each makes its section active and the nav button gets the active class; the previously active section loses the active class; zero console or page errors.
- Verify: cd accountable && npx playwright test e2e/navigation.spec.ts

### crm-edf: accountable/e2e/search.spec.ts
- Scope: top-bar search finds a created organization, contact and deal; clicking a result navigates to its section.
- Architecture: week1-e2e per-spec ownership (K4-K6); search route GET /api/search?q= from search-and-dashboard-api.
- Interfaces: none.
- Depends on: accountable/playwright.config.ts (week1-ui).
- Consumed by: <none>.
- Acceptance: type a query into `#global-search` and see results in `#search-results`; an empty query shows no results and the results list is hidden; organization, contact and deal matches each appear; clicking a result navigates to the matching section; zero console or page errors.
- Verify: cd accountable && npx playwright test e2e/search.spec.ts

### crm-48q: accountable/e2e/activities.spec.ts
- Scope: log an activity against a contact or deal, see it in the timeline, see the follow-up on the Dashboard, and mark it done.
- Architecture: week1-e2e per-spec ownership (T6).
- Interfaces: none.
- Depends on: accountable/playwright.config.ts (week1-ui).
- Consumed by: <none>.
- Acceptance: sign in; create an activity through the UI or the activity resource route against a contact or deal; the timeline shows it; a follow-up date in the past or today appears in the Dashboard follow-up list from GET /api/dashboard; mark the activity done and confirm its done state; zero console or page errors.
- Verify: cd accountable && npx playwright test e2e/activities.spec.ts

### crm-vnm: accountable/e2e/dashboard.spec.ts
- Scope: KPIs, follow-ups and recent activity shown; numbers change after a deal or activity is created.
- Architecture: week1-e2e per-spec ownership (H4-H6); dashboard fields from search-and-dashboard-api.
- Interfaces: none.
- Depends on: accountable/playwright.config.ts (week1-ui).
- Consumed by: <none>.
- Acceptance: navigating to the dashboard shows `#dash-expected-revenue`, `#dash-won-month`, `#dash-open-value` and `#dash-open-count` with non-empty content; currency KPIs match the USD pattern; `#dash-stage-totals` is attached; after creating a deal or activity the open count or open value changes; zero console or page errors.
- Verify: cd accountable && npx playwright test e2e/dashboard.spec.ts

### crm-mks: accountable/e2e/harness.spec.ts
- Scope: assert baseURL and webServer configuration from playwright.config.ts; assert GET / returns 200 in the browser.
- Architecture: week1-e2e per-spec ownership (harness row).
- Interfaces: none.
- Depends on: accountable/playwright.config.ts (week1-ui).
- Consumed by: <none>.
- Acceptance: config.use.baseURL equals http://localhost:8080; webServer command equals `go run ./cmd/server`; url equals http://localhost:8080; GET / returns 200.
- Verify: cd accountable && npx playwright test e2e/harness.spec.ts

### crm-bjw: accountable/e2e/auth.spec.ts
- Scope: sign-in form, invalid password error, valid sign-in, initials menu, theme toggle persistence, sign-out (N1-N5, U1-U3).
- Architecture: week1-e2e per-spec ownership; sign-in contract in E2E section.
- Interfaces: none.
- Depends on: accountable/playwright.config.ts (week1-ui).
- Consumed by: <none>.
- Acceptance: valid credentials show `#app-shell` and hide `#login-view`; wrong password shows `#login-error` text and keeps the login view; sign-out returns to `#login-view`; zero console or page errors.
- Verify: cd accountable && npx playwright test e2e/auth.spec.ts

### crm-ce2: accountable/e2e/contacts.spec.ts
- Scope: status filter All, Lead, Qualified, Customer; create, edit and delete a contact (T1, T3, T5).
- Architecture: week1-e2e per-spec ownership.
- Interfaces: none.
- Depends on: accountable/playwright.config.ts (week1-ui).
- Consumed by: <none>.
- Acceptance: a contact created through the contact resource route is listed and found via `#contact-filter`; zero console or page errors.
- Verify: cd accountable && npx playwright test e2e/contacts.spec.ts

## Future considerations
- Contact status-filter subsets and contact edit/delete UI flows are covered by the existing closed contacts bead scope; no new bead is created for them in this phase.
