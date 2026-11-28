# Implementation plan

Phase: week1-ui. Scope: the five frontend and Playwright-manifest files listed in required_files. Backend phases (auth-and-attribution, search-and-dashboard-api) are complete and are not re-planned here. Later phase week1-e2e gets its own beads. The Go entrypoint accountable/cmd/server/main.go belongs to auth-and-attribution and is not changed in this phase.

## Bead map

### crm-9y5: accountable/web/index.html
- Scope: single page shell with the sign-in view, top bar (global search input, user initials menu, light/dark theme toggle), and sections for Dashboard, Organizations, Contacts, Deals and Pipeline. Nav items carry role-addressable labels so Playwright can use getByRole.
- Architecture: frontend section of architecture.md, week1-ui requirements; served at GET / from accountable/web/index.html.
- Interfaces: DOM ids and labels consumed by app.js (sign-in form, search input, initials menu, theme toggle, five nav items, five section containers). Exports no JavaScript.
- Depends on: <none> (static markup; script and style are referenced by relative path).
- Consumed by: accountable/web/app.js, accountable/web/style.css, accountable/e2e/navigation.spec.ts, accountable/e2e/auth.spec.ts.
- Acceptance: all five nav items present; every section container present in the DOM; sign-in form has labelled email and password fields; search input and theme toggle are reachable by role; no inline secrets or external CDN requirements.
- Verify: cd accountable && go test ./... && cd .. && node --check accountable/web/app.js

### crm-3e1: accountable/web/app.js
- Scope: fetch-based SPA controller. Handles sign-in via POST /api/auth/login, sign-out via POST /api/auth/logout, session check via GET /api/auth/me, navigation between sections, global search via GET /api/search?q=, dashboard rendering from GET /api/dashboard, pipeline columns per stage, attribution display from created_by and updated_by, and theme persistence.
- Architecture: frontend section of architecture.md; routes listed in the HTTP and entrypoint integration section.
- Interfaces: browser script only; no module exports. Calls only routes that exist in accountable/internal/api/handlers.go and accountable/internal/api/search.go.
- Depends on: accountable/web/index.html (element ids).
- Consumed by: accountable/e2e/search.spec.ts, accountable/e2e/dashboard.spec.ts, accountable/e2e/pipeline.spec.ts.
- Acceptance: a 401 from /api/auth/me shows the sign-in view; a successful login shows the initials menu; search results render at most 10 per category; the dashboard renders expected revenue, won this month and stage totals from the API; a stage change in the pipeline calls the deal update route; theme toggle switches a class on the root element.
- Verify: cd accountable && go test ./... && cd .. && node --check accountable/web/app.js

### crm-wwu: accountable/web/style.css
- Scope: layout and theme rules for light and dark modes, the top bar, pipeline columns, dashboard cards and the overdue highlight used by deals.
- Architecture: visual design and frontend sections of architecture.md.
- Interfaces: class names and root theme attribute consumed by accountable/web/app.js.
- Depends on: accountable/web/index.html (structure), accountable/web/app.js (class toggles).
- Consumed by: accountable/web/index.html at load time.
- Acceptance: light and dark themes both define text, background and accent colours; late open deals have a distinct highlight class; no mobile layout rules (out of scope); no external font or CDN imports.
- Verify: cd accountable && go test ./... && cd .. && node --check accountable/web/app.js

### crm-eja: accountable/package.json
- Scope: Playwright dependency manifest for the e2e suite. Declares @playwright/test as the only test dependency and a test script that runs npx playwright test.
- Architecture: E2E harness section; dependencies come from this file in week1-ui.
- Interfaces: npm package metadata only.
- Depends on: <none>.
- Consumed by: accountable/playwright.config.ts, and week1-e2e spec files under accountable/e2e/.
- Acceptance: valid JSON; name is accountable; devDependencies include @playwright/test; no runtime frameworks or bundlers added (constraint: no framework, no bundler).
- Verify: cd accountable && go test ./... && cd .. && node --check accountable/web/app.js

### crm-hx3: accountable/playwright.config.ts
- Scope: Playwright config with baseURL http://localhost:8080 and a webServer entry that starts the Go server from the accountable directory.
- Webserver command (verbatim from SPEC, run from accountable/):

```
cd accountable && go run ./cmd/server
```

- Architecture: E2E and integration testing section of architecture.md; the server is the one built from accountable/cmd/server/main.go.
- Interfaces: default export of the Playwright config object.
- Depends on: accountable/package.json (provides @playwright/test).
- Consumed by: every file under accountable/e2e/ (accountable/e2e/harness.spec.ts asserts these values).
- Acceptance: baseURL equals http://localhost:8080; webServer command equals the verbatim command above; reuseExistingServer is set so local runs do not fail when the server is already up; test directory points to accountable/e2e.
- Verify: cd accountable && go test ./... && cd .. && node --check accountable/web/app.js

## Notes

- Bead IDs above come from bd list --limit=0 output in this session. Closed beads are acceptable here because each required file already exists on disk with content.
- No Dockerfile or docker-compose file is required by SPEC.
- Future considerations (not in this phase): none recorded.
