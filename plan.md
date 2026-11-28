# Implementation plan — phase hardening-e2e

Active phase: `hardening-e2e`. Verification: `cd accountable && go test ./... && npx playwright test`.
Scope: the nine files below only. Earlier phases (foundation, full-api, core-ui, pipeline-activities) are closed and not re-planned here.
Live server: `cd accountable && go run ./cmd/server` must log `listening on :8080`. Playwright uses `baseURL: 'http://localhost:8080'`.

## Bead map

### crm-6bp: accountable/package.json
- Scope: Node manifest with `@playwright/test` as the only devDependency and an npm script `test:e2e` that runs `npx playwright test`. No other dependencies (SPEC: "only for Playwright + devDependency @playwright/test").
- Architecture: architecture.md, "Planned file layout" and "E2E / integration testing".
- Interfaces: none (manifest only).
- Depends on: <none>
- Consumed by: accountable/playwright.config.ts, accountable/e2e/navigation.spec.ts, accountable/e2e/organizations.spec.ts, accountable/e2e/contacts.spec.ts, accountable/e2e/deals.spec.ts, accountable/e2e/pipeline.spec.ts, accountable/e2e/activities.spec.ts, accountable/e2e/dashboard.spec.ts
- Acceptance:
  - `npm install --ignore-scripts` completes inside `accountable/` and produces a lockfile.
  - `npx playwright --version` resolves the locally installed `@playwright/test`.
  - No runtime dependencies are added to the manifest.
- Verify: `cd accountable && npx playwright --version`

### crm-ba1: accountable/playwright.config.ts
- Scope: Playwright configuration with `testDir: './e2e'`, `use.baseURL: 'http://localhost:8080'`, and a `webServer` entry running `cd accountable && go run ./cmd/server` with `reuseExistingServer: true` (architecture.md, "E2E / integration testing").
- Architecture: architecture.md, "E2E / integration testing".
- Interfaces: exports the default Playwright config object.
- Depends on: accountable/package.json
- Consumed by: all seven spec files under accountable/e2e/.
- Acceptance:
  - `baseURL` equals `http://localhost:8080` exactly.
  - The `webServer.url` points at `http://localhost:8080/`.
  - `npx playwright test --list` discovers all seven spec files and no others.
- Verify: `cd accountable && npx playwright test --list`

### crm-03t: accountable/e2e/navigation.spec.ts
- Scope: Covers SPEC row "navigation.spec.ts": all five nav items (Dashboard, Organizations, Contacts, Deals, Pipeline) are visible; clicking each switches the visible section; the active nav item carries an active state.
- Architecture: architecture.md, "E2E / integration testing" (navigation bullet); SPEC "Frontend" requirements.
- Interfaces: test file only, no exports.
- Depends on: accountable/playwright.config.ts
- Consumed by: none.
- Acceptance:
  - Each of the five nav items is located with `getByRole('link' | 'button', { name })`.
  - A click on each item followed by an assertion that its section heading is visible.
  - The active item is asserted via `aria-current` or an active class.
  - At least one assertion fails if a major section is absent from the DOM.
- Verify: `cd accountable && npx playwright test e2e/navigation.spec.ts`

### crm-rti: accountable/e2e/organizations.spec.ts
- Scope: Organizations list is visible; create an organization through the form, see it in the list, edit it, delete it; the empty state appears after the last delete.
- Architecture: architecture.md, "E2E / integration testing" (organizations bullet); SPEC "Organizations" section.
- Interfaces: test file only.
- Depends on: accountable/playwright.config.ts
- Consumed by: none.
- Acceptance:
  - Form fields are found with `getByLabel`; buttons with `getByRole('button')`.
  - Create, edit and delete each perform a real click or submit followed by a DOM check.
  - After the final delete, an empty-state text is visible.
  - Form validation errors returned by the API (400) are displayed.
- Verify: `cd accountable && npx playwright test e2e/organizations.spec.ts`

