# Implementation plan

Active phase: week1-ui. Scope is limited to the five required_files for this phase. Beads for other phases (auth-and-attribution, search-and-dashboard-api, week1-e2e) are not part of this plan.

## Bead map

### crm-9y5: accountable/web/index.html
- Scope: single-page shell with the sign-in view, user initials menu, light/dark theme toggle, top-bar global search box, attribution display, and the Dashboard, Organizations, Contacts, Deals and Pipeline sections.
- Architecture: architecture.md Frontend entry (index.html, app.js, style.css); SPEC.md frontend.md sign-in view, user menu, theme toggle, global search bar.
- Interfaces: static HTML served by GET / ; no exported symbols.
- Depends on: <none>
- Consumed by: accountable/web/app.js and the e2e specs (selectors via getByRole, getByText, getByLabel).
- Acceptance: sign-in form has labelled email and password fields; initials menu and theme toggle are reachable by role; global search input sits in the top bar; the five nav items exist for Dashboard, Organizations, Contacts, Deals and Pipeline.
- Verify: cd accountable && go test ./... && cd .. && node --check accountable/web/app.js

### crm-3e1: accountable/web/app.js
- Scope: client logic for sign-in via POST /api/auth/login, sign-out, session check via GET /api/auth/me, theme toggle, debounced top-bar search against GET /api/search?q= (300ms), attribution display of created_by and updated_by names, and enriched dashboard rendering from GET /api/dashboard.
- Architecture: architecture.md Frontend entry; SPEC.md frontend.md; Quality Q1 (search debounces within 300ms) and Q2 (no uncaught console errors).
- Interfaces: browser script with no exports; consumes only the HTTP routes in the architecture.md HTTP table.
- Depends on: accountable/web/index.html (DOM ids and roles).
- Consumed by: accountable/e2e/*.spec.ts through the rendered DOM.
- Acceptance: node --check passes; a failed login shows "invalid email or password"; search requests are debounced to 300ms; dashboard renders pipeline value, expected revenue, won-this-month and follow-up counts from GET /api/dashboard.
- Verify: cd accountable && go test ./... && cd .. && node --check accountable/web/app.js

### crm-wwu: accountable/web/style.css
- Scope: light and dark colour tokens, stage colours for the six pipeline stages, typography, visible focus rings on interactive controls, and prefers-reduced-motion handling.
- Architecture: architecture.md Frontend entry; SPEC.md visual-design.md; Quality Q3 (keyboard focus rings, reduced motion).
- Interfaces: stylesheet under accountable/web/; no exports.
- Depends on: accountable/web/index.html (class names and ids).
- Consumed by: accountable/web/app.js (theme class toggled on the root element).
- Acceptance: dark theme class overrides the light tokens; each stage has a distinct colour; :focus-visible rings are present on buttons, inputs and links; animations are disabled under prefers-reduced-motion: reduce.
- Verify: cd accountable && go test ./... && cd .. && node --check accountable/web/app.js

### crm-eja: accountable/package.json
- Scope: Playwright dependency manifest for the E2E suite. Declares @playwright/test and a test script that runs npx playwright test.
- Architecture: architecture.md E2E / integration testing; docs/TECH_STACK.md.
- Interfaces: npm package manifest; no code exports.
- Depends on: <none>
- Consumed by: accountable/playwright.config.ts and accountable/e2e/*.spec.ts.
- Acceptance: valid JSON; devDependencies include @playwright/test; scripts include a test entry that invokes playwright.
- Verify: cd accountable && go test ./... && cd .. && node --check accountable/web/app.js

### crm-hx3: accountable/playwright.config.ts
- Scope: Playwright config with baseURL http://localhost:8080, testDir ./e2e, and a webServer entry that starts the Go entrypoint in accountable/cmd/server/main.go from the accountable directory. The server is not started during planning.
- Architecture: architecture.md E2E section; SPEC.md Quality Q4 (Chromium via Playwright).
- Interfaces: default export of the Playwright config object.
- Depends on: accountable/package.json.
- Consumed by: accountable/e2e/harness.spec.ts (week1-e2e phase).
- Acceptance: config sets baseURL http://localhost:8080; webServer launches the accountable/cmd/server/main.go entrypoint; Chromium is the configured browser project.
- Verify: cd accountable && go test ./... && cd .. && node --check accountable/web/app.js

## Notes

- Existing beads were reused. No new beads were created for week1-ui paths.
- Closed beads (crm-9y5, crm-3e1, crm-wwu, crm-eja) are reopened by planning sync if their files are missing or stubbed on disk.
