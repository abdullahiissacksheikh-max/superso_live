# Independent native cipher input review

Task: native encrypted transactional input custody.
Author: root. Reviewer: database. Status: PASSED for the scoped local native
cipher/SQL software seam (2026-12-12).
Reviewer ownership: this record and `custody/input_review_test.go` only.

Scope: frozen custody objects.go, input.go and input_test.go; actual AES-GCM
private gateway and disposable PostgreSQL integration, native current authority,
dedicated MAC custody, exact receipt/object binding, canonical numeric precision,
quota/known-charge and rollback semantics. Root's concurrently authored logs
implementation is outside review scope.

No production source edits by reviewer. Fixtures may simulate host/key-policy and
physical-quota qualification but must use real cipher storage and SQL for their
claims. No tenant code, compiler, handler, CLI or VM execution is included.

Native gateway host attestation, physical-quota/key providers, actual wiring and
Development/Staging runtime acceptance remain independent open gates.

## Finding and correction

CI01 independently reproduced: deduplicated-input `Publish` returned immediately
after verified cipher IO without the late absolute deadline check present on the
new-object path. A real encrypted existing object with a deliberately delayed
gateway Open crossed its 60ms binding deadline and the publisher returned nil.
Original failure: `.run/functions/cipher-input-dedup-deadline-regression.jsonl`.
The author added a fresh database clock check after dedup verification and before
returning success. The unchanged reviewer regression passes. Outer
`execution.AdmitWithInput` already separately checked the deadline: this was a
private publisher contract defect, not a reproduced accepted-execution bypass.

No remaining blocking finding in this frozen source scope.

## Independent verification

After author freeze, ran:

```
go test -race -count=1 -json ./internal/modules/functions/custody -run '^(TestEncryptedInput|TestInputMAC|TestReview(Input|UnknownLegacyInput|ActualCipher|Rollback|DedupPublication|ValidSecondProject))'
go vet ./internal/modules/functions/custody
GOOS=linux GOARCH=amd64 go vet ./internal/modules/functions/custody
```

Race result: 17 test/subtest passes, zero failures/skips, exit 0. Native and Linux
vet exited 0. Evidence: `.run/functions/cipher-input-independent-final.jsonl`.
Root's concurrently authored log custody tests were deliberately excluded from
the acceptance selection; package compilation/vet is not their review approval.

Coverage includes real AES-GCM roundtrip and dedup, exact logical charge once,
plaintext absence in owned encrypted files, integer precision and canonical key
ordering, retained MAC key rotation and missing key, wrapping/MAC/host policy
revocation, bad receipt verification key, stale epoch and expired binding before
publication, CI01 late dedup deadline, actual cipher corruption, unknown legacy
charge rejection, and a real authorized second project/function denied access to
the first project's existing object. The latter fixture establishes valid
foreign parents; denial is not attributable to a nonexistent random project.

Rollback verification explicitly found the encrypted published object remains
while the SQL input row, used bytes and reserved bytes all roll back to zero.
This is an actual orphan obligation, not automatic erasure: the separately gated
Core-reference oracle, physical quota and published-object reconciliation must
retain safe physical holds and later prove unreferenced status. Native adapter
or scheduler wiring is not supplied or qualified by this review.

## Frozen source

Exact pre/post-test fingerprints matched, capture at
`.run/functions/cipher-input-independent-final-hashes.json`:

| File in custody/ | SHA256 |
| --- | --- |
| objects.go | c5fb94c262650517ae1640692e5cbe79a0a1fa8dbb002b81edc5aa0de0a289c2 |
| input.go | 1c19c733bd734e40e4247bb91ffb5485bab3f5cd38e2250cdea3c49e45f310e7 |
| input_test.go | 81c1fe6658e52e3601dd16d9969b1aac323cc1438e67f83c134ec1bb45739f48 |
| input_review_test.go | ddb0667b167f8f974b5fba5e4cef5f93d50e2b44a6387f56f22340ef607870d6 |

The native authority/transaction/accounting calls are real. Fixtures explicitly
simulate host attestation, key-policy and physical-quota qualification; this is
not public hostile-storage qualification, invocation execution, HTTP/native
factory enablement, full runtime Development/Staging acceptance or an IMP gate.
