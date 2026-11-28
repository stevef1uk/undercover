# Implementation plan: phase week1-e2e

Verify: `cd accountable && go test ./... && npx playwright test`. This phase creates no new beads and covers only the nine paths in `required_files`. Resource endpoints (organizations, contacts, deals, activities) are defined in backend.md's HTTP API Summary; this plan refers to them by resource name.

## Shared acceptance rules

- Seed calls that write a resource (create, update, delete) must run after signing in on the same browser context. The unauthenticated `request` fixture returns 401 `not signed in`.
- Selectors come from `accountable/web/index.html`: `#nav-<section>` for nav items and `#section-<section>` for sections, with the `active` class when shown.
- Interactive checks use a real click, submit or type, followed by a DOM assertion or a GET on the matching resource list.
- Do not weaken an assertion to pass. If an id named here is missing from the markup, report it to week1-ui instead of adding a fake hook.

## Bead map

### crm-bjw: accountable/e2e/auth.spec.ts
- Scope: sign-in view when unauthenticated; valid demo login reaches the app shell; wrong password shows `invalid email or password`; logout returns to sign-in.
- Architecture: SPEC U1–U8; login, logout and `GET /api/auth/me`.
- Acceptance: after logout, `GET /api/auth/me` returns 401.

### crm-edf: accountable/e2e/search.spec.ts
- Status: in progress. Its own three tests pass. The bead stays open until the phase verify is green.
- Scope: top-bar search finds a seeded organization, contact and deal by substring; at most 10 results per category; debounce within 300ms.
- Architecture: SPEC K1–K3, H1–H3; `GET /api/search?q=` with non-null arrays.
- Acceptance: a seeded name appears under its category; an empty query shows no results; rapid keystrokes produce one request after the debounce.

### crm-684: accountable/e2e/navigation.spec.ts
- Status: cached and validated; do not modify.
- Scope: five nav items visible; each switches its section; the active item is marked.
- Acceptance: `#section-dashboard` is active on load; clicking each nav item activates its section.
- Known failure: `#section-*`, `#nav-deals`, `#nav-organizations` and `#nav-pipeline` are not visible in the current markup. Resolve through week1-ui or a reviewed spec change.

### crm-3ce: accountable/e2e/organizations.spec.ts
- Scope: create via the form and see the row; edit and see the updated row; delete and see the empty state after the last delete.
- Architecture: SPEC Organizations resource (create, update, delete).
- Acceptance: each step is confirmed by a GET on the organization list.
- Known failure: seed calls return 401; `#nav-organizations` times out.

### crm-ce2: accountable/e2e/contacts.spec.ts
- Scope: status filter (All, Lead, Qualified, Customer) shows the right subset; create, edit and delete a contact.
- Architecture: SPEC Contacts resource, including the status filter.
- Acceptance: a `lead` contact appears under Lead and not under Customer; deletion removes it from the contact list.

### crm-yi8: accountable/e2e/deals.spec.ts
- Scope: create through the form; 250000 cents renders as `$2,500.00`; a late open deal carries the highlight; an edit reflects in the table; delete.
- Architecture: SPEC Deals resource; stage probabilities New 5, Qualified 20, Proposal 40, Negotiation 70, Won 100, Lost 0.
- Acceptance: a stage change stores the stage default probability.

### crm-u4r: accountable/e2e/pipeline.spec.ts
- Scope: six stage columns visible; a card appears in its stage column; a stage change on the board moves the card and is confirmed by the deal list.
- Architecture: SPEC Pipeline board and Deals resource update.
- Known failure: `#nav-pipeline` is not visible; deal seed calls return 401.

### crm-48q: accountable/e2e/activities.spec.ts
- Scope: log an activity against a contact or deal and see it in the timeline; a follow-up date appears on the Dashboard; mark it done.
- Architecture: SPEC Activity record and its create and update operations.
- Acceptance: the done flag is confirmed by a GET on the activity list.

### crm-vnm: accountable/e2e/dashboard.spec.ts
- Scope: pipeline value, open deal count, follow-ups and recent activity render; numbers change after a deal or activity is created.
- Architecture: SPEC Dashboard; `GET /api/dashboard`.
- Known failure: `#dashboard-summary` is missing from the markup.

## Future considerations
- Shared login helper for the seed calls, if more specs need it. Owner: the first spec that adds one.
