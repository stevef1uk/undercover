# Test Plan — Accountable (Week 1)

## Requirements → tests

Test-carrying phases: auth-and-attribution, search-and-dashboard-api, week1-e2e.
Setup-only phase week1-ui is omitted: it owns no test files. Its browser behaviour is covered by the week1-e2e section.

### auth-and-attribution
Requirement: Teammate sign-in, sessions, auth guard, and created_by and updated_by attribution (U1 through U8), with stage probabilities New 5, Qualified 20, Proposal 40, Negotiation 70, Won 100, Lost 0 (SPEC backend.md).
Level: unit
Test file: accountable/internal/auth/auth_test.go
Bead ID: completed
Phase: auth-and-attribution
Scenarios:
- Salted password hash verifies the correct password and rejects a wrong one.
- Session token issued on sign-in resolves to the teammate through UserFromContext; an unknown or empty token resolves to no user.
- Sign-out invalidates the session token.
- Store layer (accountable/internal/store/store_test.go) rejects a deal stage outside the six stages and sets probability from the stage default when the stage changes.
- Store layer records created_by and updated_by on create and update of organization, contact, deal and activity.
- Handler layer (accountable/internal/api/handlers_test.go, httptest on temporary SQLite with InitSchema): sign-in returns 200 with id, email, name, initials and sets the accountable_session cookie; wrong password returns 401 with the invalid email or password error.
- Handler layer: sign-out returns 204 and clears the cookie; the auth-me route returns 200 with a session and 401 without.
- Handler layer: the health route returns 200 with status ok without a session; any other API route without a session returns 401.
- Static serving rejects paths containing dot-dot and returns 404 for missing files.
Assertions:
- Hash check returns true for the original password and false otherwise.
- Sign-in status is 200 or 401 exactly as specified, with Content-Type application-json and decoded JSON keys id, email, name, initials.
- Stage update response probability equals the stage default regardless of the supplied value.
- Unauthenticated protected route status is 401 with a decoded error key.

### search-and-dashboard-api
Requirement: The search route is a case-insensitive substring match over organizations, contacts and deals, capped at 10 per category with non-null arrays; the dashboard route returns expected revenue, won this month, stage totals and overdue and upcoming follow-ups (K1 through K3, H1 through H3).
Level: integration
Test file: accountable/internal/api/search_test.go
Bead ID: completed
Phase: search-and-dashboard-api
Scenarios:
- Search with a matching term returns matching organizations, contacts and deals in their arrays.
- Search with no match returns empty non-null arrays for all three keys.
- Search caps each category at 10 results when more than 10 match.
- Search matching is case-insensitive.
- Expected revenue equals round of value_cents times probability divided by 100, summed over open deals only (excluding Won and Lost), with half-up rounding.
- Won this month counts only Won deals closed in the current month.
- Overdue follow-ups count activities with done false and follow_up strictly before today; upcoming counts follow_up today or later.
- Stage totals include all six stages.
- Search and dashboard routes without a session return 401.
Assertions:
- Status is 200 and Content-Type is application-json.
- Decoded organizations, contacts and deals are JSON arrays, never null, with length at most 10.
- Dashboard numeric fields match fixtures computed by hand for the seeded data.

### week1-e2e
Requirement: Harness: Playwright baseURL is http://localhost:8080 and GET / returns 200 in the browser (Q2, Q4).
Level: ui
Test file: accountable/e2e/harness.spec.ts
Bead ID: crm-mks
Phase: week1-e2e
Scenarios:
- Config baseURL is http://localhost:8080 and webServer command is `cd accountable && go run ./cmd/server`.
- Browser loads GET / and the app shell is present.
Assertions:
- config.use.baseURL equals http://localhost:8080.
- Root page response status is 200.
- Zero console or page errors.

### week1-e2e
Requirement: Sign-in form, invalid password error, valid sign-in, initials menu, theme toggle persistence and sign-out (N1-N5, U1-U3, Q2).
Level: ui
Test file: accountable/e2e/auth.spec.ts
Bead ID: crm-bjw
Phase: week1-e2e
Scenarios:
- Wrong password submitted through the sign-in form shows the login error and keeps the login view.
- Valid alex@accountable.local / password123 submitted through the form shows the app shell.
- Initials menu opens, theme toggles light and dark, and the choice persists across reload.
- Sign out returns to the login view.
Assertions:
- `#login-error` text is visible after a wrong password; `#login-view` stays visible.
- `#app-shell` is visible and `#login-view` is hidden after valid sign-in.
- Theme attribute flips on toggle and remains after reload.
- `#login-view` is visible after sign-out.
- Zero console or page errors.

### week1-e2e
Requirement: Global search finds a created organization, contact and deal, and clicking a result navigates to its section (K4-K6, Q1, Q2).
Level: ui
Test file: accountable/e2e/search.spec.ts
Bead ID: crm-edf
Phase: week1-e2e
Scenarios:
- Create an organization, contact and deal through the UI, then type each name into `#global-search`.
- Empty query hides the `#search-results` list.
- Clicking an organization, contact or deal result navigates to the matching section.
- Results appear after the 300ms debounce.
Assertions:
- `#search-results` lists the organization, contact and deal matches.
- Results list is hidden for an empty query.
- Active section after click matches the result type.
- Zero console or page errors.

