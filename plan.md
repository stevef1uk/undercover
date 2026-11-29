# Implementation plan (week1-e2e)

Active phase: `week1-e2e`. This is the test-carrying phase. It owns the ten Playwright specs under `accountable/e2e/`. Phase gate: `cd accountable && go test ./... && npx playwright test`. Architecture reference: architecture.md "Delivery phases" and "E2E / integration testing". SPEC reference: Q1-Q4 and the Area files table.

## Queue order

Failing or unresolved work comes first. Closed green beads come last so they do not hold the shared gate red. The config (`accountable/playwright.config.ts`, `accountable/package.json`) is delivered by the completed week1-ui phase and is not a bead in this phase.

1. crm-vnm (dashboard.spec.ts): in_progress. Last full run failed at dashboard.spec.ts:64 (open KPI count 174 vs expected 171, likely shared DB state).
2. crm-48q (activities.spec.ts): failing, `#dash-upcoming` empty.
3. crm-u4r (pipeline.spec.ts): failing, the deal create route (docs/specs/backend.md) returned 401 "not signed in".
4. crm-3ce (organizations.spec.ts): failing across create, edit and delete.
5. crm-ce2 (contacts.spec.ts): sign-in helper and status filter.
6. crm-684 (navigation.spec.ts): failing nav section switching.
7. crm-edf (search.spec.ts): failing empty-query hide (`#search-results` stays visible).
8. crm-mks (harness.spec.ts): config assertions, green.
9. crm-bjw (auth.spec.ts): closed, green.
10. crm-yi8 (deals.spec.ts): closed, green.

## Bead map

### crm-vnm: accountable/e2e/dashboard.spec.ts
- Scope: Dashboard KPIs, follow-ups and recent activity. Numbers change after a deal or activity is created. Sign in through the real UI form before asserting.
- Architecture: "E2E / integration testing" dashboard row; week1-e2e per-spec ownership (H4-H6).
- Interfaces: none (spec file only; reads `GET /api/dashboard` and the `#dash-*` DOM).
- Depends on: accountable/e2e/auth.spec.ts (sign-in behaviour), accountable/playwright.config.ts.
- Consumed by: none.
- Acceptance: the open-pipeline KPI delta equals the created deal's expected revenue; no assertion on an absolute count shared with other specs (use unique names and relative deltas); the follow-up section is checked after an activity is created.
- Acceptance: zero console or page errors (Q2).
- Verify: `cd accountable && go test ./... && npx playwright test`

### crm-48q: accountable/e2e/activities.spec.ts
- Scope: log an activity against a contact or deal, see it in the timeline, see the follow-up on the Dashboard, mark it done.
- Architecture: "E2E / integration testing" activities row; per-spec ownership (T6).
- Interfaces: none (spec file only).
- Depends on: crm-bjw sign-in helper; crm-vnm dashboard expectations for `#dash-upcoming`.
- Consumed by: none.
- Acceptance: the follow-up appears in `#dash-upcoming` after creation; marking done removes it from the upcoming list; no empty-container assertion without a preceding create action.
- Verify: `cd accountable && go test ./... && npx playwright test`

### crm-u4r: accountable/e2e/pipeline.spec.ts
- Scope: six stage columns; a deal card appears in its stage column; a UI stage change moves the card and is confirmed by `the deal list route (docs/specs/backend.md)`.
- Architecture: "E2E / integration testing" pipeline row; per-spec ownership (P1-P6).
- Interfaces: none (spec file only).
- Depends on: crm-bjw sign-in, so `the deal create route (docs/specs/backend.md)` returns 201 instead of 401.
- Consumed by: none.
- Acceptance: the create request carries the session cookie; status 201 is asserted with the response body in the message; the stage move is confirmed by the list route.
- Verify: `cd accountable && go test ./... && npx playwright test`

