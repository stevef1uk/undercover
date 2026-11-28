# Implementation plan — phase full-api

Active phase: full-api. This plan covers only the three implement beads owned by this phase. Later phases (cmd/server/main.go, e2e specs, web assets, schema DDL, store tests) get their own beads when their phase activates.

## Bead map

### crm-d4j: accountable/internal/api/handlers.go
- Scope: HTTP handlers for the CRM REST API, implemented in package `api` under `accountable/internal/api/`.
- Architecture: see architecture.md, HTTP contract and handler ownership sections. Route table and status codes must match SPEC.md verbatim.
- Acceptance:
  - Every route in the SPEC HTTP table is registered with the method, path, and response status defined in architecture.md.
  - Successful responses return JSON; error responses return a JSON body with an error field, not plain text.
  - Handlers call only the store API exported by `accountable/internal/store/store.go`; no direct SQL in handlers.
  - No TODO, FIXME, or stub bodies remain in the file.
- Verify: `cd accountable && go test ./internal/api/...`

### crm-avf: accountable/internal/api/handlers_test.go
- Scope: unit tests for the handlers in `accountable/internal/api/handlers.go`, package `api`.
- Architecture: see architecture.md, test plan for the API layer.
- Acceptance:
  - One test per route in the SPEC HTTP table, asserting status code and JSON body shape.
  - Error paths (missing record, bad input) assert JSON error bodies.
  - Tests exercise real handler behavior through the store, not mocks that bypass the contract.
- Verify: `cd accountable && go test ./internal/api/...`

### crm-jii: accountable/internal/store/store.go
- Scope: store API for organizations, contacts, deals, activities, and pipeline queries, package `store`.
- Architecture: see architecture.md, store API signatures. Exported function names and signatures must match SPEC.md verbatim.
- Acceptance:
  - Exported functions match the signatures in architecture.md; no extra exported helpers beyond the spec.
  - Create and read round-trips return the stored record unchanged.
  - List functions honor the status filters described in SPEC.md.
  - DDL stays in `accountable/internal/store/schema.go`, owned by a different bead; store.go holds only data access.
- Verify: `cd accountable && go test ./internal/store/...`

## Dependency order

1. crm-jii (store.go) first: handlers depend on its exported API.
2. crm-d4j (handlers.go) second: consumes store.go exports.
3. crm-avf (handlers_test.go) last: tests the handlers against the store.

## Future considerations

- Server entrypoint, e2e specs, and web assets are deferred to their phases and are not part of this plan.
