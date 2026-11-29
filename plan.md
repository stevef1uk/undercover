# Implementation plan

Active phase: week1-e2e. Scope: the ten Playwright spec files under `accountable/e2e/`, which are the only paths in this phase's `required_files`. Each spec drives the live server at `http://localhost:8080` (started by the `webServer` entry in `accountable/playwright.config.ts`, command `cd accountable && go run ./cmd/server`) through real click, type and submit actions, then checks DOM or API state. Each spec also asserts zero console and page errors (Q2).

Verify for every bead: `cd accountable && go test ./... && npx playwright test`

Dependency order: `accountable/playwright.config.ts` and `accountable/package.json` come from week1-ui and already exist. Every spec depends on that config. Specs that need a signed-in session use the UI sign-in form (auth.spec.ts) or the sign-in helper request path from docs/specs/backend.md. No spec depends on another spec's output.

## Bead map

### crm-mks: accountable/e2e/harness.spec.ts
- Scope: Harness check. Asserts `config.use.baseURL` is `http://localhost:8080` and the webServer command is `cd accountable && go run ./cmd/server`.
- Architecture: E2E harness section; week1-e2e per-spec ownership row for harness.spec.ts.
- Interfaces: none (test file; imports `@playwright/test` and the default export of `accountable/playwright.config.ts`).
- Depends on: `accountable/playwright.config.ts` (week1-ui).
- Consumed by: none.
- Acceptance:
  - baseURL equals `http://localhost:8080`.
  - webServer command equals `cd accountable && go run ./cmd/server`.
  - In the browser, `GET /` returns 200 and the login view is present.
  - Zero console or page errors while loading `/`.
- Status: bead closed or in progress before this rewrite; do not recreate.

### crm-bjw: accountable/e2e/auth.spec.ts
- Scope: sign-in, wrong-password error, sign-out, initials menu and theme persistence through the real UI.
- Architecture: week1-e2e row for auth.spec.ts (N1–N5, U1–U3).
- Interfaces: none (test file).
- Depends on: sign-in, sign-out and `/api/auth/me` routes from docs/specs/backend.md.
- Consumed by: other specs may reuse the sign-in helper request path.
- Acceptance:
  - Email and password fields and a submit control are visible on the login view.
  - Wrong password `not-the-password` shows the login error and keeps the login view visible.
  - Valid sign-in with `alex@accountable.local` / `password123` hides the login view and shows the app shell.
  - The initials menu opens from the top bar.
  - The theme toggle switches light and dark, and the choice persists after reload.
  - Sign-out from the menu returns to the login view.
  - Zero console or page errors.
- Status: bead closed or in progress before this rewrite; do not recreate.

### crm-ce2: accountable/e2e/contacts.spec.ts
- Scope: status filter and contact CRUD through the UI.
- Architecture: week1-e2e row for contacts.spec.ts (T1, T3, T5).
- Interfaces: none (test file).
- Depends on: sign-in; the contacts section and filter controls in index.html.
- Consumed by: none.
- Acceptance:
  - Status filter All, Lead, Qualified and Customer each show only the matching subset.
  - Creating a contact through the form lists it.
  - Editing a contact's name or status shows the new value.
  - Deleting a contact removes it from the list.
  - Zero console or page errors.
- Status: bead closed or in progress before this rewrite; do not recreate.

### crm-48q: accountable/e2e/activities.spec.ts
- Scope: log an activity against a contact or deal, see it in the timeline, see the follow-up on the Dashboard, mark it done.
- Architecture: week1-e2e row for activities.spec.ts (T6).
- Interfaces: none (test file).
- Depends on: contact or deal created in the spec; activity form and timeline in index.html.
- Consumed by: dashboard.spec.ts reads the same follow-up data.
- Acceptance:
  - Logging an activity against a contact shows it in that contact's timeline.
  - Logging an activity against a deal shows it in that deal's timeline.
  - A follow-up date appears as a follow-up on the Dashboard.
  - Marking the activity done is reflected in the timeline and in the activity list route.
  - Zero console or page errors.
