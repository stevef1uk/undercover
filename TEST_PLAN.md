# Test Plan — Accountable (Week 1)

## Requirements → tests

### auth-and-attribution
Requirement: Teammate sign-in with salted password hashing, opaque session cookies, auth routes (login, logout, me), auth guard, public health route, four seeded teammates, created_by/updated_by attribution, stage probabilities 5/20/40/70/100/0 (SPEC U1–U8).
Level: unit
Test file: accountable/internal/auth/auth_test.go
Bead ID: crm-6h4
Phase: auth-and-attribution
Scenarios:
- A correct password verifies; a wrong password is rejected.
- Two hashes of the same password differ (salt applied).
- Two sessions for one user receive different random tokens.
- Initials: "Alex Rivera" gives AR, "Sam" gives S, empty name with "pat@x.com" gives P.
- UserFromContext returns false on a context with no user.
Assertions:
- Verify and hash functions return the expected result for each case.
- Session tokens are non-empty and differ between sessions.
- Initials match the expected strings exactly.

Level: unit
Test file: accountable/internal/store/store_test.go
Bead ID: crm-45o
Phase: auth-and-attribution
Scenarios:
- Invalid name length, stage, status, negative valueCents, probability outside 0-100, and activity type are each rejected.
- Moving a deal to Won stores 100; moving it to Lost stores 0.
- Updating a deal without a stage change keeps the supplied probability.
- InitSchema run twice on the same file returns nil both times.
Assertions:
- Each invalid input returns a non-nil error.
- Stored probability equals the stage default after a stage change.
- Stored probability equals the supplied value when the stage is unchanged.
- users and sessions exist, and entity tables have created_by and updated_by.

Level: integration
Test file: accountable/internal/api/handlers_test.go
Bead ID: crm-5za
Phase: auth-and-attribution
Scenarios:
- Login with valid credentials returns 200 with id, email, name, initials and sets accountable_session; wrong credentials return 401.
- Logout returns 204 and clears the cookie.
- Unauthenticated contacts list returns 401; health route returns 200 with status ok.
- Create returns 201, validation failure returns 400, unknown id returns 404, delete returns 204.
- Static serving returns 404 for missing files and rejects paths containing "..".
Assertions:
- Status codes match the SPEC HTTP table.
- Error bodies are an object with an error key.
- Cookie name and clearing behaviour are asserted from response headers.

### search-and-dashboard-api
Requirement: Search endpoint (search route with q) returns case-insensitive substring matches across organizations, contacts and deals, capped at 10 per category with non-null arrays (SPEC K1–K3).
Level: integration
Test file: accountable/internal/api/handlers_test.go
Bead ID: crm-5za (search owner: crm-w9y in search.go)
Phase: search-and-dashboard-api
Scenarios:
- A matching substring returns matches in organizations, contacts and deals (K1).
- Matching is case-insensitive (K2).
- No matches returns empty non-null arrays (K3).
- More than 10 matches in one category are capped at 10.
- Empty or missing q returns three empty arrays with status 200.
Assertions:
- Search route returns 200 with keys organizations, contacts and deals, each an array, never null.
- Array lengths are at most 10.

Requirement: Dashboard expected revenue equals the sum of round(value_cents times probability divided by 100) over open deals, rounding half-up (SPEC H1).
Level: integration
Test file: accountable/internal/api/handlers_test.go
Bead ID: crm-kqr (store.go dashboard enrichment), crm-4kp (handlers.go route); both are closed and must be reopened or reassigned before this row can run
Phase: search-and-dashboard-api
Scenarios:
- Open deals (New through Negotiation) contribute the rounded product of value cents and probability each.
- A value that yields x.5 cents rounds half-up.
- Won and Lost deals are excluded.
- An empty deal table gives 0.
Assertions:
- expected_revenue equals the sum computed from seeded fixtures.

Requirement: Dashboard won-this-month total (SPEC H2).
Level: integration
Test file: accountable/internal/api/handlers_test.go
Bead ID: crm-kqr, crm-4kp (reopen required, as above)
Phase: search-and-dashboard-api
Scenarios:
- A Won deal with a close date in the current calendar month is counted.
- Won deals from the previous or next month are not counted.
- Lost deals are not counted.
Assertions:
- won_this_month equals the fixture total for the current month.

