# Independent native cipher log review

Task: native encrypted log custody and private W03 registration.
Author: root. Reviewer: database. Status: PASSED for the explicitly scoped local
custody and registration seams (2026-12-12).
Reviewer ownership: this record, custody/logs_review_test.go and optionally
workerapi/log_registration_review_test.go only.

Scope: frozen custody/logs.go and logs_test.go, plus workerapi/server.go's
workerlogs import, Options.Logs and private registerLogs call. The workerlogs
service is authored and reviewed separately; no approval of it is implied here.
Real crypto/SQL tests use owned encrypted roots and disposable PostgreSQL with
explicitly simulated host/key/physical-quota qualification. No tenant execution.

Native gateway qualification, actual W03 capture/redaction/flush, worker and
runtime gates remain independent.

## Finding and correction

NCL01 independently reproduced: the native reader omitted physical lease kind
binding. With real encrypted bytes, a charged log object, matching build/log
index and existing lease, changing only lease kind from build to readiness
(permitted by the schema) still returned decrypted build log bytes. Failure
preserved in `.run/functions/cipher-logs-ancestry-regression.jsonl`. The outer log
history service already validates physical ancestry, so no HTTP bypass was
demonstrated.

The author corrected native Read to require lease kind equal job kind, physical
execution identity equal the job, null non-execution attempt, or an exact physical
execution attempt with project/environment/execution/worker/generation ancestry.
Historical worker pool must equal lease kind. Extra exact resource-parent joins
defend the expected build/deployment/execution function ancestry. The correction
does not require the historical worker to remain active or the lease to remain
the current job pointer, preserving closed historical reads. The original
unchanged reviewer regression now passes; no blocking source finding remains in
this scope.

## Independent execution

```
go test -race -count=1 -json ./internal/modules/functions/custody -run '^(TestEncryptedLog|TestReviewCipherLogRead)'
go test -race -count=1 -json ./internal/modules/functions/workerapi -run '^TestLogTransport'
go vet ./internal/modules/functions/custody ./internal/modules/functions/workerapi
```

Custody: 11 test/subtest passes (10 author plus one independent regression), zero
failures/skips, exit 0. Tests exercise actual AES-GCM files and PostgreSQL,
charged dedup, bounded UTF-8 content, closed append denial with historical read,
epoch/worker/lease expiry, owner/parent/generation/object rejection and current
cipher key revocation. Evidence:
`.run/functions/cipher-logs-ancestry-corrected-independent.jsonl`.

Registration: 13 transport test/subtest passes, zero failures/skips, exit 0,
including the real private New/Serve local mTLS W03 route and central query guard.
Registry, limiter and log service are simulated in these transport fixtures.
Evidence: `.run/functions/cipher-logs-registration-independent.jsonl`.
Native vet passed. The reviewed server delta adds only a workerlogs service
option/import and private registerLogs call; no public Core route was added.

## Frozen source

| File | SHA256 |
| --- | --- |
| custody/logs.go | 9a30d35495e9792bca6bb543c3e271561e38ac9f1894f603edc2adaec76bbd4e |
| custody/logs_test.go | e493d5a31520210bf626e06ad319aa8ffe4e1c241fc95aeced628ba5c4473b40 |
| custody/logs_review_test.go | 47904289d67878daf60f929caffd559d0cff5a8f0dc7dbde1c6a3739980905b1 |
| workerapi/server.go | 9d427222f857b5dec30bd39b1a2389549b532539a090b91dee503b1aedf1c362 |

Author froze the correction before the independent rerun; these hashes remained
unchanged at final record. No implementation edits were made by the reviewer.

## Limits and next integration fixture

The custody tests construct trusted physical metadata and use a direct ledger
hold to establish a charged log object. They do not claim the complete W03
service→native engine→reservation charge→gateway→log index pipeline was tested
with this real cipher publisher. That cross-integration fixture remains next:
start from an actual engine claim and strict pinned reservation, inject this real
Logs publisher and an explicitly simulated redactor/host/key/physical-quota policy,
then prove indexed append/replay/closure, reservation accounting and cipher
revocation under the same passed SQL transaction. Such a fixture is local
software integration, not worker capture or runtime isolation evidence.

No approval of the separately authored workerlogs service is issued by this
review. Actual redaction policy, secret protection, final flush/sequence proof,
native host attestation/key/physical quota, artifact/runtime workers and full
Development/Staging acceptance remain open. SQL rollback can leave a physical
encrypted orphan; native reference reconciliation and physical holds must remain
gated rather than inferred from logical rollback. No tenant code, compiler,
handler or VM was executed.
