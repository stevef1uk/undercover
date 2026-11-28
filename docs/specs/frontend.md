# Frontend — Accountable (Week 1)

## Shell, Sign-in & Theme (`N1`–`N7`)

- **N1.** On load, the app calls `GET /api/auth/me`. When `401`, it renders a clean sign-in card with email/password fields and a quick-fill list of the 4 demo teammates.
- **N2.** After signing in, the top navigation bar shows the brand, 5 section links (`Dashboard`, `Organizations`, `Contacts`, `Deals`, `Pipeline`), the global search input, and the user initials avatar button.
- **N3.** Clicking the user initials button opens a menu showing the teammate's name/email, a **Dark / Light theme** toggle, and **Sign out**.
- **N4.** Toggling the theme updates `data-theme="dark"` (or `"light"`) on `document.documentElement` and persists the choice in `localStorage`.
- **N5.** Signing out calls `POST /api/auth/logout` and returns immediately to the sign-in screen.
- **N6.** Failed API reads display a visible error banner without crashing the view.
- **N7.** Any `401` response from an API call redirects back to the sign-in screen cleanly.

## Top-Bar Global Search (`K4`–`K6`)

- **K4.** Typing in the top-bar search box queries `GET /api/search?q=...` (debounced ≤ 300ms) and displays grouped results for Organizations, Contacts, and Deals in a dropdown.
- **K5.** Clicking a search result navigates to that section and highlights/selects the matching record.
- **K6.** Pressing `Escape` or clearing the input closes the search dropdown.

## Records & Attribution (`T1`–`T6`)

- **T1.** Organizations, Contacts, and Deals tables support instant client-side text filtering.
- **T2.** Each record row or detail panel displays `Added by` / `Last changed by` attribution when present.
- **T3.** Contacts form sends `organization_id` as an integer (`Number(val)`) or `null` when blank.
- **T4.** Deals form sends `organization_id`, `contact_id`, `value_cents`, and `probability` as numeric types (or `null` for optional IDs).
- **T5.** Deleting an organization or contact cleanly updates linked lists without stale entries.
- **T6.** Activities can be created, marked done/undone, and filtered by contact or deal.

## Pipeline Board (`P1`–`P6`)

- **P1.** Pipeline displays 6 columns: `New`, `Qualified`, `Proposal`, `Negotiation`, `Won`, `Lost`.
- **P2.** Each column header shows deal count and total dollar value.
- **P3.** Dragging a deal card to another stage column calls `PUT /api/deals/{id}` with the new stage.
- **P4.** Moving a deal to a new stage updates its probability to the stage's usual probability (`5/20/40/70/100/0`).
- **P5.** Board header displays total open pipeline value and expected revenue.
- **P6.** Clicking a deal card opens its edit dialog.

## Dashboard (`H4`–`H6`)

- **H4.** Dashboard displays KPI cards for Open Pipeline Value, Expected Revenue, Won This Month, and Open Deals count.
- **H5.** Dashboard renders a visual stage breakdown bar/chart showing deal value per stage.
- **H6.** Dashboard separates Overdue Follow-ups (highlighted) and Upcoming Follow-ups with one-click completion toggle.
