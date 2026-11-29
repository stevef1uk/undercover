# Implementation plan: week1-ui

Active phase: week1-ui. Setup-only UI phase. It owns no test files and no test IDs. Browser behaviour is verified by week1-e2e. Scope is limited to the five paths in required_files. Later phases (week1-e2e specs, Go search and dashboard files) get their own beads and are out of scope here.

Verification for every bead: `cd accountable && go test ./... && cd .. && node --check accountable/web/app.js`. The go test step is a regression gate only. It creates no test file.

## Bead map

### crm-9y5: accountable/web/index.html
- Scope: single page shell with Dashboard, Organizations, Contacts, Deals and Pipeline sections; sign-in view; user initials menu holding the theme toggle and Sign out; top-bar global search box.
- Architecture: Frontend (accountable/web/index.html) in architecture.md; SPEC.md Area files, frontend.md.
- Interfaces: static HTML served at GET / by the existing handler; no exported symbols.
- Depends on: <none>
- Consumed by: accountable/web/app.js (DOM ids and roles it binds to), accountable/web/style.css (class names it styles).
- Acceptance: contains all five nav items and a sign-in form with email and password fields; contains the top-bar search input; contains the initials menu trigger and the theme toggle; no inline script that bypasses accountable/web/app.js.
- Verify: cd accountable && go test ./... && cd .. && node --check accountable/web/app.js

### crm-3e1: accountable/web/app.js
- Scope: sign-in flow against the sign-in route, session check via GET /api/auth/me, initials menu, light/dark theme toggle persisted across reloads, debounced top-bar search (300ms) against GET /api/search?q=, attribution display, enriched dashboard and pipeline rendering from GET /api/dashboard.
- Architecture: Frontend (accountable/web/app.js) in architecture.md; frontend.md; Q1 debounce rule in SPEC.md.
- Interfaces: browser script only; no exported module symbols.
- Depends on: accountable/web/index.html (element ids and roles).
- Consumed by: week1-e2e Playwright specs drive these interactions.
- Acceptance: search input is debounced by at least 300ms before a request; theme choice persists; sign-out clears the session and returns to the sign-in view; no uncaught exceptions on load; passes node --check.
- Verify: cd accountable && go test ./... && cd .. && node --check accountable/web/app.js

### crm-wwu: accountable/web/style.css
- Scope: light and dark colour tokens, stage colours for the six pipeline stages, focus rings on interactive controls, prefers-reduced-motion handling.
- Architecture: visual-design.md in SPEC.md Area files; architecture.md Frontend.
- Interfaces: stylesheet only; no exported symbols.
- Depends on: accountable/web/index.html (selectors).
- Consumed by: accountable/web/index.html at load time.
- Acceptance: every interactive control has a visible focus ring; animations are disabled or reduced under prefers-reduced-motion; dark theme overrides the same token set as light.
- Verify: cd accountable && go test ./... && cd .. && node --check accountable/web/app.js

### crm-eja: accountable/package.json
- Scope: Playwright dependency manifest for the E2E harness. Declares @playwright/test and the npm script used to run the suite.
- Architecture: E2E / integration testing in architecture.md; Delivery phases week1-ui.
- Interfaces: npm manifest; no exported symbols.
- Depends on: <none>
- Consumed by: accountable/playwright.config.ts (resolves the test runner); week1-e2e specs.
- Acceptance: valid JSON; lists @playwright/test as a dev dependency; no runtime dependencies beyond the test runner.
- Verify: cd accountable && go test ./... && cd .. && node --check accountable/web/app.js

### crm-hx3: accountable/playwright.config.ts
- Scope: Playwright configuration with baseURL http://localhost:8080 and a webServer entry that runs the Go server from accountable/.
- Architecture: E2E / integration testing in architecture.md; the webServer entry launches the entrypoint accountable/cmd/server/main.go using the SPEC launch command from accountable/.
- Interfaces: default export of a Playwright config object; no other exported symbols.
- Depends on: accountable/package.json (test runner dependency).
- Consumed by: accountable/e2e/harness.spec.ts and all week1-e2e specs.
- Acceptance: baseURL equals http://localhost:8080; webServer command is the verbatim launch command from SPEC; the config type-checks against @playwright/test.
- Verify: cd accountable && go test ./... && cd .. && node --check accountable/web/app.js

## Dependency order

1. accountable/package.json (crm-eja)
2. accountable/playwright.config.ts (crm-hx3), depends on package.json
3. accountable/web/index.html (crm-9y5)
4. accountable/web/style.css (crm-wwu), depends on index.html selectors
5. accountable/web/app.js (crm-3e1), depends on index.html element ids

## YAGNI

Nothing beyond SPEC is in scope: no roles, no OAuth, no CSV import or export, no mobile layout, no undo, no custom pipeline stages.

## Future considerations

- The week1-e2e phase adds the ten Playwright specs and is planned separately.
