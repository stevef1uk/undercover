# Implementation plan: phase week1-e2e

Active phase: week1-e2e. Test ownership: all ten Playwright specs under `accountable/e2e/`. Each spec drives the live server at `http://localhost:8080` through real click, submit or type actions, then checks DOM or API state. Each spec must finish with zero console errors and zero page errors (Q2). These are Playwright browser tests, not Go unit tests. Phase verification: `cd accountable && go test ./... && npx playwright test`.

Sign-in fixture: teammate `alex@accountable.local`, password `password123`, seeded by `seedTeammates` in `accountable/cmd/server/main.go`. Sign-in goes through the real UI form in auth.spec.ts; other specs may use the sign-in helper request from docs/specs/backend.md.

CRUD routes for organizations, contacts, deals and activities are defined in the HTTP API Summary of docs/specs/backend.md. This plan refers to them by resource name only. The SPEC-level routes are GET /api/auth/me, GET /api/dashboard, GET /api/health and GET /api/search.

## Bead map

### crm-mks: accountable/e2e/harness.spec.ts
- Scope: assert the Playwright configuration delivered by week1-ui in `accountable/playwright.config.ts`.
- Architecture: E2E harness section; per-spec ownership row for harness.spec.ts.
- Acceptance:
  - `use.baseURL` equals `http://localhost:8080`.
  - The webServer entry runs `go run ./cmd/server` from `accountable` and its url is `http://localhost:8080`.
  - `page.goto('/')` returns HTTP 200 and `#login-view` is present.
  - No console or page errors while loading `/`.

### crm-bjw: accountable/e2e/auth.spec.ts
- Scope: sign-in form, invalid password error, valid sign-in, initials menu, theme toggle persistence, sign-out (N1–N5, U1–U3).
- Architecture: per-spec ownership row for auth.spec.ts; sign-in goes through the real UI form.
- Acceptance:
  - Valid sign-in with `alex@accountable.local` / `password123` makes `#app-shell` visible and hides `#login-view`.
  - Wrong password shows a non-empty `#login-error`, keeps `#login-view` visible and `#app-shell` hidden.
  - After sign-in, clicking `#user-menu-button` shows the teammate initials.
  - Toggling the light/dark theme persists after `page.reload()`.
  - Clicking `#user-menu-button` then `#signout-button` returns to `#login-view` and hides `#app-shell`.

### crm-edf: accountable/e2e/search.spec.ts
- Scope: top-bar global search finds a created organization, contact and deal; clicking a result navigates (K4–K6).
- Architecture: per-spec ownership row for search.spec.ts; GET `/api/search?q=` is a case-insensitive substring match, max 10 per category.
- Acceptance:
  - Create one organization, one contact and one deal, each with a unique stamp in its name.
  - Typing the stamp into the top-bar search lists all three in the results.
  - Clicking the organization result activates `#section-organizations`; the contact result activates `#section-contacts`; the deal result activates `#section-deals`.
  - A query with no match shows empty result groups, not an error.

### crm-684: accountable/e2e/navigation.spec.ts
- Scope: five nav items visible, each switches the section, active item marked.
- Architecture: per-spec ownership row for navigation.spec.ts.
- Acceptance:
  - `#nav-dashboard`, `#nav-organizations`, `#nav-contacts`, `#nav-deals`, `#nav-pipeline` are all visible after sign-in.
  - Clicking `#nav-organizations` activates `#section-organizations`, deactivates `#section-dashboard`, and adds `active` to `#nav-organizations`.
  - Clicking `#nav-contacts`, `#nav-deals`, `#nav-pipeline` each activates its section and clears the previous one.
  - Clicking `#nav-dashboard` returns to `#section-dashboard` and clears `#section-pipeline`.

### crm-3ce: accountable/e2e/organizations.spec.ts
- Scope: create, list, edit and delete an organization; empty state after the last delete (T1, T5).
- Architecture: per-spec ownership row for organizations.spec.ts; organization CRUD routes from the backend.md HTTP API Summary.
- Acceptance:
  - Submitting a unique organization name adds it to the organizations table.
  - Editing the name and saving replaces the old name in the table.
  - Deleting the row removes it.
  - After deleting the last organization, the empty-state message is visible in the organizations section.

### crm-ce2: accountable/e2e/contacts.spec.ts
- Scope: status filter All, Lead, Qualified, Customer; create, edit and delete a contact (T1, T3, T5).
- Architecture: per-spec ownership row for contacts.spec.ts; the contact list accepts a `status` filter per the backend.md HTTP API Summary.
- Acceptance:
  - A contact created through the contact create route (201) with a unique name appears in `#contact-table-body`.
  - Typing the unique name into `#contact-filter` shows only that contact.
  - Selecting Lead, Qualified or Customer shows only contacts with that status; All shows every contact.
  - Editing the contact name or status through the UI and saving updates the table.
  - Deleting the contact removes it from the table.

### crm-yi8: accountable/e2e/deals.spec.ts
- Scope: create, edit and delete a deal; USD currency rendering; late open deals highlighted (T4).
- Architecture: per-spec ownership row for deals.spec.ts; money is stored as integer cents.
- Acceptance:
  - A deal with value 12345 cents appears in the deals table as `$123.45`.
  - Editing the name or value and saving updates the row, with the value still formatted as USD.
  - Deleting the deal removes it from the table.
  - An open deal whose close date is in the past carries the late highlight class.

### crm-u4r: accountable/e2e/pipeline.spec.ts
- Scope: six stage columns; a deal card appears in its stage column; a UI stage change moves the card and is confirmed by the deal list (P1–P6).
- Architecture: per-spec ownership row for pipeline.spec.ts; stage determines probability inside UpdateDeal.
- Acceptance:
  - The pipeline shows six stage columns: New, Qualified, Proposal, Negotiation, Won, Lost.
  - A newly created deal's card appears in the column matching its stage.
  - Changing the stage through the UI moves the card to the new column.
  - The deal list, read through the backend.md deal list route, reports the new stage and the stage default probability (New 5, Qualified 20, Proposal 40, Negotiation 70, Won 100, Lost 0).

### crm-vnm: accountable/e2e/dashboard.spec.ts
- Scope: KPIs, follow-ups and recent activity shown; numbers change after a deal or activity is created (H4–H6).
- Architecture: per-spec ownership row for dashboard.spec.ts; GET `/api/dashboard` returns the KPI object.
- Acceptance:
  - After `#nav-dashboard` is clicked, the expected revenue, won this month, open value and open count KPIs are visible and non-empty.
  - Currency KPIs match the USD format `$<digits>.<cents>`.
  - Creating a deal or activity changes the relevant KPI or follow-up count after reloading the dashboard.
  - Overdue and upcoming follow-up lists are rendered.

### crm-48q: accountable/e2e/activities.spec.ts
- Scope: log an activity against a contact or deal, see it in the timeline, see the follow-up on the Dashboard, mark it done (T6).
- Architecture: per-spec ownership row for activities.spec.ts; the activity list filters by `contact_id` and `deal_id` per the backend.md HTTP API Summary.
- Acceptance:
  - Logging an activity against a contact adds it to that contact's timeline.
  - An activity with a follow-up date appears in the Dashboard follow-up list.
  - Marking the activity done updates its state in the timeline.

## Ordering

Dependency order: harness, then auth, then navigation, then organizations, contacts, deals, pipeline, activities, dashboard, and search last because it consumes records created by the others.
