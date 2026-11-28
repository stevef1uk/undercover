# Test Plan — accountable CRM

## Requirements → tests

### foundation
Requirement: Organizations and Contacts store validation and CRUD (SPEC Store API and validation rules).
Level: unit
Test file: accountable/internal/store/store_test.go
Bead ID: crm-lcc
Phase: foundation
Scenarios:
- Create organization then list returns the record
- Empty organization name and 201-character name are rejected
- Contact with invalid status is rejected; lead, qualified, customer are accepted
- ListContacts with empty status returns all contacts
- Delete then list omits the record
Assertions:
- Returned errors carry a non-empty message naming the field
- Created record fields match inputs; ID is non-zero

Requirement: Organizations and Contacts HTTP routes return 201/200/204/400/404 with {"error":"..."} bodies; static serving returns 404 for missing files and rejects paths containing "..".
Level: integration
Test file: accountable/internal/api/handlers_test.go
Bead ID: GAP — no open bead in bd list --limit=0 owns handlers.go or handlers_test.go; Planner must create an owner bead
Phase: foundation
Scenarios:
- Organizations and Contacts CRUD via httptest on a temporary SQLite DB initialised by InitSchema
- POST with invalid body returns 400; PUT and DELETE on unknown id return 404
- DELETE success returns 204 with no body
- Static request for a missing file returns 404; path containing ".." is rejected
Assertions:
- Status codes match the SPEC HTTP table exactly
- Error responses decode as {"error":"..."}

### full-api
Requirement: Deals and Activities CRUD; UpdateDeal on stage change sets probability to the stage default (New 10, Qualified 25, Proposal 50, Negotiation 75, Won 100, Lost 0) and ignores the supplied value; unchanged stage stores the supplied probability.
Level: unit
Test file: accountable/internal/store/store_test.go
Bead ID: crm-jii
Phase: full-api
Scenarios:
- CreateDeal defaults stage to New with probability 10
- UpdateDeal with changed stage overrides probability with the stage default
- UpdateDeal with unchanged stage stores the supplied probability
- Negative deal value, probability outside 0-100, invalid stage are rejected
- Activity type outside {note, call, email} and empty description are rejected
Assertions:
- Stored probability equals the stage table value after a stage change
- Validation errors name the offending field

Requirement: Deals and Activities HTTP routes return the SPEC status codes and JSON shapes.
Level: integration
Test file: accountable/internal/api/handlers_test.go
Bead ID: GAP — same ownership gap as foundation; no open bead in bd list --limit=0
Phase: full-api
Scenarios:
- Deals and Activities list, create, update, delete via httptest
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
Assertions:
- Section visibility changes after a real click
- Active nav item carries an active marker
