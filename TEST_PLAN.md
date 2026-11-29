# Test Plan — Accountable (Week 1)

## Requirements → tests

Test-carrying phases: auth-and-attribution, search-and-dashboard-api, week1-e2e.
Setup-only phase week1-ui is omitted: it owns no test files; its browser behaviour is covered by week1-e2e.

### auth-and-attribution

Requirement: Salted password hashing, opaque session cookies, auth guard, and created_by and updated_by attribution (U1–U8).
Level: unit
Test file: accountable/internal/auth/auth_test.go
Bead ID: closed
Phase: auth-and-attribution
Scenarios:
- Salted hash verifies the correct password and rejects a wrong one.
- Session token resolves to the teammate via UserFromContext; unknown or empty token resolves to no user.
- Sign-out invalidates the session token.
Assertions:
- Hash check returns true for the original password and false otherwise.
- Unknown or empty token yields no user.

Requirement: Store validation and attribution rules; stage probability New 5, Qualified 20, Proposal 40, Negotiation 70, Won 100, Lost 0 (U4–U8).
Level: unit
Test file: accountable/internal/store/store_test.go
Bead ID: closed
Phase: auth-and-attribution
Scenarios:
- A stage outside the six stages is rejected.
- A stage change stores the stage default probability and ignores the supplied value.
- created_by and updated_by are recorded on create and update of organization, contact, deal and activity.
Assertions:
- Invalid stage returns an error.
- Probability equals the stage default after a stage change.
- Attribution fields equal the acting teammate ID.

Requirement: Sign-in, sign-out, current teammate, health route and auth guard over HTTP (U1–U3, U8).
Level: integration
Test file: accountable/internal/api/handlers_test.go
Bead ID: closed
Phase: auth-and-attribution
Scenarios:
- Valid sign-in returns 200 with id, email, name, initials and sets accountable_session; wrong password returns 401 with the invalid email or password error.
- Sign-out returns 204 and clears the cookie; auth-me returns 200 with a session and 401 without.
- Health returns 200 with status ok without a session; other API routes without a session return 401.
- Static serving rejects paths containing dot-dot and returns 404 for missing files.
Assertions:
- Content-Type is application/json; decoded keys match the spec.
- Unauthenticated protected route returns 401 with an error key.

### search-and-dashboard-api

Requirement: Case-insensitive substring search over organizations, contacts and deals, capped at 10 per category, non-null arrays (K1–K3).
Level: integration
Test file: accountable/internal/api/search_test.go
Bead ID: closed
Phase: search-and-dashboard-api
Scenarios:
- A matching term returns matches in each array; a non-matching term returns empty non-null arrays.
- More than 10 matches are capped at 10 per category; matching is case-insensitive.
- Search without a session returns 401.
Assertions:
- Status 200 with application/json.
- Each decoded array is never null and has length at most 10.

Requirement: Dashboard expected revenue, won this month, stage totals, overdue and upcoming follow-ups (H1–H3).
Level: integration
Test file: accountable/internal/api/search_test.go
Bead ID: closed
Phase: search-and-dashboard-api
Scenarios:
- Expected revenue is the half-up rounded sum of value_cents times probability divided by 100 over open deals only.
- Won this month counts only Won deals closed in the current month.
- Overdue counts done false with follow_up before today; upcoming counts follow_up today or later.
- Stage totals include all six stages; dashboard without a session returns 401.
Assertions:
- Numeric fields match hand-computed values from the seeded fixtures.

### week1-e2e

Requirement: Playwright baseURL is http://localhost:8080 and the root page returns 200 (Q2, Q4).
Level: ui
Test file: accountable/e2e/harness.spec.ts
Bead ID: crm-mks
Phase: week1-e2e
Scenarios:
- Config baseURL and webServer command match the spec; the browser loads the root page.
Assertions:
- baseURL equals http://localhost:8080; root status is 200; zero console or page errors.

