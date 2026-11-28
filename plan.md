# Implementation plan: phase week1-e2e

Active phase `week1-e2e`. Scope is the nine Playwright specs in `accountable/e2e/` listed in `required_files`. Specs run against the live server at `http://localhost:8080`, started by the `playwright.config.ts` webServer entry (`cd accountable && go run ./cmd/server`). Phase verification: `cd accountable && go test ./... && npx playwright test`.

Global rules for every spec:
- Sign in first with a seeded demo teammate (SPEC: teammate sign-in).
- Selectors use `getByRole`, `getByText` or `getByLabel`.
- Every interactive assertion pairs a real click, submit or type with a DOM or API state check.
- No `assert True`, empty test bodies, or tests that only import a module.
- Each test name cites the SPEC requirement it proves. Do not add features outside SPEC.md (YAGNI).

## Bead map

### crm-bjw: accountable/e2e/auth.spec.ts
- Scope: sign-in view and session behaviour.
- Architecture: POST `/api/auth/login` returns 200 `{id,email,name,initials}` and sets `accountable_session`, or 401 `{"error":"invalid email or password"}`. POST `/api/auth/logout` returns 204. GET `/api/auth/me` returns 401 without a session.
- Interfaces: none (browser spec). Depends on: `accountable/playwright.config.ts`. Consumed by: every other spec's sign-in step.
- Acceptance:
  - Wrong password shows "invalid email or password" and the app shell stays hidden.
  - Correct credentials show the app shell and the teammate's initials in the user menu.
  - Sign out returns to the sign-in view, and reload does not restore the session.
- Verify: `cd accountable && go test ./... && npx playwright test e2e/auth.spec.ts`

### crm-684: accountable/e2e/navigation.spec.ts
- Scope: five-section sidebar navigation.
- Architecture: Dashboard, Organizations, Contacts, Deals and Pipeline each switch the visible section.
- Interfaces: none. Depends on: `accountable/e2e/auth.spec.ts`. Consumed by: none.
- Acceptance:
  - All five nav items are visible after sign-in.
  - Clicking each item shows its section and hides the others.
  - The active item is marked (`aria-current` or active class).
- Verify: `cd accountable && go test ./... && npx playwright test e2e/navigation.spec.ts`

### crm-edf: accountable/e2e/search.spec.ts
- Scope: top-bar global search.
- Architecture: GET `/api/search?q=` returns 200 with non-null arrays capped at 10 per category. Matching is case-insensitive substring.
- Interfaces: none. Depends on: `accountable/e2e/auth.spec.ts`. Consumed by: none.
- Acceptance:
  - Typing a seeded organization name in any case shows it under organizations.
  - Contact and deal matches appear under their own groups.
  - A query with no match shows an empty state with no uncaught page errors.
- Verify: `cd accountable && go test ./... && npx playwright test e2e/search.spec.ts`

### crm-3ce: accountable/e2e/organizations.spec.ts
- Scope: organization create, edit, delete and empty state.
- Architecture: POST returns 201, PUT returns 200, DELETE returns 204, and the list route returns 200 array.
- Interfaces: none. Depends on: `accountable/e2e/auth.spec.ts`. Consumed by: `accountable/e2e/contacts.spec.ts`, `accountable/e2e/deals.spec.ts`.
- Acceptance:
  - Creating an organization via the form shows it in the table.
  - Editing its name updates the row; deleting it removes the row.
  - Deleting the last organization shows the empty state.
- Verify: `cd accountable && go test ./... && npx playwright test e2e/organizations.spec.ts`

### crm-ce2: accountable/e2e/contacts.spec.ts
- Scope: contact CRUD and status filter (All, Lead, Qualified, Customer).
- Architecture: GET `/api/contacts?status=` returns 200 array; POST returns 201; PUT returns 200; DELETE returns 204.
- Interfaces: none. Depends on: `accountable/e2e/organizations.spec.ts`. Consumed by: `accountable/e2e/activities.spec.ts`.
- Acceptance:
  - Each filter shows only the matching subset.
  - A contact created as Lead appears under Lead and All; changing its status moves it out of Lead.
  - Deleting a contact removes it from every filter.
- Verify: `cd accountable && go test ./... && npx playwright test e2e/contacts.spec.ts`

### crm-yi8: accountable/e2e/deals.spec.ts
- Scope: deal CRUD, USD currency and late-deal highlight.
- Architecture: deal routes return 201, 200 and 204. `UpdateDeal` stores the stage default probability on a stage change (New 5, Qualified 20, Proposal 40, Negotiation 70, Won 100, Lost 0).
- Interfaces: none. Depends on: `accountable/e2e/organizations.spec.ts`, `accountable/e2e/contacts.spec.ts`. Consumed by: `accountable/e2e/pipeline.spec.ts`, `accountable/e2e/dashboard.spec.ts`.
- Acceptance:
  - A deal with value 12000 shows "$12,000".
  - Changing the stage to Proposal shows 40% regardless of the typed probability.
  - An open deal past its close date carries the late highlight class.
- Verify: `cd accountable && go test ./... && npx playwright test e2e/deals.spec.ts`

### crm-u4r: accountable/e2e/pipeline.spec.ts
- Scope: six-column board and stage change.
- Architecture: columns New, Qualified, Proposal, Negotiation, Won, Lost. A stage change calls the deal update route, and GET `/api/deals` reflects it.
- Interfaces: none. Depends on: `accountable/e2e/deals.spec.ts`. Consumed by: none.
- Acceptance:
  - Six stage columns are visible by name.
  - A seeded deal card appears in its stage column.
  - Moving the card to Negotiation updates the stage shown by the deal list route.
- Verify: `cd accountable && go test ./... && npx playwright test e2e/pipeline.spec.ts`

### crm-48q: accountable/e2e/activities.spec.ts
- Scope: activity logging, timeline, follow-up and done toggle.
- Architecture: POST `/api/activities` returns 201; PUT `/api/activities/{id}` returns 200. Overdue and upcoming follow-ups are derived from `follow_up` against today.
- Interfaces: none. Depends on: `accountable/e2e/contacts.spec.ts`, `accountable/e2e/deals.spec.ts`. Consumed by: `accountable/e2e/dashboard.spec.ts`.
- Acceptance:
  - A note logged against a contact appears in that contact's timeline.
  - Its follow-up appears in the Dashboard upcoming list.
  - Marking it done removes it from the open follow-up list.
- Verify: `cd accountable && go test ./... && npx playwright test e2e/activities.spec.ts`

### crm-vnm: accountable/e2e/dashboard.spec.ts
- Scope: dashboard KPIs and recent activity.
- Architecture: GET `/api/dashboard` returns expected revenue `round(value_cents*probability/100)` over open stages, won this month, stage totals, and overdue and upcoming follow-ups.
- Interfaces: none. Depends on: `accountable/e2e/deals.spec.ts`, `accountable/e2e/activities.spec.ts`. Consumed by: none.
- Acceptance:
  - The Dashboard shows pipeline value, open deal count, follow-ups and recent activity.
  - Creating an open deal changes the pipeline value and open count.
  - Creating an activity with a follow-up increases the upcoming count.
- Verify: `cd accountable && go test ./... && npx playwright test e2e/dashboard.spec.ts`

## Ordering

The harness (`week1-e2e-harness`) is already complete. Author in this order: auth, navigation, search, organizations, contacts, deals, pipeline, activities, dashboard.
