# Implementation plan: week1-e2e

Active phase: week1-e2e. Scope is the ten Playwright spec files under accountable/e2e/. Phase verify: cd accountable && go test ./... && npx playwright test. The live server runs on http://localhost:8080 via accountable/playwright.config.ts (bead crm-hx3, closed).

Route policy: only the canonical SPEC routes are named literally: /api/health, /api/auth/me, /api/search?q=, /api/dashboard. Organization, contact, deal and activity CRUD routes are referenced by family and defined in the HTTP API Summary of docs/specs/backend.md. Specs drive them through the UI.

Policy note: the Verify lines keep npx playwright test as the phase gate. The polecat scope rejects npx, so this is an operator decision. The Verify lines are not weakened.

## Queue order

1. crm-bjw (auth.spec.ts, closed): dependency of crm-yi8, crm-vnm, crm-edf, crm-u4r, crm-ce2
2. crm-yi8 (deals.spec.ts, in progress)
3. crm-vnm (dashboard.spec.ts, open): dependency of crm-48q
4. crm-edf (search.spec.ts, open)
5. crm-u4r (pipeline.spec.ts, open)
6. crm-3ce (organizations.spec.ts, open)
7. crm-684 (navigation.spec.ts, open)
8. crm-mks (harness.spec.ts, closed)
9. crm-ce2 (contacts.spec.ts, closed)
10. crm-48q (activities.spec.ts, closed): depends on crm-vnm

## Bead map

### crm-bjw: accountable/e2e/auth.spec.ts
- Scope: sign in through the form with alex@accountable.local and password123; a wrong password shows #login-error; sign-out returns to the login view.
- Architecture: week1-e2e per-spec ownership, auth row; N1–N5, U1–U3.
- Depends on: accountable/playwright.config.ts (crm-hx3).
- Consumed by: accountable/e2e/deals.spec.ts (crm-yi8), accountable/e2e/dashboard.spec.ts (crm-vnm), accountable/e2e/search.spec.ts (crm-edf), accountable/e2e/pipeline.spec.ts (crm-u4r), accountable/e2e/contacts.spec.ts (crm-ce2).
- Acceptance: valid sign-in shows #app-shell; invalid password shows #login-error; sign-out hides #app-shell; zero console or page errors.
- Verify: cd accountable && go test ./... && npx playwright test e2e/auth.spec.ts

### crm-yi8: accountable/e2e/deals.spec.ts
- Scope: sign in through the UI, then create, edit and delete a deal; value renders as USD currency (value_cents 80000 shows $800.00); the row is removed after delete.
- Architecture: week1-e2e per-spec ownership, deals row; T4; SPEC Q2.
- Depends on: accountable/e2e/auth.spec.ts (crm-bjw), accountable/playwright.config.ts (crm-hx3).
- Consumed by: none.
- Acceptance: created deal shows formatted currency; deleted deal's row is removed; no uncaught console or page errors.
- Verify: cd accountable && go test ./... && npx playwright test e2e/deals.spec.ts

### crm-vnm: accountable/e2e/dashboard.spec.ts
- Scope: sign in, assert KPIs, follow-ups and recent activity render; creating an open deal changes the open pipeline KPI.
- Architecture: week1-e2e per-spec ownership, dashboard row; H4–H6. Data from GET /api/dashboard in accountable/internal/api/handlers.go.
- Depends on: accountable/e2e/auth.spec.ts (crm-bjw), accountable/playwright.config.ts (crm-hx3).
- Consumed by: accountable/e2e/activities.spec.ts (crm-48q).
- Acceptance: KPI values match the dashboard JSON; the open pipeline value changes after an open deal is created; no console or page errors.
- Verify: cd accountable && go test ./... && npx playwright test e2e/dashboard.spec.ts

### crm-edf: accountable/e2e/search.spec.ts
- Scope: sign in, use #global-search to find a created organization, contact and deal; clicking a result navigates; an empty query hides #search-results.
- Architecture: week1-e2e per-spec ownership, search row; K4–K6. GET /api/search?q= from accountable/internal/api/search.go.
- Depends on: accountable/e2e/auth.spec.ts (crm-bjw), accountable/playwright.config.ts (crm-hx3).
- Consumed by: none.
- Acceptance: each created record is found by name; clicking a result navigates; empty query leaves #search-results hidden.
- Verify: cd accountable && go test ./... && npx playwright test e2e/search.spec.ts

