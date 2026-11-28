# Test Plan — Accountable (Week 1)

## Requirements → tests

### auth-and-attribution
Requirement: U1–U8 teammate sign-in, logout, /api/auth/me, auth guard on protected routes, /api/health public, created_by/updated_by attribution, initials derivation, stage probabilities 5/20/40/70/100/0 (SPEC backend.md).
Level: unit
Test file: accountable/internal/auth/auth_test.go
Bead ID: closed
Phase: auth-and-attribution
Scenarios:
- Password hash verifies correct password and rejects wrong password
- Session token is opaque and unique per login
- Initials: two-word name, single word, and empty name falling back to email first letter
- UserFromContext returns nil when no session is attached
Assertions:
- Login with seeded alex@accountable.local / password123 succeeds
- Wrong password yields invalid-credentials error
- Initials for "Alex Rivera" are "AR"

Level: integration
Test file: accountable/internal/api/handlers_test.go
Bead ID: closed
Phase: auth-and-attribution
Scenarios:
- POST /api/auth/login with valid credentials returns 200 and sets accountable_session (HttpOnly, SameSite=Lax)
- Invalid login returns 401 with {"error":"invalid email or password"}
- POST /api/auth/logout returns 204 and deletes the session row
- GET /api/auth/me returns 200 when authenticated and 401 otherwise
- Every /api/organizations, /api/contacts, /api/deals, /api/activities, /api/search, /api/dashboard request without a cookie returns 401
- GET /api/health returns 200 {"status":"ok"} without a cookie
Assertions:
- Status codes and JSON bodies match the HTTP table
- Set-Cookie contains HttpOnly and SameSite=Lax
- Decoded JSON keys and values match, not raw whitespace

Level: integration
Test file: accountable/internal/store/store_test.go
Bead ID: closed
Phase: auth-and-attribution
Scenarios:
- InitSchema is idempotent on a second run and adds created_by/updated_by to all four tables
- Seeding inserts four demo teammates only when users is empty
- Creating and updating a record sets created_by and updated_by; update preserves created_by
- UpdateDeal applies stage default probability when stage changes and stores supplied probability when unchanged
Assertions:
- Stage probability map is New 5, Qualified 20, Proposal 40, Negotiation 70, Won 100, Lost 0
- created_by equals the creator display name after update
- Row count of users equals 4 after seeding

### search-and-dashboard-api
Requirement: K1–K3 case-insensitive global search capped at 10 per category; H1–H3 dashboard KPIs with half-up expected revenue and follow-up split (SPEC backend.md).
Level: integration
Test file: accountable/internal/api/search_test.go
Bead ID: closed
Phase: search-and-dashboard-api
Scenarios:
- Search matches organizations by name, industry, website; contacts by name, email, job_title; deals by name, stage
- Match is case-insensitive
- Empty or whitespace-only q returns 200 with three empty non-null arrays
- More than 10 matches returns exactly 10 per category
- Dashboard expected revenue uses (value_cents*probability+50)/100 over open deals only
- Overdue vs upcoming split uses done == false, non-empty follow_up, compared to UTC today
Assertions:
- Response decodes to keys organizations, contacts, deals with array values, never null
- expected_revenue_cents equals the hand-computed half-up sum
- overdue_follow_ups and upcoming_follow_ups counts match fixture dates

### week1-ui
Requirement: N1–N7 sign-in view, user menu, theme toggle persistence, top-bar search box, attribution display, enriched dashboard and pipeline rendering (SPEC frontend.md).
Level: ui
Test file: UNASSIGNED — no test file is declared in week1-ui required_files and architecture.md declares this phase setup-only. Reported as architecture_failure.
Bead ID: crm-9y5, crm-3e1, crm-wwu, crm-eja, crm-hx3
Phase: week1-ui
Scenarios:
- Sign-in card renders when /api/auth/me returns 401
- Theme toggle updates data-theme on the root element
Assertions:
- Ownership must be assigned by the Architect before this section can be finalised
