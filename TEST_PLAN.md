# Test Plan — Accountable (Week 1)

## Requirements → tests

### auth-and-attribution
Requirement: Teammate sign-in with salted password hashing, opaque session cookie, auth guard on non-public /api routes, public /api/health (U1–U8).
Level: unit
Test file: accountable/internal/auth/auth_test.go
Bead ID: closed
Phase: auth-and-attribution
Scenarios:
- Password hash verifies the correct password and rejects a wrong one
- Hashes are salted: the same password hashes differently twice
- Session tokens are opaque and unique per login
- UserFromContext returns the stored teammate, or nil when absent
Assertions:
- Verify returns true only for the matching password
- Two hashes of the same password are not equal
- Two session tokens are non-empty and not equal
- UserFromContext returns the expected user ID and initials

Requirement: Auth routes return the specified status codes and bodies; unauthenticated /api routes return 401 (U1–U8).
Level: integration
Test file: accountable/internal/api/handlers_test.go
Bead ID: closed
Phase: auth-and-attribution
Scenarios:
- POST /api/auth/login with valid credentials returns 200 and sets accountable_session
- POST /api/auth/login with bad credentials returns 401 with the invalid-credentials error
- POST /api/auth/logout returns 204 and clears the cookie
- GET /api/auth/me returns 200 with a session and 401 without one
- GET /api/health returns 200 {"status":"ok"} without a session
- GET /api/organizations without a session returns 401
Assertions:
- Status codes match the route table
- Decoded JSON keys and values match the spec
- Set-Cookie header contains accountable_session

### search-and-dashboard-api
Requirement: GET /api/search?q= performs case-insensitive substring matching over organizations, contacts and deals, capped at 10 per category, with non-null arrays (K1–K3).
Level: integration
Test file: accountable/internal/api/search_test.go
Bead ID: closed
Phase: search-and-dashboard-api
Scenarios:
- Matching is case-insensitive
- Each category is capped at 10 results
- An unmatched query returns empty arrays, not null
- Unauthenticated search returns 401
Assertions:
- Status is 200 for an authenticated query
- Each array length is at most 10
- Empty results serialise as []

Requirement: GET /api/dashboard returns expected revenue (round half-up of value × probability / 100 over open deals), won this month, stage totals, and overdue and upcoming follow-ups (H1–H3).
Level: integration
Test file: accountable/internal/api/search_test.go
Bead ID: closed
Phase: search-and-dashboard-api
Scenarios:
- Expected revenue excludes Won and Lost deals
- Half-up rounding is applied to expected revenue
- Overdue follow-up is done=false with a date before today
- Upcoming follow-up is done=false with a date today or later
Assertions:
- Dashboard values equal those computed from seeded fixtures
- Stage totals cover all six stages

### week1-ui
Requirement: Served page returns 200 for GET / on the Playwright webServer origin, and the shell exposes labelled sign-in fields, initials menu, theme toggle and global search input (N1–N7, Q3).
Level: ui
Test file: accountable/e2e/harness.spec.ts
Bead ID: crm-hx3
Phase: week1-ui
Scenarios:
- Playwright starts the server and GET / returns the shell
- Sign-in form is reachable by label and submit works with a real click
- Theme toggle and initials menu are reachable by role and change DOM state on click
- Global search input accepts typing and triggers a debounced request
Assertions:
- Response status for / is 200
- getByLabel finds the email and password fields
- After a theme click, the root element class changes
- After typing a query, a request to /api/search is observed

### week1-e2e
Requirement: Chromium E2E flows for sign-in, navigation, CRUD, pipeline, activities and dashboard (Q2, Q4, U1–U8, N1–N7, K4–K6, T1–T6, P1–P6).
Level: ui
Test file: accountable/e2e/auth.spec.ts
Bead ID: pending
Phase: week1-e2e
Scenarios:
- Sign in with a seeded teammate, then sign out from the user menu
- Navigation switches sections and marks the active item
- Organization, contact and deal create, edit and delete through the UI
- Activity logged, shown in the timeline, and marked done
- Dashboard numbers change after a deal or activity is created
Assertions:
- Each interaction is a real click, submit or type action
- DOM state after the action matches the expected section or value
- No uncaught console or page errors occur during any flow
