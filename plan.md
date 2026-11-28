# Implementation plan

Active phase: full-api. Required files: accountable/internal/store/store.go, accountable/internal/api/handlers.go.
Both implement beads are already closed (crm-jii, crm-d4j). Their files were written during the foundation phase and passed QA, so no new beads are created for this phase.

## Bead map

### crm-jii: accountable/internal/store/store.go
- Scope: Data access layer for organizations, contacts, deals, and activities over the package-level DB handle initialized by InitSchema.
- Architecture: architecture.md, store section (per-file ownership for accountable/internal/store/store.go).
- Interfaces: exactly the exported store functions listed in architecture.md (organization, contact, deal, and activity create/get/list/update/delete).
- Depends on: accountable/internal/store/schema.go (InitSchema, DB var).
- Consumed by: accountable/internal/api/handlers.go.
- Acceptance: each store function matches its architecture signature; contact default status is applied on create; list filters return only matching rows; not-found cases return the sentinel error the handlers map to 404.
- Verify: cd accountable && go test ./...

### crm-d4j: accountable/internal/api/handlers.go
- Scope: HTTP handlers for organizations, contacts, deals, and activities, plus static file serving and route registration per the SPEC HTTP table.
- Architecture: architecture.md, api section (per-file ownership for accountable/internal/api/handlers.go).
- Interfaces: RegisterRoutes and the handler functions named in architecture.md.
- Depends on: accountable/internal/store/store.go.
- Consumed by: accountable/cmd/server/main.go (full-api phase wiring, if present in this phase).
- Acceptance: GET / and /static/{file} serve content; organization and contact CRUD return the status codes in the SPEC table (201 on create, 404 with error body on missing id); static traversal is rejected.
- Verify: cd accountable && go test ./...

## Future considerations
- Deferred files belonging to later phases get their own beads when those phases activate.
