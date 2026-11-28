# Test Plan — Accountable (Week 1)

## Requirements → tests

### auth-and-attribution
Requirement: Teammate sign-in, sessions, auth guard, public /api/health, created_by/updated_by attribution, and stage probability rule (U1–U8).
Level: integration
Test file: accountable/internal/api/handlers_test.go
Bead ID: closed
Phase: auth-and-attribution
Scenarios:
- POST /api/auth/login with valid credentials returns 200 with id, email, name, initials and sets accountable_session
- POST /api/auth/login with a bad password returns 401 with error "invalid email or password"
- POST /api/auth/logout returns 204 and clears the session cookie
- GET /api/auth/me returns 200 with a valid session and 401 without one
- GET /api/health returns 200 {"status":"ok"} without a session
- Any other /api/* route without a session returns 401
Assertions:
- Status codes are 200, 204, 401 as specified
- Decoded JSON keys and values match the login payload; error body is {"error":"..."}
- Set-Cookie for accountable_session is present on login and expired on logout

### search-and-dashboard-api
Requirement: GET /api/search?q= is a case-insensitive substring match capped at 10 per category, and GET /api/dashboard is enriched with KPIs (K1–K3, H1–H3).
Level: integration
Test file: accountable/internal/api/search_test.go
Bead ID: closed
Phase: search-and-dashboard-api
Scenarios:
- Search matches organizations, contacts and deals case-insensitively
- Search returns at most 10 results per category
- Empty result sets return non-null empty arrays
- Dashboard returns expected revenue, won this month, stage totals, overdue and upcoming follow-ups
Assertions:
- Arrays are JSON arrays, never null
- Expected revenue equals sum of round(value_cents * probability / 100) over open deals
- Overdue follow-ups use done=false and a date strictly before today

### week1-ui
Requirement: Sign-in view, initials menu, light/dark theme toggle, top-bar global search, attribution display, and enriched dashboard/pipeline (N1–N7, T1–T6, P1–P6, K4–K6, H4–H6).
Level: ui
Test file: accountable/e2e/navigation.spec.ts
Bead ID: crm-9y5, crm-3e1, crm-wwu, crm-eja, crm-hx3
Phase: week1-ui
Scenarios:
- Sign-in form has labelled email and password fields; failed login shows "invalid email or password"
- Initials menu opens and exposes theme toggle and Sign out
- Theme toggle switches light and dark on the root element
- Top-bar search input debounces requests to 300ms
- All five nav items are visible and each switches the visible section
Assertions:
- Real click or type actions followed by DOM state checks (role, label, text)
- No uncaught console or page errors during these flows
- Dark theme class overrides light tokens; focus rings visible on keyboard focus

### week1-e2e
Requirement: Playwright specs drive sign-in, search, and every Week 1 section end-to-end against the live server on port 8080 (Q1–Q4).
Level: ui
Test file: accountable/e2e/auth.spec.ts
Bead ID: pending
Phase: week1-e2e
Scenarios:
- Sign in as a seeded teammate, then sign out
- Search finds a seeded organization, contact and deal
- Each section (Dashboard, Organizations, Contacts, Deals, Pipeline) is reachable after sign-in
Assertions:
- Real click, submit and type actions followed by DOM or API state checks
- Zero uncaught console or page errors in Chromium
