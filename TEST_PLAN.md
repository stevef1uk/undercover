# Test Plan — Accountable (Week 1)

## Requirements → tests

### auth-and-attribution
Requirement: U1–U8 — teammate email/password sign-in with salted hashing, opaque session cookie `accountable_session`, logout clears the session, `/api/auth/me` returns 401 without a session, all non-public `/api/*` routes return 401 without a session, `/api/health` is public, four demo teammates are seeded when `users` is empty, `created_by`/`updated_by` are recorded, stage probabilities are 5/20/40/70/100/0.
Level: unit
Test file: accountable/internal/auth/auth_test.go
Bead ID: crm-oxy
Phase: auth-and-attribution
Scenarios:
- Password hash verifies the correct password and rejects a wrong one; two hashes of the same password differ (salt).
- Session tokens are opaque and distinct per login; `UserFromContext` returns the teammate for a valid session and nothing for an empty context.
- Logout invalidates the session token.
Assertions:
- Hash/verify round-trip returns true only for the correct password.
- Generated session tokens are non-empty and distinct across two logins.
- A deleted or expired session yields no user.

Level: unit
Test file: accountable/internal/store/store_test.go
Bead ID: crm-kqr
Phase: auth-and-attribution
Scenarios:
- `UpdateDeal` stores the stage default probability when the stage changes (New 5, Qualified 20, Proposal 40, Negotiation 70, Won 100, Lost 0), ignoring the supplied value.
- `UpdateDeal` stores the supplied probability when the stage is unchanged.
- `InitSchema` is idempotent on a temp SQLite file and creates `users`, `sessions`, `created_by`, `updated_by`.
- Validation rejects empty name, unknown stage, unknown contact status, negative `valueCents`, probability outside 0–100, unknown activity type; no row is written on rejection.
Assertions:
- Stored probability equals the stage table value after each stage change.
- A second `InitSchema` call returns nil.
- Each invalid input returns an error and leaves the table unchanged.

Level: integration
Test file: accountable/internal/api/handlers_test.go
Bead ID: closed
Phase: auth-and-attribution
Scenarios:
- POST `/api/auth/login` with valid credentials returns 200 `{"id","email","name","initials"}` and sets `accountable_session`; wrong password returns 401 `{"error":"invalid email or password"}`.
- POST `/api/auth/logout` returns 204 and clears the cookie.
- GET `/api/auth/me` returns 200 with a session and 401 without.
- An unauthenticated protected `/api/*` request returns 401; `/api/health` returns 200 `{"status":"ok"}` without a session.
- Create and update of organization, contact, deal and activity record `created_by`/`updated_by` from the signed-in teammate.
Assertions:
- Decoded JSON keys and values match the contract (values, not byte formatting).
- Status codes are 200, 204 or 401 as specified.
- Attribution fields equal the signed-in teammate's ID and name.

### search-and-dashboard-api
Requirement: K1–K3 and H1–H3 — `GET /api/search?q=` is a case-insensitive substring match across organizations, contacts and deals, capped at 10 per category with non-null arrays; `GET /api/dashboard` returns expected revenue (`round(value_cents*probability/100)` over open deals), won this month, stage totals, overdue and upcoming follow-ups.
Level: unit
Test file: accountable/internal/store/store_test.go
Bead ID: crm-kqr
Phase: search-and-dashboard-api
Scenarios:
- Expected revenue excludes Won and Lost deals and rounds half-up on whole numbers.
- Overdue follow-up: `done=false` and non-empty `follow_up` strictly before today; upcoming: `done=false` and `follow_up` today or later.
- Won-this-month sums only Won deals whose close date is in the current month.
Assertions:
- Totals equal hand-calculated values for a fixed seeded dataset.
- An x.5 product rounds up.

Level: integration
Test file: accountable/internal/api/handlers_test.go
Bead ID: none — no bead owns accountable/internal/api/handlers_test.go (crm-w9y owns search.go)
Phase: search-and-dashboard-api
Scenarios:
- `GET /api/search?q=` matches case-insensitively across the three categories and returns empty non-null arrays when nothing matches.
- More than 10 matches in one category returns exactly 10.
- `GET /api/dashboard` returns the KPI object with expected revenue, won this month, stage breakdown, overdue and upcoming counts.
- Search and dashboard without a session return 401.
Assertions:
- Arrays serialize as `[]`, never `null`.
- Each category returns at most 10 results.
- Dashboard numeric fields equal the seeded expected values.

### week1-e2e-harness
Requirement: The Playwright harness drives Chromium against a live server at `http://localhost:8080` (Q4), with a `webServer` entry that runs `cd accountable && go run ./cmd/server`.
Level: integration
Test file: accountable/e2e/harness.spec.ts
Bead ID: crm-i1s
Phase: week1-e2e-harness
Scenarios:
- The configured base URL reaches the running server and `GET /api/health` returns 200 with `{"status":"ok"}`.
- The browser opens `/` and the app root element is present after load.
- The browser records zero console or page errors during the load.
- The `webServer` entry in `playwright.config.ts` runs `go run ./cmd/server` against `http://localhost:8080`.
Assertions:
- Health response status is 200 and decodes to `{"status":"ok"}`.
- The app root element is visible after load.
- Recorded console and page error lists are empty.
- Config `baseURL` and `webServer.command`/`url` match the contract.

### week1-e2e
Requirement: Q1–Q4 and the Week 1 browser flows — sign-in, global search, navigation, CRUD for organizations, contacts, deals and activities, pipeline stage moves, and dashboard numbers. Interactive assertions use real click/type/submit actions followed by DOM or API state checks. Zero uncaught console or page errors in Chromium. Top-bar search debounces within 300 ms.
Level: ui
Test file: accountable/e2e/auth.spec.ts
Bead ID: pending
Phase: week1-e2e
Scenarios:
- Signing in with a seeded teammate shows the app shell and the initials menu.
- A wrong password shows `invalid email or password` and keeps the sign-in view.
- Sign out via the user menu returns to the sign-in view, and `/api/auth/me` then returns 401.
- The theme toggle switches light and dark and persists the choice.
Assertions:
- Real `fill` and `click` on the sign-in form, then the initials control is visible by role.
- The error text appears in the DOM.
- No uncaught console or page errors.

Level: ui
Test file: accountable/e2e/search.spec.ts
Bead ID: pending
Phase: week1-e2e
Scenarios:
- Typing in the top-bar search returns matching organizations, contacts and deals after the debounce.
- Clicking a result opens its record.
- Clearing the query hides the results.
Assertions:
- Results appear within 300 ms of the last keystroke, plus network time.
- Result text contains the typed substring.
- No uncaught console or page errors.

Level: ui
Test file: accountable/e2e/navigation.spec.ts
Bead ID: pending
Phase: week1-e2e
Scenarios:
- All five nav items (Dashboard, Organizations, Contacts, Deals, Pipeline) are visible, each switches the visible section, and the active item is marked.
Assertions:
- Each nav control is found by role and its section becomes visible after a real click.
- The active nav item carries the active state.
- No uncaught console or page errors.
