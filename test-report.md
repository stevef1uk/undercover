# Test Review — full-api

## Summary
Phase verify passed (`cd accountable && go test -count=1 ./...`: internal/api ok, internal/store ok), but review of the repaired tests shows the four original findings are NOT covered. Outcome: failure.

## Per-requirement results
### full-api — FAIL
- Test file: accountable/internal/api/handlers_test.go
- Verify result: passed (green), coverage insufficient
- Notes:
  1. TestListActivitiesNewestFirst (line 364) still seeds two activities. The length check at line 387 is `if len(rows) < 2`, not three. There are no contact_id or deal_id filter calls anywhere in the function, so filter coverage is missing.
  2. TestActivitiesRoutesStatusCodes (line 322) has no GET calls with contact_id or deal_id query filters.
  3. TestCreateActivityRejectsUnknownType (line 352) asserts only the 400 for type "bogus" (line 358-361). It does not POST note, call or email and assert 201.
  4. TestCreateDealRejectsNegativeValueAndProbability (line 299) sends probability 150 at line 313 and asserts 400 at line 314. It does not send probability 101.

### foundation — deferred to completed-phase check (file exists, verify green)

### core-ui, pipeline-activities, hardening-e2e — DEFERRED (future phases, not evaluated)

## Evidence
- Evidence: {"file":"accountable/internal/api/handlers_test.go","line":387,"excerpt":"if len(rows) < 2 {"}
- Evidence: {"file":"accountable/internal/api/handlers_test.go","line":313,"excerpt":"rec = doRequest(mux, http.MethodPut, path, `{\"name\":\"Ok\",\"stage\":\"New\",\"value_cents\":100,\"probability\":150}`)"}
- Evidence: {"file":"accountable/internal/api/handlers_test.go","line":361,"excerpt":"assertErrorBody(t, rec.Body.String())"}

## Overall assessment
Failure. Owning bead: crm-d4j (closed; reopen). Required test repairs in accountable/internal/api/handlers_test.go:
- Seed a third activity and assert the list is newest-first across three rows.
- Add contact_id and deal_id filter GETs to the activities route test and assert narrowed results.
- Assert note, call and email POSTs return 201 in the unknown-type test.
- Add a probability 101 PUT returning 400 in the negative/probability deal test.
Then re-run `cd accountable && go test -count=1 ./...`.
