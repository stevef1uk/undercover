# Tech Stack — Accountable (Week 1)

Accountable evolves directly on top of the working MVP stack:

- **Backend:** Go 1.22+ (`module accountable`), standard library `net/http` (`http.NewServeMux`), `crypto/rand`, `crypto/sha256` (no external web frameworks).
- **Database:** SQLite via `github.com/mattn/go-sqlite3` (local file `accountable.db` or `ACCOUNTABLE_DB` env var; `:memory:` in tests).
- **Frontend:** Vanilla HTML5, CSS3 (custom properties for light/dark themes), and ES2020 JavaScript served statically from `accountable/web/` by the Go binary.
- **Server Port:** `8080` (`:8080`, overrideable via `PORT` env var).
- **Testing:**
  - Backend unit & handler tests: `cd accountable && go test ./...`
  - Frontend syntax check: `node --check accountable/web/app.js`
  - End-to-end browser tests: `cd accountable && npx playwright test` (`@playwright/test`, Chromium).

## Module (`accountable/go.mod`)

```go
module accountable

go 1.22

require github.com/mattn/go-sqlite3 v1.14.22
```

## Runtime launch command

```bash
cd accountable && go run ./cmd/server
```