- Status: bead in progress before this rewrite; do not recreate.

### crm-vnm: accountable/e2e/dashboard.spec.ts
- Scope: Dashboard KPIs, follow-ups and recent activity.
- Architecture: week1-e2e row for dashboard.spec.ts (H4–H6).
- Interfaces: none (test file).
- Depends on: `GET /api/dashboard`; dashboard section in index.html.
- Consumed by: none.
- Acceptance:
  - Dashboard shows pipeline value, open deal count, follow-ups and recent activity.
  - Currency KPIs render as USD (for example `$1,234.00`).
  - Creating a deal through the UI changes the open pipeline value or open deal count.
  - Logging an activity with a follow-up changes the follow-up list.
  - Zero console or page errors.
- Status: open.

### crm-u4r: accountable/e2e/pipeline.spec.ts
- Scope: six-stage pipeline board and UI stage changes.
- Architecture: week1-e2e row for pipeline.spec.ts (P1–P6).
- Interfaces: none (test file).
- Depends on: deal create and deal list routes; pipeline section in index.html.
- Consumed by: none.
- Acceptance:
  - Six stage columns are visible: New, Qualified, Proposal, Negotiation, Won, Lost.
  - A deal created in a stage appears as a card in that column.
  - A UI stage change moves the card to the new column.
  - The change is confirmed by the deal list route showing the new stage.
  - Zero console or page errors.
- Status: open.

### crm-yi8: accountable/e2e/deals.spec.ts
- Scope: deal create, edit, delete, USD rendering and late-open highlight.
- Architecture: week1-e2e row for deals.spec.ts (T4).
- Interfaces: none (test file).
- Depends on: deal controls in the deals section.
- Consumed by: pipeline.spec.ts and dashboard.spec.ts use the same deal data.
- Acceptance:
  - Creating a deal with name, value and close date lists it.
  - Deal value renders as USD currency (for example `$5,000.00`).
  - Editing a deal's name or value shows the new values.
  - Deleting a deal removes it from the list.
  - An open deal with a past close date carries the late-open highlight.
  - Zero console or page errors.
- Status: open.

### crm-3ce: accountable/e2e/organizations.spec.ts
- Scope: organization create, list, edit, delete and empty state.
- Architecture: week1-e2e row for organizations.spec.ts (T1, T5).
- Interfaces: none (test file).
- Depends on: organization controls in the organizations section.
- Consumed by: search.spec.ts searches the created organization.
- Acceptance:
  - Creating an organization lists it.
  - Editing an organization's name or industry shows the new value.
  - Deleting an organization removes it from the list.
  - After deleting the last organization, the empty state is shown.
  - Zero console or page errors.
- Status: open.

### crm-684: accountable/e2e/navigation.spec.ts
- Scope: five top-level nav items switch sections and mark the active item.
- Architecture: week1-e2e row for navigation.spec.ts.
- Interfaces: none (test file).
- Depends on: `#nav-dashboard`, `#nav-organizations`, `#nav-contacts`, `#nav-deals`, `#nav-pipeline` in index.html.
- Consumed by: none.
- Acceptance:
  - All five nav items are visible after sign-in.
  - Each nav item makes its section visible and hides the others.
  - The active nav item carries the active marker.
  - Zero console or page errors.
- Status: open.

### crm-edf: accountable/e2e/search.spec.ts
- Scope: top-bar global search finds created records and navigates on click.
- Architecture: week1-e2e row for search.spec.ts (K4–K6).
- Interfaces: none (test file).
- Depends on: `GET /api/search?q=` and the top-bar search input in index.html; organization, contact and deal created in the spec.
- Consumed by: none.
- Acceptance:
  - Create an organization, a contact and a deal that share a unique term.
  - Searching the term in the top bar lists each record in its category.
  - Clicking a search result navigates to that record's section.
  - Zero console or page errors.
- Status: open.

## Future considerations

- None for this phase. Later phases own the backend and UI files that these specs exercise.