### crm-u4r: accountable/e2e/pipeline.spec.ts
- Scope: six stage columns are visible; a created deal's card appears in its stage column; a UI stage change moves the card and is confirmed by the deal list route in docs/specs/backend.md.
- Architecture: week1-e2e per-spec ownership, pipeline row; P1–P6. Stage probability follows UpdateDeal (New 5, Qualified 20, Proposal 40, Negotiation 70, Won 100, Lost 0).
- Depends on: accountable/e2e/auth.spec.ts (crm-bjw), accountable/playwright.config.ts (crm-hx3).
- Consumed by: none.
- Acceptance: six stage columns render; a changed stage moves the card; the deal list route reports the new stage with status 200.
- Verify: cd accountable && go test ./... && npx playwright test e2e/pipeline.spec.ts

### crm-3ce: accountable/e2e/organizations.spec.ts
- Scope: create an organization through the form and see it in the table; edit it and see the row update; delete it so the empty state appears when none remain.
- Architecture: week1-e2e per-spec ownership, organizations row; T1, T5. Routes per the HTTP API Summary of docs/specs/backend.md.
- Depends on: accountable/playwright.config.ts (crm-hx3).
- Consumed by: none.
- Acceptance: create, edit and delete each produce the expected row state; the empty-state element is visible after the last delete.
- Verify: cd accountable && go test ./... && npx playwright test e2e/organizations.spec.ts

### crm-684: accountable/e2e/navigation.spec.ts
- Scope: click each of the five nav items (Dashboard, Organizations, Contacts, Deals, Pipeline); the visible section switches and the active item is marked.
- Architecture: week1-e2e per-spec ownership, navigation row; SPEC five sections.
- Depends on: accountable/playwright.config.ts (crm-hx3).
- Consumed by: none.
- Acceptance: five nav items visible; each click activates its section; the previous section loses the active class.
- Verify: cd accountable && go test ./... && npx playwright test e2e/navigation.spec.ts

### crm-mks: accountable/e2e/harness.spec.ts
- Scope: assert the Playwright config targets http://localhost:8080 and its webServer entry starts accountable/cmd/server.
- Architecture: week1-e2e per-spec ownership, harness row.
- Depends on: accountable/playwright.config.ts (crm-hx3).
- Consumed by: none.
- Acceptance: baseURL equals http://localhost:8080; the webServer command and url match the architecture.
- Verify: cd accountable && go test ./... && npx playwright test e2e/harness.spec.ts

### crm-ce2: accountable/e2e/contacts.spec.ts
- Scope: sign in, create a contact through the contact create route in docs/specs/backend.md, and find it with the #contact-filter.
- Architecture: week1-e2e per-spec ownership, contacts row; T1, T3, T5.
- Depends on: accountable/e2e/auth.spec.ts (crm-bjw), accountable/playwright.config.ts (crm-hx3).
- Consumed by: none.
- Acceptance: the contact table contains the created name after filtering.
- Verify: cd accountable && go test ./... && npx playwright test e2e/contacts.spec.ts

### crm-48q: accountable/e2e/activities.spec.ts
- Scope: log a follow-up activity against a contact or deal, see it in the timeline, see it on the dashboard, and mark it done.
- Architecture: week1-e2e per-spec ownership, activities row; T6.
- Depends on: accountable/e2e/dashboard.spec.ts (crm-vnm), accountable/playwright.config.ts (crm-hx3).
- Consumed by: none.
- Acceptance: the activity appears in the timeline; the follow-up appears on the dashboard; marking it done removes it from the overdue or upcoming list.
- Verify: cd accountable && go test ./... && npx playwright test e2e/activities.spec.ts

## Notes

- Bead IDs come from bd list --limit=0 output in this session. No new beads were created.
- Requirement coverage: N1–N5, U1–U3, K4–K6, T1–T6, P1–P6, H4–H6, Q2.
