# Implementation plan: core-ui phase

## Scope

Active phase `core-ui` owns exactly three files: `accountable/web/index.html`, `accountable/web/app.js`, `accountable/web/style.css`. No Go, store, handler, Playwright or pipeline-activities work belongs in this plan. Backend gate is unchanged: `cd accountable && go test ./...`.

## Bead map

### crm-aw2: accountable/web/index.html
- Status: open (planned work)
- Scope: single-page shell with five navigable sections: Dashboard, Organizations, Contacts, Deals, Pipeline. Each section has a nav item with an active-state marker.
- Architecture: architecture.md, Frontend section and "Delivery phases" core-ui entry.
- Acceptance: the file contains the literal markers `dashboard`, `organizations`, `contacts`, `deals` and `pipeline` (case-insensitive grep must pass).
- Acceptance: includes `app.js` and `style.css` references using `/static/` paths served by the Go server.
- Verify: `cd accountable && go test ./... && cd .. && grep -qi dashboard accountable/web/index.html && grep -qi organizations accountable/web/index.html && grep -qi contacts accountable/web/index.html && grep -qi deals accountable/web/index.html && grep -qi pipeline accountable/web/index.html`

### crm-wj0: accountable/web/app.js
- Status: open, rework required (prior polecat report: truncated read of line 172 in `renderContacts`)
- Scope: vanilla JavaScript SPA logic: section switching, Organizations and Contacts tables (list, create, edit, delete), Deals table, Dashboard summary numbers. Calls only the `/api/...` routes in the SPEC HTTP table.
- Architecture: architecture.md, Frontend section and core-ui gates in "UI requirement test ownership".
- Repair note: the `renderContacts` row template must be closed correctly. Use an exact EDIT of the broken `orgName(c.organization_id)` expression and its closing `'</td>'` and `'</tr>'` tokens. Do not rewrite the whole file.
- Acceptance: the file parses as valid JavaScript (`node --check` is the QA gate, run by the orchestrator, not by the polecat).
- Acceptance: each table row template in `renderContacts`, `renderOrganizations` and the Deals renderer closes every `<td>` and the `<tr>`.
- Acceptance: all user-facing strings escape values through `esc()`.
- Verify: `cd accountable && go test ./... && cd .. && node --check accountable/web/app.js`

### crm-3km: accountable/web/style.css
- Status: closed (file already on disk; not reopened)
- Scope: minimal styling for nav active state, tables, forms, validation error text and empty states.
- Architecture: architecture.md, Frontend section.
- Acceptance: file exists and is non-empty; no change required in this phase unless QA rewinds.
- Verify: `test -s accountable/web/style.css`

## Dependencies

- index.html has no code dependencies; app.js depends on the element IDs it defines.
- app.js consumes the HTTP routes already implemented in the full-api phase (`/api/organizations`, `/api/contacts`, `/api/deals`).
- style.css is independent of app.js.

## Acceptance for the phase

- All three required files exist with non-empty content.
- `cd accountable && go test ./...` passes.
- `node --check accountable/web/app.js` passes.
- The five grep markers in index.html all match.

## Future considerations

Pipeline drag-and-drop, activity logging, late-deal highlighting and Playwright coverage belong to later phases (`pipeline-activities`, `hardening-e2e`). They are out of scope for this plan.
