# H01 body-budget primitive review

Author: build_recovery. Independent implementation reviewer: root. Scoped PASS.

Reviewed both frozen implementation/author-test hashes against BODY_BUDGET_EVIDENCE.json. The existing weighted semaphore is reused; dual reservation/rollback is serialized, capacity denial precedes allocation/reader calls, per-read cap is320KiB and sentinel storage is charged. Error, overflow, cancellation and panic paths clear owned memory and return capacity after the actual read exits. Shared state prevents copied OwnedBody handles from releasing a later lease. Borrowing is synchronous and trusted: callbacks cannot retain aliases or reenter locked methods, and the owner must Close; concurrent Close waits for the borrow. Arbitrary blocked readers cannot be interrupted by context alone, and no background goroutine or early credit return claims otherwise.

Independent exact `^TestBodyBudget` race allowlist with `-vet=off` passed25 test/subtest events, zero failures/skips and process exit0. This is24author events plus one new reviewer case: cancellation during terminal EOF returns no body, clears the entire synthetic observed scratch buffer and permits a replacement reservation. Both frozen author hashes remained unchanged. Independent package-only httpingress vet passed with no diagnostics; no held package vet or product/runtime verification was invoked.

Evidence: `.run/functions/h01-body-budget-independent-4imcktf7/report.json` and `.run/functions/h01-body-budget-vet-3b4wwpt_/report.json`. New reviewer fixture is body_budget_recovery_review_test.go. No source correction was needed.

This is a native library primitive, not HTTP integration. It establishes no bound on transport prefetch, framework pools, parser copies, total RSS or blocked transport read duration. No route/main/auth/signature change, network/provider/PG/guest execution or held verification occurred. H01 remains unregistered; lifecycle admission, attempt limits, actual stream first materialization and timeout/undrained connection closure still require separately reviewed integration. The2223/110 archive predates this code.
