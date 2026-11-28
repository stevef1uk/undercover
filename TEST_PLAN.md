# Test Plan — accountable CRM

## Requirements → tests

### foundation
Requirement: Organizations and Contacts CRUD with validation, schema init, root page and static file serving (SPEC phase foundation).
Level: integration
Test file: accountable/internal/api/handlers_test.go
Bead ID: crm-d4j
Phase: foundation
Scenarios:
- POST organizations returns 201 with JSON; invalid body returns 400.
- PUT and DELETE on an unknown id return 404; DELETE on a valid id returns 204.
- Static route for a missing file returns 404; a path containing dot-dot is rejected.
- Root page returns 200 serving the index file.
Assertions:
- Status codes match the SPEC HTTP table via net/http/httptest.
- Error bodies decode to an object with key "error".
- Store validation (name length, contact status set) is covered in accountable/internal/store/store_test.go (bead crm-jii), and InitSchema succeeds twice (bead crm-22e).

### full-api
Requirement: Deals and Activities CRUD; UpdateDeal sets probability from the stage default when the stage changes (SPEC phase full-api).
Level: unit
Test file: accountable/internal/store/store_test.go
Bead ID: pending (full-api beads not yet created)
Phase: full-api
Scenarios:
- Stage change New to Won stores probability 100 regardless of the supplied value.
- Unchanged stage stores the supplied probability.
- Deal value_cents below 0 and probability outside 0–100 are rejected.
- Activity type outside {note, call, email} is rejected; ListActivities returns newest first.
Assertions:
- Stage default map: New 10, Qualified 25, Proposal 50, Negotiation 75, Won 100, Lost 0.
- Validation errors are non-nil and name the failing field.

### core-ui
Requirement: Five-section single-page app with nav, Organizations and Contacts tables with CRUD, Deals table, and Dashboard numbers.
Level: ui
Test file: accountable/e2e/navigation.spec.ts
Bead ID: pending (core-ui beads not yet created)
Phase: core-ui
Scenarios:
- Clicking each of the five nav items shows the matching section and marks it active.
- Adding an organization through the form shows it in the table.
Assertions:
- Nav items are visible by role; the active section is the only visible one.
- Form validation error text returned by the API is visible after an invalid submit.

### pipeline-activities
Requirement: Six-column pipeline with drag-and-drop stage change, deal creation from a column, activity logging, Dashboard follow-ups, late deals highlighted.
Level: ui
Test file: accountable/e2e/pipeline.spec.ts
Bead ID: pending (pipeline-activities beads not yet created)
Phase: pipeline-activities
Scenarios:
- Six stage columns are visible; a deal card appears in its column.
- Dragging a card to another column updates the stage reported by the deals API.
- Logging an activity with a follow-up shows it on the Dashboard.
Assertions:
- Card DOM moves to the target column and the API stage matches.
- Late open deals carry a distinct class or label.

### hardening-e2e
Requirement: Full Playwright suite covering every row of the SPEC Playwright table, empty states, and error handling.
Level: ui
Test file: accountable/e2e/organizations.spec.ts
Bead ID: pending (hardening-e2e beads not yet created)
Phase: hardening-e2e
Scenarios:
- Create, edit, delete an organization; the empty state appears after the last delete.
- Contacts status filter shows the correct subset; deal value renders as USD.
- Marking an activity done and creating a deal change the dashboard numbers.
Assertions:
- Assertions use getByRole, getByText, getByLabel after a real click, submit, or type.
- At least one test fails when a major section is missing from the DOM.
