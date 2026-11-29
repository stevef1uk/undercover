# Implementation plan

Active phase: week1-e2e. Test-carrying phase that owns the ten Playwright spec files under `accountable/e2e/`. Verification: `cd accountable && go test ./... && npx playwright test`.

Bead coverage: every required file maps to exactly one existing bead. Nine beads are CLOSED because their files are already on disk with valid content; they are listed here for traceability and must not be duplicated. `crm-mks` is the only open bead.

## Shared context

- Dependency: `accountable/playwright.config.ts` and `accountable/package.json` were delivered in week1-ui and are already on disk. Specs import nothing from `accountable/internal/`.
- Base URL: `http://localhost:8080` (from playwright.config.ts `baseURL`).
- Server: `cd accountable && go run ./cmd/server`, started by the `webServer` entry.
- Selectors: `getByRole`, `getByText`, `getByLabel`.
- Each interactive assertion uses a real click, submit or type action followed by a DOM or API state check.
- Zero console or page errors are asserted per flow (Q2).
- Sign-in: `auth.spec.ts` signs in through the real UI form. Other specs may use the sign-in helper request (path in docs/specs/backend.md) to obtain the session cookie.
- No Dockerfile or docker-compose file is required by SPEC.

## Bead map

### crm-mks: accountable/e2e/harness.spec.ts
- Scope: Playwright harness check for config wiring.
- Architecture: week1-e2e per-spec ownership row for harness.spec.ts.
- Interfaces: none (test file only).
- Depends on: accountable/playwright.config.ts (week1-ui, on disk).
- Consumed by: none.
- Acceptance: asserts baseURL `http://localhost:8080`; asserts the webServer command `cd accountable && go run ./cmd/server`; asserts `GET /` returns 200 in the browser.
- Verify: `cd accountable && npx playwright test e2e/harness.spec.ts`.
- Status: OPEN.

### crm-bjw: accountable/e2e/auth.spec.ts
- Scope: sign-in flow and session UI through the real form.
- Architecture: N1–N5, U1–U3.
- Interfaces: none.
- Depends on: accountable/playwright.config.ts; harness.spec.ts baseURL.
- Consumed by: none.
- Acceptance: sign-in form visible; invalid password shows an error; valid sign-in with `alex@accountable.local` / `password123` reaches the initials menu; theme toggle persists across reload; sign-out returns to the sign-in view.
- Verify: `cd accountable && npx playwright test e2e/auth.spec.ts`.
- Status: CLOSED (file present, 1616 bytes).

### crm-edf: accountable/e2e/search.spec.ts
- Scope: top-bar global search.
- Architecture: K4–K6.
- Interfaces: none.
- Depends on: auth.spec.ts sign-in flow.
- Consumed by: none.
- Acceptance: search finds a created organization, contact and deal; clicking a result navigates to the matching section; debounce is observed (Q1).
- Verify: `cd accountable && npx playwright test e2e/search.spec.ts`.
- Status: CLOSED (file present, 3291 bytes).

### crm-684: accountable/e2e/navigation.spec.ts
- Scope: sidebar navigation.
- Architecture: T1 navigation coverage.
- Interfaces: none.
- Depends on: auth helper.
- Consumed by: none.
- Acceptance: five nav items visible (Dashboard, Organizations, Contacts, Deals, Pipeline); each click switches the visible section; active item carries a marker.
- Verify: `cd accountable && npx playwright test e2e/navigation.spec.ts`.
- Status: CLOSED (file present, 1248 bytes).

### crm-3ce: accountable/e2e/organizations.spec.ts
- Scope: organization CRUD through the UI.
- Architecture: T1, T5.
- Interfaces: none.
- Depends on: auth helper.
- Consumed by: none.
- Acceptance: create an organization and see it in the list; edit it; delete it; empty state appears after the last delete.
- Verify: `cd accountable && npx playwright test e2e/organizations.spec.ts`.
- Status: CLOSED (file present, 4583 bytes).

### crm-ce2: accountable/e2e/contacts.spec.ts
- Scope: contact CRUD and status filter.
- Architecture: T1, T3, T5.
- Interfaces: none.
- Depends on: auth helper.
- Consumed by: none.
- Acceptance: status filter All/Lead/Qualified/Customer shows the correct subset; create, edit and delete a contact.
- Verify: `cd accountable && npx playwright test e2e/contacts.spec.ts`.
- Status: CLOSED (file present, 1598 bytes).

### crm-yi8: accountable/e2e/deals.spec.ts
- Scope: deal CRUD, currency rendering and overdue highlight.
- Architecture: T4.
- Interfaces: none.
- Depends on: auth helper.
- Consumed by: none.
- Acceptance: create, edit and delete a deal; value rendered as USD currency; late open deals carry a distinct highlight.
- Verify: `cd accountable && npx playwright test e2e/deals.spec.ts`.
- Status: CLOSED (file present, 4794 bytes).

### crm-u4r: accountable/e2e/pipeline.spec.ts
- Scope: six-column pipeline board.
- Architecture: P1–P6.
- Interfaces: none.
- Depends on: deals.spec.ts flow.
- Consumed by: none.
- Acceptance: six stage columns visible; a deal card appears in its stage column; a UI stage change moves the card and is confirmed by the deal list route.
- Verify: `cd accountable && npx playwright test e2e/pipeline.spec.ts`.
- Status: CLOSED (file present, 3002 bytes).

### crm-48q: accountable/e2e/activities.spec.ts
- Scope: activity logging and follow-up lifecycle.
- Architecture: T6.
- Interfaces: none.
- Depends on: contacts.spec.ts and dashboard data.
- Consumed by: dashboard.spec.ts.
- Acceptance: log an activity against a contact or deal; see it in the timeline; see the follow-up on the Dashboard; mark it done.
- Verify: `cd accountable && npx playwright test e2e/activities.spec.ts`.
- Status: CLOSED (file present, 3347 bytes).

### crm-vnm: accountable/e2e/dashboard.spec.ts
- Scope: dashboard KPIs, follow-ups and recent activity.
- Architecture: H4–H6.
- Interfaces: none.
- Depends on: activities.spec.ts, deals.spec.ts.
- Consumed by: none.
- Acceptance: KPIs, follow-ups and recent activity shown; numbers change after a deal or activity is created.
- Verify: `cd accountable && npx playwright test e2e/dashboard.spec.ts`.
- Status: CLOSED (file present, 2011 bytes).

## Future considerations

- None for this phase. Later phases own any additional specs.
