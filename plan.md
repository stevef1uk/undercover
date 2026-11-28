# Implementation plan

Active phase: week1-e2e. This plan covers only the nine Playwright spec files in `required_files`. Backend, frontend and harness files belong to earlier or later phases and are not planned here.

Canonical SPEC HTTP paths referenced below: /api/auth/me, /api/dashboard, /api/health, /api/search. Resource routes (organizations, contacts, deals, activities) are described by resource name, as in the backend HTTP API Summary.

## Bead map

### crm-bjw: accountable/e2e/auth.spec.ts
- Scope: sign-in with a demo teammate, wrong-password rejection, sign-out, using real fill and click actions against http://localhost:8080.
- Architecture: E2E / integration testing section; auth-and-attribution behaviour exercised through the browser; session check via /api/auth/me.
- Interfaces: <none> (spec file; DOM ids #login-view, #login-email, #login-password, #login-submit, #app-shell, #login-error, #user-menu-button, #signout-button).
- Depends on: <none>
- Consumed by: <none>
- Acceptance: a valid demo teammate reaches the app shell; a wrong password shows #login-error and keeps the login view; sign-out returns to the login view.
- Verify: cd accountable && go test ./... && npx playwright test e2e/auth.spec.ts

### crm-edf: accountable/e2e/search.spec.ts
- Scope: global search in the top bar after sign-in, with real typing and result checks.
- Architecture: search-and-dashboard-api phase (GET /api/search, max 10 per category); week1-e2e requirements.
- Interfaces: <none> (spec file).
- Depends on: <none>
- Consumed by: <none>
- Acceptance: a substring query lists matching organizations, contacts and deals; a non-matching query shows an empty result state; matching is case-insensitive.
- Verify: cd accountable && go test ./... && npx playwright test e2e/search.spec.ts

### crm-684: accountable/e2e/navigation.spec.ts
- Scope: five sidebar nav items and section switching.
- Architecture: E2E section row for navigation; week1-ui gate for the five sections.
- Interfaces: <none> (spec file).
- Depends on: <none>
- Consumed by: <none>
- Acceptance: each nav item makes its section active and hides the previous one; the active nav item carries the active class.
- Verify: cd accountable && go test ./... && npx playwright test e2e/navigation.spec.ts

### crm-3ce: accountable/e2e/organizations.spec.ts
- Scope: organization create, list visibility, edit and delete; empty state after the last delete.
- Architecture: E2E section row for organizations; organization resource routes in the backend HTTP API Summary.
- Interfaces: <none> (spec file).
- Depends on: <none>
- Consumed by: <none>
- Acceptance: a created organization appears in the table; an edit is reflected in its row; a delete removes it; the empty state appears when none remain.
- Verify: cd accountable && go test ./... && npx playwright test e2e/organizations.spec.ts

### crm-ce2: accountable/e2e/contacts.spec.ts
- Scope: contacts status filter (All, Lead, Qualified, Customer) and contact CRUD.
- Architecture: E2E section row for contacts; the contact list resource route with its status filter in the backend HTTP API Summary.
- Interfaces: <none> (spec file).
- Depends on: <none>
- Consumed by: <none>
- Acceptance: each filter shows only contacts with that status; a created contact appears; an edit and a delete are reflected in the list.
- Verify: cd accountable && go test ./... && npx playwright test e2e/contacts.spec.ts

### crm-yi8: accountable/e2e/deals.spec.ts
- Scope: deal create, edit and delete; USD currency rendering; late open-deal highlight.
- Architecture: E2E section row for deals; deal resource routes in the backend HTTP API Summary; money stored as integer cents.
- Interfaces: <none> (spec file).
- Depends on: <none>
- Consumed by: <none>
- Acceptance: values render as USD currency; an edit or delete is reflected in the table; an open deal past its close date carries the highlight class.
- Verify: cd accountable && go test ./... && npx playwright test e2e/deals.spec.ts

### crm-u4r: accountable/e2e/pipeline.spec.ts
- Scope: six stage columns, deal card placement, and a stage change made through the UI.
- Architecture: E2E section row for pipeline; stage probability rule in UpdateDeal; the deal list resource route confirms the change.
- Interfaces: <none> (spec file).
- Depends on: <none>
- Consumed by: <none>
- Acceptance: six stage columns are visible; a deal card appears in its stage column; a UI stage change moves the card and is confirmed by the deal list resource.
- Verify: cd accountable && go test ./... && npx playwright test e2e/pipeline.spec.ts

### crm-48q: accountable/e2e/activities.spec.ts
- Scope: log an activity against a contact or deal, see it in the timeline, see its follow-up on the Dashboard, mark it done.
- Architecture: E2E section row for activities; activity resource routes in the backend HTTP API Summary.
- Interfaces: <none> (spec file).
- Depends on: <none>
- Consumed by: <none>
- Acceptance: a logged activity appears in the timeline; its follow-up appears on the Dashboard; marking it done updates the timeline state.
- Verify: cd accountable && go test ./... && npx playwright test e2e/activities.spec.ts

### crm-vnm: accountable/e2e/dashboard.spec.ts
- Scope: Dashboard pipeline value, open deal count, follow-ups and recent activity, and how they change after writes.
- Architecture: E2E section row for dashboard; GET /api/dashboard.
- Interfaces: <none> (spec file).
- Depends on: <none>
- Consumed by: <none>
- Acceptance: the Dashboard shows pipeline value, open deal count, follow-ups and recent activity; the numbers change after a deal or activity is created.
- Verify: cd accountable && go test ./... && npx playwright test e2e/dashboard.spec.ts

## Shared requirements for all specs

- Seeding API calls (create, update, delete) require a valid session. Each spec signs in through the UI or the login API first and reuses the session cookie `accountable_session`. A 401 `not signed in` response is a failed precondition, not a passing result.
- Selectors use getByRole, getByText and getByLabel. Each interaction is a real click, submit or type action followed by a DOM or API state check.
- No spec adds behaviour that the SPEC does not describe.

## Future considerations

Browser verification depends on a Node.js toolchain in the rig. Phase ownership of that toolchain is outside this plan.
