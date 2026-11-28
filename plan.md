# Implementation plan: core-ui

Active delivery phase: core-ui. Scope is limited to the three frontend files in required_files. Go handlers and store (full-api) are already complete and verified; pipeline-activities and hardening-e2e are deferred to their own phases.

## Bead map

### crm-aw2: accountable/web/index.html
- Scope: single page shell with a nav bar holding five items (Dashboard, Organizations, Contacts, Deals, Pipeline), one section element per item, and a container for each table and summary block.
- Architecture: "Frontend" and "core-ui" requirement in architecture.md; file listed in Planned file layout.
- Interfaces: none exported. Loads ./static/style.css and ./static/app.js.
- Depends on: <none>
- Consumed by: accountable/web/app.js (element IDs for sections, nav items, tables, forms).
- Acceptance:
  - Five nav items are present and each has a matching section element.
  - Organizations and Contacts tables each have a header row and an empty-state element.
  - Deals table and Dashboard summary numbers containers exist.
  - Page references app.js and style.css through /static/ paths.
- Verify: cd accountable && go test ./... && cd .. && node --check accountable/web/app.js

### crm-wj0: accountable/web/app.js
- Scope: plain JavaScript SPA logic. Navigation switches the visible section and marks the active nav item. Organizations and Contacts support list, create, edit and delete via /api/organizations and /api/contacts. Contacts list filters by status (All, Lead, Qualified, Customer) through ?status=. Deals table lists /api/deals. Dashboard shows summary numbers computed from /api/deals.
- Architecture: "core-ui" requirement; HTTP table in architecture.md for every route used.
- Interfaces: none exported (browser script, no modules).
- Depends on: accountable/web/index.html (element IDs).
- Consumed by: none.
- Acceptance:
  - Clicking a nav item shows only that section and sets aria-current or an active class on it.
  - Organization create posts JSON to /api/organizations and refreshes the list; edit uses PUT /api/organizations/{id}; delete uses DELETE and shows the empty state when no rows remain.
  - Contact status filter sends the status query parameter and renders only matching rows.
  - Deal values are rendered as USD currency from integer cents.
  - Dashboard pipeline value and open deal count are derived from the deals response.
  - Script passes node --check.
- Verify: cd accountable && go test ./... && cd .. && node --check accountable/web/app.js

### crm-3km: accountable/web/style.css
- Scope: layout for the nav bar, section visibility, tables, forms and the active nav state. No dark mode, mobile layout, or charts (out of scope per SPEC).
- Architecture: "core-ui" requirement; file listed in Planned file layout.
- Interfaces: none.
- Depends on: accountable/web/index.html (class names and IDs used by app.js).
- Consumed by: accountable/web/index.html.
- Acceptance:
  - A hidden-section rule exists so only the active section is displayed.
  - The active nav item has a distinct style.
  - Tables and the empty-state element have visible styles.
- Verify: cd accountable && go test ./... && cd .. && node --check accountable/web/app.js

## Ordering

1. crm-aw2 (index.html) first, since it defines the element IDs and classes.
2. crm-wj0 (app.js) second, consuming those IDs.
3. crm-3km (style.css) last, styling the final markup.

## Future considerations

- Pipeline board, drag-and-drop and activity logging belong to pipeline-activities.
- Playwright coverage belongs to hardening-e2e.
