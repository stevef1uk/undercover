# Test Plan — accountable CRM

## Requirements → tests

### foundation
Requirement: Organizations and Contacts store validation/CRUD, Organizations and Contacts HTTP routes (201/200/204/400/404 with {"error":...} bodies), and static serving of web index and static files with 404 for missing files and rejection of ".." paths.
Level: unit
Test file: accountable/internal/store/store_test.go
Bead ID: crm-lcc
Phase: foundation
Scenarios:
- Create organization then list returns the record
- Empty organization name is rejected
- 201-character organization name is rejected
- Contact with invalid status is rejected; lead, qualified, customer are accepted
- ListContacts with empty status returns all contacts
- Delete then list omits the record
- InitSchema run twice on the same file does not fail
Assertions:
- Returned errors carry a non-empty clear message
- Created record fields match inputs; ID is non-zero
- Row count matches expected after delete

Level: integration
Test file: accountable/internal/api/handlers_test.go
Bead ID: crm-avf
Phase: foundation
Scenarios:
- GET/POST/PUT/DELETE organizations and contacts API routes via httptest with a temporary SQLite DB initialised by InitSchema
- POST with invalid body returns 400; PUT/DELETE unknown id returns 404
- DELETE success returns 204 with no body
- Error responses decode as {"error":"..."}
- Static request for a missing file returns 404; path containing ".." is rejected
Assertions:
- Status codes match the SPEC HTTP table exactly
- JSON bodies decode to expected keys and types
- Traversal attempt never returns file contents

### full-api
Requirement: Complete CRUD for Deals and Activities; UpdateDeal on stage change sets probability to the stage default (New 10, Qualified 25, Proposal 50, Negotiation 75, Won 100, Lost 0) and ignores the supplied value; unchanged stage stores the supplied probability.
Level: unit
Test file: accountable/internal/store/store_test.go
Bead ID: pending (future-phase bead, full-api)
Phase: full-api
Scenarios:
- CreateDeal defaults stage to New with probability 10
- UpdateDeal with changed stage overrides probability with stage default
- UpdateDeal with unchanged stage stores supplied probability
- Negative deal value, probability outside 0-100, invalid stage are rejected
- Activity type outside {note, call, email} and empty description are rejected
Assertions:
- Stored probability equals the stage table value after stage change
- Validation errors name the offending field

Level: integration
Test file: accountable/internal/api/handlers_test.go
Bead ID: pending (future-phase bead, full-api)
Phase: full-api
Scenarios:
- Deals and Activities routes: list, create, update, delete via httptest
- POST deals returns 201; PUT with bad stage returns 400; unknown id returns 404
- GET activities filters by contact_id and deal_id
Assertions:
- Status codes and JSON shapes match the SPEC HTTP table
- Filtered activity list contains only matching rows

### hardening-e2e
Requirement: Playwright suite against the live server on port 8080 covering navigation, organizations, contacts, deals, pipeline, activities and dashboard flows, with empty states and error display.
Level: ui
Test file: accountable/e2e/navigation.spec.ts
Bead ID: pending (future-phase bead, hardening-e2e)
Phase: hardening-e2e
Scenarios:
- All five nav items visible; clicking each shows its section and marks it active
- A major section removed from the DOM causes a failing assertion
Assertions:
- Section visibility changes after a real click
- Active nav item carries an active marker

Level: ui
Test file: accountable/e2e/organizations.spec.ts
Bead ID: pending (future-phase bead, hardening-e2e)
Phase: hardening-e2e
Scenarios:
- Fill create form, submit, org appears in list; edit it; delete it; empty state appears
- Submitting an empty name shows the API validation error
Assertions:
- Visible text reflects created, edited and removed values

Level: ui
Test file: accountable/e2e/contacts.spec.ts
Bead ID: pending (future-phase bead, hardening-e2e)
Phase: hardening-e2e
Scenarios:
- Status filter All/Lead/Qualified/Customer shows the correct subset after clicking each
- Create, edit and delete a contact through forms
Assertions:
- Rows visible match the selected filter

Level: ui
Test file: accountable/e2e/deals.spec.ts
Bead ID: pending (future-phase bead, hardening-e2e)
Phase: hardening-e2e
Scenarios:
- Create, edit and delete a deal; value shown as USD currency
- Late open deal shows a distinct highlight
Assertions:
- Currency text matches $ formatting of value_cents

Level: ui
Test file: accountable/e2e/pipeline.spec.ts
Bead ID: pending (future-phase bead, hardening-e2e)
Phase: hardening-e2e
Scenarios:
- Six stage columns visible; deal card appears in the correct column
- Changing stage in the UI moves the card and the deals API reflects it
Assertions:
- Card is inside the expected column container
- API stage equals UI stage after change

Level: ui
Test file: accountable/e2e/activities.spec.ts
Bead ID: pending (future-phase bead, hardening-e2e)
Phase: hardening-e2e
Scenarios:
- Log an activity against a contact; it appears in the timeline
- Follow-up appears on Dashboard; Mark Done clears it
Assertions:
- Activity text visible after submit; done state visible after click

Level: ui
Test file: accountable/e2e/dashboard.spec.ts
Bead ID: pending (future-phase bead, hardening-e2e)
Phase: hardening-e2e
Scenarios:
- Dashboard shows pipeline value, open deal count, follow-ups, recent activity
- Numbers change after creating a deal or activity
Assertions:
- Displayed numbers increase after the real create action
