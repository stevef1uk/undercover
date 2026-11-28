# Implementation plan — phase core-ui

Active phase: core-ui. Scope is limited to the three files below. Backend, store, and E2E files belong to other phases and are out of scope here.

Phase verification (authoritative): `cd accountable && go test ./... && cd .. && node --check accountable/web/app.js && grep -qi dashboard accountable/web/index.html && grep -qi organizations accountable/web/index.html && grep -qi contacts accountable/web/index.html && grep -qi deals accountable/web/index.html && grep -qi pipeline accountable/web/index.html`

Rework note: a prior implementation attempt left `accountable/web/app.js` truncated at `renderContacts` (line ~172, unclosed `esc(orgName(c.organ`). The phase cannot pass until app.js is complete through end of file and `node --check` succeeds on it.

## Bead map

### crm-aw2: accountable/web/index.html
- Scope: single-page shell with five navigable sections: Dashboard, Organizations, Contacts, Deals, Pipeline.
- Architecture: architecture.md, Frontend row; one page hosting all five sections.
- Interfaces: loads `/static/style.css` and `/static/app.js`; exposes nav links labelled Dashboard, Organizations, Contacts, Deals, Pipeline.
- Depends on: <none>
- Consumed by: crm-wj0 (app.js renders into section containers defined here), crm-3km (style.css targets these classes and ids).
- Acceptance:
  - Exactly one nav element containing five links labelled Dashboard, Organizations, Contacts, Deals, Pipeline.
  - Each section has a unique id matching its nav target; all five sections are present in the DOM.
  - Contacts section contains a status filter with options All, Lead, Qualified, Customer.
  - Forms and tables have containers with stable ids so app.js can attach handlers.
- Verify: `grep -qi dashboard accountable/web/index.html && grep -qi organizations accountable/web/index.html && grep -qi contacts accountable/web/index.html && grep -qi deals accountable/web/index.html && grep -qi pipeline accountable/web/index.html`

### crm-wj0: accountable/web/app.js
- Scope: client-side section routing, Organizations and Contacts tables with create/edit/delete, Deals table, Dashboard summary numbers. The file must be complete from top to bottom, including the full `renderContacts` function and every function it calls, closed braces and parentheses, and no trailing partial expression.
- Architecture: architecture.md, Frontend row; plain JavaScript calling the existing `/api/*` routes.
- Interfaces: section switching function that sets an active state on the nav link and shows one section; fetch helpers for `/api/organizations`, `/api/contacts`, `/api/deals`.
- Depends on: crm-aw2 (element ids and nav labels).
- Consumed by: crm-3km (class names applied to rendered rows, active nav item, and form error messages).
- Acceptance:
  - `renderContacts` renders one row per contact with name, email, phone, and organization name (via `orgName(c.organization…)`), with every expression and tag string closed.
  - The file ends with a complete statement; no line is truncated mid-expression.
  - Clicking each nav item shows its section and marks that item active; other sections are hidden.
  - Organizations and Contacts lists render one table row per API record and support create, edit, and delete.
  - Contacts status filter limits rows to All, Lead, Qualified, or Customer.
  - Deals table shows stage, value formatted as USD currency, probability, and close date.
  - Dashboard shows total open pipeline value and open deal count from the API.
  - API validation errors (`{"error":"..."}`) are displayed in the form, not swallowed.
- Verify: `node --check accountable/web/app.js` (must succeed as part of the phase verify above; if the polecat is blocked from running Node, report that as a blocker rather than skipping the check)

### crm-3km: accountable/web/style.css
- Scope: layout, navigation, tables, forms, and status indicators for the five core-ui sections.
- Architecture: architecture.md, Frontend row; plain CSS, no dark mode, no mobile layout.
- Interfaces: classes for nav, nav active state, section containers, table, form, field error, and late-deal highlight.
- Depends on: crm-aw2 (element ids and structure), crm-wj0 (class names that app.js applies).
- Consumed by: none (final frontend file for this phase).
- Acceptance:
  - Nav is a horizontal bar above the content area; content fills remaining width; only one section displays at a time via a hidden or display rule.
  - Active nav item has a class style distinct from inactive items; hover and focus states are defined.
  - Tables have collapsed borders, a distinct header background, cell padding, and no horizontal overflow at 1024px width.
  - Inputs and selects are full width within their form; labels precede inputs; a field error class renders error text in a contrasting colour.
  - A late open deal highlight class has a visible background or border distinct from normal rows.
  - Pipeline: six stage columns lay out side by side using flex or grid, each with a scrollable card area.
  - No rule references a dark-mode media query or mobile-only breakpoint.
- Verify: `grep -q 'nav' accountable/web/style.css && grep -q 'table' accountable/web/style.css && grep -q ':focus' accountable/web/style.css && grep -qi 'error' accountable/web/style.css`

## Future considerations
- Playwright E2E coverage belongs to the hardening-e2e phase.
- Pipeline drag-and-drop and activity timelines belong to the pipeline-activities phase.
