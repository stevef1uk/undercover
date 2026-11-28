# Implementation plan: week1-ui

Active phase: `week1-ui`. Scope is the five `required_files` declared for this phase. Bead IDs below come from `bd list --limit=0 ` and the planning sync in this session. The beads are closed because their files already exist with content, so no duplicates were created. Later phases (`search-and-dashboard-api`, `week1-e2e`) are deferred and are not in this map.

Phase verification: `cd accountable && go test ./... && cd .. && node --check accountable/web/app.js`

## Bead map

### crm-hx3: accountable/playwright.config.ts
- Scope: Playwright config with `baseURL` `http://localhost:8080` and a `webServer` entry running `cd accountable && go run ./cmd/server`.
- Architecture: "E2E / integration testing" and "week1-ui" sections of architecture.md.
- Interfaces: exported default config object consumed by the Playwright runner. No Go symbols.
- Depends on: accountable/package.json (crm-eja).
- Consumed by: accountable/e2e/harness.spec.ts (week1-e2e, deferred).
- Acceptance: `baseURL` equals `http://localhost:8080`; `webServer.command` runs the Go server from `accountable/`; file parses as TypeScript.
- Verify: `cd accountable && go test ./... && cd .. && node --check accountable/web/app.js`

### crm-eja: accountable/package.json
- Scope: Playwright dependency manifest for the e2e harness. No runtime framework dependencies.
- Architecture: "E2E / integration testing" section of architecture.md.
- Interfaces: npm package metadata and `@playwright/test` dev dependency.
- Depends on: <none>.
- Consumed by: accountable/playwright.config.ts (crm-hx3).
- Acceptance: valid JSON; declares `@playwright/test` as a dev dependency; no bundler or framework entries.
- Verify: `cd accountable && go test ./... && cd .. && node --check accountable/web/app.js`

### crm-9y5: accountable/web/index.html
- Scope: single page with sign-in view, user initials menu, light/dark theme toggle, top-bar global search, attribution display, Dashboard, Organizations, Contacts, Deals and Pipeline sections.
- Architecture: "Frontend" constraint and "week1-ui" section of architecture.md.
- Interfaces: DOM ids and nav items consumed by app.js; loads `/static/style.css` and `/static/app.js`.
- Depends on: <none>.
- Consumed by: accountable/web/app.js (crm-3e1); accountable/web/style.css (crm-wwu).
- Acceptance: all five nav items present; sign-in view and global search input present; no external framework script tags.
- Verify: `cd accountable && go test ./... && cd .. && node --check accountable/web/app.js`

### crm-3e1: accountable/web/app.js
- Scope: plain JavaScript SPA logic: sign-in, nav switching, theme toggle, global search, org/contact/deal/pipeline views, enriched dashboard, attribution display.
- Architecture: "Frontend" section and "week1-ui" section of architecture.md. Plain JavaScript, no framework or bundler.
- Interfaces: calls `/api/auth/*`, `/api/search?q=`, `/api/dashboard`, `/api/organizations`, `/api/contacts`, `/api/deals`, `/api/activities`.
- Depends on: accountable/web/index.html (crm-9y5).
- Consumed by: browser runtime only; exercised by week1-e2e specs (deferred).
- Acceptance: `node --check accountable/web/app.js` exits 0; no `require`/`import` of external modules; each route in the SPEC HTTP table is called from the UI.
- Verify: `cd accountable && go test ./... && cd .. && node --check accountable/web/app.js`

### crm-wwu: accountable/web/style.css
- Scope: styles for layout, light and dark themes, pipeline columns, highlight for late open deals.
- Architecture: "Frontend" and visual design sections of architecture.md.
- Interfaces: class names and theme attribute selectors used by index.html and app.js.
- Depends on: accountable/web/index.html (crm-9y5).
- Consumed by: accountable/web/index.html (crm-9y5).
- Acceptance: defines both light and dark theme rules; file is non-empty; no external font or CDN imports.
- Verify: `cd accountable && go test ./... && cd .. && node --check accountable/web/app.js`

## Checks for reviewers

- Every `### <id>:` line uses a real bead ID printed by `bd list --all` in this session.
- Paths match `required_files` exactly, including the `accountable/` prefix.
- No week1-e2e or search-and-dashboard-api paths appear in this map.
