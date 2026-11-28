# Test Plan — Accountable (Week 1)

## Requirements → tests

### auth-and-attribution
Requirement: U1-U8 teammate sign-in, opaque session cookie, auth guard on /api/* (401 without session), public /api/health, created_by/updated_by attribution, stage probabilities 5/20/40/70/100/0 enforced in UpdateDeal.
Level: integration
Test file: accountable/internal/api/handlers_test.go
Bead ID: closed
Phase: auth-and-attribution
Scenarios:
- POST /api/auth/login with valid seeded credentials returns 200 with id, email, name, initials and sets accountable_session
- POST /api/auth/login with a wrong password returns 401 with {"error":"invalid email or password"}
- POST /api/auth/logout returns 204 and clears the session cookie
- GET /api/auth/me returns 200 with a valid session and 401 without one
- Other /api/* routes without a session return 401; GET /api/health stays public
Assertions:
- Status codes and JSON bodies match the SPEC auth contract
- Set-Cookie on login carries accountable_session; logout expires it
- Protected routes reject missing and invalid session cookies with 401
Companion unit tests: accountable/internal/auth/auth_test.go (salted hashing, token generation); accountable/internal/store/store_test.go (UpdateDeal stage-to-probability rule, idempotent created_by/updated_by migration)

### search-and-dashboard-api
Requirement: K1-K3 and H1-H3. GET /api/search?q= does a case-insensitive substring match across organizations, contacts and deals, capped at 10 per category with non-null arrays. GET /api/dashboard returns expected revenue, won this month, stage totals and overdue/upcoming follow-ups.
Level: integration
Test file: accountable/internal/api/search_test.go
Bead ID: closed
Phase: search-and-dashboard-api
Scenarios:
- Search matches a substring regardless of case across all three categories
- Search with no matches returns empty non-null arrays
- Search caps each category at 10 results
- Dashboard expected revenue is round(value_cents * probability / 100) over open deals only (excludes Won and Lost)
- Overdue follow-up is done=false with follow_up strictly before today; upcoming is follow_up today or later
- Search and dashboard without a session return 401
Assertions:
- Response JSON keys are organizations, contacts and deals, each an array
- Result counts never exceed 10
- Expected revenue, won-this-month and follow-up counts match fixture data
