# Implementation plan — phase hardening-e2e

Scope: Playwright E2E harness for the Accountable CRM. Nine implement beads cover exactly the `required_files` of this phase. No new beads are created in this pass; every path below already has a bead in the rig database. Paths are relative to the rig root and keep the `accountable/` prefix. Verification for the phase is `cd accountable && go test ./... && npx playwright test`.

## Bead map

### crm-6bp: accountable/package.json
- Scope: Playwright package manifest. `@playwright/test` is the only devDependency and the `test` script runs the chromium project. No runtime dependencies.
- Architecture: architecture.md "E2E / integration testing" and SPEC "Technical requirements for Playwright".
- Acceptance: package.json parses as JSON; devDependencies contains only `@playwright/test`; the `test` script targets chromium.
- Verify: `cd accountable && node -e "JSON.parse(require('fs').readFileSync('package.json','utf8'))"`

### crm-ba1: accountable/playwright.config.ts
- Scope: config with `testDir: './e2e'`, `baseURL: 'http://localhost:8080'`, a chromium project, and a webServer entry running `go run ./cmd/server`.
- Architecture: SPEC "Technical requirements for Playwright"; architecture.md "E2E / integration testing".
- Acceptance: baseURL and port 8080 match SPEC; retries and reporter do not hide failures.
- Verify: `cd accountable && npx playwright --version`

### crm-03t: accountable/e2e/navigation.spec.ts
- Scope: clicking each sidebar item (Dashboard, Organizations, Contacts, Deals, Pipeline) shows the matching section and marks that nav item active; the previous section is hidden.
- Architecture: SPEC Playwright table row `navigation.spec.ts`.
- Acceptance: each nav click shows the matching `#section-*` element with the active class and removes it from the prior section.
- Verify: `cd accountable && npx playwright test e2e/navigation.spec.ts`

### crm-rti: accountable/e2e/organizations.spec.ts
- Scope: organization create, list, edit and delete through the UI; empty state after the last delete.
- Architecture: SPEC Playwright table row `organizations.spec.ts`.
- Acceptance: a created organization appears in the list; edit and delete work; the empty state shows after deletion.
- Verify: `cd accountable && npx playwright test e2e/organizations.spec.ts`

### crm-k3f: accountable/e2e/contacts.spec.ts
- Scope: one test seeds an organization through `POST /api/organizations`, opens the Contacts section, picks a real organization in `#contact-organization-id`, fills name and email, submits `#contact-submit`, and checks the new contact in `#contacts-tbody`.
- Architecture: SPEC Playwright table row `contacts.spec.ts`.
- Acceptance: the seeded organization returns HTTP 201; the organization select is populated before selection; after submit `#contact-error` is empty, the contact name appears in `#contacts-tbody`, and `#contacts-empty` is hidden.
- Verify: `cd accountable && npx playwright test e2e/contacts.spec.ts`

### crm-aj8: accountable/e2e/deals.spec.ts
- Scope: deal create, edit and delete; value formatted as USD; late open deals visually distinct.
- Architecture: SPEC Playwright table row `deals.spec.ts`.
- Acceptance: a deal can be created, edited and deleted; value renders as currency; late open deals carry a distinct highlight.
- Verify: `cd accountable && npx playwright test e2e/deals.spec.ts`

### crm-ngs: accountable/e2e/pipeline.spec.ts
- Scope: six stage columns; deal cards in the correct column; a stage change made in the UI moves the card and is confirmed through `GET /api/deals`.
- Architecture: SPEC Playwright table row `pipeline.spec.ts`.
- Acceptance: six columns are visible; a card moves on stage change; the API reflects the new stage.
- Verify: `cd accountable && npx playwright test e2e/pipeline.spec.ts`

### crm-awp: accountable/e2e/activities.spec.ts
- Scope: the activities API returns a JSON list with status 200.
- Architecture: SPEC Playwright table row `activities.spec.ts`.
- Acceptance: `GET /api/activities` returns 200 and an array body.
- Verify: `cd accountable && npx playwright test e2e/activities.spec.ts`

### crm-64x: accountable/e2e/dashboard.spec.ts
- Scope: dashboard loads and shows pipeline value, open deal count, follow-ups and recent activity; figures update after a deal or activity is created. This is the last spec bead and carries the full phase verify.
- Architecture: SPEC Playwright table row `dashboard.spec.ts`.
- Acceptance: each dashboard figure is present and changes after the matching create action.
- Verify: `cd accountable && go test ./... && npx playwright test`

## Ordering

1. crm-6bp, crm-ba1 (configuration and manifest first)
2. crm-03t, crm-rti, crm-k3f, crm-aj8, crm-ngs, crm-awp
3. crm-64x (dashboard, runs the full phase verify)

## Future considerations

Failures caused by missing or incorrect files from completed phases are not planning defects in this phase. They are handled by the QA rewind to the owning phase and are out of scope for the beads above.