### crm-3ce: accountable/e2e/organizations.spec.ts
- Scope: create, see in list, edit and delete an organization; the empty state appears after the last delete.
- Architecture: "E2E / integration testing" organizations row; per-spec ownership (T1, T5).
- Interfaces: none (spec file only).
- Depends on: crm-bjw sign-in helper.
- Consumed by: none.
- Acceptance: each step uses a real click or type action followed by a DOM check on the organizations table; the empty-state assertion runs only after deleting every organization this spec created.
- Verify: `cd accountable && go test ./... && npx playwright test`

### crm-ce2: accountable/e2e/contacts.spec.ts
- Scope: status filter All, Lead, Qualified, Customer shows the correct subset; create, edit and delete a contact.
- Architecture: "E2E / integration testing" contacts row; per-spec ownership (T1, T3, T5).
- Interfaces: none (spec file only).
- Depends on: crm-bjw sign-in helper.
- Consumed by: none.
- Acceptance: the created contact appears under its status filter and is hidden under the others; edit and delete are verified in the table.
- Verify: `cd accountable && go test ./... && npx playwright test`

### crm-684: accountable/e2e/navigation.spec.ts
- Scope: five nav items visible; each switches the visible section; the active nav item is marked.
- Architecture: "E2E / integration testing" navigation row.
- Interfaces: none (spec file only).
- Depends on: crm-bjw sign-in helper (the app shell is behind sign-in).
- Consumed by: none.
- Acceptance: each click asserts the matching `#section-*` has the active class and the others do not; `#nav-*` active marking is asserted after each switch.
- Verify: `cd accountable && go test ./... && npx playwright test`

### crm-edf: accountable/e2e/search.spec.ts
- Scope: top-bar search finds a created organization, contact and deal; clicking a result navigates to it; an empty query hides results.
- Architecture: "E2E / integration testing" and SPEC K4-K6; Q1 (debounce within 300ms).
- Interfaces: none (spec file only; consumes `GET /api/search?q=`).
- Depends on: crm-bjw sign-in helper.
- Consumed by: none.
- Acceptance: an empty query hides `#search-results` after the debounce window; each found record is clicked and the target section is asserted active.
- Verify: `cd accountable && go test ./... && npx playwright test`

### crm-mks: accountable/e2e/harness.spec.ts
- Scope: asserts baseURL `http://localhost:8080` and the webServer command `go run ./cmd/server` from accountable/playwright.config.ts; `GET /` returns 200.
- Architecture: "E2E / integration testing" harness row.
- Interfaces: none (spec file only).
- Depends on: accountable/playwright.config.ts (week1-ui).
- Consumed by: none.
- Acceptance: the config assertions pass without a live browser step beyond the `GET /` check.
- Verify: `cd accountable && go test ./... && npx playwright test`

### crm-bjw: accountable/e2e/auth.spec.ts
- Scope: sign-in form, invalid password error, valid sign-in with `alex@accountable.local`, sign-out returns to the login view.
- Architecture: per-spec ownership (N1-N5, U1-U3).
- Interfaces: none (spec file only).
- Depends on: none in this phase.
- Consumed by: crm-48q, crm-u4r, crm-3ce, crm-ce2, crm-684, crm-edf, crm-vnm.
- Acceptance: green on the current run; no change required beyond keeping sign-in selectors stable.
- Verify: `cd accountable && go test ./... && npx playwright test`

### crm-yi8: accountable/e2e/deals.spec.ts
- Scope: create, edit and delete a deal; USD currency rendering; late open deals carry a distinct highlight.
- Architecture: per-spec ownership (T4).
- Interfaces: none (spec file only).
- Depends on: crm-bjw sign-in helper.
- Consumed by: crm-u4r (pipeline cards reuse deal fixtures).
- Acceptance: green on the current run.
- Verify: `cd accountable && go test ./... && npx playwright test`

## Future considerations

None for this phase. Dashboard data isolation across specs (crm-vnm) is handled by relative deltas inside the spec rather than new helpers.
