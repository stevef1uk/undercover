# Test Plan — accountable (crm)

## Requirements → tests

### foundation
Requirement: Schema, package-level store validation and CRUD for Organizations and Contacts; HTTP Organizations and Contacts routes; server serves `/` and `/static/{file}`.
Level: unit
Test file: accountable/internal/store/store_test.go
Bead ID: closed
Phase: foundation
Scenarios:
- Organization name empty or over 200 runes returns an error.
- Contact name empty or over 200 runes returns an error; status outside {lead, qualified, customer} is rejected; status "" lists all.
- InitSchema creates tables on a temporary SQLite file; store.DB is set in each test.
Assertions:
- Create/Update/Delete return the stored row and a non-nil error only on rule violations.
- CREATE TABLE text appears only in schema.go.

Requirement: HTTP Organizations and Contacts routes return SPEC status codes and `{"error":"..."}` bodies.
Level: integration
Test file: accountable/internal/api/handlers_test.go
Bead ID: closed
Phase: foundation
Scenarios:
- POST organization returns 201; invalid name returns 400; PUT unknown id returns 404; DELETE returns 204, then 404.
- GET /api/contacts?status=lead returns only lead rows.
- GET / returns 200; missing static file returns 404; paths containing `..` are rejected.
Assertions:
- Status codes match the HTTP table; API responses have Content-Type application/json.
- Error bodies decode to an object with key "error".

### full-api
Requirement: Complete CRUD for Deals and Activities; UpdateDeal sets probability to the stage default on stage change and stores the supplied probability when the stage is unchanged.
Level: unit
Test file: accountable/internal/store/store_test.go
Bead ID: closed
Phase: full-api
Scenarios:
- New deal defaults to stage "New"; stage change to Won sets probability 100 regardless of the supplied value.
- Unchanged stage stores the supplied probability; probability outside 0-100 and valueCents < 0 are rejected.
- Activity type outside {note, call, email} and empty description are rejected; ListActivities returns newest first.
Assertions:
- Stage defaults: New 10, Qualified 25, Proposal 50, Negotiation 75, Won 100, Lost 0.

Requirement: Deals and Activities HTTP routes return SPEC status codes and JSON bodies.
Level: integration
Test file: accountable/internal/api/handlers_test.go
Bead ID: closed
Phase: full-api
Scenarios:
- POST /api/deals returns 201; invalid stage returns 400; PUT and DELETE on unknown id return 404; DELETE valid id returns 204.
- GET /api/activities?contact_id=&deal_id= filters rows; POST/PUT/DELETE activities return 201/200/204.
Assertions:
- Bodies decode to Deal and Activity shapes with matching probability and status values.

### core-ui
Requirement: Single-page app with navigation across five sections, active nav item marked; Organizations and Contacts list/create/edit/delete; Deals table; Dashboard summary numbers.
Level: ui
Test file: accountable/e2e/navigation.spec.ts
Bead ID: crm-aw2, crm-wj0, crm-3km
Phase: core-ui
Scenarios:
- Click each of the five nav items; only the matching section is visible; the active nav item has aria-current or an active class.
- Each section is reachable by getByRole.
Assertions:
- After clicking Contacts, the Contacts section is visible and the Dashboard section is hidden.
- The test fails if any major section is missing from the DOM.

Requirement: Organizations create, edit and delete through the UI; empty state shown when no rows remain.
Level: ui
Test file: accountable/e2e/organizations.spec.ts
Bead ID: crm-wj0
Phase: core-ui
Scenarios:
- Fill the organization form and submit; the new row appears in the table.
- Edit the row and save; the updated name is shown. Delete the row; the empty state appears.
Assertions:
- Each action is a real click, submit or type followed by a DOM check and a GET /api/organizations check.

### pipeline-activities
Requirement: Pipeline board with six stage columns; drag-and-drop changes stage via PUT /api/deals/{id}; create deal from a column; activity logging; follow-up on Dashboard; late open deals highlighted.
Level: ui
Test file: accountable/e2e/pipeline.spec.ts
Bead ID: pending
Phase: pipeline-activities
Scenarios:
- Six stage columns are visible; a deal card appears in its stage column.
- Moving a card to another column updates the stage and is confirmed by GET /api/deals.
Assertions:
- Stage in the API response matches the column the card was dropped into.

### hardening-e2e
Requirement: Full Playwright suite covering navigation, organizations, contacts, deals, pipeline, activities and dashboard; empty states; error handling.
Level: ui
Test file: accountable/e2e/contacts.spec.ts
Bead ID: pending
Phase: hardening-e2e
Scenarios:
- Contacts status filter shows the correct subset for All, Lead, Qualified and Customer.
- Create, edit and delete a contact through the UI.
- Deals: value rendered as USD currency; late open deals carry a distinct highlight.
Assertions:
- Each interactive step is followed by a DOM check and an API state check.
