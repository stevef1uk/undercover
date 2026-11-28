# Implementation plan (phase week1-e2e)

Scope: the nine Playwright end-to-end specs under `accountable/e2e/` listed in `required_files` for this phase. Bead IDs below come from `bd list --all --flat --limit=0 in this session. Files owned by other phases (including `accountable/e2e/harness.spec.ts`, owned by week1-e2e-harness) are not planned here.

Phase verify: `cd accountable && go test ./... && npx playwright test`. The Go half covers `accountable/internal/api`, `accountable/internal/auth` and `accountable/internal/store`. The Playwright half runs against a live server on `http://localhost:8080`.

## Bead map

### crm-bjw: accountable/e2e/auth.spec.ts
- Scope: sign-in with valid credentials, wrong-password rejection, and sign-out through the user menu.
- Architecture: `#login-view`, `#login-email`, `#login-password`, `#login-submit`, `#login-error`, `#app-shell`, `#user-menu-button`, `#signout-button`. Demo teammate seeded by `accountable/cmd/server/main.go` seedTeammates.
- Interfaces: none exported (spec file).
- Depends on: `<none>`
- Consumed by: `<none>`
- Acceptance: valid credentials show `#app-shell` and hide `#login-view`; a wrong password shows a non-empty `#login-error` and keeps the login view; sign-out returns to `#login-view`.
- Verify: `cd accountable && npx playwright test e2e/auth.spec.ts`

### crm-684: accountable/e2e/navigation.spec.ts
- Scope: sidebar navigation switches the active section.
- Architecture: nav items `#nav-dashboard`, `#nav-organizations`, `#nav-contacts`, `#nav-deals`, `#nav-pipeline`; sections `#section-<name>` with class `active`.
- Interfaces: none exported (spec file).
- Depends on: `<none>`
- Consumed by: `<none>`
- Acceptance: clicking each nav item makes its section active, removes `active` from the previous section, and marks the nav item active. Initial load shows the dashboard section active.
- Verify: `cd accountable && npx playwright test e2e/navigation.spec.ts`

### crm-3ce: accountable/e2e/organizations.spec.ts
- Scope: organization create, list, edit and delete, including the empty state after the last delete.
- Architecture: `#nav-organizations`, `#section-organizations`, organization form and table per architecture.md.
- Interfaces: none exported (spec file).
- Depends on: `<none>`
- Consumed by: `<none>`
- Acceptance: creating an organization adds it to the organizations table; editing and deleting update the table; the empty state appears after the last delete.
- Verify: `cd accountable && npx playwright test e2e/organizations.spec.ts`

### crm-ce2: accountable/e2e/contacts.spec.ts
- Scope: create and cancel contacts from the contacts view.
- Architecture: `#nav-contacts`, `#view-contacts`, `#contact-new`, `#contact-form`, `#contact-name-input`, `#contact-email`, `#contact-save`, `#contact-cancel`, `#contact-table-body`.
- Interfaces: none exported (spec file).
- Depends on: sign-in flow from `accountable/e2e/auth.spec.ts` (duplicated locally, not imported).
- Consumed by: `<none>`
- Acceptance: saving a new contact adds its name to `#contact-table-body`; cancelling hides `#contact-form` and keeps the cancelled name out of the table.
- Verify: `cd accountable && go test ./... && npx playwright test e2e/contacts.spec.ts`

### crm-yi8: accountable/e2e/deals.spec.ts
- Scope: deal create, edit and delete; value rendered as USD currency; late open deals carry a distinct highlight.
- Architecture: `#nav-deals`, `#section-deals`, deal form and table controls per architecture.md.
- Interfaces: none exported (spec file).
- Depends on: `<none>`
- Consumed by: `<none>`
- Acceptance: a new deal appears in the deals table with the entered name and value; an empty required field blocks save; late open deals show the highlight.
- Verify: `cd accountable && npx playwright test e2e/deals.spec.ts`

### crm-u4r: accountable/e2e/pipeline.spec.ts
- Scope: pipeline section shows six stage columns and moves deal cards on stage change.
- Architecture: `#nav-pipeline`, `#section-pipeline`, stage columns per architecture.md.
- Interfaces: none exported (spec file).
- Depends on: `<none>`
- Consumed by: `<none>`
- Acceptance: six stage columns are visible; a deal card appears in its stage column; a UI stage change moves the card and is confirmed by the deal list route.
- Verify: `cd accountable && npx playwright test e2e/pipeline.spec.ts`

### crm-48q: accountable/e2e/activities.spec.ts
- Scope: log an activity against a contact or deal, see it in the timeline, see the follow-up on the dashboard, and mark it done.
- Architecture: activities section and form per architecture.md; activities routes per the HTTP table.
- Interfaces: none exported (spec file).
- Depends on: `<none>`
- Consumed by: `<none>`
- Acceptance: recording an activity adds it to the timeline with its description; the follow-up appears on the dashboard; marking it done updates its state.
- Verify: `cd accountable && npx playwright test e2e/activities.spec.ts`

### crm-vnm: accountable/e2e/dashboard.spec.ts
- Scope: dashboard shows pipeline value, open deal count, follow-ups and recent activity, and the numbers change after a deal or activity is created.
- Architecture: `#section-dashboard` active on load; dashboard KPI elements per architecture.md; `GET /api/dashboard` contract.
- Interfaces: none exported (spec file).
- Depends on: `<none>`
- Consumed by: `<none>`
- Acceptance: after sign-in the dashboard is active and its KPI values render; creating a deal or activity changes the displayed numbers.
- Verify: `cd accountable && npx playwright test e2e/dashboard.spec.ts`

### crm-edf: accountable/e2e/search.spec.ts
- Scope: global search from the top bar returns matching records and an empty state for non-matches.
- Architecture: top-bar search input and results per architecture.md, backed by `GET /api/search?q=` implemented in `accountable/internal/api/search.go`.
- Interfaces: none exported (spec file). Consumes the search HTTP route only.
- Depends on: `accountable/internal/api/search.go` (route contract; implemented in the search-and-dashboard-api phase, bead crm-w9y, already closed).
- Consumed by: `<none>`
- Acceptance: a query matching a seeded contact or organization name lists it in results; a non-matching query shows an empty result state.
- Verify: `cd accountable && npx playwright test e2e/search.spec.ts`

## Ordering

Auth first (`crm-bjw`), because every other spec signs in through the same form. Navigation, organizations, contacts, deals, pipeline, activities and dashboard follow. Search depends only on the closed route bead `crm-w9y`.

## Future considerations

- The Playwright half of the phase verify depends on the polecat session being allowed to run `npx`. Resolution belongs to the operator or the workflow profile.
