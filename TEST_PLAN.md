# Test Plan — accountable CRM

## Requirements → tests

### foundation
Requirement: Organizations and Contacts HTTP API (list, create, PUT update, delete) with 400/404 error bodies; server serves / and /static/{file} and rejects paths containing "..".
Level: integration
Test file: accountable/internal/api/handlers_test.go
Bead ID: closed
Phase: foundation
Scenarios:
- GET /api/organizations returns 200 JSON array; POST returns 201; PUT returns 200; DELETE returns 204; unknown id returns 404.
- POST /api/organizations with empty name or name over 200 runes returns 400.
- POST and PUT /api/contacts with status outside {lead, qualified, customer} return 400.
- GET /api/contacts?status=lead returns only lead contacts.
- GET /static/{file} returns 200 for a file under web/, 404 for a missing file, and any path containing ".." is rejected.
Assertions:
- Status codes match the SPEC HTTP table exactly.
- Error bodies decode to an object with a non-empty string key "error".
- Decoded JSON values match request values (id, name, status, organization_id, created_at in RFC3339 UTC).

### full-api
Requirement: Deals and Activities CRUD; a stage change sets probability to the stage default (New 10, Qualified 25, Proposal 50, Negotiation 75, Won 100, Lost 0) and ignores the supplied probability; an unchanged stage stores the supplied probability.
Level: integration
Test file: accountable/internal/api/handlers_test.go
Bead ID: closed
Phase: full-api
Scenarios:
- POST /api/deals with no stage yields stage New and probability 10 with status 201.
- PUT /api/deals/{id} with a changed stage ignores the supplied probability and stores the stage default.
- PUT /api/deals/{id} with the same stage stores the supplied probability.
- POST /api/deals with valueCents < 0, probability outside 0-100, or invalid stage returns 400.
- GET /api/activities?contact_id=&deal_id= returns newest first and is filtered by the query.
- POST /api/activities with type outside {note, call, email} or empty description returns 400.
- PUT /api/activities/{id} updates done; DELETE returns 204; unknown id returns 404.
Assertions:
- Decoded deal.probability equals the stage table value after a stage change.
- Decoded deal.value_cents equals the request value.
- Activity list is ordered descending by happened_at.
- Every error body is {"error":"..."} with status 400 or 404.

### core-ui
Requirement: Five navigable sections; Organizations and Contacts tables with list, create, edit, delete; Deals table; Dashboard summary numbers derived from /api/deals; deal values rendered as USD from integer cents.
Level: integration
Test file: accountable/internal/api/handlers_test.go
Bead ID: crm-aw2 (index.html), crm-wj0 (app.js), crm-3km (style.css)
Phase: core-ui
Scenarios:
- GET /api/organizations, GET /api/contacts?status=, and GET /api/deals return 200 JSON arrays that the SPA consumes.
- Grep and node --check gates from the phase verify command confirm the five section markers and valid JS syntax. These are smoke gates, not behaviour tests.
- Browser behaviour for these rows is owned by the hardening-e2e specs.
Assertions:
- Handler responses decode to arrays whose objects carry the field names the SPA reads.
- The phase verify command exits 0.
- index.html contains dashboard, organizations, contacts, deals and pipeline markers.

### pipeline-activities
Requirement: Six-column pipeline board; drag-and-drop stage change via PUT /api/deals/{id}; create deal from a column; activity logging; Dashboard follow-up display; late open deals highlighted.
Level: integration
Test file: accountable/internal/api/handlers_test.go
Bead ID: pending
Phase: pipeline-activities
Scenarios:
- PUT /api/deals/{id} with a new stage from a drag action returns 200 and the stored stage matches.
- POST /api/deals with a stage from a column creates the deal in that column.
- POST /api/activities with a follow_up date is returned by GET /api/activities for the same contact or deal.
- A deal with close_date before today and an open stage is identified as late by the API response fields.
Assertions:
- Stage in the response equals the requested stage.
- follow_up and close_date are returned as YYYY-MM-DD strings.
- Late detection uses the close_date field only; no extra fields are invented.

### hardening-e2e
Requirement: Playwright suite covering navigation, organizations, contacts, deals, pipeline, activities and dashboard against a live server on localhost:8080, with empty states and error handling.
Level: ui
Test file: accountable/e2e/navigation.spec.ts
Bead ID: pending
Phase: hardening-e2e
Scenarios:
- Clicking each of the five nav items shows only its section and marks it active.
- Create, edit, and delete an organization through the UI; the empty state appears after the last delete.
- Status filter on contacts (All, Lead, Qualified, Customer) shows the correct subset after a real click.
- Create a deal, check the currency-formatted value, and confirm late open deals are visually distinct.
- Drag a deal card to another column; the card moves and GET /api/deals shows the new stage.
- Log an activity against a contact, see it in the timeline, see the follow-up on the Dashboard, and mark it done.
- Dashboard numbers change after creating a deal or activity.
Assertions:
- Each assertion follows a real click, submit, or type action.
- The suite fails if a major section is missing from the DOM.
- Selectors use getByRole, getByText, or getByLabel.
