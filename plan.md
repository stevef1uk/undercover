# Implementation plan

Active phase: week1-e2e (test-carrying phase). Verify: `cd accountable && go test ./... && npx playwright test`.

## Review feedback addressed

The previous QA run failed 18 of 26 Playwright tests. The harness spec passes and all Go packages pass. The remaining failures have root causes outside the harness bead and are routed to their owning beads:

1. Navigation ids and sections are missing. The nav ids and the section containers are not present in `accountable/web/index.html` and `accountable/web/app.js`. Owner: week1-ui (completed phase, QA rewind).
2. Seeding requests return 401 `not signed in`. The Playwright request context is not signed in when seeding helpers create records. The helpers must sign in first and reuse the session cookie, using the sign-in route in docs/specs/backend.md HTTP API Summary. Owner: crm-yi8, crm-3ce, crm-u4r, crm-48q.
3. The dashboard does not render the follow-up. The upcoming follow-up element never shows the created activity. Owner: crm-48q (activities) with the week1-ui dashboard render.
4. Search shows results on an empty query. The results list stays visible when the query is empty, but the spec expects it hidden. Owner: crm-edf (search).

The harness bead crm-mks closes only after the phase verify passes. Its acceptance does not depend on the four findings above.

## SPEC alignment

Routes named in this plan are limited to the SPEC canonical set: `GET /api/health`, `GET /api/auth/me`, `GET /api/search?q=`, `GET /api/dashboard`. The root page `GET /` is also in SPEC. Static file serving and CRUD routes are defined in docs/specs/backend.md HTTP API Summary and are referenced there, not restated here. This plan adds no routes.

## Bead map

### crm-mks: accountable/e2e/harness.spec.ts
- Scope: assert the baseURL `http://localhost:8080` and the webServer command `go run ./cmd/server` from `accountable/playwright.config.ts`.
- Architecture: E2E / integration testing; week1-e2e harness row.
- Acceptance: the spec passes; `GET /` returns 200 in the browser.
- Verify: `cd accountable && npx playwright test e2e/harness.spec.ts`.

### crm-bjw: accountable/e2e/auth.spec.ts
- Scope: sign in through the real form, assert the invalid password error, valid sign-in, initials menu, theme toggle persistence, sign-out (N1–N5, U1–U3).
- Architecture: week1-e2e per-spec ownership.
- Acceptance: the tests pass against `alex@accountable.local` / `password123`.
- Verify: `cd accountable && npx playwright test e2e/auth.spec.ts`.

### crm-edf: accountable/e2e/search.spec.ts
- Scope: top-bar search finds a created organization, contact and deal; clicking a result navigates (K4–K6). An empty query hides the results list.
- Architecture: week1-e2e per-spec ownership; `GET /api/search?q=` from search-and-dashboard-api.
- Acceptance: the empty-query test passes with the results list hidden.
- Verify: `cd accountable && npx playwright test e2e/search.spec.ts`.

### crm-684: accountable/e2e/navigation.spec.ts
- Scope: five nav items visible, each switches section, active item marked.
- Architecture: week1-e2e per-spec ownership.
- Acceptance: all five sections switch and the active class follows the click.
- Verify: `cd accountable && npx playwright test e2e/navigation.spec.ts`.

### crm-3ce: accountable/e2e/organizations.spec.ts
- Scope: create, list, edit and delete an organization; empty state after last delete (T1, T5).
- Architecture: week1-e2e per-spec ownership; CRUD family in docs/specs/backend.md.
- Acceptance: the seeding helper is signed in and the create call returns 201.
- Verify: `cd accountable && npx playwright test e2e/organizations.spec.ts`.

### crm-ce2: accountable/e2e/contacts.spec.ts
- Scope: create and cancel a contact through the form (T1, T3, T5).
- Architecture: week1-e2e per-spec ownership.
- Acceptance: the saved contact appears in the table; a cancelled one does not.
- Verify: `cd accountable && npx playwright test e2e/contacts.spec.ts`.

### crm-yi8: accountable/e2e/deals.spec.ts
- Scope: create, edit and delete a deal; USD rendering; late open deals highlighted (T4).
- Architecture: week1-e2e per-spec ownership; CRUD family in docs/specs/backend.md.
- Acceptance: the seeding helper is signed in; the currency and highlight assertions pass.
- Verify: `cd accountable && npx playwright test e2e/deals.spec.ts`.

### crm-u4r: accountable/e2e/pipeline.spec.ts
- Scope: six stage columns; a card appears in its stage column; a stage change moves the card and is confirmed by the deal list route in docs/specs/backend.md (P1–P6).
- Architecture: week1-e2e per-spec ownership.
- Acceptance: the seeding helper is signed in and returns 201.
- Verify: `cd accountable && npx playwright test e2e/pipeline.spec.ts`.

### crm-48q: accountable/e2e/activities.spec.ts
- Scope: log an activity against a contact or deal, see it in the timeline, see the follow-up on the Dashboard, mark it done (T6).
- Architecture: week1-e2e per-spec ownership; `GET /api/dashboard`.
- Acceptance: the follow-up renders on the Dashboard; mark-done works.
- Verify: `cd accountable && npx playwright test e2e/activities.spec.ts`.

### crm-vnm: accountable/e2e/dashboard.spec.ts
- Scope: KPIs render with content; currency KPIs formatted as USD (H4–H6).
- Architecture: week1-e2e per-spec ownership; `GET /api/dashboard`.
- Acceptance: the dashboard navigation test and the currency format test pass.
- Verify: `cd accountable && npx playwright test e2e/dashboard.spec.ts`.
