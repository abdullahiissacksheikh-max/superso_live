# Independent retention policy review

Reviewer: artifact_runtime. Author: root. Updated: 2026-12-11T19:56:54.787178+00:00.
Candidate feature/superso-functions at base
ceae0d359e3d7c0721fc16dd54b6307204ed96dd plus exact working-tree hashes below.
Review scope: M30/M31 retention.go, retention_http.go, retention_test.go and
RegisterOwner retention registration. Reviewer owns only retention_review_test.go
and this record, and made no production source correction. No review/approval of
the reviewer's accounting/buildplane/deletion code is implied.

Scoped local review passed after R01 author correction. Original replay code
used storedRetention(reply), allowing the legitimate stored-function {} default
in a mutation cache, and did not require a replayed valid policy to equal the
original request. The reviewer identified the source-level counterexample and
added SQL cases for empty cache against request7/2, empty cache against default
request30/5, and a different explicit valid policy. Root accepted/fixed R01
before the first independent focused test binary compiled; no failed execution
of the old code is claimed. Corrected replay requires exact two-field valid
policy and equality with the request. Only untouched stored function policy may
resolve {} to the approved effective30-day/5-version default.

Independently reproduced:

- `go test -race -count=1 ./internal/modules/functions/control -run 'TestReviewRetention|TestRetention'`:
  PASS,18 cases including three reviewer-owned tests.
- `go vet ./internal/modules/functions/control`: PASS.

The author fixture uses real native JWT/current account lookup, SQL handlers and
RegisterOwner path assembly with generated synthetic credentials. It verifies
missing owner401, denied origin403, exact body, duplicate/alias/null/missing field
rejection, bounds, unsupported query/GET body rejection and no-store responses.
No shared API or live browser was started. The independent SQL cases additionally
verify cross-project/function and current-environment ancestry; diagnostic
read-only defaults leave stored {} unchanged and enqueue nothing; and successful
PUT records a pending cleanup operation rather than a succeeded physical erasure.

Source/test checks cover native owner/current project/deletion fencing,7–90 day
and2–20 version policy bounds, atomic policy+cleanup operation+24h replay+two audit
records, concurrent same-key single enqueue, changed-body conflict, original
replay without rewriting a newer policy, full rollback after injected final audit
failure, stored policy corruption rejection, no function generation change and
no new policy mutation on deleting/deleted functions. The request contract has
only the exact two canonical policy fields; no unsupported revision/CAS field was
invented. Project row locking serializes actual writes.

This approves only the local metadata policy and durable enqueue behavior at the
recorded candidate. Operation pending means future qualified reachability/erasure/
ledger work is required; no GC worker, successful private erasure, version pruning,
backup deletion, runtime/host qualification, Development/Staging acceptance,
public release or Production verification is proved. There is no whole-task DONE
or physical retention-policy approval in this record. Later source changes need
impact review.

Corrected candidate SHA256:

| File | SHA256 |
| --- | --- |
| `backend/internal/modules/functions/control/retention.go` | `0c6b39f1946ee15c6ac8a5a4eb98c44ebb65833ff77c2af998d388f952f9aad5` |
| `backend/internal/modules/functions/control/retention_http.go` | `4eeda055ba7711ac13db552fadf5a93ac0097ee3347a1fb692ab7609b2741411` |
| `backend/internal/modules/functions/control/retention_test.go` | `56dac0d912e9baf69c620cd2ce6370aadcb74c2acd55c984e38cc038d69dad63` |
| `backend/internal/modules/functions/control/retention_review_test.go` | `6d9f0e5353f6d54f49564eced50ba086db7b2387184a6bf1ce6eec366053fdaf` |
| `backend/internal/modules/functions/control/http.go` | `dcc9314517204d9701ef34e7e092091ed9a41eecf97cd8856fd9073b7ff946bf` |
