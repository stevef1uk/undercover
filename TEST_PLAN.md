# Test Plan — accountable CRM

## Requirements → tests

Setup-only phases core-ui and pipeline-activities have no test-file rows. Their verification is their qa_verify_command (go test, node --check, grep contract). Browser behaviour for their UI is owned by hardening-e2e. The core-ui implementation beads recorded in plan.md are crm-aw2 (accountable/web/index.html), crm-wj0 (accountable/web/app.js) and crm-3km (accountable/web/style.css). crm-wj0 must be reopened and completed because app.js fails `node --check` at line 172.

### foundation
Requirement: Organizations and Contacts store validation and CRUD per SPEC Store API and validation rules.
Level: unit
Test file: accountable/internal/store/store_test.go
Bead ID: crm-lcc (closed; implements accountable/internal/store/store_test.go)
Phase: foundation
Scenarios:
- Create organization then list returns the record
- Empty organization name and 201-character name are rejected
- Contact with invalid status is rejected; lead, qualified, customer are accepted
- ListContacts with empty status returns all contacts
- Delete then list omits the record
- DeleteOrganization removes the record; deleting an unknown id returns a not-found error
- DeleteContact removes the record; deleting an unknown id returns a not-found error
- Organization name of exactly 200 runes is accepted; 201 runes is rejected
Assertions:
- Returned errors carry a non-empty message naming the field
- Created record fields match inputs; ID is non-zero

Requirement: Organizations and Contacts HTTP routes return 201, 200, 204, 400 or 404 with error JSON bodies per the SPEC HTTP table.
Level: integration
Test file: accountable/internal/api/handlers_test.go
Bead ID: closed (foundation-phase handler bead for accountable/internal/api/handlers.go; the ID is not shown in the bd list output and is not recorded in plan.md, so the Planner must record it before acceptance)
Phase: foundation
Scenarios:
- Organizations and Contacts CRUD via httptest on a temporary SQLite DB initialised by InitSchema
- POST with invalid body returns 400; PUT and DELETE on unknown id return 404
- DELETE success returns 204 with no body
- POST /api/organizations with empty name returns 400 with an error key
- POST /api/contacts with invalid status returns 400 with an error key
- PUT /api/organizations/{id} on unknown id returns 404
- PUT /api/contacts/{id} on unknown id returns 404
- DELETE /api/organizations/{id} and /api/contacts/{id} on unknown id return 404
- GET /api/contacts?status=lead returns only lead contacts
Assertions:
- Status codes match the SPEC HTTP table exactly
- Error responses decode as an object with an error key
- DELETE 204 response has an empty body

Requirement: Static serving returns 200 for the root page and for files under web, 404 for missing files, and rejects paths containing two dots.
Level: integration
Test file: accountable/internal/api/handlers_test.go
Bead ID: closed (same foundation-phase handler bead as the row above)
Phase: foundation
Scenarios:
- Root page request returns 200 with index.html
- Static request for a missing file returns 404
- Path containing two dots is rejected
Assertions:
- Status codes match SPEC; rejected path never returns file contents

### full-api
Requirement: Deals and Activities store CRUD; UpdateDeal sets probability to the stage default (New 10, Qualified 25, Proposal 50, Negotiation 75, Won 100, Lost 0) on stage change and stores the supplied value when the stage is unchanged.
Level: unit
Test file: accountable/internal/store/store_test.go
Bead ID: crm-jii (closed; implements accountable/internal/store/store.go, the unit under test)
Phase: full-api
Scenarios:
- CreateDeal defaults stage to New with probability 10
- UpdateDeal to each stage sets the stage default: Qualified 25, Proposal 50, Negotiation 75, Won 100, Lost 0, New 10
- UpdateDeal with changed stage overrides probability with the stage default
- UpdateDeal with unchanged stage stores the supplied probability
- Negative deal value, probability outside 0-100, invalid stage are rejected
- Activity type outside note, call, email and empty description are rejected
Assertions:
- Stored probability equals the stage table value after a stage change
- Validation errors name the offending field

Requirement: Deals and Activities HTTP routes return the SPEC status codes and JSON shapes.
Level: integration
Test file: accountable/internal/api/handlers_test.go
Bead ID: closed (full-api phase is completed; its route tests extend the shared handlers_test.go owned by the foundation handler bead)
Phase: full-api
Scenarios:
- Deals and Activities list, create, update, delete via httptest
- POST deals returns 201; PUT with bad stage returns 400; unknown id returns 404
- Activities list filters by contact_id and deal_id
Assertions:
- Status codes and JSON shapes match the SPEC HTTP table
- Filtered activity list contains only matching rows

### hardening-e2e
Requirement: Playwright navigation spec against the live server on port 8080 covers all five nav items and the active nav marker.
Level: ui
Test file: accountable/e2e/navigation.spec.ts
Bead ID: crm-03t (closed; implements accountable/e2e/navigation.spec.ts)
Phase: hardening-e2e
Scenarios:
- All five nav items visible; clicking each shows its section and marks it active
Assertions:
- Section visibility changes after a real click
- Active nav item carries an active marker
