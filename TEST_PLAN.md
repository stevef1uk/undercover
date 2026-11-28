# Test Plan — Accountable (Week 1)

## Requirements → tests

### auth-and-attribution
Requirement: Teammate sign-in and attribution (U1–U8): salted password hashing, opaque session cookie, /api/auth login, logout and me, auth guard on all other /api/* routes, public /api/health, created_by/updated_by on every create and update, stage probabilities 5/20/40/70/100/0.
Level: unit
Test file: accountable/internal/auth/auth_test.go
Bead ID: closed
Phase: auth-and-attribution
Scenarios:
- Password hash verifies the correct password and rejects a wrong one; hashing the same password twice yields different hashes (salt)
- Session tokens are opaque and distinct per login; UserFromContext returns nil when no session is present
Assertions:
- VerifyPassword(correct) is true and VerifyPassword(wrong) is false
- Two generated session tokens are non-empty and not equal

### auth-and-attribution
Requirement: Store validation and the stage-to-probability rule owned by UpdateDeal (5/20/40/70/100/0); created_by and updated_by recorded on create and update.
Level: unit
Test file: accountable/internal/store/store_test.go
Bead ID: closed
Phase: auth-and-attribution
Scenarios:
- Name length, stage set, status set, valueCents >= 0, probability 0–100 and activity type set are enforced
- Changing stage replaces the supplied probability with the stage default; unchanged stage stores the supplied probability
- Create and update record created_by and updated_by teammate IDs
Assertions:
- Invalid input returns an error and writes no row
- Stored probability equals the stage default after a stage change

### auth-and-attribution
Requirement: HTTP auth routes and guard: POST /api/auth/login 200 or 401, POST /api/auth/logout 204, GET /api/auth/me 200 or 401, GET /api/health 200, unauthenticated /api/* returns 401, CRUD status codes 201/200/204/400/404 with JSON error bodies.
Level: integration
Test file: accountable/internal/api/handlers_test.go
Bead ID: closed
Phase: auth-and-attribution
Scenarios:
- Valid login sets accountable_session; invalid login returns 401 with "invalid email or password"
- Logout returns 204 and clears the cookie; /api/auth/me then returns 401
- Protected route without cookie returns 401; /api/health returns {"status":"ok"}
- Static path containing .. is rejected; missing static file returns 404
Assertions:
- Status codes match the SPEC route table
- Error bodies decode as {"error":"..."}; login body includes id, email, name, initials

### search-and-dashboard-api
Requirement: GET /api/search?q= (K1–K3): case-insensitive substring match across organizations, contacts and deals, at most 10 per category, non-null arrays.
Level: integration
Test file: accountable/internal/api/search_test.go
Bead ID: closed
Phase: search-and-dashboard-api
Scenarios:
- Query matches organization, contact and deal names regardless of case
- More than 10 matches are capped at 10 per category; no match returns empty arrays, not null
- Missing or empty q returns 200 with empty non-null arrays
Assertions:
- Response keys are organizations, contacts and deals, each a non-null array of length <= 10
- Matching is case-insensitive substring

### search-and-dashboard-api
Requirement: GET /api/dashboard enriched (H1–H3): expected revenue = round(value_cents * probability / 100) over open deals, won this month, stage totals, overdue and upcoming follow-ups.
Level: integration
Test file: accountable/internal/api/search_test.go
Bead ID: closed
Phase: search-and-dashboard-api
Scenarios:
- Open deals contribute to expected revenue with half-up rounding; Won and Lost are excluded
- Overdue is done=false with follow_up before today; upcoming is done=false with follow_up today or later
- Empty database returns zero totals and an empty stage breakdown
Assertions:
- Expected revenue, won-this-month, overdue and upcoming counts equal values computed from seeded fixtures
- Response is 200 and decodes as the KPI object

### week1-ui
Requirement: Frontend shell (N1–N7, K4–K6, T1–T6, P1–P6, H4–H6): GET / serves index.html with sign-in form, initials menu, theme toggle, top-bar search and the five nav items; app.js passes node --check; playwright.config.ts targets http://localhost:8080.
Level: ui
Test file: accountable/e2e/harness.spec.ts
Bead ID: crm-hx3
Phase: week1-ui
Scenarios:
- Served page at / returns 200 and the browser loads the Dashboard shell
- Playwright baseURL and webServer configuration match the Go entrypoint
Assertions:
- GET / returns 200 and the page exposes the sign-in form, nav items and search input by role
- No uncaught console or page errors on load

### week1-e2e
Requirement: Week 1 end-to-end flows (U1–U8, K1–K6, N1–N7, T1–T6, P1–P6, H1–H6, Q1–Q4) driven through real clicks, typing and submits with DOM or API state checks.
Level: ui
Test file: accountable/e2e/auth.spec.ts
Bead ID: pending
Phase: week1-e2e
Scenarios:
- auth.spec.ts: sign in with a seeded teammate, see initials menu, toggle theme, sign out
- search.spec.ts: type in top-bar search, debounce 300ms, click a result and land on the record
- navigation.spec.ts: five nav items switch sections and the active item is marked
- organizations, contacts, deals, pipeline, activities, dashboard specs: create, edit, delete and state changes verified in DOM and API
Assertions:
- Failed login shows "invalid email or password" in the DOM
- Search results appear after the debounce; dashboard numbers change after a deal or activity is created
- Zero uncaught console or page errors in Chromium across flows
