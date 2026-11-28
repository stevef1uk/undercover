# Test Plan — accountable CRM

## Requirements → tests

### foundation
Requirement: Organizations and Contacts CRUD with validation, schema init, root page and static file serving (SPEC phase foundation).
Level: integration
Test file: accountable/internal/api/handlers_test.go
Bead ID: crm-d4j (closed)
Phase: foundation
Scenarios:
- POST organizations returns 201 with JSON; invalid body returns 400.
- PUT and DELETE on an unknown id return 404; DELETE on a valid id returns 204.
- Static route for a missing file returns 404; a path containing dot-dot is rejected.
- Root page returns 200 serving the index file.
Assertions:
- Status codes match the SPEC HTTP table via net/http/httptest.
- Error bodies decode to an object with key "error".
- Store validation (name length, contact status set) is covered by store_test.go (bead crm-jii); InitSchema succeeds twice (bead crm-22e).

### full-api
Requirement: Deals and Activities CRUD over HTTP; UpdateDeal sets probability from the stage default when the stage changes; deal value, probability and activity type are validated; ListActivities returns newest first (SPEC phase full-api).
Level: integration
Test file: accountable/internal/api/handlers_test.go
Bead ID: crm-d4j (closed)
Phase: full-api
Scenarios:
- TestDealsRoutesStatusCodes: deals list returns 200 array; deal create returns 201 or 400; deal update returns 200, 400 or 404; deal delete returns 204 or 404.
- TestUpdateDealStageChangeSetsStageProbability: stage New to Won with supplied probability 10 stores probability 100.
- TestUpdateDealUnchangedStageKeepsSuppliedProbability: unchanged stage with probability 42 stores 42.
- TestCreateDealRejectsNegativeValueAndProbability: value_cents -1 and probability -1 or 101 return 400 naming the field.
- TestActivitiesRoutesStatusCodes: activities list with contact_id and deal_id filters returns 200 array; create returns 201 or 400; update returns 200, 400 or 404; delete returns 204 or 404.
- TestCreateActivityRejectsUnknownType: type "meeting" returns 400 naming type; note, call and email return 201.
- TestListActivitiesNewestFirst: three activities with ascending happened_at return in descending order; contact_id and deal_id filters narrow the result.
Assertions:
- Stage default map: New 10, Qualified 25, Proposal 50, Negotiation 75, Won 100, Lost 0.
- Handler responses match the SPEC HTTP table via net/http/httptest against a temp SQLite file initialised with InitSchema.
- Error bodies decode to an object with key "error" naming the failing field.

### core-ui
Requirement: Five-section single-page app with nav (active state), Organizations and Contacts tables with CRUD, Contacts status filter, Deals table, and Dashboard summary numbers (SPEC phase core-ui).
Level: integration
Test file: accountable/internal/api/handlers_test.go
Bead ID: crm-aw2 (index.html, closed), crm-wj0 (app.js, closed), crm-3km (style.css, closed)
Phase: core-ui
Scenarios:
- Organizations list, create, update and delete return the status codes the single-page app relies on (201, 200, 204, 404).
- Contacts list with the status parameter returns only matching rows; an empty status returns all rows.
- Deals list returns the array the Dashboard uses to derive pipeline value and open deal count.
- Error bodies for invalid organization input decode to an object with key "error" carrying the message the form displays.
Assertions:
- Status codes and JSON array/object shapes match the SPEC HTTP table.
- Browser-level checks (nav active state, section visibility, rendered form errors) are not asserted in this phase; they belong to hardening-e2e.
- Syntax of accountable/web/app.js is verified by the phase qa_verify_command (node --check).

### pipeline-activities
Requirement: Six-column pipeline with drag-and-drop stage change, deal creation from a column, activity logging, Dashboard follow-ups, late deals highlighted (SPEC phase pipeline-activities).
Level: ui
Test file: accountable/e2e/pipeline.spec.ts
Bead ID: pending (pipeline-activities beads not yet created; deferred phase)
Phase: pipeline-activities
Scenarios:
- Six stage columns are visible; a deal card appears in its column.
- Dragging a card to another column updates the stage reported by the deals API.
- Logging an activity with a follow-up shows it on the Dashboard.
Assertions:
- Card DOM moves to the target column and the stored stage matches.
- Late open deals carry a distinct class or label.

### hardening-e2e
Requirement: Full Playwright suite covering every row of the SPEC Playwright table, empty states, and error handling (SPEC phase hardening-e2e).
Level: ui
Test file: accountable/e2e/organizations.spec.ts
Bead ID: pending (hardening-e2e beads not yet created; deferred phase)
Phase: hardening-e2e
Scenarios:
- Create, edit, delete an organization; the empty state appears after the last delete.
- Contacts status filter shows the correct subset; deal value renders as USD.
- Marking an activity done and creating a deal change the dashboard numbers.
Assertions:
- Assertions use getByRole, getByText, getByLabel after a real click, submit, or type.
- At least one test fails when a major section is missing from the DOM.
