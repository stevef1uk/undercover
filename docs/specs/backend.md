# Backend — Accountable (Week 1)

## Schema Evolution (`internal/store/schema.go`)

Preserve all MVP tables (`organizations`, `contacts`, `deals`, `activities`) and evolve `InitSchema(db *sql.DB) error` idempotently so existing databases upgrade cleanly:

1. **New `users` table:**
   - `id INTEGER PRIMARY KEY AUTOINCREMENT`
   - `email TEXT NOT NULL UNIQUE`
   - `name TEXT NOT NULL`
   - `password_hash TEXT NOT NULL`
   - `created_at TEXT NOT NULL`
2. **New `sessions` table:**
   - `token TEXT PRIMARY KEY`
   - `user_id INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE`
   - `created_at TEXT NOT NULL`
   - `expires_at TEXT NOT NULL`
3. **Attribution columns** added idempotently (`ALTER TABLE ... ADD COLUMN` if absent) to `organizations`, `contacts`, `deals`, and `activities`:
   - `created_by TEXT NOT NULL DEFAULT ''`
   - `updated_by TEXT NOT NULL DEFAULT ''`
4. **Seeded demo teammates** (inserted on startup if `users` is empty):
   - `alex@accountable.local` / `password123` (`Alex Rivera`)
   - `sam@accountable.local` / `password123` (`Sam Patel`)
   - `jordan@accountable.local` / `password123` (`Jordan Lee`)
   - `taylor@accountable.local` / `password123` (`Taylor Kim`)

## Stage Probabilities

Update deal stage defaults to match Week 1 spec:
- `New` → `5`
- `Qualified` → `20`
- `Proposal` → `40`
- `Negotiation` → `70`
- `Won` → `100`
- `Lost` → `0`

## Auth Requirements (`U1`–`U8`)

- **U1.** `POST /api/auth/login` accepts `{"email","password"}`, validates against `users`, creates a session row, sets an `HttpOnly`, `SameSite=Lax` cookie `accountable_session`, and returns `200` with `{"id","email","name","initials"}`. Invalid credentials return `401 {"error":"invalid email or password"}`.
- **U2.** `POST /api/auth/logout` deletes the active session row, clears the cookie, and returns `204`.
- **U3.** `GET /api/auth/me` returns `200` with the current teammate (`id`, `email`, `name`, `initials`) when authenticated, or `401` when not.
- **U4.** All `/api/organizations`, `/api/contacts`, `/api/deals`, `/api/activities`, `/api/search`, and `/api/dashboard` endpoints require a valid session cookie and return `401` otherwise.
- **U5.** `GET /api/health` remains public and returns `200 {"status":"ok"}`.
- **U6.** Creating any record sets `created_by` and `updated_by` to the signed-in teammate's display name.
- **U7.** Updating any record updates `updated_by` to the signed-in teammate's display name while preserving `created_by`.
- **U8.** Initials are computed from the teammate's display name (first letter of first and last word, uppercased; single word uses first letter; empty falls back to first letter of email).

## Global Search Requirements (`K1`–`K3`)

- **K1.** `GET /api/search?q=<term>` performs a case-insensitive substring match across organizations (`name`, `industry`, `website`), contacts (`name`, `email`, `job_title`), and deals (`name`, `stage`).
- **K2.** Response shape: `{"organizations":[...],"contacts":[...],"deals":[...]}` with non-null JSON arrays (`[]`, never `null`), capped at 10 results per category.
- **K3.** Empty or whitespace-only `q` returns `200` with empty arrays for all three categories.

## Dashboard API Requirements (`H1`–`H3`)

- **H1.** `GET /api/dashboard` returns `open_pipeline_cents`, `expected_revenue_cents` (sum of `round(value_cents * probability / 100)` half-up across open deals), `won_this_month_cents`, `open_deal_count`, `stage_breakdown` (per-stage count and total cents), `overdue_follow_ups`, and `upcoming_follow_ups`.
- **H2.** Expected revenue uses exact whole-number arithmetic `(value_cents * int64(probability) + 50) / 100` for open deals (`Stage != "Won" && Stage != "Lost"`).
- **H3.** Overdue vs. upcoming follow-ups compare `activity.follow_up` (`YYYY-MM-DD`) against current UTC date, including only activities where `done == false` and `follow_up != ""`.

## HTTP API Summary

| Method & Path | Purpose |
|---|---|
| `GET /api/health` | Public health check (`200 {"status":"ok"}`) |
| `POST /api/auth/login` | Sign in with email & password, set session cookie |
| `POST /api/auth/logout` | Sign out, clear session cookie |
| `GET /api/auth/me` | Return current signed-in teammate |
| `GET /api/search?q=` | Global search across organizations, contacts, deals |
| `GET /api/dashboard` | Enriched dashboard KPIs, stage breakdown, follow-ups |
| `GET/POST/PUT/DELETE /api/organizations[/{id}]` | Organization CRUD (with attribution) |
| `GET/POST/PUT/DELETE /api/contacts[/{id}]` | Contact CRUD (with attribution) |
| `GET/POST/PUT/DELETE /api/deals[/{id}]` | Deal CRUD (with attribution + Week 1 probabilities) |
| `GET/POST/PUT/DELETE /api/activities[/{id}]` | Activity CRUD (with attribution) |
