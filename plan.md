# Implementation plan (week1-e2e)

Active phase: `week1-e2e`. This is the test-carrying phase that owns the ten Playwright specs under `accountable/e2e/`. Phase gate: `cd accountable && go test ./... && npx playwright test`. Architecture reference: architecture.md "Delivery phases" and "E2E / integration testing". SPEC reference: Q1-Q4 and the Area files table.

The config files `accountable/playwright.config.ts` and `accountable/package.json` were delivered by the completed week1-ui phase and are not beads in this phase.

## Bead states (from bd list --limit=0 this session)

- Open: crm-mks, crm-3ce, crm-ce2, crm-684, crm-edf
- In progress: crm-u4r
- Closed: crm-48q, crm-vnm, crm-yi8, crm-bjw

A closed bead whose spec is red on the shared gate is unresolved debt. It stays in the queue ahead of green work.

## Queue order (unresolved work first)

The shared gate `cd accountable && go test ./... && npx playwright test` stays red until every spec passes, so failing specs come first.

1. crm-vnm (dashboard.spec.ts): closed but failing. "creating an open deal changes the open pipeline KPIs" never sees `#dash-open-count` or `#dash-open-value` update.
2. crm-48q (activities.spec.ts): closed but failing. "a follow-up activity shows on the Dashboard" never sees the follow-up in `#dash-upcoming`. Depends on crm-vnm because both read the dashboard API.
3. crm-u4r (pipeline.spec.ts): in progress. Deal create must return 201 with the session cookie.
4. crm-3ce (organizations.spec.ts): open. Create, edit and delete.
5. crm-ce2 (contacts.spec.ts): open. Sign-in helper and status filter.
6. crm-684 (navigation.spec.ts): open. Nav section switching.
7. crm-edf (search.spec.ts): open. Empty-query hide.
8. crm-mks (harness.spec.ts): open. Config assertions.
9. crm-yi8 (deals.spec.ts): closed and green. Last in queue.
10. crm-bjw (auth.spec.ts): closed and green. Last in queue.

## Bead map

### crm-vnm: accountable/e2e/dashboard.spec.ts
- Scope: dashboard KPIs, follow-ups and recent activity; open pipeline count and value change after a deal is created.
- Architecture: "E2E / integration testing" dashboard row; per-spec ownership (H4-H6).
- Depends on: crm-bjw (sign-in helper).
- Acceptance: KPI deltas are relative to values read before the create action; the create action is a real API or UI submit followed by `expect.poll` on `#dash-open-count` and `#dash-open-value`; no absolute count shared across specs; zero console or page errors (Q2).
- Verify: `cd accountable && go test ./... && npx playwright test`

### crm-48q: accountable/e2e/activities.spec.ts
- Scope: log an activity against a contact or deal, see it in the timeline, see the follow-up on the Dashboard, mark it done.
- Architecture: "E2E / integration testing" activities row; per-spec ownership (T6).
- Depends on: crm-bjw (sign-in helper); crm-vnm (dashboard `#dash-upcoming` expectations).
- Acceptance: the follow-up appears in `#dash-upcoming` after creation; marking done removes it; no empty-container assertion without a preceding create action.
- Verify: `cd accountable && go test ./... && npx playwright test`

### crm-u4r: accountable/e2e/pipeline.spec.ts
- Scope: six stage columns; a deal card appears in its stage column; a UI stage change moves the card and is confirmed by the deal list route (docs/specs/backend.md).
- Architecture: "E2E / integration testing" pipeline row; per-spec ownership (P1-P6).
- Depends on: crm-bjw (sign-in, so the deal create route returns 201 instead of 401).
- Acceptance: the create request carries the session cookie; status 201 is asserted with the response body in the message; the stage move is confirmed by the list route.
- Verify: `cd accountable && go test ./... && npx playwright test`

### crm-3ce: accountable/e2e/organizations.spec.ts
- Scope: create, see in list, edit and delete an organization; the empty state appears after the last delete.
- Architecture: "E2E / integration testing" organizations row; per-spec ownership (T1, T5).
- Depends on: crm-bjw (sign-in helper).
- Acceptance: each step uses a real click or type action followed by a DOM check on the organizations table; the empty-state assertion runs only after deleting every organization this spec created; no assertion on absolute counts shared with other specs.
- Verify: `cd accountable && go test ./... && npx playwright test`

### crm-ce2: accountable/e2e/contacts.spec.ts
- Scope: status filter All, Lead, Qualified, Customer shows the correct subset; create, edit and delete a contact.
- Architecture: "E2E / integration testing" contacts row; per-spec ownership (T1, T3, T5).
- Depends on: crm-bjw (sign-in helper).
- Acceptance: the created contact appears under its status filter and is hidden under the others; edit and delete are verified in the table.
- Verify: `cd accountable && go test ./... && npx playwright test`

### crm-684: accountable/e2e/navigation.spec.ts
- Scope: five nav items visible; each switches the visible section; the active nav item is marked.
- Architecture: "E2E / integration testing" navigation row.
- Depends on: crm-bjw (the app shell sits behind sign-in).
- Acceptance: each click asserts the matching `#section-*` has the active class and the others do not; `#nav-*` active marking is asserted after each switch.
- Verify: `cd accountable && go test ./... && npx playwright test`

### crm-edf: accountable/e2e/search.spec.ts
- Scope: top-bar search finds a created organization, contact and deal; clicking a result navigates to it; an empty query hides results.
- Architecture: "E2E / integration testing" and SPEC K4-K6; Q1 (debounce within 300ms).
- Depends on: crm-bjw (sign-in helper).
- Acceptance: an empty query hides `#search-results` after the debounce window; each found record is clicked and the target section is asserted active.
- Verify: `cd accountable && go test ./... && npx playwright test`

### crm-mks: accountable/e2e/harness.spec.ts
- Scope: asserts baseURL `http://localhost:8080` and the webServer command `go run ./cmd/server` from accountable/playwright.config.ts; `GET /` returns 200.
- Architecture: "E2E / integration testing" harness row.
- Depends on: accountable/playwright.config.ts (week1-ui, completed).
- Acceptance: the config assertions pass; the `GET /` check returns 200.
- Verify: `cd accountable && go test ./... && npx playwright test`

### crm-yi8: accountable/e2e/deals.spec.ts
- Scope: create, edit and delete a deal; USD currency rendering; late open deals carry a distinct highlight.
- Architecture: per-spec ownership (T4).
- Depends on: crm-bjw (sign-in helper).
- Acceptance: green on the current run; keep it green when earlier queue items change shared data.
- Verify: `cd accountable && go test ./... && npx playwright test`

### crm-bjw: accountable/e2e/auth.spec.ts
- Scope: sign-in form, invalid password error, valid sign-in with `alex@accountable.local`, sign-out returns to the login view.
- Architecture: per-spec ownership (N1-N5, U1-U3).
- Depends on: none in this phase.
- Acceptance: green on the current run; sign-in selectors stay stable.
- Verify: `cd accountable && go test ./... && npx playwright test`
