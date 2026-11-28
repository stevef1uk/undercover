# Spec: Accountable (Week 1)

This file is the short version of the spec: the problem Accountable solves, what it is, the terms and quality rules every area shares, and an index of the [area files](#area-files) in `docs/specs/`, which hold the detail. Together they describe Accountable as it evolves on the `week1` branch on top of the working MVP.

The stack is in [`docs/TECH_STACK.md`](docs/TECH_STACK.md). The look is set by [Visual design](docs/specs/visual-design.md).

## Problem

A small business keeps track of its customers and sales in spreadsheets, inboxes, and people's heads. Nobody can see at a glance which companies we deal with, who our contacts are, what's in the sales pipeline, what happened last with a customer, or what needs doing next.

## What Accountable is

Accountable is a sales CRM for a small team, evolving naturally from the single-user Go + SQLite + vanilla JS MVP into a shared team CRM with teammate sign-in, attribution, global search, enriched pipeline and dashboard analytics, and light/dark themes.

**Five sections:**

| Section | What it's for |
|---|---|
| Dashboard | Landing page: open pipeline value, expected revenue, won this month, overdue/upcoming follow-ups, and stage breakdown |
| Organizations | Companies we do business with, each with its contacts, deals, and combined timeline |
| Contacts | People we deal with (`lead`, `qualified`, `customer`), each with an activity timeline |
| Deals | Potential sales with stage, value, probability, close date, and timeline |
| Pipeline | Deals as cards on a 6-column stage board, moved by drag-and-drop |

Around them, a **global search box** in the top bar finds any organization, contact, or deal, and a **user menu** under the signed-in teammate's initials holds the **theme toggle** (light/dark) and **Sign out**.

**Four kinds of record:**

- **Organization:** a company we do business with; has many contacts and deals.
- **Contact:** a person at an organization with status `lead`, `qualified`, or `customer`.
- **Deal:** a potential sale moving through six stages, with value, probability, and close date.
- **Activity:** a `note`, `call`, or `email` tied to a contact or deal, with optional follow-up date and done flag.

**Not in Accountable yet:**

- Roles and permissions (all signed-in teammates have full read/write access)
- External OAuth/SSO, email/calendar integrations, or multi-currency support
- Mobile-phone layout, undo history, CSV import/export, or custom pipeline stages

## Terms

| Term | Meaning |
|---|---|
| Teammate | A local team user who signs in with email and password (seeded with 4 demo teammates on first run) |
| Initials | One or two uppercase initials (e.g. `AR` for Alex Rivera, `A` for single‑word name, or first letter of email when name empty) |
| Added by / Last changed by | Teammate ID/name recorded on every create and update of an organization, contact, deal, or activity |
| Expected revenue | `round(value_cents * probability / 100)` summed across open deals (stages other than `Won` and `Lost`), using whole-number half-up rounding |
| Overdue follow-up | Activity with `done = false` and non-empty `follow_up` date strictly before today (`YYYY-MM-DD`) |
| Upcoming follow-up | Activity with `done = false` and non-empty `follow_up` date of today or later |

| Stage | Usual probability |
|---|---|
| New | 5% |
| Qualified | 20% |
| Proposal | 40% |
| Negotiation | 70% |
| Won | 100% |
| Lost | 0% |

## Quality

- **Q1.** All API responses complete cleanly on local SQLite with no unhandled 500 errors; top-bar search debounces within 300ms.
- **Q2.** Zero uncaught console or page errors in Chromium across every screen and flow.
- **Q3.** Interactive controls are keyboard-accessible with visible focus rings; animations respect `prefers-reduced-motion`.
- **Q4.** Chromium via Playwright (`npx playwright test`) is the supported automated E2E browser.

## Area files

Each area of the product has a linked file in `docs/specs/`. Requirement IDs (`N1`–`N7`, `U1`–`U8`, `K1`–`K6`, `T1`–`T6`, `P1`–`P6`, `H1`–`H6`) are unique across the bundle.

| File | What it covers | Requirements |
|---|---|---|
| [architecture.md](docs/specs/architecture.md) | Layout tree under `accountable/`, existing MVP files preserved, Week 1 modules, server port `8080` | — |
| [backend.md](docs/specs/backend.md) | SQLite schema evolution, teammate auth & sessions, global search, dashboard metrics, store & HTTP API | `U1`–`U8`, `K1`–`K3`, `H1`–`H3` |
| [frontend.md](docs/specs/frontend.md) | App shell, sign-in view, user menu, theme toggle, global search bar, tables, pipeline board, dashboard | `N1`–`N7`, `K4`–`K6`, `T1`–`T6`, `P1`–`P6`, `H4`–`H6` |
| [visual-design.md](docs/specs/visual-design.md) | Light/dark color tokens, stage colors, typography, focus rings, motion | — |
| [testing.md](docs/specs/testing.md) | Go unit tests, JS syntax check, Playwright E2E regression + Week 1 specs | `Q1`–`Q4` |

## Delivery phases

1. **auth-and-attribution**: Extend SQLite schema (`users`, `sessions`, `created_by`/`updated_by`), implement `accountable/internal/auth/auth.go` and auth handlers, update stage probabilities (`5/20/40/70/100/0`), and verify `cd accountable && go test ./...`.
2. **search-and-dashboard-api**: Implement `accountable/internal/api/search.go` (`GET /api/search?q=`), enrich `GET /api/dashboard` (expected revenue, won this month, overdue/upcoming follow-ups, stage totals), and verify `cd accountable && go test ./...`.
3. **week1-ui**: Update `accountable/web/index.html`, `accountable/web/app.js`, and `accountable/web/style.css` with sign-in flow, user initials menu, light/dark theme toggle, top-bar global search, attribution display, and enriched dashboard/pipeline; verify `cd accountable && go test ./... && node --check web/app.js`.
4. **week1-e2e**: Add `accountable/e2e/auth.spec.ts` and `accountable/e2e/search.spec.ts` and update existing Playwright specs (`navigation.spec.ts`, `organizations.spec.ts`, `contacts.spec.ts`, `deals.spec.ts`, `pipeline.spec.ts`, `activities.spec.ts`, `dashboard.spec.ts`) to sign in and verify all Week 1 requirements end-to-end; verify `cd accountable && go test ./... && npx playwright test`.
