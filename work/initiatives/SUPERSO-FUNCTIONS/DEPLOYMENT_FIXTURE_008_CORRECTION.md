# Deployment incarnation fixture correction

Author: `qa_recovery`; independent reviewer: **root, pending**. This record does not self-approve the change. Scope: only `backend/internal/modules/functions/deployments/review_test.go`, `TestReviewCancellationRequiresSameOriginalPhysicalIncarnation`.

The failed frozen combined capture is preserved at `.run/functions/stages/run-lnihncpo/regression-result.json`. Migration008 rejects worker/generation identity rewrites before deployment settlement can reach its original-incarnation comparison; expecting only ErrUnavailable was stale fixture behavior. No production guard or observer was changed.

Worker and generation subcases now require SQLSTATE23514 with the exact `immutable analytics physical ancestry` error, and require that metering was never reached. Replacement and token subcases retain ErrUnavailable and explicitly require reaching the faulty settlement's metering phase, preserving the deployment-specific original-incarnation negatives without a pre008 fixture or disabled observer. Every case now compares complete persisted original lease/job/deployment JSON tuples before and after rejection, including cancellation flags/timestamps, and retains zero committed usage. Snapshot and usage query errors fail the test.

Narrow author verification: `go test -race -count=1 -json ./internal/modules/functions/deployments -run '^TestReviewCancellationRequiresSameOriginalPhysicalIncarnation$'`: **5 pass events (parent plus four subcases), zero fail/skip**. Evidence: `.run/functions/deployment-incarnation-008-fixture-correction.jsonl`. `go vet ./internal/modules/functions/deployments` exited0; evidence `.run/functions/deployment-incarnation-008-fixture-vet.log`. No full regression or API stage was started.

Corrected file SHA256: `2070f08a9955a4a474c4fc1171e55d0c1fc659cf70383cf33a3703dc18f8b0c0`. Exact review delta: `.run/functions/deployment-incarnation-008-fixture.patch`. Since the existing reviewer file is untracked, the patch uses the pre-edit text captured in this turn, reconstructed by reversing only this correction; reconstructed pre-edit SHA256 `0fad1c65b20992dda5532e75cc16a26ea62d0450926a7bffa6dc5d837f3a56ba` should be reconciled with root's frozen manifest before approval. Root owns independent acceptance and the next combined capture.

No other Go, SDK or harness file changed. The unknown terminal-content restriction remains UNRESOLVED and was not reproduced or bypassed.
