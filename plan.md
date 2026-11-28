# Implementation plan

## Bead map

### crm-eja: accountable/package.json
- Scope: Create `accountable/package.json` declaring the Playwright test dependency for the E2E harness. No application logic.
- Architecture: architecture.md "E2E harness" row (`accountable/package.json`, `accountable/playwright.config.ts`, `accountable/e2e/*.spec.ts`) and the Constraints section (no bundler or framework added).
- Interfaces: npm manifest with a `devDependencies` entry for `@playwright/test`; a `scripts` entry running `playwright test` is permitted. No other packages.
- Depends on: <none>
- Consumed by: accountable/playwright.config.ts (crm-hx3)
- Acceptance:
  - `accountable/package.json` exists and parses as valid JSON.
  - It lists `@playwright/test` under `devDependencies`.
  - It adds no runtime dependencies and no bundler, framework, or ORM.
  - `cd accountable && npm install --ignore-scripts --no-audit --no-fund` exits 0.
- Verify: `cd accountable && npm install --ignore-scripts --no-audit --no-fund && npx playwright --version`

### crm-hx3: accountable/playwright.config.ts
- Scope: Create `accountable/playwright.config.ts` pointing Playwright at the live Go server on port 8080. Configuration only; no spec files.
- Architecture: architecture.md "E2E / integration testing" section: `baseURL: 'http://localhost:8080'` and a `webServer` entry running `cd accountable && go run ./cmd/server`.
- Interfaces: default export of a Playwright config object with `use.baseURL` set to `http://localhost:8080`, `testDir` set to `./e2e`, and a `webServer` entry with `command: 'cd accountable && go run ./cmd/server'` (or the equivalent from `accountable/`), `url: 'http://localhost:8080'`, and `reuseExistingServer: true`.
- Depends on: accountable/package.json (crm-eja)
- Consumed by: accountable/e2e/*.spec.ts (week1-e2e phase)
- Acceptance:
  - File exists at `accountable/playwright.config.ts` and is valid TypeScript.
  - `use.baseURL` equals `http://localhost:8080`.
  - `testDir` points at `./e2e`.
  - `webServer.command` runs `go run ./cmd/server` from the `accountable` directory, matching the SPEC launch command.
  - The config contains no test definitions and no UI or application code.
  - Bead `crm-hx3` is closed only after the Verify command passes.
- Verify: `cd accountable && npm install --ignore-scripts --no-audit --no-fund && npx playwright --version`

## Phase context

Active delivery phase `week1-e2e-harness` only. This phase is setup-only: it owns no Playwright spec. The spec files under `accountable/e2e/` belong to the `week1-e2e` phase and must not be created here. Later phases start automatically after QA `all_passed`.

- Phase verification: `cd accountable && npm install --ignore-scripts --no-audit --no-fund && npx playwright --version`
