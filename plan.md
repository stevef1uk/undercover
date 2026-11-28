# Implementation plan: core-ui phase

## Scope

Active phase `core-ui` owns exactly three files: `accountable/web/index.html`, `accountable/web/app.js`, `accountable/web/style.css`. No Go, store, handler, Playwright, or activities work belongs in this plan. Backend gate for this phase: `cd accountable && go test ./...`.

Node.js is not a polecat command. The `node --check accountable/web/app.js` gate is run by the orchestrator at QA, not by the polecat. The polecat verifies app.js by reading the file with EDIT/WRITE tooling and by keeping every template literal balanced.

## Bead map

### crm-aw2: accountable/web/index.html
- Scope: single-page shell with five sections (Dashboard, Organizations, Contacts, Deals, Pipeline), one nav item per section with an active-state marker, and element IDs used by app.js.
- Architecture: architecture.md, Frontend section, core-ui phase entry.
- Interfaces: element IDs `main-nav`, `nav-dashboard`, `nav-organizations`, `nav-contacts`, `nav-deals`, `nav-pipeline`, `app-main`, and one `section-<name>` element per section, as named in architecture.md.
- Depends on: `<none>`
- Consumed by: `accountable/web/app.js` (crm-wj0) and `accountable/web/style.css` (crm-3km) reference these IDs and classes.
- Acceptance: the file contains the section names `dashboard`, `organizations`, `contacts`, `deals`, and `pipeline` (case-insensitive grep must match each).
- Acceptance: the script and stylesheet references match the paths architecture.md specifies. Do not invent a `/static/` prefix unless architecture.md states it.
- Verify: `cd accountable && go test ./... && cd .. && grep -qi dashboard accountable/web/index.html && grep -qi organizations accountable/web/index.html && grep -qi contacts accountable/web/index.html && grep -qi deals accountable/web/index.html && grep -qi pipeline accountable/web/index.html`

### crm-wj0: accountable/web/app.js
- Status: open, rework required. QA reported a syntax error near line 172 in `renderContacts`: the `orgName(c.organization_id)` call is unclosed and the row template is incomplete. The file may also be truncated after that point.
- Scope: vanilla JavaScript SPA logic: section switching, Organizations and Contacts tables (list, create, edit, delete), Deals table, Dashboard summary numbers. Calls only the API routes in the SPEC HTTP table.
- Architecture: architecture.md, Frontend section and core-ui gates.
- Interfaces: top-level functions `renderOrganizations`, `renderContacts`, `renderDeals`, `renderDashboard`, and a section-switch handler. No exported symbols; the file is loaded by the browser.
- Depends on: `accountable/web/index.html` (crm-aw2) for element IDs.
- Consumed by: `<none>`
- Repair step: first READ the current file state at and after `renderContacts` (line 160 onward) and confirm whether the defect exists. If it does, use one EDIT that completes the `orgName(c.organization_id)` call and closes `'</td>'` and `'</tr>'` for the row. Do not rewrite the whole file with WRITE or heredoc.
- Acceptance: the file is syntactically valid JavaScript. Every opened `(`, `{`, `[`, quote, and template tag is closed.
- Acceptance: each table row template in `renderContacts`, `renderOrganizations`, and the Deals renderer closes every `<td>` and the `<tr>`.
- Acceptance: every user-facing value inserted into HTML passes through `esc()`.
- Acceptance: client code calls only the routes in the SPEC HTTP table.
- Verify (polecat): `cd accountable && go test ./...`. The orchestrator separately runs `node --check accountable/web/app.js` at QA.

### crm-3km: accountable/web/style.css
- Status: closed (file exists on disk). Reopen only if QA finds the file missing or empty.
- Scope: minimal styling for the nav active state, tables, forms, validation error text, and empty states.
- Architecture: architecture.md, Frontend section.
- Interfaces: CSS classes referenced in index.html and app.js, including `nav-item`, `nav-item active`, `data-table`, `crud-form`, `error-message`, `empty-state`, `hidden`.
- Depends on: `<none>`
- Consumed by: `accountable/web/index.html` (crm-aw2) for class names.
- Acceptance: file exists and is non-empty.
- Verify: `test -s accountable/web/style.css`

## Dependencies

- index.html (crm-aw2) has no code dependencies; app.js (crm-wj0) depends on its element IDs.
- style.css (crm-3km) is independent of app.js.
- Server routes are out of scope for this phase. app.js calls them but they are implemented in other phases.

## Acceptance for the phase

- All three required files exist with non-empty content.
- `cd accountable && go test ./...` passes.
- `accountable/web/app.js` parses as valid JavaScript (orchestrator gate `node --check`).
- The five section-name markers in index.html all match.

## Future considerations

Pipeline drag-and-drop, activity logging, late-deal highlighting, and Playwright coverage belong to later phases. They are out of scope for this plan.
