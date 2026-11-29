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
Requirement: Chromium E2E coverage of sign-in, theme, initials menu, global search, navigation, the five sections, and the dashboard and pipeline behaviour, with zero console or page errors (N1 through N7, T1 through T6, P1 through P6, H4 through H6, K4 through K6, Q1 through Q4).
Level: ui
Test file: accountable/e2e/auth.spec.ts
Bead ID: pending (created by planning; implementation bead for week1-e2e)
Phase: week1-e2e
Scenarios:
- Sign-in form: invalid password shows an error; valid sign-in with alex at accountable.local and password123 shows the initials menu.
- Initials menu: opens, toggles theme between light and dark, theme persists across reload, and Sign out returns to the sign-in view.
- Search (accountable/e2e/search.spec.ts): create an organization, contact and deal, type in the top-bar search, observe debounced results, click a result and land on its section.
- Navigation (accountable/e2e/navigation.spec.ts): five nav items visible; each click switches the section; the active item is marked.
- Organizations, contacts and deals: create, edit and delete through the UI; contact status filter with All, Lead, Qualified and Customer; deal value rendered as USD; late open deals highlighted.
- Pipeline: six stage columns visible; a changed deal moves its card and the deal list route confirms the new stage.
- Activities and dashboard: log an activity, see it in the timeline, see the follow-up on the dashboard, mark it done; KPI numbers change after a deal or activity is created.
- Harness (accountable/e2e/harness.spec.ts): configured baseURL is localhost port 8080 and the root page returns 200 in the browser.
- Every spec performs a real click, submit or type followed by a DOM or API state check and asserts zero console or page errors.
Assertions:
- Visible text, roles and labels match the expected DOM state after each action.
- The deal list API response reflects the stage change made in the UI.
- Console and page error listeners record zero errors across each flow.
- A missing major section causes at least one test failure.

## Coverage summary
- Requirements covered: U1 through U8, K1 through K3, H1 through H3 (Go unit and integration); N1 through N7, K4 through K6, T1 through T6, P1 through P6, H4 through H6, Q1 through Q4 (Playwright ui).
- Levels: unit 1 section, integration 1 section, ui 1 section.
- week1-ui: setup-only, no test-carrying section. Its verify command is a regression gate plus node --check.
