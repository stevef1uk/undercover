# Test Plan — Accountable (Week 1)

## Requirements → tests

### auth-and-attribution
Requirement: U1–U8 teammate login/logout/me, auth guard on protected /api routes, public /api/health, created_by/updated_by attribution, initials derivation, stage probabilities 5/20/40/70/100/0.
Level: unit (auth.go hashing, initials, session token); integration (handlers via httptest, store via temp SQLite)
Test file: accountable/internal/auth/auth_test.go; accountable/internal/api/handlers_test.go; accountable/internal/store/store_test.go
Bead ID: closed
Phase: auth-and-attribution
Scenarios:
- Login with alex@accountable.local / password123 returns 200 with id, email, name, initials and sets accountable_session
- Wrong password or unknown email returns 401 {"error":"invalid email or password"}
- Logout returns 204 and deletes the session row
- /api/auth/me returns 200 with a valid cookie, 401 without
- Protected routes return 401 without a session; /api/health stays public
- Create and update set created_by/updated_by; update preserves created_by
- Initials: two-word name, single word, empty name falls back to email
- UpdateDeal: stage change stores the stage default; unchanged stage stores the supplied probability
Assertions:
- Status codes 200/201/204/400/401/404 match the HTTP table
- Error bodies are JSON with an "error" key
- Session cookie is HttpOnly and SameSite=Lax
- Decoded JSON keys and values match; whitespace is ignored

### search-and-dashboard-api
Requirement: K1–K3 case-insensitive search capped at 10 per category with non-null arrays; H1–H3 dashboard KPIs with half-up expected revenue, won this month, stage breakdown, overdue/upcoming follow-ups.
Level: integration
Test file: accountable/internal/api/search_test.go
Bead ID: pending
Phase: search-and-dashboard-api
Scenarios:
- Substring match on org name/industry/website, contact name/email/job_title, deal name/stage, any case
- Empty or whitespace-only q returns 200 with three empty non-null arrays
- More than 10 matches returns exactly 10 per category
- Expected revenue is round-half-up of value_cents*probability/100 over open deals only
- Overdue vs upcoming follow-ups split on done=false and follow_up date vs today
Assertions:
- Response has keys organizations, contacts, deals, each a JSON array
- Dashboard numeric fields equal the hand-computed fixture values

### week1-ui
Requirement: N1–N7 shell, sign-in, user menu, theme toggle; K4–K6 top-bar search; T1–T6 records and attribution; P1–P6 pipeline board; H4–H6 dashboard, delivered in index.html, app.js, style.css.
Level: ui (browser-driven checks in the Playwright harness; app.js syntax by node --check)
Test file: accountable/playwright.config.ts
Bead ID: crm-hx3 (config); crm-9y5 (index.html); crm-3e1 (app.js); crm-wwu (style.css); crm-eja (package.json)
Phase: week1-ui
Scenarios:
- Config baseURL is http://localhost:8080 and webServer runs the Go server
- app.js parses under node --check
Assertions:
- Playwright config parses and exposes baseURL and webServer.command
- node --check exits 0 for web/app.js
- Behavioral UI flows are asserted in week1-e2e, not here
