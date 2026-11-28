# Architecture — Accountable (Week 1)

## Layout (Preserve MVP files; add Week 1 modules)

```
accountable/
├── go.mod
├── cmd/server/main.go
├── internal/auth/auth.go         # Week 1: password hashing, session cookies, seeded teammates
├── internal/store/schema.go      # models + InitSchema + DDL + migrations only
├── internal/store/store.go       # package-level CRUD + search + dashboard queries
├── internal/api/handlers.go      # HTTP handlers + auth middleware
├── internal/api/search.go        # Week 1: GET /api/search?q= handler
├── web/
│   ├── index.html
│   ├── app.js
│   └── style.css
├── playwright.config.ts
├── package.json
└── e2e/
    ├── auth.spec.ts              # Week 1: sign-in, user menu, theme toggle, sign-out
    ├── search.spec.ts            # Week 1: global top-bar search
    ├── navigation.spec.ts
    ├── organizations.spec.ts
    ├── contacts.spec.ts
    ├── deals.spec.ts
    ├── pipeline.spec.ts
    ├── activities.spec.ts
    └── dashboard.spec.ts
```

## How the parts connect

1. `cmd/server/main.go` opens SQLite (`ACCOUNTABLE_DB`, default `accountable.db`), calls `store.InitSchema(db)`, seeds the 4 demo teammates if the `users` table is empty, mounts API routes under `/api/` and static files from `web/` at `/`, and listens on `:8080` (or `:$PORT`).
2. `internal/auth/auth.go` manages salted password hashes, opaque HTTP-only session cookies (`accountable_session`), and request context helpers (`UserFromContext`).
3. `internal/api/handlers.go` wraps `/api/*` mutation and data endpoints (everything except `/api/health`, `/api/auth/login`, and `/api/auth/logout`) with session authentication, returning `401 Unauthorized` when unauthenticated.
4. `web/app.js` checks `GET /api/auth/me` on startup: if unauthenticated, renders the sign-in screen; once signed in, renders the 5-section CRM shell with top-bar search and user initials menu.
