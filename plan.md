# Implementation plan - phase week1-e2e

Scope: Playwright end-to-end specs for the CRM, covering exactly the 10 paths in required_files for this phase. Go API and server files belong to later phases and are not planned here.

Verification for every bead: run the Playwright suite from the accountable directory with npx playwright test.

## Bead status snapshot

| Bead | Path | Status |
|------|------|--------|
| crm-mks | accountable/e2e/harness.spec.ts | closed |
| crm-bjw | accountable/e2e/auth.spec.ts | closed |
| crm-ce2 | accountable/e2e/contacts.spec.ts | closed |
| crm-48q | accountable/e2e/activities.spec.ts | closed |
| crm-vnm | accountable/e2e/dashboard.spec.ts | in_progress |
| crm-684 | accountable/e2e/navigation.spec.ts | open |
| crm-3ce | accountable/e2e/organizations.spec.ts | open |
| crm-yi8 | accountable/e2e/deals.spec.ts | open |
| crm-u4r | accountable/e2e/pipeline.spec.ts | open |
| crm-edf | accountable/e2e/search.spec.ts | open |

No duplicate beads exist for these paths. Do not create new beads for them. Reopen or update a bead only if its file is missing or stubbed.

## Bead map

### crm-mks: accountable/e2e/harness.spec.ts
- Scope: Playwright config check for baseURL and webServer wiring.
- Architecture: e2e harness section of architecture.md.
- Interfaces: none (test file).
- Depends on: none
- Consumed by: none
- Acceptance: config baseURL is http://localhost:8080; webServer command is go run ./cmd/server; webServer url is http://localhost:8080.

### crm-bjw: accountable/e2e/auth.spec.ts
- Scope: login, bad-password error, and sign-out against the seeded demo teammate.
- Architecture: auth section of architecture.md.
- Interfaces: DOM ids #login-view, #login-email, #login-password, #login-submit, #login-error, #app-shell, #user-menu-button, #signout-button.
- Depends on: harness (crm-mks).
- Consumed by: contacts, activities, dashboard specs.
- Acceptance: valid credentials show #app-shell and hide #login-view; wrong password shows non-empty #login-error and stays on login; sign-out returns to #login-view.

### crm-ce2: accountable/e2e/contacts.spec.ts
- Scope: create a contact via POST /api/contacts, then find it with the contacts filter.
- Architecture: contacts section of architecture.md.
- Interfaces: POST /api/contacts returns 201; #nav-contacts, #view-contacts, #contact-filter, #contact-table-body.
- Depends on: auth (crm-bjw).
- Consumed by: none
- Acceptance: create returns 201; the new row appears in #contact-table-body after filtering by the unique name.

### crm-48q: accountable/e2e/activities.spec.ts
- Scope: activities section flows as covered by the existing spec.
- Architecture: activities section of architecture.md.
- Depends on: auth (crm-bjw).
- Consumed by: none
- Acceptance: assertions match the existing validated spec; do not change them.

### crm-vnm: accountable/e2e/dashboard.spec.ts
- Scope: KPIs render after navigating away and back via the nav control; currency KPIs are USD formatted.
- Architecture: dashboard section of architecture.md.
- Interfaces: #dash-expected-revenue, #dash-won-month, #dash-open-value, #dash-open-count, #dash-stage-chart, #dash-stage-totals, #view-dashboard, #nav-dashboard, #nav-organizations.
- Depends on: auth (crm-bjw), navigation (crm-684).
- Consumed by: none
- Acceptance: each KPI is visible and non-empty; stage chart and totals are attached; currency KPIs match the USD pattern.

### crm-684: accountable/e2e/navigation.spec.ts
- Scope: nav items switch the visible section and the active nav class.
- Architecture: navigation section of architecture.md.
- Interfaces: #nav-dashboard, #nav-organizations, #nav-contacts, #nav-deals, #nav-pipeline, #section-* ids.
- Depends on: auth (crm-bjw).
- Consumed by: dashboard (crm-vnm).
- Acceptance: each nav click activates the matching #section-* and clears active from the previous section.

### crm-3ce: accountable/e2e/organizations.spec.ts
- Scope: organizations section flows.
- Architecture: organizations section of architecture.md.
- Depends on: auth (crm-bjw), navigation (crm-684).
- Consumed by: none
- Acceptance: assertions match the existing validated spec; do not change them.

### crm-yi8: accountable/e2e/deals.spec.ts
- Scope: deals section flows.
- Architecture: deals section of architecture.md.
- Depends on: auth (crm-bjw), navigation (crm-684).
- Consumed by: pipeline (crm-u4r).
- Acceptance: assertions match the existing validated spec; do not change them.

### crm-u4r: accountable/e2e/pipeline.spec.ts
- Scope: pipeline stage view flows.
- Architecture: pipeline section of architecture.md.
- Depends on: auth (crm-bjw), navigation (crm-684), deals (crm-yi8).
- Consumed by: none
- Acceptance: assertions match the existing validated spec; do not change them.

### crm-edf: accountable/e2e/search.spec.ts
- Scope: global search flows as covered by the existing spec.
- Architecture: search section of architecture.md.
- Depends on: auth (crm-bjw), contacts (crm-ce2).
- Consumed by: none
- Acceptance: assertions match the existing validated spec; do not change them.

## Ordering

1. harness (crm-mks)
2. auth (crm-bjw)
3. navigation (crm-684), contacts (crm-ce2), activities (crm-48q), organizations (crm-3ce)
4. deals (crm-yi8), search (crm-edf)
5. pipeline (crm-u4r)
6. dashboard (crm-vnm)

## Future considerations

- Go unit tests and the server entrypoint are handled in later phases.