### week1-e2e
Requirement: Navigation exposes five sections, each click switches the visible section, and the active nav item is marked (N6, N7, Q2).
Level: ui
Test file: accountable/e2e/navigation.spec.ts
Bead ID: crm-684
Phase: week1-e2e
Scenarios:
- After sign-in all five nav buttons are visible.
- Clicking each nav button shows its section and marks it active.
- Switching sections removes the active mark from the previous nav item.
Assertions:
- `#nav-dashboard`, `#nav-organizations`, `#nav-contacts`, `#nav-deals` and `#nav-pipeline` are visible.
- Clicked nav button has the active class; the previous one does not.
- Zero console or page errors.

### week1-e2e
Requirement: Organizations can be created, edited and deleted through the UI, with an empty state after the last delete (T1, T5, Q2).
Level: ui
Test file: accountable/e2e/organizations.spec.ts
Bead ID: crm-3ce
Phase: week1-e2e
Scenarios:
- Create an organization through the form and see its row in the organizations table.
- Edit the name and see the updated row.
- Delete the organization and confirm the row is removed.
- After the last delete the empty state is visible.
Assertions:
- Row text matches the created, then edited, name.
- Row count drops after delete.
- Empty-state element is visible after the last delete.
- Zero console or page errors.

### week1-e2e
Requirement: Contacts support the status filter (All, Lead, Qualified, Customer) and create, edit and delete (T1, T3, T5, Q2).
Level: ui
Test file: accountable/e2e/contacts.spec.ts
Bead ID: crm-ce2
Phase: week1-e2e
Scenarios:
- Create a contact through the form and see it listed.
- Filter by Lead, Qualified and Customer and confirm the subset; All shows every contact.
- Edit and delete a contact and confirm the row changes.
Assertions:
- `#contact-filter` selection changes the visible rows.
- Created, edited and deleted contact rows match the expected state.
- Zero console or page errors.

### week1-e2e
Requirement: Deals can be created, edited and deleted; value renders as USD; late open deals are highlighted (T4, Q2).
Level: ui
Test file: accountable/e2e/deals.spec.ts
Bead ID: crm-yi8
Phase: week1-e2e
Scenarios:
- Create a deal through the form and see it in the deals table.
- Value cell renders in USD currency format.
- A late open deal row carries the highlight class.
- Edit a deal stage and confirm the table reflects it; delete the deal and confirm the row is gone.
Assertions:
- Value cell text matches the USD currency pattern.
- Late open deal row has the highlight class.
- Row is removed after delete.
- Zero console or page errors.

### week1-e2e
Requirement: Pipeline shows six stage columns; a deal card moves on a UI stage change and the deal list route confirms it (P1-P6, Q2).
Level: ui
Test file: accountable/e2e/pipeline.spec.ts
Bead ID: crm-u4r
Phase: week1-e2e
Scenarios:
- Six stage columns are visible on the pipeline section.
- A deal created in a stage appears as a card in that column.
- Moving the card to another stage in the UI changes the stage shown in the deal list route.
Assertions:
- Six stage column elements are attached and visible.
- Card appears in the matching stage column.
- Deal list API response reflects the new stage after the move.
- Zero console or page errors.

### week1-e2e
Requirement: Activities are logged against a contact or deal, appear in the timeline, show as a Dashboard follow-up, and can be marked done (T6, Q2).
Level: ui
Test file: accountable/e2e/activities.spec.ts
Bead ID: crm-48q
Phase: week1-e2e
Scenarios:
- Log an activity against a contact or deal through the UI.
- The activity appears in the timeline.
- A follow-up dated today or earlier appears in the Dashboard follow-up list.
- Mark the activity done and confirm its done state.
Assertions:
- Timeline entry text matches the logged activity.
- Dashboard follow-up list contains the activity before it is marked done.
- Done state is confirmed after marking done.
- Zero console or page errors.

### week1-e2e
Requirement: Dashboard shows KPIs, follow-ups and recent activity, and the numbers change after a deal or activity is created (H4-H6, Q2).
Level: ui
Test file: accountable/e2e/dashboard.spec.ts
Bead ID: crm-vnm
Phase: week1-e2e
Scenarios:
- Dashboard KPI elements render with content after navigation.
- Creating a deal or activity changes the open count or open value.
- Stage totals section is attached.
Assertions:
- `#dash-expected-revenue`, `#dash-won-month`, `#dash-open-value` and `#dash-open-count` have non-empty content.
- `#dash-stage-totals` is attached.
- KPI values change after the create action.
- Zero console or page errors.

## Coverage summary
- Requirements covered: U1 through U8, K1 through K3, H1 through H3 (Go unit and integration); N1 through N7, K4 through K6, T1 through T6, P1 through P6, H4 through H6, Q1 through Q4 (Playwright ui).
- Levels: unit 1 section, integration 1 section, ui 1 section.
- week1-ui: setup-only, no test-carrying section. Its verify command is a regression gate plus node --check.
