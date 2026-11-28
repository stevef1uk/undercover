# Test Plan - Accountable (Week 1)

## Requirements -> tests

### auth-and-attribution
Requirement: Salted password hashing, opaque session cookies, auth routes, auth guard and health endpoint (U1-U8).
Level: unit
Test file: accountable/internal/auth/auth_test.go
Bead ID: closed
Phase: auth-and-attribution
Scenarios:
- Correct password verifies; wrong password is rejected.
- Two hashes of the same password differ (salted).
- Login returns 200 with session cookie; bad credentials return 401 with the SPEC error body.
- Unauthenticated organizations list returns 401; health returns 200 with status ok.
Assertions:
- VerifyPassword is true for the correct password and false otherwise.
- Status codes match the SPEC HTTP table; error bodies carry a non-empty error key.

### search-and-dashboard-api
Requirement: Case-insensitive substring search (K1) capped at 10 per category with non-null arrays (K2, K3). Organizations match name, industry and website; contacts match name, email and job_title; deals match name and stage.
Level: integration
Test file: accountable/internal/api/search_test.go
Bead ID: crm-x4u (test); implementation beads crm-w9y (search.go, closed) and crm-kqr (store.go)
Phase: search-and-dashboard-api
Scenarios:
- "acme" matches organization name "Acme Corp" case-insensitively.
- Query matches organization industry and website substrings.
- Query matches contact name, email and job_title substrings.
- Query matches deal name and stage substrings (e.g. "negot" matches stage Negotiation).
- More than 10 matches in one category returns exactly 10.
- No matches returns empty arrays, not null.
- Missing or empty q returns 200 with non-null empty arrays for all three keys.
- GET /api/search without a session returns 401 with a JSON error body.
Assertions:
- Each category holds a JSON array of length at most 10; never null.
- Each listed field, when queried, returns the seeded record in its category.
- Empty and no-match responses encode [] for each key.
- Unauthenticated search returns 401 and a non-empty error key.

### search-and-dashboard-api
Requirement: Expected revenue (H1): round-half-up of value_cents * probability / 100 summed over deals not in Won or Lost.
Level: integration
Test file: accountable/internal/api/search_test.go
Bead ID: crm-x4u (test); implementation beads crm-kqr (store.go) and crm-hi7 (handlers.go)
Phase: search-and-dashboard-api
Scenarios:
- Seeded open deals (1000 cents at 5%, 333 cents at 40%) return the half-up sum via GET /api/dashboard.
- Won and Lost deals are excluded.
- Unauthenticated GET /api/dashboard returns 401.
Assertions:
- expected_revenue_cents equals the hand-computed half-up total; response is 200 JSON.

### search-and-dashboard-api
Requirement: Won this month (H2): sum of value_cents for Won deals with close date in the current calendar month.
Level: integration
Test file: accountable/internal/api/search_test.go
Bead ID: crm-x4u (test); implementation beads crm-kqr and crm-hi7
Phase: search-and-dashboard-api
Scenarios:
- A Won deal closed this month counts; a Won deal closed last month does not.
Assertions:
- won_this_month_cents equals the seeded in-month Won value.

### search-and-dashboard-api
Requirement: Stage breakdown and follow-ups (H3): six stage totals; overdue is done false and follow_up before today; upcoming is done false and follow_up today or later.
Level: integration
Test file: accountable/internal/api/search_test.go
Bead ID: crm-x4u (test); implementation beads crm-kqr and crm-hi7
Phase: search-and-dashboard-api
Scenarios:
- Done activities are excluded from overdue and upcoming.
- Activity dated today appears in upcoming, not overdue.
Assertions:
- stage_breakdown has six entries; overdue and upcoming lists match seeded rows.

### week1-ui
Requirement: Static UI shell and Playwright runner configuration for the browser suite (N1-N7, H4-H6 are covered by week1-e2e DOM flows; this phase verifies the shell loads and the runner is wired).
Level: unit
Test file: accountable/playwright.config.ts
Bead ID: pending (no open bead yet; Planner to create)
Phase: week1-ui
Scenarios:
- playwright.config.ts declares testDir pointing at accountable/e2e.
- webServer or baseURL targets the dev server port 8080.
- accountable/web/app.js passes node --check (phase qa_verify_command).
Assertions:
- Config file loads without a syntax error and exposes the e2e testDir and port 8080.
- node --check accountable/web/app.js exits 0; no unit test file is owned by this phase.

### week1-e2e
Requirement: Sign-in, search and dashboard flows driven through the browser (Q2, Q4).
Level: ui
Test file: accountable/e2e/auth.spec.ts
Bead ID: pending (no open bead yet; Planner to create)
Phase: week1-e2e
Scenarios:
- Sign in with a real form submit, then reach the dashboard.
- Type into top-bar search and click a result.
Assertions:
- DOM shows the signed-in initials and the search results list after real interactions.
