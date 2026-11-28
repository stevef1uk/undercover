# Implementation plan

Active phase: pipeline-activities. Scope is limited to the three files in `required_files`: `accountable/web/index.html`, `accountable/web/app.js`, `accountable/web/style.css`. Bead IDs come from `bd list --limit=0 ` in this session.

Phase verification (run by the polecat and QA): `cd accountable && go test ./... && cd .. && node --check accountable/web/app.js`

Dependency order (acyclic): accountable/web/style.css <- accountable/web/index.html <- accountable/web/app.js. index.html loads style.css by link only; app.js attaches to index.html element ids only. Neither style.css nor index.html imports app.js for structure.

## Bead map

### crm-3km: accountable/web/style.css
- Scope: Styling for the pipeline columns, deal cards, late-deal highlight, activity list, follow-up entries, empty states, and the active navigation state in `accountable/web/style.css`.
- Architecture: architecture.md, Delivery phases, pipeline-activities; SPEC.md Frontend requirements (active nav indicated; empty states visible).
- Interfaces: CSS class names for columns, cards, late deals, active nav item, and empty states. Names are chosen here and must match what index.html and app.js use.
- Depends on: <none>
- Consumed by: accountable/web/index.html (loaded as `/static/style.css`); class hooks are applied by accountable/web/app.js at runtime.
- Acceptance:
  - Six pipeline columns are laid out side by side, each with a distinct visible heading.
  - Late open deal cards have a visually distinct highlight class.
  - Empty-state elements are visible when their list is empty.
  - The active navigation item is visually distinct from inactive items.
  - No dark mode, mobile breakpoints, or charts are added (out of scope in SPEC.md).
- Verify: `cd accountable && go test ./... && cd .. && node --check accountable/web/app.js`

### crm-aw2: accountable/web/index.html
- Scope: Extend the single-page shell in `accountable/web/index.html` with pipeline board markup, a per-column create-deal control, activity logging controls, and dashboard follow-up and recent-activity lists. The five section markers from core-ui (dashboard, organizations, contacts, deals, pipeline) must remain.
- Architecture: architecture.md, Delivery phases, pipeline-activities; Requirements, pipeline-activities; Frontend section of SPEC.md.
- Interfaces: Served at `/`; links `/static/style.css` and loads `/static/app.js`. Provides stable element ids for app.js: pipeline board container, one column container per stage (New, Qualified, Proposal, Negotiation, Won, Lost), create-deal control per column, dashboard follow-up list, dashboard recent-activity list, activity form fields (type, description, happened-at, follow-up).
- Depends on: <none>
- Consumed by: accountable/web/app.js (DOM ids and form fields), accountable/web/style.css (class hooks in markup).
- Acceptance:
  - Pipeline section contains exactly six stage columns labelled New, Qualified, Proposal, Negotiation, Won, Lost.
  - Each column has a visible, labelled control to create a deal directly into that stage.
  - Dashboard markup has a visible follow-up list and a recent-activity list, each with an empty-state element.
  - Activity logging controls for type (note, call, email), description, happened-at and follow-up date are present and labelled.
  - Navigation items for the five sections remain present and labelled.
- Verify: `cd accountable && go test ./... && cd .. && node --check accountable/web/app.js`

### crm-wj0: accountable/web/app.js
- Scope: Client-side behaviour in `accountable/web/app.js` for the pipeline board, drag-and-drop stage changes, deal creation from a column, activity logging, and dashboard follow-up display.
- Architecture: architecture.md, Delivery phases, pipeline-activities; SPEC.md Frontend section and HTTP API table.
- Interfaces: Calls only existing SPEC routes: `GET /api/deals`, `POST /api/deals`, `PUT /api/deals/{id}` (stage change), `GET /api/activities?contact_id=&deal_id=`, `POST /api/activities`, `PUT /api/activities/{id}` (mark done), `GET /api/contacts`.
- Depends on: accountable/web/index.html (element ids and form fields), backend routes from full-api in accountable/internal/api/handlers.go.
- Consumed by: accountable/web/index.html via `/static/app.js`.
- Acceptance:
  - Pipeline render groups deals by `stage` into the six columns and shows each card with name and value in USD.
  - Dropping a card onto another column sends `PUT /api/deals/{id}` with the new stage and re-renders the board from the response.
  - Creating a deal from a column sends `POST /api/deals` with that column's stage and adds the card to that column.
  - Logging an activity sends `POST /api/activities` and, on success, shows it in the recent-activity list.
  - Follow-up dates from activities are shown on the Dashboard. An API error from `{"error":"..."}` is displayed next to the form.
  - Open deals whose close date is before today get the late-deal class; Won and Lost deals are never marked late.
  - Behaviour uses real event handlers and fetch calls; a static content-only screen is not acceptance.
- Verify: `cd accountable && go test ./... && cd .. && node --check accountable/web/app.js`

## Phase boundaries

- hardening-e2e Playwright specs under `accountable/e2e/` are not part of this phase.
- SPEC.md requires no Dockerfile or docker-compose file.
- Backend contract changes belong to full-api; this phase only consumes existing routes.

## Future considerations

- Keyboard alternative for drag-and-drop and accessibility polish belong to hardening-e2e if SPEC is extended.
