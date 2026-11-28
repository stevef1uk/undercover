# Test Plan — accountable (crm)

Sources: SPEC.md (requirements, HTTP table, store API), architecture.md (ownership, test directives), plan.md (bead map), .gastown/workflow-profile.json. REQUIREMENTS.md is absent, so SPEC.md is the requirements source.
Layout root: accountable/. Go suite: `cd accountable && go test ./...`. Browser checks run in hardening-e2e via `npx playwright test`.

## Requirements → tests

### foundation
Requirement: Schema, package-level store validation, and Organizations/Contacts HTTP API (201/200/204/400/404, `{"error":"..."}` bodies); server serves `/` and `/static/{file}` and rejects paths containing `..`.
Level: unit
Test file: accountable/internal/store/store_test.go
Bead ID: closed
Phase: foundation
Scenarios:
- Organization name empty is rejected; 201-rune name is rejected; 200-rune name is accepted.
- Contact status outside {lead, qualified, customer} is rejected.
- InitSchema on a temp SQLite file creates the organizations and contacts tables.
Assertions:
- Each rejected call returns a non-nil error naming the failing field.
- ListContacts("") returns all rows; ListContacts("lead") returns only lead rows.

Level: integration
Test file: accountable/internal/api/handlers_test.go
Bead ID: closed
Phase: foundation
Scenarios:
- POST /api/organizations with a valid body returns 201 and a JSON org; an invalid name returns 400.
- PUT and DELETE on an unknown organization or contact id return 404.
- GET /api/contacts?status=lead returns 200 with a JSON array.
- GET /static/../secret is rejected; a missing static file returns 404; GET / returns 200.
Assertions:
- Status codes match the SPEC HTTP table; successful DELETE returns 204 with an empty body.
- Error bodies decode to an object with key "error".

### full-api
Requirement: Deals and Activities CRUD; UpdateDeal applies the stage-default probability on stage change and stores the supplied probability when the stage is unchanged.
Level: unit
Test file: accountable/internal/store/store_test.go
Bead ID: closed
Phase: full-api
Scenarios:
- CreateDeal with stage "New" stores probability 10.
- UpdateDeal to each stage stores New 10, Qualified 25, Proposal 50, Negotiation 75, Won 100, Lost 0, ignoring the supplied probability.
- UpdateDeal with an unchanged stage stores the supplied probability.
- valueCents < 0, probability outside 0–100, and an invalid stage are rejected.
- Activity type outside {note, call, email} and an empty description are rejected.
Assertions:
- Stored Deal.Probability equals the rule value after each update.
- ListActivities returns rows newest first.

Level: integration
Test file: accountable/internal/api/handlers_test.go
Bead ID: closed
Phase: full-api
Scenarios:
- POST /api/deals returns 201; an invalid stage returns 400; PUT on an unknown id returns 404; DELETE returns 204.
- GET /api/activities?contact_id=&deal_id= filters the list.
- POST, PUT and DELETE /api/activities follow the same status rules.
Assertions:
- JSON keys match the struct tags (value_cents, close_date, contact_id, deal_id, happened_at, follow_up).
- A PUT that changes stage returns the stage-default probability in the response body.

### core-ui
Requirement: Single-page shell with five navigable sections (Dashboard, Organizations, Contacts, Deals, Pipeline), Organizations/Contacts/Deals table containers, and Dashboard summary containers.
Level: integration
Test file: accountable/internal/api/handlers_test.go
Bead ID: crm-aw2 (web/index.html), crm-wj0 (web/app.js), crm-3km (web/style.css)
Phase: core-ui
Scenarios:
- GET / returns index.html containing five nav items and one section element per item.
- Organizations, Contacts and Deals table containers and Dashboard summary containers are present.
- index.html references /static/app.js and /static/style.css.
Assertions:
- Response status is 200 with Content-Type text/html.
- The body contains the element IDs that app.js and style.css depend on.

### pipeline-activities
Requirement: Six-column pipeline board with drag-and-drop stage change via PUT /api/deals/{id}; deal creation from a column; activity logging; follow-up display on Dashboard; late open deals highlighted.
Level: integration
Test file: accountable/internal/api/handlers_test.go
Bead ID: pending
Phase: pipeline-activities
Scenarios:
- PUT /api/deals/{id} with a new stage returns the stage-default probability.
- Deals with a past close_date and an open stage are flagged as late in the list response.
Assertions:
- Response probability matches the stage default; the stage value is persisted.

### hardening-e2e
Requirement: Playwright suite covering navigation, organizations, contacts, deals, pipeline, activities and dashboard flows against a live server on localhost:8080.
Level: ui
Test file: accountable/e2e/navigation.spec.ts
Bead ID: pending
Phase: hardening-e2e
Scenarios:
- All five nav items are visible; clicking each shows its section and marks it active.
- Organizations, contacts, deals, pipeline, activities and dashboard specs each drive a real click, fill or submit, then assert the DOM and the API state change.
- Contacts status filter, deal currency formatting, and late-deal highlight are asserted through the UI.
Assertions:
- The test fails when a major section is missing from the DOM.
- Each mutating action is confirmed by a subsequent GET on the matching /api/ route.
