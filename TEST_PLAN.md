# Test Plan — accountable CRM

## Requirements → tests

### foundation
Requirement: Organization and contact store functions enforce SPEC validation (organization name non-empty, max 200 runes; contact status in {lead, qualified, customer}) and list, create, update and delete correctly.
Level: unit
Test file: accountable/internal/store/store_test.go
Bead ID: closed
Phase: foundation
Scenarios:
- Organization name empty or longer than 200 runes is rejected and no row is written.
- Contact status outside {lead, qualified, customer} is rejected.
- ListContacts with status "" returns all rows; with a status returns only matching rows.
- Deleting an organization or a contact removes that row only.
Assertions:
- Validation returns a clear error and leaves the table unchanged.
- Created rows get a non-zero ID and an RFC3339 UTC created_at.

Level: integration
Test file: accountable/internal/api/handlers_test.go
Bead ID: closed
Phase: foundation
Scenarios:
- GET, POST, PUT and DELETE on /api/organizations and /api/contacts return 200, 201, 200 and 204 on success.
- Invalid body returns 400 with {"error":"..."}; unknown id on PUT or DELETE returns 404.
- GET /static/{file} returns 404 for a missing file and rejects paths containing "..".
Assertions:
- Status codes match the SPEC HTTP table.
- Response bodies decode as JSON with the documented keys.

### full-api
Requirement: Deals and activities have complete CRUD; UpdateDeal sets probability from the stage default when the stage changes and stores the supplied probability otherwise; every route returns the SPEC status codes.
Level: unit
Test file: accountable/internal/store/store_test.go
Bead ID: closed
Phase: full-api
Scenarios:
- A stage change to Won stores probability 100 even when the argument differs.
- An unchanged stage stores the supplied probability.
- Probability outside 0-100, negative valueCents, unknown activity type and empty description are rejected.
- ListActivities returns newest first, filtered by contact_id or deal_id.
Assertions:
- Stored probability follows New 10, Qualified 25, Proposal 50, Negotiation 75, Won 100, Lost 0.

Level: integration
Test file: accountable/internal/api/handlers_test.go
Bead ID: closed
Phase: full-api
Scenarios:
- POST, PUT and DELETE on /api/deals and /api/activities return 201, 200 and 204 on success.
- Unknown id on PUT or DELETE returns 404; invalid body returns 400.
Assertions:
- Status codes and {"error":"..."} bodies match SPEC.

### core-ui
Requirement: Single-page app switches among five sections, marks the active nav item, supports organization and contact list, create, edit and delete with a contact status filter, shows the deals table, and shows dashboard summary numbers.
Level: ui
Test file: accountable/e2e/navigation.spec.ts
Bead ID: crm-aw2, crm-wj0, crm-3km
Phase: core-ui
Scenarios:
- Clicking each of the five nav items shows only the matching section and marks that item active.
- Creating, editing and deleting an organization through the form updates the visible table.
- Selecting each contact status filter shows only matching rows.
- Dashboard pipeline value and open deal count update after a deal is created through the UI.
Assertions:
- Each real click, submit or type action produces the expected visible DOM and API state.
- Deleting the last organization shows the empty-state element.
- Gap: core-ui declares no test file in required_files; this path is owned by hardening-e2e.

### pipeline-activities
Requirement: Six-column pipeline board with drag-and-drop stage change via PUT /api/deals/{id}, deal creation from a column, activity logging, Dashboard follow-ups and highlighting of late open deals.
Level: ui
Test file: accountable/e2e/pipeline.spec.ts
Bead ID: pending
Phase: pipeline-activities
Scenarios:
- Six stage columns are visible.
- Dragging a card to another column moves it and GET /api/deals reports the new stage.
Assertions:
- Card appears in the target column after the drop.
- Late open deals carry a distinct highlight.

### hardening-e2e
Requirement: Full Playwright suite covering navigation, organizations, contacts, deals, pipeline, activities and dashboard against a live server on localhost:8080.
Level: ui
Test file: accountable/e2e/dashboard.spec.ts
Bead ID: pending
Phase: hardening-e2e
Scenarios:
- Dashboard shows pipeline value, open deal count, follow-ups and recent activity.
- Logging an activity against a deal updates the Dashboard follow-up list.
Assertions:
- Numbers change after a real create action.
- At least one test fails when a major section is missing from the DOM.
