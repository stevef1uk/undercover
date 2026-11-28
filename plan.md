# Implementation plan — phase week1-e2e

Scope: the 9 Playwright specs in `accountable/e2e/` listed in `required_files`. No Go or frontend source changes belong to this phase. Verification: `cd accountable && go test ./... && npx playwright test`.

## Shared findings from QA rework

- The request fixture calls POST `/api/*` without a session, so seeding returns 401 `not signed in`. Every spec must sign in first, through the UI sign-in view or `POST /api/auth/login`, before any seed request.
- `accountable/web/index.html` exposes sections as `#view-*`, not `#section-*`. Specs must target `#view-<name>` or role-based locators (`getByRole`), and must not depend on `#section-*`.
- Some nav buttons (`#nav-deals`, `#nav-organizations`, `#nav-pipeline`) are not visible until the teammate is signed in. Specs must sign in before clicking nav.
- Queue order: crm-vnm (dashboard) first, then crm-u4r, crm-yi8, crm-3ce, crm-ce2, crm-684, crm-bjw, crm-edf, and crm-48q last (activities, currently in progress). Re-run the full Verify after each bead.

## Bead map

### crm-vnm: accountable/e2e/dashboard.spec.ts
- Scope: Dashboard shows pipeline value, open deal count, follow-ups and recent activity; numbers change after a deal or activity is created.
- Architecture: week1-e2e row for dashboard in E2E / integration testing; dashboard metrics from backend.md.
- Interfaces: none (consumes GET `/api/dashboard`, POST `/api/deals`, POST `/api/activities`).
- Depends on: accountable/internal/api/handlers.go (already delivered); accountable/web/index.html `#view-dashboard`.
- Consumed by: none.
- Acceptance: sign in first; read dashboard KPIs; create a deal via API and assert open deal count increments; assert organization count matches GET `/api/organizations`.
- Verify: `cd accountable && npx playwright test e2e/dashboard.spec.ts`

### crm-u4r: accountable/e2e/pipeline.spec.ts
- Scope: six stage columns visible; a deal card appears in its stage column; a UI stage change moves the card and is confirmed by GET `/api/deals`.
- Architecture: week1-e2e pipeline row.
- Interfaces: none.
- Depends on: crm-vnm (sign-in helper pattern).
- Consumed by: none.
- Acceptance: sign in; navigate with a visible nav button; assert six columns; create deal with stage; assert the card in its column; change stage and confirm via API list.
- Verify: `cd accountable && npx playwright test e2e/pipeline.spec.ts`

### crm-yi8: accountable/e2e/deals.spec.ts
- Scope: create, edit and delete a deal; value rendered as USD currency; late open deals visually distinct.
- Architecture: week1-e2e deals row.
- Interfaces: none.
- Depends on: crm-u4r.
- Consumed by: none.
- Acceptance: sign in; create via form; edit via API updates stage and the table row; delete removes row; currency text matches USD format.
- Verify: `cd accountable && npx playwright test e2e/deals.spec.ts`

### crm-3ce: accountable/e2e/organizations.spec.ts
- Scope: create, edit and delete an organization; empty state appears after the last delete.
- Architecture: week1-e2e organizations row.
- Interfaces: none.
- Depends on: crm-yi8.
- Consumed by: none.
- Acceptance: sign in; create through the form; edit row; delete; empty-state text visible when none remain.
- Verify: `cd accountable && npx playwright test e2e/organizations.spec.ts`

### crm-ce2: accountable/e2e/contacts.spec.ts
- Scope: status filter (All, Lead, Qualified, Customer) shows the correct subset; create, edit and delete a contact.
- Architecture: week1-e2e contacts row.
- Interfaces: none.
- Depends on: crm-3ce.
- Consumed by: none.
- Acceptance: sign in; filter assertions per status; CRUD through UI with DOM checks.
- Verify: `cd accountable && npx playwright test e2e/contacts.spec.ts`

### crm-684: accountable/e2e/navigation.spec.ts
- Scope: five nav items visible; each switches the visible section; the active nav item is marked.
- Architecture: week1-e2e navigation row.
- Interfaces: none.
- Depends on: crm-ce2.
- Consumed by: none.
- Acceptance: sign in; click each nav item; assert `#view-<name>` is active and the nav button carries the active class.
- Verify: `cd accountable && npx playwright test e2e/navigation.spec.ts`

### crm-bjw: accountable/e2e/auth.spec.ts
- Scope: sign-in view, failed login shows `invalid email or password`, successful login shows initials menu, sign out returns to sign-in view.
- Architecture: week1-e2e auth row; POST `/api/auth/login`, `/api/auth/logout`, GET `/api/auth/me`.
- Interfaces: none.
- Depends on: crm-684.
- Consumed by: all other specs (sign-in helper).
- Acceptance: type email and password, submit, assert the menu; wrong password shows the error; logout returns 204 and sign-in view returns.
- Verify: `cd accountable && npx playwright test e2e/auth.spec.ts`

### crm-edf: accountable/e2e/search.spec.ts
- Scope: top-bar global search finds organizations, contacts and deals; debounce within 300ms.
- Architecture: week1-e2e search row; GET `/api/search?q=`.
- Interfaces: none.
- Depends on: crm-bjw.
- Consumed by: none.
- Acceptance: sign in; type a query; results appear for each category; empty query shows no results.
- Verify: `cd accountable && npx playwright test e2e/search.spec.ts`

### crm-48q: accountable/e2e/activities.spec.ts
- Scope: log an activity against a contact or deal, see it in the timeline, see a follow-up on the Dashboard, mark it done.
- Architecture: week1-e2e activities row.
- Interfaces: none.
- Depends on: crm-edf, crm-vnm (dashboard follow-up assertion).
- Consumed by: none.
- Acceptance: sign in; log activity; timeline entry visible; follow-up appears on Dashboard; mark done updates the row. Remaining API-list, log-against-deal and follow-up tests already pass.
- Verify: `cd accountable && npx playwright test e2e/activities.spec.ts`

## Future considerations
- A shared sign-in fixture in a helper module could remove repeated login code, but this phase should keep each spec self-contained.
