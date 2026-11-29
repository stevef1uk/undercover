# Implementation plan: week1-e2e

Active phase: week1-e2e. Scope is the ten Playwright spec files under accountable/e2e/. Phase verify command: cd accountable && go test ./... && npx playwright test. Browser behaviour is checked against the live server on http://localhost:8080. The webServer entry in accountable/playwright.config.ts (bead crm-hx3, closed) starts the entrypoint accountable/cmd/server with the SPEC run command (cd accountable && go run ./cmd/server).

Queue order: unresolved beads first (crm-yi8 deals, in_progress; then the open specs crm-vnm, crm-u4r, crm-3ce, crm-684, crm-edf), closed beads last. Closed beads stay in the map so the file set is complete.

Routes: use only SPEC routes (/api/health, /api/auth/me, /api/search?q=, /api/dashboard) and the CRUD route families named in docs/specs/backend.md HTTP API Summary.

Policy note: the Verify lines use npx playwright test. gt-agent rejects npx in polecat scope, so the Playwright verify cannot run from the polecat session. This is an operator decision (permit npx, or verify e2e beads another way). Verify commands are kept as the phase gate and are not weakened here.

## Bead map

### crm-yi8: accountable/e2e/deals.spec.ts
- Scope: Sign in through the UI form, then create, edit and delete a deal. Assert the deal value renders as USD currency in the deals table (value_cents 80000 shows $800.00). Assert the row is gone after delete.
- Architecture: week1-e2e per-spec ownership, deals row; T4; SPEC Q2 (zero console or page errors).
- Depends on: accountable/playwright.config.ts (crm-hx3).
- Acceptance: a created deal appears with formatted currency; a deleted deal's row is removed; no uncaught console or page errors during the flow.
- Verify: cd accountable && go test ./... && npx playwright test e2e/deals.spec.ts

### crm-vnm: accountable/e2e/dashboard.spec.ts
- Scope: Sign in, then assert the dashboard KPIs, follow-ups and recent activity render. Create an open deal and assert the open pipeline KPI changes.
- Architecture: week1-e2e per-spec ownership, dashboard row; H4–H6; expected revenue is round(value_cents * probability / 100) over open stages.
- Depends on: accountable/e2e/auth.spec.ts (crm-bjw), accountable/playwright.config.ts (crm-hx3).
- Consumed by: accountable/e2e/activities.spec.ts (crm-48q).
- Acceptance: KPI values match the dashboard JSON; creating an open deal changes the open pipeline value; no console or page errors.
- Verify: cd accountable && go test ./... && npx playwright test e2e/dashboard.spec.ts

### crm-u4r: accountable/e2e/pipeline.spec.ts
- Scope: Assert six stage columns on the pipeline board. Create a deal, check its card appears in its stage column, change its stage in the UI, and confirm the move through the deal list route in backend.md (status 200).
- Architecture: week1-e2e per-spec ownership, pipeline row; P1–P6.
- Depends on: accountable/playwright.config.ts (crm-hx3).
- Acceptance: pipeline shows six stage columns; a changed stage moves the card; the deal list route reports the new stage.
- Verify: cd accountable && go test ./... && npx playwright test e2e/pipeline.spec.ts

### crm-3ce: accountable/e2e/organizations.spec.ts
- Scope: Sign in, create an organization through the form and see it in the table, edit it and see the row update, then delete it so the empty state appears when none remain.
- Architecture: week1-e2e per-spec ownership, organizations row; T1, T5.
- Depends on: accountable/playwright.config.ts (crm-hx3).
- Acceptance: create, edit and delete each produce the expected row state; the empty-state element is visible after the last delete.
- Verify: cd accountable && go test ./... && npx playwright test e2e/organizations.spec.ts

### crm-684: accountable/e2e/navigation.spec.ts
- Scope: Sign in, click each of the five nav items, and assert the visible section switches and the active nav item is marked.
- Architecture: week1-e2e per-spec ownership, navigation row; SPEC five sections.
- Depends on: accountable/playwright.config.ts (crm-hx3).
- Acceptance: five nav items are visible; each click makes its section active; the previous section loses the active class.
- Verify: cd accountable && go test ./... && npx playwright test e2e/navigation.spec.ts

### crm-edf: accountable/e2e/search.spec.ts
- Scope: Sign in, then use the top-bar global search to find a created organization, contact and deal. Clicking a result navigates to its section. An empty query hides the results list.
- Architecture: week1-e2e per-spec ownership, search row; K4–K6; GET /api/search?q= returns non-null arrays, max 10 each.
- Depends on: accountable/e2e/auth.spec.ts (crm-bjw), accountable/playwright.config.ts (crm-hx3).
- Acceptance: each created record is found by name; clicking a result navigates; an empty query leaves #search-results hidden.
- Verify: cd accountable && go test ./... && npx playwright test e2e/search.spec.ts

### crm-bjw: accountable/e2e/auth.spec.ts
- Scope: Sign in through the real form with alex@accountable.local and password123. A wrong password shows an error and stays on the login view. Sign-out returns to the login view.
- Architecture: week1-e2e per-spec ownership, auth row; N1–N5, U1–U3.
- Depends on: accountable/playwright.config.ts (crm-hx3).
- Consumed by: accountable/e2e/search.spec.ts (crm-edf), accountable/e2e/dashboard.spec.ts (crm-vnm).
- Acceptance: valid sign-in shows #app-shell; invalid password shows #login-error; sign-out hides #app-shell.
- Verify: cd accountable && go test ./... && npx playwright test e2e/auth.spec.ts

### crm-mks: accountable/e2e/harness.spec.ts
- Scope: Assert the Playwright config targets http://localhost:8080 and that its webServer entry starts the entrypoint accountable/cmd/server.
- Architecture: week1-e2e per-spec ownership, harness row.
- Depends on: accountable/playwright.config.ts (crm-hx3).
- Acceptance: baseURL equals http://localhost:8080; the webServer command and url match the architecture.
- Verify: cd accountable && go test ./... && npx playwright test e2e/harness.spec.ts

### crm-ce2: accountable/e2e/contacts.spec.ts
- Scope: Sign in, create a contact through the API, list it in the contacts section, and find it with the contacts filter.
- Architecture: week1-e2e per-spec ownership, contacts row; T1, T3, T5.
- Depends on: accountable/playwright.config.ts (crm-hx3).
- Acceptance: the contact table contains the created name after filtering.
- Verify: cd accountable && go test ./... && npx playwright test e2e/contacts.spec.ts

### crm-48q: accountable/e2e/activities.spec.ts
- Scope: Log a follow-up activity against a contact or deal, see it in the timeline, see it on the Dashboard, and mark it done.
- Architecture: week1-e2e per-spec ownership, activities row; T6.
- Depends on: accountable/e2e/dashboard.spec.ts (crm-vnm), accountable/playwright.config.ts (crm-hx3).
- Acceptance: the activity appears in the timeline; the follow-up appears on the dashboard; marking it done removes it from the overdue or upcoming list.
- Verify: cd accountable && go test ./... && npx playwright test e2e/activities.spec.ts

## Notes

- Bead IDs come from bd list --limit=0 output in this session. No new beads were created.
- Requirement coverage: N1–N5, U1–U3, K4–K6, T1–T6, P1–P6, H4–H6, Q2.
