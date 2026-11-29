# Implementation plan

Active phase: week1-e2e (test-carrying phase; owns all ten Playwright specs under accountable/e2e/).
Phase verify: `cd accountable && go test ./... && npx playwright test`.
Scope: only the ten week1-e2e required files. Later phases (auth-and-attribution, search-and-dashboard-api, week1-ui) keep their own beads and are not re-planned here.

## Bead state and reuse

No new beads are created in this revision. The planning sync already created one bead per required path. Bead IDs below are the only IDs printed by `bd list --limit=0 ` in this session.

| Required path | Bead | State |
|---------------|------|-------|
| accountable/e2e/harness.spec.ts | crm-mks | in_progress |
| accountable/e2e/auth.spec.ts | crm-bjw | closed |
| accountable/e2e/search.spec.ts | crm-edf | closed |
| accountable/e2e/navigation.spec.ts | crm-684 | closed |
| accountable/e2e/organizations.spec.ts | crm-3ce | closed |
| accountable/e2e/contacts.spec.ts | crm-ce2 | closed |
| accountable/e2e/deals.spec.ts | crm-yi8 | closed |
| accountable/e2e/pipeline.spec.ts | crm-u4r | closed |
| accountable/e2e/activities.spec.ts | crm-48q | closed |
| accountable/e2e/dashboard.spec.ts | crm-vnm | closed |

Closed beads whose files already hold validated content are not reopened. If a required file is missing or stubbed at QA, planning sync reopens its existing bead. The harness bead crm-mks stays in progress until the phase verify passes.

## Review feedback addressed

The failed week1-e2e review reported Playwright failures. Each finding is routed to the owning bead or phase:

1. Navigation ids and section containers (nav-*, section-*) must exist in accountable/web/index.html and accountable/web/app.js. Those files belong to week1-ui, a completed phase. The gap is repaired by the QA rewind to week1-ui, not by new e2e beads. crm-684 asserts the behaviour only.
2. Seeding and sign-in helpers must sign in first and reuse the accountable_session cookie, using the sign-in route in docs/specs/backend.md HTTP API Summary. This applies to crm-3ce, crm-ce2, crm-yi8, crm-u4r and crm-48q, which share the helper pattern.
3. The dashboard must render the created follow-up. This is asserted in crm-vnm and depends on the activity seeding in crm-48q.
4. The search results list must stay hidden on an empty query. This is asserted in crm-edf.

## Bead map

### crm-mks: accountable/e2e/harness.spec.ts
- Scope: assert baseURL `http://localhost:8080` and the webServer command `cd accountable && go run ./cmd/server` from accountable/playwright.config.ts.
- Architecture: E2E / integration testing; week1-e2e harness row.
- Interfaces: none (test file only).
- Depends on: accountable/playwright.config.ts (week1-ui).
- Consumed by: none.
- Acceptance: the spec passes; `GET /` returns 200 in the browser.
- Verify: `cd accountable && npx playwright test e2e/harness.spec.ts`.

### crm-bjw: accountable/e2e/auth.spec.ts
- Scope: sign in through the real form (fill email and password, submit); invalid password shows an error; valid sign-in shows the app shell; initials menu; theme toggle persistence; sign-out (N1-N5, U1-U3).
- Architecture: week1-e2e per-spec ownership.
- Depends on: accountable/playwright.config.ts (week1-ui); sign-in route in docs/specs/backend.md.
- Consumed by: none.
- Acceptance: tests pass against `alex@accountable.local` / `password123`; zero console or page errors.
- Verify: `cd accountable && npx playwright test e2e/auth.spec.ts`.

### crm-edf: accountable/e2e/search.spec.ts
- Scope: top-bar search finds a created organization, contact and deal; clicking a result navigates (K4-K6). An empty query hides the results list.
- Architecture: week1-e2e per-spec ownership; `GET /api/search?q=` from search-and-dashboard-api.
- Depends on: accountable/playwright.config.ts (week1-ui).
- Consumed by: none.
- Acceptance: the empty-query test passes with the results list hidden.
- Verify: `cd accountable && npx playwright test e2e/search.spec.ts`.

