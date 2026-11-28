# Test Plan — Accountable (Week 1)

## Requirements → tests

### auth-and-attribution
Requirement: Salted password hashing, opaque session cookies and initials derivation (SPEC U1–U3).
Level: unit
Test file: accountable/internal/auth/auth_test.go
Bead ID: closed (crm-6h4)
Phase: auth-and-attribution
Scenarios:
- A correct password verifies; a wrong password is rejected.
- Two hashes of the same password differ (salt applied).
- Initials: "Alex Rivera" gives AR, "Sam" gives S, empty name with "pat@x.com" gives P.
Assertions:
- Verify and hash return the expected result for each case.
- Initials match the expected strings exactly.

Requirement: Entity validation, attribution columns and the stage-to-probability rule in UpdateDeal (SPEC U4–U8, Stage table).
Level: unit
Test file: accountable/internal/store/store_test.go
Bead ID: closed (crm-45o)
Phase: auth-and-attribution
Scenarios:
- Invalid name length, stage, status, negative valueCents, probability outside 0-100, and activity type are each rejected.
- Moving a deal to Won stores 100; moving it to Lost stores 0.
- InitSchema run twice on the same file returns nil both times.
Assertions:
- Each invalid input returns a non-nil error.
- Stored probability equals the stage default after a stage change.
- users and sessions tables exist; entity tables have created_by and updated_by.

Requirement: Auth routes, auth guard, public health route and static path rejection (SPEC U1–U8, HTTP table).
Level: integration
Test file: accountable/internal/api/handlers_test.go
Bead ID: closed (crm-5za)
Phase: auth-and-attribution
Scenarios:
- Login with valid credentials returns 200 and sets accountable_session; wrong credentials return 401.
- Logout returns 204 and clears the cookie; unauthenticated contacts list returns 401.
- Health route returns 200 with status ok; static serving rejects paths containing two dots.
Assertions:
- Status codes match the SPEC HTTP table.
- Error bodies are an object with an error key.

### search-and-dashboard-api
Requirement: The search route with a q parameter returns case-insensitive substring matches capped at 10 per category with non-null arrays (SPEC K1–K3).
Level: integration
Test file: accountable/internal/api/handlers_test.go
Bead ID: closed (crm-w9y search.go owner; crm-5za test owner)
Phase: search-and-dashboard-api
Scenarios:
- Substring matches appear in organizations, contacts and deals; matching is case-insensitive.
- No matches returns empty non-null arrays; more than 10 matches are capped at 10.
Assertions:
- Status 200 with keys organizations, contacts and deals, each an array.

Requirement: Dashboard expected revenue, won this month, follow-up counts and stage totals match seeded fixtures (SPEC H1–H3).
Level: integration
Test file: accountable/internal/api/handlers_test.go
Bead ID: closed (crm-kqr store.go enrichment; crm-4kp handlers.go route)
Phase: search-and-dashboard-api
Scenarios:
- Expected revenue sums value_cents times probability divided by 100, rounded half-up, over open deals; Won and Lost are excluded.
- Won-this-month counts only Won deals closed in the current month.
- Overdue is follow_up strictly before today and undone; upcoming is today or later; done and empty follow-ups are excluded.
Assertions:
- expected_revenue, won_this_month, overdue, upcoming and stage totals equal the fixture values.

### week1-e2e-harness
Requirement: Playwright tooling is installed from accountable/package.json and accountable/playwright.config.ts resolves the Playwright CLI (SPEC Q4, Integration and testing section).
Level: integration
Test file: MISSING — workflow-profile.json declares no test file for phase week1-e2e-harness (only accountable/package.json and accountable/playwright.config.ts, which are config/manifest files, not tests). Architect must declare a test file or amend the delivery contract.
Bead ID: crm-eja (package.json, in_progress); crm-hx3 (playwright.config.ts, open)
Phase: week1-e2e-harness
Scenarios:
- npm install with --ignore-scripts completes from accountable/package.json.
- The Playwright CLI resolves and reports a version via accountable/playwright.config.ts.
Assertions:
- qa_verify_command "cd accountable && npm install --ignore-scripts --no-audit --no-fund && npx playwright --version" exits 0.
- npx playwright --version prints a version string.

### week1-e2e
Requirement: Sign-in, sign-out and wrong-password error through the real form (SPEC N1–N7, Q1–Q2).
Level: ui
Test file: accountable/e2e/auth.spec.ts
Bead ID: pending (future phase; no open bead yet)
Phase: week1-e2e
Scenarios:
- Sign in with a seeded teammate, sign out via the user menu, and a wrong password shows an error.
Assertions:
- After submitting the sign-in form, the initials menu is visible in the DOM.
- No uncaught console or page errors.

Requirement: Top-bar search debounces and shows matching organizations, contacts and deals (SPEC K4–K6, Q1).
Level: ui
Test file: accountable/e2e/search.spec.ts
Bead ID: pending (future phase; no open bead yet)
Phase: week1-e2e
Scenarios:
- Typing in the top-bar search shows matching organizations, contacts and deals after the 300ms debounce.
Assertions:
- Result rows appear in the DOM after typing.
- The search request fires once per debounce window, not once per keystroke.

Requirement: Navigation between the five sections with real clicks (SPEC N1–N7).
Level: ui
Test file: accountable/e2e/navigation.spec.ts
Bead ID: pending (future phase; no open bead yet)
Phase: week1-e2e
Scenarios:
- Clicking each of the five nav items shows only that section and marks it active.
Assertions:
- Five nav items are visible by role and each click changes the visible section.

Requirement: Organization, contact and deal CRUD with real click and type actions (SPEC T1–T6, K4–K6).
Level: ui
Test file: accountable/e2e/organizations.spec.ts
Bead ID: pending (future phase; no open bead yet)
Phase: week1-e2e
Scenarios:
- Create, edit and delete an organization through the UI; the empty state appears after the last delete.
- The status filter (All, Lead, Qualified, Customer) shows the correct contact subset; create, edit and delete a contact.
- Create, edit and delete a deal; value renders as USD currency; late open deals carry a distinct highlight.
Assertions:
- The organization row appears after create and carries the edited name after edit.
- The empty-state text is in the DOM after the last delete.
- Filtered contact rows match the selected status; created and edited values appear in the list.
- The deal value cell is formatted as USD currency and the late-deal highlight class is present.

Requirement: Pipeline board and activity timeline with real clicks, and dashboard numbers after a UI create (SPEC P1–P6, H4–H6).
Level: ui
Test file: accountable/e2e/pipeline.spec.ts
Bead ID: pending (future phase; no open bead yet)
Phase: week1-e2e
Scenarios:
- Six stage columns are visible; a deal card appears in its stage column; a stage change moves the card.
- Log an activity, see it in the timeline, see its follow-up on the dashboard, and mark it done.
- The dashboard shows pipeline value, expected revenue, won this month, follow-up counts and the stage breakdown; numbers update after a create.
Assertions:
- Six stage columns are in the DOM; after a stage change the card sits in the new column.
- The new activity appears in the timeline after submit; the done state is reflected after marking.
- Summary numbers in the DOM equal the values returned by the dashboard API after a real create action.
