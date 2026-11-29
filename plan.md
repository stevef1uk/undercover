# Implementation plan: week1-e2e

Active phase: week1-e2e. Ten Playwright spec files under accountable/e2e/. Verify with `cd accountable && go test ./... && npx playwright test`.

## Queue order

Unresolved work first, then already-green specs. crm-yi8 is open and blocks the shared Playwright gate, so it leads the queue. The remaining beads are ordered after it.

## Bead map

### crm-yi8: accountable/e2e/deals.spec.ts
- Scope: create, edit and delete a deal; USD currency rendering; late open deals carry a distinct highlight (T4).
- Architecture: docs/specs/testing.md deals row; architecture.md week1-e2e per-spec ownership.
- Depends on: accountable/web/index.html, accountable/web/app.js (week1-ui).
- Acceptance: the create-deal form (name, value, org, stage, submit) is driven through real UI actions, and the new row appears in #deal-table-body.
- Acceptance: a late open deal row (expected_close before today) has a class that differs from an on-time row.
- Acceptance: the spec does not weaken or remove the two failing tests.
- Verify: cd accountable && go test ./... && npx playwright test e2e/deals.spec.ts
- Note: failures trace to missing week1-ui UI. Fixing those files is week1-ui rework, and planning does not reopen that phase.

### crm-vnm: accountable/e2e/dashboard.spec.ts
- Scope: KPIs, follow-ups and recent activity shown; numbers change after a deal or activity is created (H4–H6).
- Architecture: architecture.md week1-e2e per-spec ownership.
- Acceptance: the Dashboard shows pipeline value, open deal count, follow-ups and recent activity.
- Verify: cd accountable && go test ./... && npx playwright test e2e/dashboard.spec.ts

### crm-48q: accountable/e2e/activities.spec.ts
- Scope: log an activity against a contact or deal, see it in the timeline, see the follow-up on the Dashboard, mark it done (T6).
- Acceptance: a real click and type flow followed by a DOM or API state check.
- Verify: cd accountable && go test ./... && npx playwright test e2e/activities.spec.ts

### crm-u4r: accountable/e2e/pipeline.spec.ts
- Scope: six stage columns; a card appears in its stage column; a UI stage change moves the card and is confirmed by the deal list route (P1–P6).
- Verify: cd accountable && go test ./... && npx playwright test e2e/pipeline.spec.ts

### crm-3ce: accountable/e2e/organizations.spec.ts
- Scope: create, list, edit and delete an organization; empty state after last delete (T1, T5).
- Verify: cd accountable && go test ./... && npx playwright test e2e/organizations.spec.ts

### crm-ce2: accountable/e2e/contacts.spec.ts
- Scope: status filter All/Lead/Qualified/Customer; create, edit and delete a contact (T1, T3, T5).
- Verify: cd accountable && go test ./... && npx playwright test e2e/contacts.spec.ts

### crm-684: accountable/e2e/navigation.spec.ts
- Scope: five nav items visible, each switches section, active item marked.
- Verify: cd accountable && go test ./... && npx playwright test e2e/navigation.spec.ts

### crm-edf: accountable/e2e/search.spec.ts
- Scope: top-bar search finds a created organization, contact and deal; clicking a result navigates (K4–K6).
- Verify: cd accountable && go test ./... && npx playwright test e2e/search.spec.ts

### crm-mks: accountable/e2e/harness.spec.ts
- Scope: asserts baseURL http://localhost:8080 and the webServer entry `cd accountable && go run ./cmd/server` from accountable/playwright.config.ts.
- Verify: cd accountable && go test ./... && npx playwright test e2e/harness.spec.ts

### crm-bjw: accountable/e2e/auth.spec.ts
- Scope: sign-in form, invalid password error, valid sign-in with alex@accountable.local, initials menu, theme toggle persistence, sign-out (N1–N5, U1–U3).
- Verify: cd accountable && go test ./... && npx playwright test e2e/auth.spec.ts

## Future considerations

- Deals create form and late-row styling belong to week1-ui. If week1-ui is not reopened, crm-yi8 cannot pass.
