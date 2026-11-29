# Implementation plan: phase week1-e2e

Active phase: week1-e2e. All ten Playwright specs under `accountable/e2e/` drive the live server at `http://localhost:8080` through real click, submit or type actions, then check DOM or API state. Phase verify: `cd accountable && go test ./... && npx playwright test`.

Sign-in fixture: `alex@accountable.local` / `password123`, seeded by `seedTeammates` in `accountable/cmd/server/main.go`. Only auth.spec.ts signs in through the UI form directly. Every other spec calls a shared `signIn(page)` helper first (fill `#login-email`, fill `#login-password`, click `#login-submit`, wait for `#app-shell`). Every `/api/*` route except health and sign-in returns 401 without a session, and the app shell is hidden before sign-in.

## Review amendments

- Any spec calling `page.request` POST, PUT or DELETE on `/api/*` calls `signIn(page)` first (deals, organizations, pipeline, activities, search).
- Any spec clicking `#nav-*` calls `signIn(page)` first (navigation, pipeline).
- Search empty query: `#search-results li` count is 0. `#search-results` itself need not be hidden.
- Activities: a follow-up dated today or earlier must render in `#dash-upcoming`. If it stays empty, that is an app.js defect owned by week1-ui; report it through the failure path and do not weaken the assertion.
- crm-vnm (dashboard) acceptance is unchanged; the phase closes only after the full verify passes.

## Bead map

### crm-mks: accountable/e2e/harness.spec.ts
- Scope: assert the config in `accountable/playwright.config.ts`.
- Acceptance: `use.baseURL` is `http://localhost:8080`; webServer runs `go run ./cmd/server` from `accountable`; `GET /` returns 200 with `#login-view` present; no console or page errors.

### crm-bjw: accountable/e2e/auth.spec.ts
- Scope: sign-in form, wrong password error, valid sign-in, initials menu, theme persistence, sign-out (N1–N5, U1–U3).
- Acceptance: valid sign-in shows `#app-shell` and hides `#login-view`; wrong password shows non-empty `#login-error`; `#user-menu-button` shows initials; theme survives `page.reload()`; `#signout-button` returns to `#login-view`.

### crm-edf: accountable/e2e/search.spec.ts
- Scope: top-bar search finds a created organization, contact and deal; clicking a result navigates (K4–K6).
- Acceptance: after `signIn(page)`, create one org, contact and deal with a unique stamp; typing the stamp into `#global-search` lists all three in `#search-results li`; each result click activates its section; a non-matching query leaves `#search-results li` at 0.

### crm-684: accountable/e2e/navigation.spec.ts
- Scope: five nav items visible, each switches the section, active item marked.
- Acceptance: `signIn(page)` precedes nav clicks; all five `#nav-*` visible; each click activates its `#section-*` and marks `active` on the nav item; `#nav-dashboard` returns to the dashboard.

### crm-3ce: accountable/e2e/organizations.spec.ts
- Scope: create, edit, delete an organization; empty state after last delete (T1, T5).
- Acceptance: `signIn(page)` precedes `page.request` POST to `/api/organizations` (201, not 401); unique name appears in the table; edit replaces the name; delete removes the row; empty state shows after the last delete.

### crm-ce2: accountable/e2e/contacts.spec.ts
- Scope: status filter All, Lead, Qualified, Customer; create, edit, delete a contact (T1, T3, T5).
- Acceptance: contact created via the API (201) appears in `#contact-table-body`; `#contact-filter` narrows to it; each status filter shows only matching contacts; edit and delete update the table.

### crm-yi8: accountable/e2e/deals.spec.ts
- Scope: create, edit, delete a deal; USD rendering; late open deals highlighted (T4).
- Acceptance: `signIn(page)` precedes POST `/api/deals` (201, not 401); value 12345 cents shows as `$123.45`; edit keeps USD format; delete removes the row; a past-due open deal carries the late class.

### crm-u4r: accountable/e2e/pipeline.spec.ts
- Scope: six stage columns; card in its stage column; UI stage change moves the card and is confirmed by the deal list (P1–P6).
- Acceptance: `signIn(page)` precedes `#nav-pipeline` and POST `/api/deals`; columns New, Qualified, Proposal, Negotiation, Won, Lost; a stage change moves the card; the deal list reports the new stage and its default probability (5/20/40/70/100/0).

### crm-vnm: accountable/e2e/dashboard.spec.ts
- Scope: KPIs, follow-ups and recent activity shown; numbers change after a deal or activity is created (H4–H6).
- Acceptance: after `#nav-dashboard`, expected revenue, won this month, open value and open count are visible and non-empty; currency KPIs match `$<digits>.<cents>`; overdue and upcoming lists render; closure gated on full phase verify.

### crm-48q: accountable/e2e/activities.spec.ts
- Scope: log an activity against a contact or deal, see it in the timeline, see the follow-up on the Dashboard, mark it done (T6).
- Acceptance: `signIn(page)` precedes POST `/api/activities`; a logged activity appears in the contact timeline; a follow-up dated today or earlier appears in `#dash-upcoming`; marking it done updates its timeline state.
