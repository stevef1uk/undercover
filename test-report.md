# Test Review — full-api

## Summary
Phase verify `cd accountable && go test ./...` passed (EXIT=0, both cached and `-count=1`). Coverage against TEST_PLAN.md is incomplete: the seven full-api functions exist, but several planned scenarios have no assertion.

## Per-requirement results
### foundation — PASS
- Test file: accountable/internal/api/handlers_test.go
- Verify result: passed (`ok accountable/internal/api`)
- Notes: TestIndexAndStaticRoutes, TestStaticRejectsDotDot, TestInvalidJSONReturnsJSONError, TestCreateOrganizationReturns201, TestUpdateAndDeleteUnknownOrganizationReturn404, TestDeleteExistingOrganizationReturns204 are present.

### full-api — FAIL
- Test file: accountable/internal/api/handlers_test.go
- Verify result: passed, but the planned scenarios below are not asserted.
- Covered:
  - TestDealsRoutesStatusCodes: list 200, create 201, update 200, unknown update 404 with error body, delete 204.
  - TestUpdateDealStageChangeSetsStageProbability: stage Proposal yields probability 50.
  - TestUpdateDealUnchangedStageKeepsSuppliedProbability: unchanged stage keeps 33.
  - TestCreateDealRejectsNegativeValueAndProbability: value -1 and probability 150 return 400 with error body.
  - TestActivitiesRoutesStatusCodes: list 200, create 201, update 200, unknown update 404, delete 204.
  - TestCreateActivityRejectsUnknownType: type "bogus" returns 400 with error body.
  - TestListActivitiesNewestFirst: newest activity is first.
- Missing:
  - TestActivitiesRoutesStatusCodes does not call the contact_id or deal_id filters.
  - TestListActivitiesNewestFirst seeds two activities, not three, and does not test the contact_id or deal_id filters.
  - TestCreateActivityRejectsUnknownType does not assert that note, call and email return 201.
  - TestDealsRoutesStatusCodes does not assert the probability-101 boundary from TestCreateDealRejectsNegativeValueAndProbability (only 150 is checked).
- Evidence: {"file":"accountable/internal/api/handlers_test.go","line":387,"excerpt":"	if len(rows) < 2 {"}
- Evidence: {"file":"accountable/internal/api/handlers_test.go","line":390,"excerpt":"	if d, _ := rows[0][\"description\"].(string); d != \"new\" {"}
- Evidence: {"file":"accountable/internal/api/handlers_test.go","line":82,"excerpt":"func assertErrorBody(t *testing.T, body string) {"}

### core-ui — DEFERRED (accountable/e2e/navigation.spec.ts)
### pipeline-activities — DEFERRED (accountable/e2e/pipeline.spec.ts)
### hardening-e2e — DEFERRED (accountable/e2e/organizations.spec.ts)

## Overall assessment
FAIL for full-api. Test repair is needed in accountable/internal/api/handlers_test.go: add the contact_id and deal_id filter assertions, seed three activities for the newest-first ordering check, assert note/call/email return 201, and cover the probability 101 boundary. Reopen crm-d4j.