Requirement: Dashboard overdue and upcoming follow-ups (SPEC H3; overdue strictly before today, upcoming today or later, done respected).
Level: integration
Test file: accountable/internal/api/handlers_test.go
Bead ID: crm-kqr, crm-4kp (reopen required, as above)
Phase: search-and-dashboard-api
Scenarios:
- An undone activity with follow_up yesterday is overdue.
- An undone activity with follow_up today is upcoming, not overdue.
- A done activity is excluded from both counts.
- An empty follow_up is excluded from both counts.
Assertions:
- overdue and upcoming counts match the boundary fixtures.

Requirement: Stage totals for all six stages match seeded fixtures (SPEC H1–H3 stage breakdown).
Level: integration
Test file: accountable/internal/api/handlers_test.go
Bead ID: crm-kqr, crm-4kp (reopen required, as above)
Phase: search-and-dashboard-api
Scenarios:
- Each of New, Qualified, Proposal, Negotiation, Won and Lost reports its seeded count and value.
Assertions:
- Stage totals equal the fixture values for all six stages.

Requirement: Search and dashboard responses are valid JSON with status 200 on seeded fixtures.
Level: integration
Test file: accountable/internal/api/handlers_test.go
Bead ID: crm-5za
Phase: search-and-dashboard-api
Scenarios:
- Search and dashboard responses use the same seeded fixtures as the rows above.
Assertions:
- Status is 200 and the response is valid JSON for both routes.

### week1-e2e-harness
Requirement: Playwright runs against the local app address on port 8080 and starts the Go server through its webServer entry (SPEC Q4).
Level: integration
Test file: accountable/e2e/auth.spec.ts
Bead ID: pending (week1-e2e-harness beads not yet created)
Phase: week1-e2e-harness
Scenarios:
- The Playwright run starts the server via webServer and reaches the configured base URL.
Assertions:
- Requests to the local app on port 8080 reach the running server.
- Playwright version check exits 0 after npm install --ignore-scripts with ignore-scripts.

### week1-e2e
Requirement: Chromium Playwright E2E covers sign-in, search, navigation, CRUD, pipeline, activities and dashboard with real click/type actions and DOM or API state checks, and no uncaught console errors (SPEC Q1–Q4, N1–N7, K4–K6, T1–T6, P1–P6, H4–H6).
Level: ui
Test file: accountable/e2e/auth.spec.ts
Bead ID: pending (week1-e2e beads not yet created)
Phase: week1-e2e
Scenarios:
- Sign in with a seeded teammate, sign out via the user menu, and a wrong password shows an error.
Assertions:
- After submitting the sign-in form, the initials menu is visible in the DOM.
- The wrong-password error message appears in the DOM.
- No uncaught console or page errors.

Level: ui
Test file: accountable/e2e/search.spec.ts
Bead ID: pending (week1-e2e beads not yet created)
Phase: week1-e2e
Scenarios:
- Typing in the top-bar search returns matching organizations, contacts and deals after the 300ms debounce.
- Selecting a result navigates to its section.
Assertions:
- Result rows appear in the DOM after typing.
- The search request is issued once per debounce window, not once per keystroke.

Level: ui
Test file: accountable/e2e/navigation.spec.ts
Bead ID: pending (week1-e2e beads not yet created; crm-dt8 and crm-wwu are the week1-ui markup and style beads)
Phase: week1-e2e
Scenarios:
- Clicking each of the five nav items shows only that section; the active nav item carries the active marker.
Assertions:
- Five nav items are visible by role and each click changes the visible section in the DOM.

Level: ui
Test file: accountable/e2e/dashboard.spec.ts
Bead ID: pending (week1-e2e beads not yet created; crm-5ya renders the dashboard)
Phase: week1-e2e
Scenarios:
- The dashboard shows pipeline value, expected revenue, won this month, follow-up counts and the stage breakdown.
- Summary numbers update after a deal or activity is created through the UI.
Assertions:
- Summary numbers in the DOM equal the values returned by /api/dashboard after a real create action.
