# Test Plan — Accountable (Week 1)

## Requirements → tests

### auth-and-attribution
Requirement: Salted password hashing and opaque session cookies for teammate sign-in (U1–U3).
Level: unit
Test file: accountable/internal/auth/auth_test.go
Bead ID: closed
Phase: auth-and-attribution
Scenarios:
- Correct password verifies; wrong password is rejected.
- Two hashes of the same password differ (salted).
- Unknown session token resolves to no teammate.
Assertions:
- VerifyPassword with the correct password is true; with a wrong password is false.
- HashPassword called twice on the same input returns different strings.

### auth-and-attribution
Requirement: Store validation, stage-probability rule (New 5, Qualified 20, Proposal 40, Negotiation 70, Won 100, Lost 0), and created_by and updated_by attribution (U4–U8).
Level: unit
Test file: accountable/internal/store/store_test.go
Bead ID: closed
Phase: auth-and-attribution
Scenarios:
- UpdateDeal with changed stage stores the stage default and ignores the supplied probability.
- UpdateDeal with unchanged stage stores the supplied probability.
- Empty name, unknown stage, negative valueCents, probability outside 0-100, unknown activity type are rejected.
- Created and updated records carry the acting teammate ID.
Assertions:
- Won stores 100, Lost stores 0, Proposal stores 40.
- Invalid input returns a non-nil error and writes no row.

### auth-and-attribution
Requirement: Auth routes, auth guard, and health endpoint per the SPEC HTTP table (U1–U8).
Level: integration
Test file: accountable/internal/api/handlers_test.go
Bead ID: closed
Phase: auth-and-attribution
Scenarios:
- Login with valid credentials returns 200 with id, email, name, initials and sets accountable_session.
- Login with bad credentials returns 401 with error "invalid email or password".
- Logout returns 204 and clears the cookie; auth me returns 401 without a session.
- Unauthenticated organizations list returns 401; health returns 200 with status ok.
- Create returns 201, validation failure 400, unknown id 404, delete 204.
Assertions:
- Status codes match the SPEC HTTP table exactly.
- Error bodies decode to an error key with a non-empty message.

### search-and-dashboard-api
Requirement: Case-insensitive substring search capped at 10 per category with non-null arrays (K1–K3).
Level: integration
Test file: accountable/internal/api/handlers_test.go
Bead ID: crm-w9y
Phase: search-and-dashboard-api
Scenarios:
- Search query "acme" matches "Acme Corp" case-insensitively.
- More than 10 matches in one category returns exactly 10.
- No matches returns an empty array for each category, not null.
Assertions:
- Response has organizations, contacts and deals keys holding arrays.
- Each array length is at most 10.

### search-and-dashboard-api
Requirement: Enriched dashboard with expected revenue, won this month, stage totals, overdue and upcoming follow-ups (H1–H3).
Level: integration
Test file: accountable/internal/api/handlers_test.go
Bead ID: crm-w9y
Phase: search-and-dashboard-api
Scenarios:
- Expected revenue sums rounded value cents times probability, divided by 100, over open deals, excluding Won and Lost.
- Won this month counts only Won deals closed in the current month.
- Overdue follow-ups are undone activities dated before today; upcoming are today or later; done activities are excluded.
Assertions:
- Response includes expected revenue, won this month, stage breakdown, overdue and upcoming keys.
- Half-up rounding is applied on the whole-number example.

### week1-ui
Requirement: Sign-in view, initials menu with theme toggle and Sign out, top-bar search with 300ms debounce, attribution display, and enriched dashboard and pipeline (N1–N7, T1–T6, P1–P6, H4–H6); client-side logic for initials derivation, search debounce timing, and theme toggling lives in app.js.
Level: unit
Test file: accountable/web/app.test.js
Bead ID: crm-3e1
Phase: week1-ui
Scenarios:
- Initials derivation returns one or two uppercase letters (AR for Alex Rivera, A for a single word, first email letter when name is empty).
- The search debounce helper delays the query by 300ms and fires only the last call within the window.
- The theme toggle helper flips between light and dark values.
- app.js passes the node --check syntax gate (phase verify command).
Assertions:
- Pure helper outputs equal the expected initials, debounce call counts, and theme values.
- Syntax check exits 0 for accountable/web/app.js.

### week1-e2e
Requirement: Playwright suite drives the live server on port 8080 through sign-in and every Week 1 flow with real click and type actions and DOM or API checks (Q1–Q4).
Level: ui
Test file: accountable/e2e/auth.spec.ts
Bead ID: pending
Phase: week1-e2e
Scenarios:
- Valid sign-in opens the dashboard; invalid credentials show "invalid email or password".
- Sign out removes accountable_session and returns to sign-in.
Assertions:
- Visible error text matches the 401 error body.
- Session cookie is set after login and removed after sign out.

### week1-e2e
Requirement: Playwright config wiring (baseURL http://localhost:8080, webServer running cd accountable && go run ./cmd/server) (Q4).
Level: integration
Test file: accountable/e2e/harness.spec.ts
Bead ID: pending
Phase: week1-e2e
Scenarios:
- harness.spec.ts asserts the baseURL and the webServer entry from playwright.config.ts.
Assertions:
- Config baseURL equals http://localhost:8080 and webServer command equals cd accountable && go run ./cmd/server.

### week1-e2e
Requirement: Sign-in view, initials menu with theme toggle and Sign out, and top-bar search debounce exercised through the browser (N1–N7, U1–U8, K4–K6).
Level: ui
Test file: accountable/e2e/navigation.spec.ts
Bead ID: pending
Phase: week1-e2e
Scenarios:
- Submitting valid credentials in the sign-in form reveals the app shell and the initials menu.
- Typing in the top-bar search shows matching results only after the 300ms debounce.
- Clicking the theme toggle changes the theme attribute on the root element.
- Clicking Sign out returns to the sign-in view.
Assertions:
- After submit, the sign-in form is absent from the DOM and the nav is visible.
- No uncaught console or page errors occur during these flows (Q2).

### week1-e2e
Requirement: Search, navigation, section CRUD, and dashboard change flows (N1–N7, K4–K6, T1–T6, P1–P6).
Level: ui
Test file: accountable/e2e/search.spec.ts
Bead ID: pending
Phase: week1-e2e
Scenarios:
- Typing a query into the top-bar search returns organizations, contacts and deals.
- Creating a deal or activity changes the Dashboard numbers.
Assertions:
- Result rows appear in the DOM after the debounce.
- Dashboard values change after the create action.
