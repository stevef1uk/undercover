# Implementation plan

Active delivery phase: core-ui. Only these three files from required_files are in scope:
- accountable/web/index.html
- accountable/web/app.js
- accountable/web/style.css

Backend and test paths belong to other phases and have no beads in this phase.

## Bead map

### crm-aw2: accountable/web/index.html
- Scope: single page shell served at `/` by the Go server. Contains navigation and five sections: Dashboard, Organizations, Contacts, Deals, Pipeline. Loads `/static/style.css` and `/static/app.js`.
- Architecture: architecture.md "Frontend" component; SPEC.md "Layout" lists this as the one page.
- Interfaces: DOM ids that accountable/web/app.js targets (one container per section, one nav link per section, one form per entity). No inline scripts beyond the script tag.
- Depends on: `<none>`.
- Consumed by: accountable/web/app.js (queries these ids); accountable/web/style.css (class and id selectors).
- Acceptance:
  - GET `/` returns this file; the page shows Dashboard, Organizations, Contacts, Deals and Pipeline as nav labels or headings.
  - Each section has a container with a stable id.
  - Forms for organizations, contacts and deals use named inputs matching SPEC fields (name, website, industry, notes, email, phone, job title, status, stage, value, close date).
  - Page references `/static/style.css` and `/static/app.js`.
  - No framework or bundler markup.
- Verify: `cd accountable && go test ./... && cd .. && node --check accountable/web/app.js && grep -qi dashboard accountable/web/index.html && grep -qi organizations accountable/web/index.html && grep -qi contacts accountable/web/index.html && grep -qi deals accountable/web/index.html && grep -qi pipeline accountable/web/index.html`

### crm-wj0: accountable/web/app.js
- Scope: plain JavaScript SPA logic. Section switching from nav clicks, fetch calls to the SPEC API, list rendering, and create/update/delete actions for organizations, contacts, deals and activities. Pipeline view groups deals by stage.
- Architecture: architecture.md "Frontend" and "HTTP + entrypoint integration"; SPEC.md API table.
- Interfaces: browser script, no exports. Calls only SPEC routes: GET/POST `/api/organizations`, PUT/DELETE `/api/organizations/{id}`, GET/POST `/api/contacts` (`?status=` filter), PUT/DELETE `/api/contacts/{id}`, GET/POST `/api/deals`, PUT/DELETE `/api/deals/{id}`, GET/POST `/api/activities`, PUT/DELETE `/api/activities/{id}`.
- Depends on: accountable/web/index.html (element ids, form field names).
- Consumed by: accountable/web/style.css (rendered class names).
- Acceptance:
  - Clicking a nav link shows that section and hides the others.
  - Organizations form submits POST `/api/organizations`; the list re-renders with the new row.
  - Deal stage change sends PUT `/api/deals/{id}`; the displayed probability comes from the server response, not the client.
  - API errors (`{"error":"..."}`) are shown in the section.
  - Delete buttons call the matching DELETE route and remove the row on 204.
  - File passes `node --check`.
- Verify: `cd accountable && go test ./... && cd .. && node --check accountable/web/app.js && grep -qi dashboard accountable/web/index.html && grep -qi organizations accountable/web/index.html && grep -qi contacts accountable/web/index.html && grep -qi deals accountable/web/index.html && grep -qi pipeline accountable/web/index.html`

### crm-3km: accountable/web/style.css
- Scope: layout and styling for the single page: nav bar, section visibility, tables or lists, forms, and a pipeline board with one column per stage (New, Qualified, Proposal, Negotiation, Won, Lost).
- Architecture: architecture.md "Frontend" (no framework, no dark mode, no mobile layout, no charts).
- Interfaces: class and id selectors used by accountable/web/index.html and accountable/web/app.js.
- Depends on: accountable/web/index.html (selectors), accountable/web/app.js (dynamically rendered classes).
- Consumed by: accountable/web/index.html (stylesheet link).
- Acceptance:
  - Only one section is visible at a time (a hidden-section rule exists).
  - Pipeline board lays out six stage columns side by side.
  - Forms and buttons have visible, distinct styling.
  - No dark-mode rules, mobile media queries, or chart styles.
- Verify: `cd accountable && go test ./... && cd .. && node --check accountable/web/app.js && grep -qi dashboard accountable/web/index.html && grep -qi organizations accountable/web/index.html && grep -qi contacts accountable/web/index.html && grep -qi deals accountable/web/index.html && grep -qi pipeline accountable/web/index.html`

## Phase context

Active delivery phase `core-ui` only. Later phases start automatically after QA `all_passed`.

- Phase verification: `cd accountable && go test ./... && cd .. && node --check accountable/web/app.js && grep -qi dashboard accountable/web/index.html && grep -qi organizations accountable/web/index.html && grep -qi contacts accountable/web/index.html && grep -qi deals accountable/web/index.html && grep -qi pipeline accountable/web/index.html`

## Future considerations

- Dashboard summary numbers and charts are not specified in SPEC beyond the section name; not planned here.
