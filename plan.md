# Implementation plan

Phase: week1-e2e. Every bead is a Playwright browser spec. Verification for each bead: `cd accountable && go test ./... && npx playwright test`. Specs sign in as the seeded demo teammate `alex@accountable.local` / `password123`. No unit-test bullets apply to these files.

Dependency rule: `Depends on` lists only earlier files in this map, using full paths. The graph is acyclic: auth -> navigation -> organizations and contacts -> deals -> pipeline and activities -> dashboard; search depends on organizations, contacts, and deals.

## Bead map

### crm-bjw: accountable/e2e/auth.spec.ts
- Scope: sign-in success, wrong-password error, and sign-out.
- Architecture: login view `#login-view`, `#login-email`, `#login-password`, `#login-submit`, `#login-error`; shell `#app-shell`; user menu `#user-menu-button`, `#signout-button`.
- Depends on: <none>.
- Acceptance:
  - Valid credentials hide `#login-view` and show `#app-shell`.
  - Wrong password keeps `#login-view` visible, shows text in `#login-error`, and keeps `#app-shell` hidden.
  - Sign-out from the user menu returns to `#login-view`.

### crm-684: accountable/e2e/navigation.spec.ts
- Scope: sidebar navigation switches the active section and nav state.
- Architecture: sections `#section-dashboard`, `#section-organizations`, `#section-contacts`, `#section-deals`, `#section-pipeline`; links `#nav-*`.
- Depends on: accountable/e2e/auth.spec.ts.
- Acceptance:
  - Dashboard section is active on load.
  - Each nav click activates exactly its section and clears the previous one.
  - The clicked nav link carries the `active` class.

### crm-3ce: accountable/e2e/organizations.spec.ts
- Scope: create, edit, and delete organizations through the form and table.
- Architecture: `#organization-name`, `#organization-industry`, `#organization-website`, `#organization-submit`, `#organization-id`, `#organization-error`, `#organizations-tbody`, `#organizations-empty`; POST 201, PUT 200, DELETE 204 on `/api/organizations`.
- Depends on: accountable/e2e/auth.spec.ts, accountable/e2e/navigation.spec.ts.
- Acceptance:
  - A form submission returns 201, the new name appears in `#organizations-tbody`, and `#organizations-empty` is hidden.
  - Editing a seeded row loads its name into the form, PUT returns 200, and the table shows only the renamed row.
  - Deleting a row (confirm accepted) returns 204; deleting the last row shows `#organizations-empty`.

### crm-ce2: accountable/e2e/contacts.spec.ts
- Scope: create and cancel contacts from the contacts section.
- Architecture: `#contact-new`, `#contact-form`, `#contact-name-input`, `#contact-email`, `#contact-save`, `#contact-cancel`, `#contact-table-body`, `#view-contacts`.
- Depends on: accountable/e2e/auth.spec.ts, accountable/e2e/navigation.spec.ts.
- Acceptance:
  - Saving a uniquely named contact with an email adds that name to `#contact-table-body`.
  - Cancelling after typing a name hides `#contact-form` and the name never reaches `#contact-table-body`.

### crm-yi8: accountable/e2e/deals.spec.ts
- Scope: deal creation and USD display in the deals section.
- Architecture: `#section-deals`, `#view-deals`; POST `/api/deals` with `name`, `stage`, `value` (cents), `organization_id`.
- Depends on: accountable/e2e/auth.spec.ts, accountable/e2e/navigation.spec.ts, accountable/e2e/organizations.spec.ts.
- Acceptance:
  - A created deal appears in the deals list by name.
  - A value entered in cents renders as a USD string matching `^$[\d,]+$`.
  - The stage shown matches the stored stage (for example, New).

### crm-u4r: accountable/e2e/pipeline.spec.ts
- Scope: pipeline board stage columns and card movement.
- Architecture: `#section-pipeline`, `#view-pipeline`; stage columns and deal cards per frontend.md.
- Depends on: accountable/e2e/navigation.spec.ts, accountable/e2e/deals.spec.ts.
- Acceptance:
  - A seeded deal appears as a card in the column for its stage.
  - Moving a card with the UI control updates its column and persists after reload.
  - Totals for the source and destination columns update.

### crm-48q: accountable/e2e/activities.spec.ts
- Scope: log an activity and see it in the activities list.
- Architecture: `#section-activities`, `#view-activities`; POST `/api/activities` through the form.
- Depends on: accountable/e2e/auth.spec.ts, accountable/e2e/navigation.spec.ts, accountable/e2e/contacts.spec.ts.
- Acceptance:
  - A subject entered through the form adds a row to the activities list.
  - Type and linked record name appear when set.
  - An empty subject adds no row and shows a validation message.

### crm-vnm: accountable/e2e/dashboard.spec.ts
- Scope: dashboard KPIs and stage chart after returning via navigation.
- Architecture: `#dash-expected-revenue`, `#dash-won-month`, `#dash-open-value`, `#dash-open-count`, `#dash-stage-chart`, `#dash-stage-totals`, `#view-dashboard`.
- Depends on: accountable/e2e/navigation.spec.ts, accountable/e2e/deals.spec.ts, accountable/e2e/pipeline.spec.ts.
- Acceptance:
  - After leaving and returning via `#nav-dashboard`, all four KPIs are visible and non-empty.
  - `#dash-open-value`, `#dash-expected-revenue`, and `#dash-won-month` match `^$[\d,]+$`.
  - `#dash-stage-chart` and `#dash-stage-totals` are attached to the DOM.

### crm-edf: accountable/e2e/search.spec.ts
- Scope: global search across organizations, contacts, and deals with debounced input.
- Architecture: `#global-search`, `#search-results`; GET `/api/search?q=`.
- Depends on: accountable/e2e/auth.spec.ts, accountable/e2e/organizations.spec.ts, accountable/e2e/contacts.spec.ts, accountable/e2e/deals.spec.ts.
- Acceptance:
  - A unique token matches the seeded organization, contact, and deal names in `#search-results`.
  - Typing fires fewer search requests than keystrokes (debounce).
  - A query with no matches shows no result items, and clearing the input hides `#search-results`.

## Future considerations
- None for this phase.
