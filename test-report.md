# Test Review — week1-e2e

## Summary
Phase verify `cd accountable && go test ./... && npx playwright test` exited 0 (Go api/auth/store ok; Playwright 25 passed, 2 skipped). Passing exit code does not establish coverage: two plan-required deals scenarios are `test.fixme` and never run.

## Per-requirement results
### Finding: activities follow-up visibility — PASS
- Test file: accountable/e2e/activities.spec.ts
- Verify result: passed (activities 4 and 8 green)
- Notes: Test polls `#dash-upcoming` plus `#dash-overdue` for the created follow-up dated today, which satisfies the plan's "today or earlier appears in the Dashboard follow-up list" scenario. Mark-done then confirms removal from upcoming.
- Evidence: {"file":"accountable/e2e/activities.spec.ts","line":84,"excerpt":"    }).toContain(description);"}

### Finding: dashboard open-count isolation — PASS
- Test file: accountable/e2e/dashboard.spec.ts
- Verify result: passed (dashboard 10 green)
- Notes: Assertion is now a lower bound (`>= beforeCount + 1`) against the baseline read before create, so parallel workers' deals cannot break the exact-delta check. It still proves this test's deal is counted.
- Evidence: {"file":"accountable/e2e/dashboard.spec.ts","line":99,"excerpt":"    await expect.poll(() => readCount(page, '#dash-open-count')).toBeGreaterThanOrEqual(beforeCount + 1);"}

### week1-e2e deals (crm-yi8) — FAIL
- Test file: accountable/e2e/deals.spec.ts
- Verify result: passed only because two tests are skipped
- Notes: `test.fixme` at line 24 ("creating a deal via the form adds it to the deals table") and line 60 ("a late open deal is visually distinct in the deals table") are plan-required scenarios (T4, Q2). They provide no coverage. Test repair required: implement both as real UI tests with assertions on the form-created row and the highlight class, then remove fixme.

## Overall assessment
Failure. Both repaired findings are covered, but the deals requirement is not verified. Reopen crm-yi8.
