# Test Plan — accountable CRM

## Requirements → tests

### foundation
Requirement: Organizations and Contacts store API (list, create, update, delete) with validation: organization name non-empty and at most 200 runes; contact name non-empty and at most 200 runes; contact status in {lead, qualified, customer}; InitSchema creates the schema and all CREATE TABLE DDL lives only in schema.go.
Level: integration
Test file: accountable/internal/store/store_test.go
Bead ID: crm-lcc
Phase: foundation
Scenarios:
- CreateOrganization with empty name returns an error; a 200-rune name succeeds and a 201-rune name fails.
- CreateOrganization then ListOrganizations returns the row with a non-empty RFC3339 UTC created_at.
- UpdateOrganization changes the stored fields; DeleteOrganization on an unknown id returns a not-found error.
- CreateContact and UpdateContact reject status values outside {lead, qualified, customer}.
- ListContacts with status "lead" returns only lead contacts; status "" returns all contacts.
- InitSchema on a temporary SQLite file is idempotent when called twice.
Assertions:
- Returned values match the inputs (name, status, organization_id, created_at).
- Validation errors are non-nil and name the rule that failed.
- Each test uses an isolated temporary database and sets store.DB.
- HTTP status and error-body behaviour for these routes is asserted by the full-api handlers_test.go rows, not here.

### full-api
Requirement: Deals and Activities CRUD; a stage change sets probability to the stage default (New 10, Qualified 25, Proposal 50, Negotiation 75, Won 100, Lost 0) and ignores the supplied probability; an unchanged stage stores the supplied probability.
Level: integration
Test file: accountable/internal/api/handlers_test.go
Bead ID: pending
Phase: full-api
Scenarios:
- POST /api/deals with no stage yields stage New and probability 10 with status 201.
- PUT /api/deals/{id} with a changed stage ignores the supplied probability and stores the stage default.
- PUT /api/deals/{id} with the same stage stores the supplied probability.
- POST /api/deals with valueCents < 0, probability outside 0-100, or invalid stage returns 400.
- GET /api/activities?contact_id=&deal_id= returns newest first and is filtered by the query.
- POST /api/activities with type outside {note, call, email} or empty description returns 400.
- PUT /api/activities/{id} updates done; DELETE returns 204; unknown id returns 404.
- Organizations and Contacts HTTP routes: list 200, create 201, PUT 200, DELETE 204, unknown id 404; static /static/{file} returns 404 for a missing file and rejects paths containing "..".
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
