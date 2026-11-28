# Test Plan — Accountable (Week 1)

## Requirements → tests

### auth-and-attribution
Requirement: Teammate sign-in with salted password hashing, opaque session cookies, /api/auth/* routes, auth guard on other /api/* routes, public /api/health, four seeded teammates, created_by/updated_by attribution, and stage probabilities 5/20/40/70/100/0 (SPEC U1–U8).
Level: unit
Test file: accountable/internal/auth/auth_test.go
Bead ID: crm-6h4
Phase: auth-and-attribution
Scenarios:
- A correct password verifies; a wrong password is rejected.
- Two hashes of the same password differ (salt applied).
- Two sessions for one user receive different random tokens, not user IDs.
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
- Each test uses its own temporary SQLite file.
Assertions:
- Each invalid input returns a non-nil error.
- Stored probability equals the stage default after a stage change.
- Stored probability equals the supplied value when the stage is unchanged.
- users and sessions exist, and entity tables have created_by and updated_by, checked via sqlite metadata.

Level: integration
Test file: accountable/internal/api/handlers_test.go
Bead ID: crm-5za
Phase: auth-and-attribution
Scenarios:
- Login with valid credentials returns 200 with id, email, name, initials and sets accountable_session; wrong credentials return 401 with the error body.
- Logout returns 204 and clears the cookie.
- Unauthenticated /api/contacts returns 401; /api/health returns 200 {"status":"ok"}.
- Create returns 201, validation failure returns 400, unknown id returns 404, delete returns 204.
- Static serving returns 404 for missing files and rejects paths containing "..".
- Created and updated records carry the caller's teammate ID in created_by and updated_by.
Assertions:
- Status codes match the SPEC HTTP table exactly.
- Decoded JSON keys and values match; error bodies are {"error":"..."}.
- Cookie name and clearing behaviour are asserted from response headers.

### search-and-dashboard-api
Requirement: GET /api/search?q= returns case-insensitive substring matches capped at 10 per category with non-null arrays; GET /api/dashboard returns expected revenue, won this month, stage totals and overdue/upcoming follow-ups (SPEC K1–K3, H1–H3).
Level: integration
Test file: accountable/internal/api/handlers_test.go
Bead ID: pending (search-and-dashboard-api beads not yet created)
Phase: search-and-dashboard-api
Scenarios:
- A matching substring returns matches in organizations, contacts and deals.
- No matches returns empty non-null arrays.
- More than 10 matches in one category are capped at 10.
- Expected revenue equals the sum of round(value_cents * probability / 100) over open deals, rounding half-up.
- Won-this-month and follow-up counts respect the done flag and date boundaries.
Assertions:
- GET /api/search returns 200 with keys organizations, contacts and deals, each an array and never null.
- Array lengths are at most 10.
- Dashboard numeric fields equal values computed from seeded fixtures.

### week1-e2e-harness
Requirement: Playwright runs against http://localhost:8080 and starts the Go server through its webServer entry (SPEC Q4).
Level: integration
Test file: accountable/e2e/auth.spec.ts
Bead ID: pending (week1-e2e-harness beads not yet created)
Phase: week1-e2e-harness
Scenarios:
- The Playwright run starts the server via webServer and reaches baseURL.
Assertions:
- Requests to http://localhost:8080 reach the running server.
- npx playwright --version exits 0 after npm install --ignore-scripts.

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
Bead ID: pending (week1-e2e beads not yet created)
Phase: week1-e2e
Scenarios:
- All five nav items are visible; each switches the visible section and marks itself active.
Assertions:
- Exactly one section is visible after each click.
- The clicked nav item carries the active state.
