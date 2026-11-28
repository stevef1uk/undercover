# Implementation plan (phase week1-e2e)

Scope: the nine Playwright end-to-end specs under `accountable/e2e/` listed in `required_files`. No other phase's files are planned here. Bead IDs come from `bd list --limit=0 --all` in this session.

Phase verify: `cd accountable && go test ./... && npx playwright test`. The Go half runs `accountable/internal/api`, `accountable/internal/auth`, and `accountable/internal/store`. `accountable/cmd/server` has no test files. The Playwright half is required before any bead is closed. Polecat scope currently rejects `npx`, so the bead stays open until the full verify runs in a session that permits it.

## Bead map

### crm-bjw: accountable/e2e/auth.spec.ts
- Scope: sign-in, wrong-password rejection, and sign-out through the login form and user menu.
- Architecture: login view (`#login-view`, `#login-email`, `#login-password`, `#login-submit`, `#login-error`), app shell (`#app-shell`), user menu (`#user-menu-button`, `#signout-button`). The demo teammate is seeded by `accountable/cmd/server/main.go` seedTeammates.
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

### crm-ce2: accountable/e2e/contacts.spec.ts
- Scope: create and cancel contacts from the contacts view.
- Architecture: `#nav-contacts`, `#view-contacts`, `#contact-new`, `#contact-form`, `#contact-name-input`, `#contact-email`, `#contact-save`, `#contact-cancel`, `#contact-table-body`.
- Interfaces: none exported (spec file).
- Depends on: `accountable/e2e/auth.spec.ts` sign-in flow (duplicated locally, not imported).
- Consumed by: `<none>`
- Acceptance: saving a new contact adds its name to `#contact-table-body`; cancelling hides `#contact-form` and keeps the cancelled name out of the table.
- Verify: `cd accountable && go test ./... && npx playwright test e2e/contacts.spec.ts`. The bead stays in progress until this full verify passes.

### crm-yi8: accountable/e2e/deals.spec.ts
- Scope: deal creation through the deals section.
- Architecture: `#nav-deals`, `#section-deals`, deal form and table controls per architecture.md frontend section.
- Interfaces: none exported (spec file).
- Depends on: `<none>`
- Consumed by: `<none>`
- Acceptance: a new deal appears in the deals table with the entered title and value; an empty required field blocks save.
- Verify: `cd accountable && npx playwright test e2e/deals.spec.ts`

### crm-u4r: accountable/e2e/pipeline.spec.ts
- Scope: pipeline section shows deals grouped by stage.
- Architecture: `#nav-pipeline`, `#section-pipeline`, stage columns per architecture.md.
- Interfaces: none exported (spec file).
- Depends on: `<none>`
- Consumed by: `<none>`
- Acceptance: opening the pipeline shows one column per stage; a deal in a stage appears in that column.
- Verify: `cd accountable && npx playwright test e2e/pipeline.spec.ts`

### crm-3ce: accountable/e2e/organizations.spec.ts
- Scope: organization list and create flow.
- Architecture: `#nav-organizations`, `#section-organizations`, organization form and table per architecture.md.
- Interfaces: none exported (spec file).
- Depends on: `<none>`
- Consumed by: `<none>`
- Acceptance: creating an organization adds it to the organizations table; the list loads for the seeded demo account.
- Verify: `cd accountable && npx playwright test e2e/organizations.spec.ts`

### crm-edf: accountable/e2e/search.spec.ts
- Scope: global search returns matching records.
- Architecture: search input and results per architecture.md, backed by `accountable/internal/api/search.go`.
- Interfaces: none exported (spec file). Consumes the search HTTP route exposed by `accountable/internal/api/search.go`.
- Depends on: `accountable/internal/api/search.go` (route contract only; bead crm-w9y).
- Consumed by: `<none>`
- Acceptance: a query matching a seeded contact or organization name lists it in results; a non-matching query shows an empty result state.
- Verify: `cd accountable && npx playwright test e2e/search.spec.ts`

### crm-48q: accountable/e2e/activities.spec.ts
- Scope: activities section lists and records activities.
- Architecture: activities section and form per architecture.md.
- Interfaces: none exported (spec file).
- Depends on: `<none>`
- Consumed by: `<none>`
- Acceptance: recording an activity adds it to the activities list with its subject; the list renders for the signed-in user.
- Verify: `cd accountable && npx playwright test e2e/activities.spec.ts`

### crm-vnm: accountable/e2e/dashboard.spec.ts
- Scope: dashboard is the default landing section with summary widgets.
- Architecture: `#section-dashboard` active on load; dashboard summary elements per architecture.md.
- Interfaces: none exported (spec file).
- Depends on: `<none>`
- Consumed by: `<none>`
- Acceptance: after sign-in the dashboard section is active and its summary widgets render with non-empty values for seeded data.
- Verify: `cd accountable && npx playwright test e2e/dashboard.spec.ts`

## Ordering

Auth first (`crm-bjw`), because every other spec signs in through the same form. Navigation, contacts, deals, pipeline, organizations, activities, and dashboard follow. Search depends on the search route in `accountable/internal/api/search.go`, which is already closed (`crm-w9y`).

## Future considerations

- Polecat scope rejects `npx`, so the Playwright half of the phase verify cannot run from polecat sessions. This blocks closing `crm-ce2` and the remaining e2e beads. Resolution belongs to the operator or the workflow profile.