### crm-k3f: accountable/e2e/contacts.spec.ts
- Scope: Status filter (All, Lead, Qualified, Customer) shows the correct subset; create, edit and delete a contact.
- Architecture: architecture.md, "E2E / integration testing" (contacts bullet); SPEC "Contacts" section.
- Interfaces: test file only.
- Depends on: accountable/playwright.config.ts
- Consumed by: none.
- Acceptance:
  - Selecting each filter value shows only rows with that status.
  - Create and edit submit the form and check the row text.
  - Delete removes the row from the table.
- Verify: `cd accountable && npx playwright test e2e/contacts.spec.ts`

### crm-aj8: accountable/e2e/deals.spec.ts
- Scope: Create, edit and delete a deal; value rendered as USD currency (for example `$12,500.00` from `value_cents` 1250000); late open deals carry a distinct highlight class or text.
- Architecture: architecture.md, "E2E / integration testing" (deals bullet); SPEC "Deals" section.
- Interfaces: test file only.
- Depends on: accountable/playwright.config.ts
- Consumed by: none.
- Acceptance:
  - Currency text matches `/$[\d,]+\.\d{2}/`.
  - A deal whose close date is in the past and whose stage is not Won or Lost is asserted to have the highlight.
  - Edit changes the displayed name after save.
- Verify: `cd accountable && npx playwright test e2e/deals.spec.ts`

### crm-ngs: accountable/e2e/pipeline.spec.ts
- Scope: Six stage columns (New, Qualified, Proposal, Negotiation, Won, Lost) are visible; a deal card appears in its stage column; a UI stage change moves the card and is confirmed by `GET /api/deals`.
- Architecture: architecture.md, "E2E / integration testing" (pipeline bullet); SPEC "Pipeline" section.
- Interfaces: test file only.
- Depends on: accountable/playwright.config.ts
- Consumed by: none.
- Acceptance:
  - Six column headings are asserted by role or text.
  - Drag-and-drop (or the UI stage control) moves the card; the API response from `GET /api/deals` shows the new stage.
  - Probability after a stage change matches the stage default (New 10, Qualified 25, Proposal 50, Negotiation 75, Won 100, Lost 0).
- Verify: `cd accountable && npx playwright test e2e/pipeline.spec.ts`

### crm-awp: accountable/e2e/activities.spec.ts
- Scope: Log an activity against a contact or deal; it appears in the timeline or list; a follow-up appears on the Dashboard; the activity can be marked done.
- Architecture: architecture.md, "E2E / integration testing" (activities bullet); SPEC "Activities" section.
- Interfaces: test file only.
- Depends on: accountable/playwright.config.ts
- Consumed by: none.
- Acceptance:
  - The new activity text is visible in the timeline after submit.
  - The follow-up date is visible on the Dashboard follow-up list.
  - Mark Done changes the activity's visible state.
- Verify: `cd accountable && npx playwright test e2e/activities.spec.ts`

### crm-64x: accountable/e2e/dashboard.spec.ts
- Scope: Dashboard loads; shows pipeline value, open deal count, follow-ups (upcoming and overdue) and recent activities; numbers change after creating a deal or activity.
- Architecture: architecture.md, "E2E / integration testing" (dashboard bullet); SPEC "Dashboard" section.
- Interfaces: test file only.
- Depends on: accountable/playwright.config.ts
- Consumed by: none.
- Acceptance:
  - Each of the four summary regions is asserted visible by role or text.
  - Read the open-deal count before and after creating a deal; the after value is one higher.
  - At least one assertion fails if the Dashboard section is missing from the DOM.
- Verify: `cd accountable && npx playwright test e2e/dashboard.spec.ts`

## Ordering

1. accountable/package.json (crm-6bp)
2. accountable/playwright.config.ts (crm-ba1)
3. The seven spec files (crm-03t, crm-rti, crm-k3f, crm-aj8, crm-ngs, crm-awp, crm-64x), in any order after step 2.

## Out of scope for this phase

- No changes to `accountable/web/` or `accountable/internal/`. Those files belong to earlier phases.
- No Dockerfile or docker-compose file (SPEC does not require them).
- Integration contract not required: this phase has no `accountable/cmd/.../main` required file.

## Future considerations

- None for this phase.
