# Implementation plan: week1-e2e

Active phase: week1-e2e (test-carrying). Owns the ten Playwright spec files under accountable/e2e/. No production source is changed in this phase. Phase verify command (SPEC and architecture): `cd accountable && go test ./... && npx playwright test`.

## Scope rules

- Only the ten paths below are in scope. Other phases' files are deferred.
- Each spec pairs a real click, submit or type action with a DOM or API state check.
- Each spec asserts zero uncaught console or page errors (Q2).
- Selectors use getByRole, getByText, getByLabel, or the stable element IDs in accountable/web/index.html.
- Sign-in uses the seeded demo teammate alex@accountable.local / password123.

## Bead map

### crm-mks: accountable/e2e/harness.spec.ts
- Scope: assert Playwright config targets baseURL http://localhost:8080 and the webServer entry runs `cd accountable && go run ./cmd/server` (accountable/playwright.config.ts, from week1-ui).
- Architecture: E2E harness; Playwright drives a live server on port 8080.
- Interfaces: <none>
- Depends on: accountable/playwright.config.ts (crm-hx3)
- Consumed by: <none>
- Acceptance: baseURL equals http://localhost:8080; webServer command equals the run command above; GET / returns 200 in the browser.
- Verify: `cd accountable && npx playwright test e2e/harness.spec.ts`

### crm-bjw: accountable/e2e/auth.spec.ts
- Scope: sign-in through the real form, wrong-password error, valid sign-in, initials menu, theme toggle persistence, sign-out (N1-N5, U1-U3).
- Architecture: auth-and-attribution; frontend sign-in view and user menu.
- Interfaces: <none>
- Depends on: accountable/web/index.html, accountable/web/app.js (week1-ui)
- Consumed by: <none>
- Acceptance: valid credentials show #app-shell and hide #login-view; wrong password shows #login-error and stays on login; sign-out returns to #login-view.
- Verify: `cd accountable && npx playwright test e2e/auth.spec.ts`

### crm-edf: accountable/e2e/search.spec.ts
- Scope: top-bar search finds a created organization, contact and deal; clicking a result navigates (K4-K6).
- Architecture: GET /api/search?q= returns non-null arrays capped at 10 each; debounce within 300ms (Q1).
- Interfaces: <none>
- Depends on: accountable/internal/api/search.go (crm-w9y)
- Consumed by: <none>
- Acceptance: a typed query lists matching organization, contact and deal results; an empty query hides #search-results; clicking a result navigates to its section.
- Verify: `cd accountable && npx playwright test e2e/search.spec.ts`

### crm-684: accountable/e2e/navigation.spec.ts
- Scope: five nav items visible; each switches the visible section; the active item is marked.
- Architecture: sections Dashboard, Organizations, Contacts, Deals, Pipeline.
- Interfaces: <none>
- Depends on: accountable/web/index.html (week1-ui)
- Consumed by: <none>
- Acceptance: clicking #nav-organizations, #nav-contacts, #nav-deals, #nav-pipeline and #nav-dashboard each makes the matching #section-* active and clears the others.
- Verify: `cd accountable && npx playwright test e2e/navigation.spec.ts`

### crm-3ce: accountable/e2e/organizations.spec.ts
- Scope: create, list, edit and delete an organization through the form; empty state after the last delete (T1, T5).
- Architecture: organization CRUD routes; organizations section.
- Interfaces: <none>
- Depends on: accountable/internal/api/handlers.go (auth-and-attribution); accountable/web/app.js (week1-ui)
- Consumed by: <none>
- Acceptance: a created organization appears in the table; an edited name updates its row; after the last delete the empty state is shown.
- Verify: `cd accountable && npx playwright test e2e/organizations.spec.ts`

### crm-ce2: accountable/e2e/contacts.spec.ts
- Scope: status filter All, Lead, Qualified, Customer shows the right subset; create, edit and delete a contact (T1, T3, T5).
- Architecture: contact list accepts a status filter.
- Interfaces: <none>
- Depends on: accountable/internal/api/handlers.go (auth-and-attribution); accountable/web/app.js (week1-ui)
- Consumed by: <none>
- Acceptance: each filter shows only contacts with that status; create, edit and delete update #contact-table-body.
- Verify: `cd accountable && npx playwright test e2e/contacts.spec.ts`

### crm-yi8: accountable/e2e/deals.spec.ts
- Scope: create, edit and delete a deal; value rendered as USD; late open deals visually distinct (T4).
- Architecture: money as integer cents; deal CRUD.
- Interfaces: <none>
- Depends on: accountable/internal/store/store.go (auth-and-attribution); accountable/web/app.js (week1-ui)
- Consumed by: <none>
- Acceptance: a created deal appears in the deals table; value shows a leading $ and two decimals; a late open deal has the highlight class.
- Verify: `cd accountable && npx playwright test e2e/deals.spec.ts`

### crm-u4r: accountable/e2e/pipeline.spec.ts
- Scope: six stage columns visible; a deal card sits in its stage column; a stage change moves the card and the deal list route in docs/specs/backend.md confirms it (P1-P6).
- Architecture: 6-column pipeline board; UpdateDeal sets stage probability.
- Interfaces: <none>
- Depends on: accountable/internal/store/store.go (auth-and-attribution); accountable/web/app.js (week1-ui)
- Consumed by: <none>
- Acceptance: #pipeline-board shows six columns; a new deal's card is in its stage column; changing the stage moves the card and the deal list route reports the new stage.
- Verify: `cd accountable && npx playwright test e2e/pipeline.spec.ts`

### crm-48q: accountable/e2e/activities.spec.ts
- Scope: log an activity against a contact or deal, see it in the timeline, see its follow-up on the Dashboard, mark it done (T6).
- Architecture: activities carry optional follow-up date and done flag.
- Interfaces: <none>
- Depends on: accountable/internal/store/store.go (auth-and-attribution); accountable/web/app.js (week1-ui)
- Consumed by: <none>
- Acceptance: a logged activity appears in the timeline; its follow-up appears on the Dashboard; marking it done removes it from upcoming follow-ups.
- Verify: `cd accountable && npx playwright test e2e/activities.spec.ts`

### crm-vnm: accountable/e2e/dashboard.spec.ts
- Scope: KPIs render (expected revenue, won this month, open value, open count); currency KPIs format as USD (H4-H6).
- Architecture: GET /api/dashboard returns the KPI object.
- Interfaces: <none>
- Depends on: accountable/internal/api/handlers.go (search-and-dashboard-api); accountable/web/app.js (week1-ui)
- Consumed by: <none>
- Acceptance: navigating to #nav-dashboard shows each KPI with content; currency KPIs match /^$[\d,]+\.\d{2}$/; #dash-stage-totals is attached.
- Verify: `cd accountable && npx playwright test e2e/dashboard.spec.ts`

## Open risk: verify command vs. polecat scope

The phase verify command includes `npx playwright test`, but polecat scope has rejected npx in this rig. The planner keeps the verify command because SPEC and architecture require it. The orchestrator must decide whether to allow the Node toolchain for this phase or change the verify command. Until then the polecat should report the blocker instead of closing a bead without a green run.

## Failing specs

Current red specs (deals, navigation, organizations, pipeline, search) fail on sign-in (401 "not signed in") and missing section visibility. These belong to the open beads above and are fixed in the spec files and dependency beads, not by changing this plan.

## Future considerations

- Drag-and-drop on the pipeline board is out of scope; stage changes use the UI control or the API.
