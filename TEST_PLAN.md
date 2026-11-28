# Test Plan — Accountable (Week 1)

## Requirements → tests

### auth-and-attribution
Requirement: U1–U8 teammate sign-in, salted password hashing, opaque session cookies, auth guard on /api/* except /api/health, created_by/updated_by attribution, stage probabilities 5/20/40/70/100/0.
Level: unit
Test file: accountable/internal/auth/auth_test.go
Bead ID: closed
Phase: auth-and-attribution
Scenarios:
- Password hash verifies the correct password and rejects a wrong one
- Two hashes of the same password differ (unique salt)
- Unknown or expired session token resolves to no teammate
Assertions:
- VerifyPassword(correct) is true; VerifyPassword(wrong) is false
- Two hashes of one password are not equal
- Unknown token yields no user from UserFromContext

### auth-and-attribution
Requirement: U1–U8 store validation, stage-to-probability rule in UpdateDeal, attribution columns on create and update.
Level: unit
Test file: accountable/internal/store/store_test.go
Bead ID: closed
Phase: auth-and-attribution
Scenarios:
- UpdateDeal with a changed stage stores the stage default probability
- UpdateDeal with an unchanged stage stores the supplied probability
- Name length, stage set, status set, valueCents >= 0, probability 0–100, activity type set are enforced
- Create and update record created_by and updated_by
Assertions:
- Stored probability equals 5/20/40/70/100/0 for New/Qualified/Proposal/Negotiation/Won/Lost
- Invalid input returns an error and writes no row
- created_by and updated_by equal the acting teammate ID

### auth-and-attribution
Requirement: /api/auth/login, logout and me; auth guard; /api/health public; 400/404/204 contract.
Level: integration
Test file: accountable/internal/api/handlers_test.go
Bead ID: closed
Phase: auth-and-attribution
Scenarios:
- Valid login returns 200 and sets accountable_session
- Invalid login returns 401 with the exact error body
- Logout returns 204 and clears the cookie
- Protected /api/* without a session returns 401; /api/health returns 200
Assertions:
- Status codes and JSON bodies match the SPEC HTTP table
- Set-Cookie contains accountable_session

### search-and-dashboard-api
Requirement: K1–K3 and H1–H3 global search (case-insensitive substring, max 10 per category, non-null arrays) and enriched dashboard KPIs.
Level: integration
Test file: accountable/internal/api/handlers_test.go
Bead ID: closed
Phase: search-and-dashboard-api
Scenarios:
- Search matches names case-insensitively across organizations, contacts, deals
- Empty categories return [] not null; more than 10 matches are capped at 10
- Expected revenue rounds half-up over open deals only
- Overdue and upcoming follow-ups split on today's date; done activities are excluded
Assertions:
- Keys organizations, contacts, deals are present and non-null
- Dashboard values equal figures computed from seeded fixtures

### week1-ui
Requirement: N1–N7, T1–T6, P1–P6, K4–K6 sign-in view, user menu, theme toggle, top-bar search, tables, pipeline board and dashboard in index.html, app.js and style.css.
Level: ui
Test file: accountable/e2e/navigation.spec.ts
Bead ID: crm-9y5, crm-3e1, crm-wwu
Phase: week1-ui
Scenarios:
- Clicking each of the five nav items switches the visible section and marks it active
- Typing a query into top-bar search shows matching results in the DOM
- Submitting sign-in with valid credentials shows the initials menu
Assertions:
- Section visibility and aria-current change after a real click
- DOM contains search results after a real type action
- No uncaught console or page errors (Q2)

### week1-e2e
Requirement: Q1–Q4 and the Week 1 browser flows against a live server on port 8080.
Level: ui
Test file: accountable/e2e/dashboard.spec.ts
Bead ID: pending
Phase: week1-e2e
Scenarios:
- Dashboard numbers change after a deal or activity is created
- Deal stage change through the pipeline moves the card and the list reflects it
- Activity created on a contact appears in its timeline and as a follow-up
Assertions:
- Real click, type or submit precedes every DOM or API state check
- Playwright run exits 0 with zero console errors