Requirement: Sign-in form, invalid password error, valid sign-in, initials menu, theme persistence, sign-out (N1–N5, U1–U3, Q2).
Level: ui
Test file: accountable/e2e/auth.spec.ts
Bead ID: crm-bjw
Phase: week1-e2e
Scenarios:
- Wrong password shows the login error; valid credentials show the app shell.
- Theme toggles and persists across reload; sign-out returns to the login view.
Assertions:
- #login-error has text after a wrong password; #app-shell visible after valid sign-in; zero console or page errors.

Requirement: Global search finds created records and clicking a result navigates to its section (K4–K6, Q1, Q2).
Level: ui
Test file: accountable/e2e/search.spec.ts
Bead ID: crm-edf
Phase: week1-e2e
Scenarios:
- Create an organization, contact and deal, then search each name in #global-search.
- Empty query hides #search-results; clicking a result navigates to the matching section.
Assertions:
- #search-results lists each match; active section matches the result type; zero console or page errors.

Requirement: Five nav sections switch on click and the active item is marked (N6, N7, Q2).
Level: ui
Test file: accountable/e2e/navigation.spec.ts
Bead ID: crm-684
Phase: week1-e2e
Scenarios:
- All five nav buttons are visible after sign-in; each click shows its section and marks it active.
Assertions:
- Clicked nav has the active class and the previous one does not; zero console or page errors.

Requirement: Organizations create, edit, delete, and empty state after last delete (T1, T5, Q2).
Level: ui
Test file: accountable/e2e/organizations.spec.ts
Bead ID: crm-3ce
Phase: week1-e2e
Scenarios:
- Create, edit and delete an organization through the UI; empty state after the last delete.
Assertions:
- Row text matches the created then edited name; empty-state element visible after delete.

Requirement: Contacts status filter and create, edit, delete (T1, T3, T5, Q2).
Level: ui
Test file: accountable/e2e/contacts.spec.ts
Bead ID: crm-ce2
Phase: week1-e2e
Scenarios:
- Filter by Lead, Qualified, Customer and All; create, edit and delete a contact.
Assertions:
- #contact-filter changes visible rows; created, edited and deleted rows match expected state.

Requirement: Deals create, edit, delete; USD value rendering; late open deals highlighted (T4, Q2).
Level: ui
Test file: accountable/e2e/deals.spec.ts
Bead ID: crm-yi8
Phase: week1-e2e
Scenarios:
- Create a deal through the form; value cell renders in USD format.
- A late open deal row carries the highlight class; edit a stage and delete the deal.
Assertions:
- Value text matches the USD pattern; highlight class present on late open rows; deleted row is gone; zero console or page errors.

Requirement: Six pipeline stage columns; card moves on stage change and the deal list confirms it (P1–P6, Q2).
Level: ui
Test file: accountable/e2e/pipeline.spec.ts
Bead ID: crm-u4r
Phase: week1-e2e
Scenarios:
- Six stage columns are visible; a deal appears in its stage column; a UI stage change moves the card.
Assertions:
- Six columns attached; deal list API reflects the new stage; zero console or page errors.

Requirement: Activities logged, shown in timeline and Dashboard follow-ups, markable done (T6, Q2).
Level: ui
Test file: accountable/e2e/activities.spec.ts
Bead ID: crm-48q
Phase: week1-e2e
Scenarios:
- Log an activity; it appears in the timeline and as a Dashboard follow-up; mark it done.
Assertions:
- Timeline text matches; done state confirmed; zero console or page errors.

Requirement: Dashboard KPIs, follow-ups and numbers change after a create (H4–H6, Q2).
Level: ui
Test file: accountable/e2e/dashboard.spec.ts
Bead ID: crm-vnm
Phase: week1-e2e
Scenarios:
- KPI elements render; creating a deal or activity changes the open count or open value.
Assertions:
- Dashboard KPI elements are non-empty; stage totals are attached; zero console or page errors.
