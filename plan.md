# Implementation plan

Active phase: week1-ui. Scope is limited to the three files in this phase's required_files. Backend (search-and-dashboard-api) is already complete and is consumed here as-is. Playwright specs belong to week1-e2e and are out of scope.

## Bead map

### crm-dt8: accountable/web/index.html
- Scope: single-page shell with the sign-in view, top bar (global search input, user menu button showing initials, theme toggle), five nav items (Dashboard, Organizations, Contacts, Deals, Pipeline) and one container section per nav item.
- Architecture: Frontend row in architecture.md; SPEC.md section table and "Around them" paragraph (global search box, user menu under initials holding theme toggle and Sign out).
- Interfaces: DOM ids and labels consumed by app.js: sign-in form (email and password inputs labelled via label elements), search input, user menu trigger, theme toggle button, Sign out button, nav links with data-section attributes for dashboard, organizations, contacts, deals, pipeline.
- Depends on: none (first bead in the phase; no code imports).
- Consumed by: accountable/web/app.js (reads the ids and data attributes above), accountable/web/style.css (targets the same classes and ids).
- Acceptance: contains the words Dashboard, Organizations, Contacts, Deals and Pipeline as nav labels; a sign-in view exists; a search input is in the top bar; the user menu and theme toggle are present; no inline script logic beyond the script tag that loads app.js.
- Verify: grep -qi dashboard accountable/web/index.html && grep -qi organizations accountable/web/index.html && grep -qi pipeline accountable/web/index.html

### crm-5ya: accountable/web/app.js
- Scope: vanilla JS SPA controller. Handles sign-in via POST /api/auth/login, session check via GET /api/auth/me, logout via POST /api/auth/logout, section switching, initials menu, theme toggle persisted to local storage, debounced top-bar search (300ms) calling GET /api/search?q=, attribution display from created_by and updated_by names, and enriched dashboard and pipeline rendering from GET /api/dashboard and the deal routes.
- Architecture: Frontend row in architecture.md; SPEC.md quality rules Q1 (search debounce within 300ms) and Q2 (no uncaught console errors).
- Interfaces: functions are internal to the file; no exports. Consumes HTTP routes exactly as listed in architecture.md HTTP section: /api/auth/login, /api/auth/logout, /api/auth/me, /api/search?q=, /api/dashboard, /api/organizations, /api/contacts, /api/deals, /api/activities.
- Depends on: accountable/web/index.html (crm-dt8) for element ids and data-section attributes.
- Consumed by: none (browser entry loaded by index.html).
- Acceptance: node --check passes; the debounce delay is 300ms; a 401 from /api/auth/me shows the sign-in view; search results render arrays that may be empty without throwing; the dashboard renders pipeline value, expected revenue, won this month and follow-up counts from the JSON keys in architecture.md.
- Verify: cd accountable && go test ./... && cd .. && node --check accountable/web/app.js

### crm-wwu: accountable/web/style.css
- Scope: light and dark colour tokens on the root element, stage colours for the six pipeline columns, focus rings on every interactive control, layout for the top bar, nav, tables and six-column pipeline board, and a prefers-reduced-motion media query that disables transitions.
- Architecture: visual-design.md tokens and SPEC.md Q3 (visible focus rings; animations respect prefers-reduced-motion).
- Interfaces: class and id selectors that match index.html and app.js; theme switch uses a data-theme attribute on the root element.
- Depends on: accountable/web/index.html (crm-dt8) for selector targets.
- Consumed by: index.html (linked stylesheet).
- Acceptance: defines both light and dark token sets; each of the six stage colours is present; :focus-visible rule exists; a prefers-reduced-motion block exists; no external font or CDN URLs.
- Verify: grep -q prefers-reduced-motion accountable/web/style.css && grep -q focus-visible accountable/web/style.css && cd accountable && go test ./... && cd .. && node --check accountable/web/app.js

## Ordering

1. crm-dt8 accountable/web/index.html
2. crm-wwu accountable/web/style.css (depends on index.html selectors)
3. crm-5ya accountable/web/app.js (depends on index.html ids)

## Future considerations

- Playwright coverage for these screens belongs to week1-e2e.
