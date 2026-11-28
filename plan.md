# Implementation plan — phase hardening-e2e

Scope: Playwright E2E harness for the Accountable CRM. Nine implement beads cover exactly the `required_files` of this phase. No beads are created in this pass: the existing beads already cover every required path (crm-6bp closed, crm-ba1 in_progress, seven spec beads open). Paths are relative to the rig root and keep the `accountable/` prefix.

## Bead map

### crm-6bp: accountable/package.json
- Scope: Playwright test package manifest. Only @playwright/test as devDependency, plus a `test` script that runs chromium. No runtime dependencies. Status: closed; artifact validated.
- Architecture: "E2E harness (`accountable/package.json`, `accountable/playwright.config.ts`, `accountable/e2e/*.spec.ts`)" in architecture.md Overview; SPEC Playwright technical requirements.
- Interfaces: npm script `test` = `npx playwright test --project=chromium`; devDependency `@playwright/test` pinned at 1.62.1.
- Depends on: <none>
- Consumed by: accountable/playwright.config.ts (crm-ba1), accountable/e2e/navigation.spec.ts (crm-03t), accountable/e2e/organizations.spec.ts (crm-rti), accountable/e2e/contacts.spec.ts (crm-k3f), accountable/e2e/deals.spec.ts (crm-aj8), accountable/e2e/pipeline.spec.ts (crm-ngs), accountable/e2e/activities.spec.ts (crm-awp), accountable/e2e/dashboard.spec.ts (crm-64x)
- Acceptance: package.json parses as JSON; devDependencies contains only @playwright/test; no runtime dependencies are added.
- Verify: `cd accountable && node -e "JSON.parse(require('fs').readFileSync('package.json','utf8'))"`

### crm-ba1: accountable/playwright.config.ts
- Scope: Playwright configuration targeting the live server at http://localhost:8080, testDir `./e2e`, chromium project, and a webServer entry that runs `go run ./cmd/server`.
- Architecture: SPEC "Technical requirements for Playwright": `playwright.config.ts` with `baseURL: 'http://localhost:8080'`; architecture.md Overview E2E harness.
- Interfaces: default export from `defineConfig`; `baseURL` = `http://localhost:8080`; `testDir` = `./e2e`; projects: chromium (Desktop Chrome).
- Depends on: accountable/package.json (crm-6bp)
- Consumed by: all seven spec beads (crm-03t, crm-rti, crm-k3f, crm-aj8, crm-ngs, crm-awp, crm-64x)
- Acceptance: config loads under `npx playwright test --list` once spec files exist; baseURL and port 8080 match SPEC exactly; retries and reporter settings do not hide failures.
- Verify (artifact check while spec beads are still open): `cd accountable && npx playwright --version`; the full phase verify `cd accountable && go test ./... && npx playwright test` is run by the final spec bead, because Playwright exits 1 with "No tests found" until at least one spec exists. The bead may close on its artifact check once the config loads without MODULE_NOT_FOUND.

### crm-03t: accountable/e2e/navigation.spec.ts
- Scope: navigation coverage only.
- Architecture: SPEC Playwright requirements table row `navigation.spec.ts`.
- Interfaces: none (test file).
- Depends on: accountable/playwright.config.ts (crm-ba1), accountable/package.json (crm-6bp)
- Consumed by: <none>
- Acceptance: all five nav items (Dashboard, Organizations, Contacts, Deals, Pipeline) are visible; clicking each shows the correct view; the active nav item is marked active.
- Verify: `cd accountable && npx playwright test e2e/navigation.spec.ts`

### crm-rti: accountable/e2e/organizations.spec.ts
- Scope: organization CRUD through the UI.
- Architecture: SPEC requirements table row `organizations.spec.ts`.
- Interfaces: none (test file).
- Depends on: accountable/playwright.config.ts (crm-ba1), accountable/package.json (crm-6bp)
- Consumed by: <none>
- Acceptance: organization list is visible; an organization can be created, appears in the list, be edited, and be deleted; an empty state appears after the last deletion.
- Verify: `cd accountable && npx playwright test e2e/organizations.spec.ts`

### crm-k3f: accountable/e2e/contacts.spec.ts
- Scope: contact CRUD and the status filter.
- Architecture: SPEC requirements table row `contacts.spec.ts`.
- Interfaces: none (test file).
- Depends on: accountable/playwright.config.ts (crm-ba1), accountable/package.json (crm-6bp)
- Consumed by: <none>
- Acceptance: status filter works; a contact can be created, edited and deleted; the filtered list shows only the matching subset.
- Verify: `cd accountable && npx playwright test e2e/contacts.spec.ts`

### crm-aj8: accountable/e2e/deals.spec.ts
- Scope: deal CRUD and presentation rules.
- Architecture: SPEC requirements table row `deals.spec.ts`.
- Interfaces: none (test file).
- Depends on: accountable/playwright.config.ts (crm-ba1), accountable/package.json (crm-6bp)
- Consumed by: <none>
- Acceptance: a deal can be created, edited and deleted; value is displayed as currency; late open deals are visually distinct from other deals.
- Verify: `cd accountable && npx playwright test e2e/deals.spec.ts`

### crm-ngs: accountable/e2e/pipeline.spec.ts
- Scope: pipeline board behavior.
- Architecture: SPEC requirements table row `pipeline.spec.ts`.
- Interfaces: none (test file).
- Depends on: accountable/playwright.config.ts (crm-ba1), accountable/package.json (crm-6bp)
- Consumed by: <none>
- Acceptance: all six stage columns are visible; deal cards appear in the correct column; changing stage through the UI moves the card and persists the change.
- Verify: `cd accountable && npx playwright test e2e/pipeline.spec.ts`

### crm-awp: accountable/e2e/activities.spec.ts
- Scope: activity logging, timelines, follow-ups and completion.
- Architecture: SPEC requirements table row `activities.spec.ts`.
- Interfaces: none (test file).
- Depends on: accountable/playwright.config.ts (crm-ba1), accountable/package.json (crm-6bp)
- Consumed by: <none>
- Acceptance: an activity can be logged against a contact or a deal; it appears in the relevant timeline or list; a follow-up appears on the Dashboard; an activity can be marked done.
- Verify: `cd accountable && npx playwright test e2e/activities.spec.ts`

### crm-64x: accountable/e2e/dashboard.spec.ts
- Scope: dashboard metrics and recent activity. This is the last spec bead; it runs the full phase verify.
- Architecture: SPEC requirements table row `dashboard.spec.ts`.
- Interfaces: none (test file).
- Depends on: accountable/playwright.config.ts (crm-ba1), accountable/package.json (crm-6bp), and all other spec beads for the full-suite run.
- Consumed by: <none>
- Acceptance: dashboard loads; shows pipeline value, open deal count, follow-ups and recent activity; numbers update after creating a deal or activity.
- Verify: `cd accountable && go test ./... && npx playwright test`

## Ordering

1. crm-6bp (closed)
2. crm-ba1 (config loads)
3. crm-03t, crm-rti, crm-k3f, crm-aj8, crm-ngs, crm-awp (one at a time, each runs its own spec file)
4. crm-64x (full phase verify)

## Future considerations

Later phases own backend and frontend files that the live server needs. Failures caused by missing later-phase files are deferred to those phases.
