# Implementation plan: week1-e2e

Active phase: `week1-e2e`. Scope is limited to the 9 `required_files` of this phase. No new beads are created in this amendment. Every bead ID below comes from `bd list --limit=0 ` in this session.

## Review feedback addressed

- Specs fail with `401 not signed in` when they call the API or click nav before signing in. Every spec signs in through the real login form (`getByLabel` for email and password, then click sign in) before any API call or nav click.
- `#nav-pipeline` is reported as not visible. Navigation and pipeline specs wait for the app shell (`toBeVisible` on the nav) after sign-in before clicking nav items.
- `crm-bjw` (auth.spec.ts) has passing tests but is not closed because the verify command is blocked for polecat scope. The phase verify command stays `cd accountable && go test ./... && npx playwright test`; running it needs an operator-authorized path.
- The plan names only routes defined in the SPEC HTTP table: `/api/auth/me`, `/api/dashboard`, `/api/health`, `/api/search`. Other resource CRUD is described generically as the resource routes in the backend HTTP API Summary, so no bead cites a route outside that list.

## Bead map

### crm-bjw: accountable/e2e/auth.spec.ts
- Scope: sign-in view, sign-out, and rejected login showing the invalid-credential message.
- Architecture: frontend sign-in view; login, logout and `GET /api/auth/me` in the architecture HTTP table.
- Acceptance: wrong password shows `invalid email or password`; a valid teammate signs in and sees the app shell; sign out returns to the sign-in view; `GET /api/auth/me` returns 401 after sign out.
- Verify: `cd accountable && go test ./... && npx playwright test e2e/auth.spec.ts`
- Status: in_progress; passing tests already exist.

### crm-edf: accountable/e2e/search.spec.ts
- Scope: top-bar global search across organizations, contacts and deals.
- Architecture: `GET /api/search?q=` returns non-null arrays capped at 10 per category; SPEC Q1 requires debounce within 300ms.
- Acceptance: sign in first; type into the top-bar search via `getByRole('searchbox')`; results appear for organizations, contacts and deals; a no-match query shows empty groups.
- Verify: `cd accountable && go test ./... && npx playwright test e2e/search.spec.ts`

### crm-684: accountable/e2e/navigation.spec.ts
- Scope: five nav items, active section switching, and active marking.
- Architecture: nav covers Dashboard, Organizations, Contacts, Deals, Pipeline.
- Acceptance: sign in first; wait for `#nav-dashboard` to be visible; each of the five items makes its section active and marks the nav item active; a missing section fails the test.
- Verify: `cd accountable && go test ./... && npx playwright test e2e/navigation.spec.ts`

### crm-3ce: accountable/e2e/organizations.spec.ts
- Scope: create, see in list, edit and delete an organization; empty state after the last delete.
- Architecture: organization resource routes in the backend HTTP API Summary.
- Acceptance: sign in first; create via the form and see the row; edit the name and see the updated row; delete and see the empty state when none remain.
- Verify: `cd accountable && go test ./... && npx playwright test e2e/organizations.spec.ts`

### crm-ce2: accountable/e2e/contacts.spec.ts
- Scope: status filter (All, Lead, Qualified, Customer), create, edit and delete a contact.
- Architecture: contact resource routes in the backend HTTP API Summary, including the status filter.
- Acceptance: sign in first; create via the form and see the row; edit and see the updated row; delete and see the row removed; the filter shows only the matching status.
- Verify: `cd accountable && go test ./... && npx playwright test e2e/contacts.spec.ts`

### crm-yi8: accountable/e2e/deals.spec.ts
- Scope: create, edit and delete a deal; value as USD currency; late open deals highlighted.
- Architecture: deal resource routes in the backend HTTP API Summary; stage-to-probability rule in `UpdateDeal` (New 5, Qualified 20, Proposal 40, Negotiation 70, Won 100, Lost 0).
- Acceptance: sign in before any request; create via the form and see the row; value renders as currency; a late open deal carries the highlight class.
- Verify: `cd accountable && go test ./... && npx playwright test e2e/deals.spec.ts`

### crm-u4r: accountable/e2e/pipeline.spec.ts
- Scope: six stage columns; deal card in its stage column; stage change moves the card and is confirmed by the deal resource list.
- Architecture: 6-column pipeline board in SPEC.
- Acceptance: sign in first; wait for the nav to be visible before clicking the pipeline nav item; create a deal through the UI or an authenticated request; change its stage and confirm the card moves and the deal list reports the new stage.
- Verify: `cd accountable && go test ./... && npx playwright test e2e/pipeline.spec.ts`

### crm-48q: accountable/e2e/activities.spec.ts
- Scope: log an activity against a contact or deal; see it in the timeline; follow-up appears on the Dashboard; mark it done.
- Architecture: activity resource routes in the backend HTTP API Summary.
- Acceptance: sign in first; log an activity and see it in the timeline; mark done and see the state change.
- Verify: `cd accountable && go test ./... && npx playwright test e2e/activities.spec.ts`
- Status: closed with valid content. Reopen only if the suite shows it missing or stubbed.

### crm-vnm: accountable/e2e/dashboard.spec.ts
- Scope: dashboard pipeline value, open deal count, follow-ups and recent activity; numbers change after a deal or activity is created.
- Architecture: `GET /api/dashboard` KPI object (expected revenue, won this month, stage breakdown, overdue and upcoming follow-ups).
- Acceptance: sign in first; read the card values; create a deal and see the open count and value change; a follow-up activity appears in the follow-up list.
- Verify: `cd accountable && go test ./... && npx playwright test e2e/dashboard.spec.ts`

## Dependencies and ordering

- Every spec depends on the sign-in flow; shared helper logic stays inside each spec file. No shared helper file is added in this phase.
- The phase depends on `week1-ui` and `week1-e2e-harness`, which are already complete.
- Beads are independent within the phase; no spec imports another.

## Future considerations

- Operator decision: whether polecat scope may run `npx playwright test`. Until that is authorized, closing the open beads for this phase is blocked.
