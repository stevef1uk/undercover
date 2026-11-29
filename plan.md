# Implementation plan (phase week1-e2e)

## Scope

This phase covers only the 10 required_files under accountable/e2e/. Each spec drives the app at http://localhost:8080 through the real UI. Production code under accountable/internal/, accountable/web/, and accountable/cmd/ belongs to the polecat implementation step and is referenced here only where a spec depends on it.

Phase verify: `cd accountable && go test ./... && npx playwright test`.

## Required app behavior

- showView sets the active class on the section wrapper and on the nav item for the chosen view.
- The dashboard upcoming list loads activities so follow-ups are visible.
- The search results list is hidden and has zero rows when the query is empty.
- Specs that need records sign in first, then create records through the UI forms, never through raw requests before sign-in.
- Endpoints referenced by specs are limited to SPEC canonical paths: /api/auth/me, /api/dashboard, /api/health, /api/search.

## Bead map

### crm-mks: accountable/e2e/harness.spec.ts
- Scope: assert the Playwright config baseURL is http://localhost:8080 and the webServer command starts accountable/cmd/server with the Go toolchain.
- Architecture: testing.md harness section; accountable/playwright.config.ts webServer block.
- Acceptance: baseURL, webServer command, and webServer url assertions pass under `npx playwright test e2e/harness.spec.ts`.

### crm-bjw: accountable/e2e/auth.spec.ts
- Scope: sign in and sign out using the seeded teammate alex@accountable.local.
- Architecture: SPEC auth flow; seeded teammates in accountable/cmd/server.
- Acceptance: valid login shows #app-shell and hides #login-view; a wrong password shows non-empty #login-error and stays on login; sign-out returns to #login-view.

### crm-edf: accountable/e2e/search.spec.ts
- Scope: global search typed into #global-search with results in #search-results.
- Architecture: SPEC global search; /api/search.
- Acceptance: a matching query yields at least one #search-results li; an empty query yields zero li rows and #search-results is hidden; clearing the input hides results.

### crm-684: accountable/e2e/navigation.spec.ts
- Scope: nav items switch the visible section for dashboard, organizations, contacts, deals, and pipeline.
- Architecture: frontend.md navigation; showView in accountable/web/app.js.
- Acceptance: each click sets active on the matching section and nav item and clears it on the prior section; returning to dashboard hides pipeline.

### crm-3ce: accountable/e2e/organizations.spec.ts
- Scope: create, edit, and delete organizations through the UI.
- Architecture: SPEC organizations section; organizations table and form in accountable/web/index.html.
- Acceptance: signIn runs before any seeding; the form adds a row; edit updates the row; delete removes it and the empty state appears when none remain.

### crm-ce2: accountable/e2e/contacts.spec.ts
- Scope: create and cancel a contact through #contact-form.
- Architecture: SPEC contacts section.
- Acceptance: save adds the name to #contact-table-body; cancel hides #contact-form and does not add the typed name.

### crm-yi8: accountable/e2e/deals.spec.ts
- Scope: deal create through the form, currency formatting, late-deal styling, edit, and delete.
- Architecture: SPEC deals section; money formatting in accountable/web/app.js.
- Acceptance: signIn runs before any record is created; the value renders as currency; a late open deal has the distinct row style; an edited stage is reflected in the table; delete removes the row.

### crm-u4r: accountable/e2e/pipeline.spec.ts
- Scope: six stage columns on #pipeline-board and stage changes made on the board.
- Architecture: SPEC pipeline section.
- Acceptance: signIn runs before any record is created; #nav-pipeline shows six columns; a card moved to a new stage is shown in that column after reload; a deal created with a stage appears in that stage column.

### crm-48q: accountable/e2e/activities.spec.ts
- Scope: a follow-up activity appears in the dashboard upcoming list and can be marked done.
- Architecture: SPEC activities section; dashboard upcoming list.
- Acceptance: after signIn, a follow-up created through the UI appears in the dashboard upcoming list; marking it done removes it from that list.

### crm-vnm: accountable/e2e/dashboard.spec.ts
- Scope: KPIs #dash-expected-revenue, #dash-won-month, #dash-open-value, #dash-open-count, plus #dash-stage-chart and #dash-stage-totals.
- Architecture: SPEC dashboard section; /api/dashboard; money formatting.
- Acceptance: each KPI is visible and non-empty after navigating back to the dashboard; currency KPIs match a dollar amount pattern; the chart and totals containers are attached.