### crm-684: accountable/e2e/navigation.spec.ts
- Scope: five nav items visible; each switches the visible section; the active nav item is marked.
- Architecture: week1-e2e per-spec ownership.
- Depends on: nav ids and section containers from week1-ui (accountable/web/index.html, accountable/web/app.js).
- Consumed by: none.
- Acceptance: all five sections switch and the active class follows each click.
- Verify: `cd accountable && npx playwright test e2e/navigation.spec.ts`.

### crm-3ce: accountable/e2e/organizations.spec.ts
- Scope: create, list, edit and delete an organization; empty state after the last delete (T1, T5).
- Architecture: week1-e2e per-spec ownership; CRUD family in docs/specs/backend.md.
- Depends on: sign-in helper that reuses the accountable_session cookie.
- Consumed by: none.
- Acceptance: seeding helper is signed in; the create call returns 201.
- Verify: `cd accountable && npx playwright test e2e/organizations.spec.ts`.

### crm-ce2: accountable/e2e/contacts.spec.ts
- Scope: create a contact through the form and see it in the table; cancel leaves no saved contact (T1, T3, T5).
- Architecture: week1-e2e per-spec ownership.
- Depends on: sign-in helper.
- Consumed by: none.
- Acceptance: the saved contact appears in the table; the cancelled contact does not.
- Verify: `cd accountable && npx playwright test e2e/contacts.spec.ts`.

### crm-yi8: accountable/e2e/deals.spec.ts
- Scope: create, edit and delete a deal; value rendered as USD currency; late open deals highlighted (T4).
- Architecture: week1-e2e per-spec ownership.
- Depends on: sign-in helper.
- Consumed by: none.
- Acceptance: deal values render as USD; late open deals carry the highlight class.
- Verify: `cd accountable && npx playwright test e2e/deals.spec.ts`.

### crm-u4r: accountable/e2e/pipeline.spec.ts
- Scope: six stage columns visible; a deal card appears in its stage column; a UI stage change moves the card and is confirmed by the deal list route (P1-P6).
- Architecture: week1-e2e per-spec ownership.
- Depends on: sign-in helper; deal list route from docs/specs/backend.md.
- Consumed by: none.
- Acceptance: the card moves after the stage change; the deal list route reflects the new stage.
- Verify: `cd accountable && npx playwright test e2e/pipeline.spec.ts`.

### crm-48q: accountable/e2e/activities.spec.ts
- Scope: log an activity against a contact or deal; see it in the timeline; see the follow-up on the Dashboard; mark it done (T6).
- Architecture: week1-e2e per-spec ownership; activity CRUD family in docs/specs/backend.md.
- Depends on: sign-in helper; contact and deal seeding.
- Consumed by: crm-vnm (dashboard follow-up assertion).
- Acceptance: the created activity appears in the timeline and is marked done after the action.
- Verify: `cd accountable && npx playwright test e2e/activities.spec.ts`.

### crm-vnm: accountable/e2e/dashboard.spec.ts
- Scope: KPIs, follow-ups and recent activity shown; numbers change after a deal or activity is created (H4-H6).
- Architecture: week1-e2e per-spec ownership; `GET /api/dashboard` from search-and-dashboard-api.
- Depends on: crm-48q (activity seeding); sign-in helper.
- Consumed by: none.
- Acceptance: the follow-up element shows the created activity; KPI values change after a create.
- Verify: `cd accountable && npx playwright test e2e/dashboard.spec.ts`.

## Verification order

1. Finish crm-mks (harness) while it is in progress.
2. Confirm the nine closed beads still have their files on disk with valid content.
3. Run the phase verify: `cd accountable && go test ./... && npx playwright test`.
4. Close crm-mks only after the phase verify passes.

## Future considerations

- Playwright worker count and timing are not specified in SPEC. They are not added as acceptance criteria.
