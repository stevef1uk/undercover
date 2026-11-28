# Testing — Accountable (Week 1)

## Automated Verification Commands

1. **Backend unit & HTTP tests:**
   ```bash
   cd accountable && go test ./...
   ```
2. **Frontend syntax check:**
   ```bash
   node --check accountable/web/app.js
   ```
3. **Playwright E2E suite (Chromium):**
   ```bash
   cd accountable && npx playwright test
   ```

## Coverage Matrix

- **Backend unit tests (`internal/auth/auth_test.go`, `internal/store/store_test.go`, `internal/api/handlers_test.go`):**
  - Covers `U1`–`U8` (login, invalid login 401, logout, `/api/auth/me`, auth guard on protected routes, attribution fields, initials).
  - Covers `K1`–`K3` (case-insensitive search across orgs/contacts/deals, empty query returns empty arrays).
  - Covers `H1`–`H3` (exact half-up expected revenue, won this month, overdue vs. upcoming follow-ups, Week 1 stage probabilities `5/20/40/70/100/0`).
- **Playwright E2E tests (`accountable/e2e/*.spec.ts`):**
  - `auth.spec.ts`: sign-in form, invalid password error, valid sign-in (`alex@accountable.local` / `password123`), initials menu, dark/light theme toggle persistence, sign-out (`N1`–`N5`, `U1`–`U3`).
  - `search.spec.ts`: top-bar search finds created organization/contact/deal and navigates on click (`K4`–`K6`).
  - Existing regression specs (`navigation.spec.ts`, `organizations.spec.ts`, `contacts.spec.ts`, `deals.spec.ts`, `pipeline.spec.ts`, `activities.spec.ts`, `dashboard.spec.ts`): sign in via UI or `/api/auth/login` helper, verify zero console/page errors (`Q2`), attribution (`T2`), pipeline drag-and-drop & expected revenue (`P1`–`P6`), and dashboard KPIs (`H4`–`H6`).
