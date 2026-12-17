# Independent owner execution review

Author: root. Reviewer: database; recovery independent QA. Status: scoped passed (2026-12-12), after OE01/OE02/alias correction.
Scope: control owner execution HTTP/store/registration delta and shared application
invocation runner. Reviewer owns this record and owner_execution_review_test.go;
production source remains author-owned. Disposable SQL and real owner JWT tests
use explicitly simulated input custody/qualification, never tenant execution.

Checks cover M32/M35/M37 owner/Origin/JWT/body enforcement, function/resource
ancestry, same-pool dependency injection, nil capabilities, shared runner outcomes
and cancellation replay. Public application actor restrictions remain separate.
Final correction checks and exact frozen hashes pending.

## Findings

OE01 independently reproduced: typed-nil Waiter and ResultReader interface values
passed the shared synchronous capability gate. Each case returned 202 and created
one durable execution despite the absent capability. Author corrected shared
application capability checks to detect typed nils, including actor/result paths;
legitimate owner fallback Polling remains available. The unchanged regression now
passes all three reported cases (table plus two cases). Original failure:
`.run/functions/owner-execution-typed-nil-regression.jsonl`; corrected rerun:
`.run/functions/owner-execution-typed-nil-corrected-independent.jsonl`.

OE02 independently reproduced (historical pre-correction): after a genuine owner cancel,
changing only cached response state to `invalid-wire-state` still returned 202
carrying that invalid enum. Shared execution.Cancel only unmarshals legacy cache
metadata; the owner wrapper validates ancestry but cannot reject this malformed
wire state. Original failure:
`.run/functions/owner-execution-cache-regression.jsonl`. This is a cache integrity/
typed wire failure under SQL corruption or restore, not a demonstrated actor
authorization bypass. The shared A04 path uses the same cache logic.

Valid existing wrong-function parent and different-database injection negatives
both passed against real owner JWT and disposable SQL, with no execution mutation
in either denial path (`owner-execution-parent-db-regressions.jsonl`).

## Power-loss recovery reconciliation (before final correction)

Recovered `.run/functions/owner-execution-corrected-independent.jsonl` is a
completed run, not an interrupted process: control passed; execution failed.
The exact failure is `TestReviewApplicationCancellationRejectsMalformedReplay/alias`,
`cancel_reply_review_test.go:62: malformed alias cache accepted: <nil>`.
Current strict decoder checks required fields and rejects unknown fields, but Go
JSON matching accepts case-insensitive optional-field aliases. Thus exact JSON
shape is still not enforced. Author notified; reviewer did not modify production
source or the frozen owner reviewer fixture. No repeat of completed checks was
needed to establish this result. OE01 corrected evidence remains valid only for
its recorded scope. Full owner/shared cancellation approval is withheld.

Recovery source fingerprints (SHA256):

- control/owner_execution_http.go: `c13406881090652049af7a329c9abb807f06ede692398075d8eb1fb266a51f80`
- control/owner_execution_http_test.go: `33c2e4807f3152aad7219c9156af59f9ec4de6d6ea1d062a13136dca5d8b8e42`
- control/owner_execution_review_test.go: `82f5f7dd0714ff3174658050e88ae270ab977166ee8babea5acf5273c706bb12`
- application/invocation.go: `ef7fc7fd38182ba9e018d9b866c888f430ebb796bbbad0816af07a12f7028eef`
- execution/cancellation.go: `4c1dbfeab5f8e3689216d197468ca34df38676d2d16b9cf5082a95625f4384b5`
- execution/cancel_reply.go: `fe606fac423f66bc10031504a8aa146c02e9ece290021b6c5983cd7eb71dad9d`

No earlier owner-execution frozen hash manifest was recovered; these hashes
identify the recovery source and are not claimed to authenticate the old run.
The unavailable prior security restriction remains unresolved; no known-rejected
check, bypass, guest execution, Production access or shared-stage verification
was attempted.

## Final independent correction review

Root corrected the exact case-sensitive key allowlist before JSON decoding.
This closes the recovered alias failure (OE03 continuation of OE02); required
fields, explicit null rejection, bounded enums/counts/error codes, current
identity/ancestry/timestamp binding and pre-replay current visibility remain in
place. Owner and application paths share the corrected cancellation service.
Prior failure logs remain unchanged. No production source or existing independent
fixture was edited by this recovery reviewer.

`.run/functions/owner-execution-independent-recovery-final.jsonl` passed 44
focused race test/subtest cases, zero failures/skips across control, execution
and application. Vet passed all three packages. This includes the unchanged
malformed-cache alias regression, typed-nil before-admission regressions, real
owner JWT, exact resource/function parent, cross-database injection, owner
Origin/body boundaries, real persistent async/cancel/replay and shared sync
invoke/result authority checks. Exact current source/fixture fingerprints are in
[OWNER_EXECUTION_RECOVERY_SOURCE.json](OWNER_EXECUTION_RECOVERY_SOURCE.json).
Final cancel_reply.go SHA256 is
`dbcfd276bc7f6ea02d8d1c248f81be15ed2ecb9b2e8850c87718e3300f2bd113`;
the earlier recovery hash above intentionally identifies the failed candidate.

This passes only the owner execution HTTP/shared-runner/cancellation software
slice. Native custody/qualification are explicitly simulated in fixtures; no
tenant execution, VM or real host proof, shared stage, full-platform IMP or
release acceptance is implied. The unavailable prior security restriction stays
unresolved; no bypass or known-rejected verification was attempted.
