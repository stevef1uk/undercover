# Test Plan — Accountable (Week 1)

## Requirements → tests

### auth-and-attribution
Requirement: U1–U8 — salted password hashing, opaque `accountable_session` cookie, logout, 401 for non-public `/api/*` without a session, public `/api/health`, four seeded teammates, `created_by`/`updated_by` attribution, stage probabilities 5/20/40/70/100/0.
Level: unit
Test file: accountable/internal/auth/auth_test.go
Bead ID: crm-oxy
Phase: auth-and-attribution
Scenarios:
- Password hash verifies the correct password and rejects a wrong one; two hashes of one password differ.
- Session tokens are opaque and distinct per login; logout invalidates the token.
Assertions:
- Verify returns true only for the correct password.
- Two logins yield distinct non-empty tokens; a deleted session yields no user.

Level: unit
Test file: accountable/internal/store/store_test.go
Bead ID: crm-kqr
Phase: auth-and-attribution
Scenarios:
- `UpdateDeal` stores the stage default probability on stage change and the supplied value when the stage is unchanged.
- `InitSchema` is idempotent; invalid input is rejected without writing a row.
Assertions:
- Stored probability equals the stage table value after each change.
- A second `InitSchema` returns nil; each invalid input returns an error.

Level: integration
Test file: accountable/internal/api/handlers_test.go
Bead ID: closed
Phase: auth-and-attribution
Scenarios:
- Login returns 200 with `{"id","email","name","initials"}` and sets `accountable_session`; a wrong password returns 401.
- Logout returns 204; `/api/auth/me` returns 401 without a session; `/api/health` returns 200 without one.
- Create and update record `created_by`/`updated_by` from the signed-in teammate.
Assertions:
- Decoded JSON values and status codes match the contract.
- Attribution fields equal the signed-in teammate's ID and name.

### search-and-dashboard-api
Requirement: K1–K3 and H1–H3 — case-insensitive search across organizations, contacts and deals capped at 10 per category with non-null arrays; dashboard expected revenue, won this month, stage totals, overdue and upcoming follow-ups.
Level: unit
Test file: accountable/internal/store/store_test.go
Bead ID: crm-kqr
Phase: search-and-dashboard-api
Scenarios:
- Expected revenue excludes Won and Lost and rounds half-up; overdue and upcoming follow-ups split on `done=false` and date.
Assertions:
- Totals equal hand-calculated values for a fixed dataset; an x.5 product rounds up.

Level: integration
Test file: accountable/internal/api/handlers_test.go
Bead ID: closed
Phase: search-and-dashboard-api
Scenarios:
- `GET /api/search?q=` matches case-insensitively, returns at most 10 per category, and empty `[]` when nothing matches.
- `GET /api/dashboard` returns the KPI object; both routes return 401 without a session.
Assertions:
- Arrays serialize as `[]`, never `null`; dashboard numbers equal seeded values.

### week1-e2e-harness
Requirement: The Playwright harness drives Chromium against `http://localhost:8080` (Q4) with a `webServer` entry running `cd accountable && go run ./cmd/server`.
Level: integration
Test file: accountable/e2e/harness.spec.ts
Bead ID: closed
Phase: week1-e2e-harness
Scenarios:
- The base URL serves `GET /api/health` with `{"status":"ok"}` and `/` renders the app root.
Assertions:
- Health status is 200; the app root is visible; console and page error lists are empty.

### week1-e2e
Requirement: Q1–Q4 and the Week 1 browser flows, driven by real click/type actions with DOM or API state checks. Zero uncaught console or page errors. Search debounces within 300 ms. Every spec except auth signs in first as `alex@accountable.local` / `password123`.
Level: ui
Test file: accountable/e2e/auth.spec.ts
Bead ID: crm-bjw
Phase: week1-e2e
Scenarios:
- Valid sign-in shows the app shell; a wrong password shows `invalid email or password`; sign-out returns to the sign-in view.
Assertions:
- The error text appears in the DOM; `/api/auth/me` returns 401 after sign-out.

Level: ui
Test file: accountable/e2e/search.spec.ts
Bead ID: crm-edf
Phase: week1-e2e
Scenarios:
- Typing a token shows matching organizations, contacts and deals after the debounce; clearing the query hides results.
Assertions:
- Results appear within 300 ms of the last keyst
