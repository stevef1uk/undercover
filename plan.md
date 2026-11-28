# Implementation plan — phase hardening-e2e

Scope: Playwright E2E harness for the Accountable CRM. Nine implement beads cover exactly the `required_files` of this phase. No beads are created in this pass; every path below already has a bead in the rig database. Paths are relative to the rig root and keep the `accountable/` prefix.

## Bead map

### crm-6bp: accountable/package.json
- Scope: Playwright package manifest. Only `@playwright/test` as devDependency and a `test` script that runs chromium. No runtime dependencies.
- Architecture: architecture.md "E2E / integration testing" and SPEC "Technical requirements for Playwright".
- Status: closed.
- Acceptance: package.json parses as JSON; devDependencies contains only `@playwright/test`.
- Verify: `cd accountable && node -e "JSON.parse(require('fs').readFileSync('package.json','utf8'))"`

### crm-ba1: accountable/playwright.config.ts
- Scope: config with `baseURL: 'http://localhost:8080'`, `testDir: './e2e'`, chromium project, and a webServer entry running `go run ./cmd/server`.
- Architecture: SPEC "Technical requirements for Playwright"; architecture.md "E2E / integration testing".
- Status: closed.
- Acceptance: baseURL and port 8080 match SPEC; retries and reporter do not hide failures.
- Verify: `cd accountable && npx playwright --version`

### crm-03t: accountable/e2e/navigation.spec.ts
- Scope: five nav items (Dashboard, Organizations, Contacts, Deals, Pipeline) are visible, each switches the view, and the active item is marked.
- Architecture: SPEC Playwright table row `navigation.spec.ts`.
- Acceptance: each nav click shows the matching section and marks the nav item active.
- Verify: `cd accountable && npx playwright test e2e/navigation.spec.ts`

### crm-rti: accountable/e2e/organizations.spec.ts
- Scope: organization create, list, edit and delete through the UI; empty state after the last delete.
- Architecture: SPEC Playwright table row `organizations.spec.ts`.
- Acceptance: a created organization appears in the list; edit and delete work; the empty state shows after deletion.
- Verify: `cd accountable && npx playwright test e2e/organizations.spec.ts`

### crm-k3f: accountable/e2e/contacts.spec.ts
- Scope: status filter (All, Lead, Qualified, Customer) and contact create, edit and delete.
- Architecture: SPEC Playwright table row `contacts.spec.ts`.
- Acceptance: the filter shows only matching contacts; a contact can be created through the form and appears in the table.
- Current blocker: the create POST returns 400 because `submitContact()` in `accountable/web/app.js` sends `organization_id` as a string, and the Go handler expects int64. The fix belongs to the completed core-ui file, not to this phase. The planner does not edit app.js. The QA rewind routes it to the owner of `accountable/web/app.js`.
- Verify: `cd accountable && npx playwright test e2e/contacts.spec.ts`

### crm-aj8: accountable/e2e/deals.spec.ts
- Scope: deal create, edit and delete; value formatted as USD; late open deals visually distinct.
- Architecture: SPEC Playwright table row `deals.spec.ts`.
- Acceptance: a deal can be created, edited and deleted; value renders as currency; late open deals carry a distinct highlight.
- Verify: `cd accountable && npx playwright test e2e/deals.spec.ts`

### crm-ngs: accountable/e2e/pipeline.spec.ts
- Scope: six stage columns; deal cards in the correct column; a UI stage change moves the card and is confirmed through `GET /api/deals`.
- Architecture: SPEC Playwright table row `pipeline.spec.ts`.
- Acceptance: six columns are visible; a card moves on stage change; the API reflects the new stage.
- Verify: `cd accountable && npx playwright test e2e/pipeline.spec.ts`

### crm-awp: accountable/e2e/activities.spec.ts
- Scope: log an activity against a contact or deal, see it in the timeline, see a follow-up on the Dashboard, and mark it done.
- Architecture: SPEC Playwright table row `activities.spec.ts`.
- Status: closed.
- Acceptance: the activities API returns a JSON list; the browser flow matches the acceptance above.
- Verify: `cd accountable && npx playwright test e2e/activities.spec.ts`

### crm-64x: accountable/e2e/dashboard.spec.ts
- Scope: dashboard loads and shows pipeline value, open deal count, follow-ups and recent activity; numbers update after a deal or activity is created. This is the last spec bead and runs the full phase verify.
- Architecture: SPEC Playwright table row `dashboard.spec.ts`.
- Acceptance: each dashboard figure is present and changes after the matching create action.
- Verify: `cd accountable && go test ./... && npx playwright test`

## Ordering

1. crm-6bp (closed), crm-ba1 (closed)
2. crm-03t, crm-rti, crm-k3f, crm-aj8, crm-ngs, crm-awp, crm-64x

## Future considerations

Failures caused by missing or incorrect files from completed phases (core-ui, pipeline-activities, full-api, foundation) are not planning defects. They are handled by the QA rewind to the owning phase.
