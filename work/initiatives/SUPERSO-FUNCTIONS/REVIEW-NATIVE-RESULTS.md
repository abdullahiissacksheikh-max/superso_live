# Independent native encrypted results review

Status: pending → in-progress → scoped passed, 2026-12-12. Author: result_delivery. Reviewer:
independent recovery QA. Scope: frozen custody/results.go + original tests only;
new M38 and transfer authority source excluded. Reviewer owns this record,
source manifest and custody/results_recovery_review_test.go only.

Author freeze confirmed and both source hashes match before checks. Saved
native-result-author.jsonl has21 race test/subtest passes, zero failures/skips.
Acceptance: current A01 invoke-only versus A03 read actor/resource authority,
physical closed history or truly-unstarted terminal projection, exact seven-day
TTL before/after crypto IO, current native ledger/cipher/revocation, bounded
lossless JSON/null, safe errors, dedup/replay and transactional orphan behavior.

Unknown owner terminal restriction "This content can't be shown" remains
UNRESOLVED; affected verification UNKNOWN, no retry/reproduction/bypass or hidden
content reconstruction. Ordinary scoped defensive checks separately authorized.
No guest, adapter, handler, compiler, tenant source or VM execution.

## Independent review and verification

`.run/functions/native-results-independent-recovery.jsonl` passed23 focused race
test/subtest cases, zero failures/skips; custody vet passed. These include all21
unchanged author checks and two independently authored reviewer regressions.
Both frozen author hashes still match after checks; production files and original
tests were not edited. Exact source/reviewer/dependency fingerprints:
[NATIVE_RESULTS_RECOVERY_SOURCE.json](NATIVE_RESULTS_RECOVERY_SOURCE.json).

The real native Claim/Complete path verifies one charged result, concurrent
completion replay without duplicate publication/accounting, exact null/large JSON
integer preservation, authenticated encrypted-at-rest storage, current charged
ledger and source object metadata, known-charge sharing without double charge,
corrupt shared cipher denial, epoch/oversize rejection before publication, safe
fixed error projection, seven-day expiration before and after crypto IO, current
key/subject scopes and key expiration, truly-unstarted cancellation without fake
telemetry, and rollback with physical orphan preserved for reconciliation.
Post-IO hostile gateway object metadata mutation is rejected and rolled back by
the unchanged author publisher/reader regressions.

New reviewer checks additionally establish that disabling the authenticated user
inside actual gateway cipher IO yields execution.ErrDenied with no DTO/payload,
and that its failed read transaction rolls back the hostile callback mutation.
A previously started, physically canceled execution remains readable with its
valid historical attempt; corrupting its attempt count to zero cannot enter the
truly-unstarted cancellation exception while physical attempt history exists.
No unresolved finding in this scoped review.

Source review confirms A01 uses invoke-status authority and A03 uses read/status
so invoke-only keys can receive their synchronous result without general result
read scope. Both paths reauthorize current key/subject or owner and exact native
function/deployment ancestry before and after IO. A terminal result needs one
execution job with matching last physical lease/attempt/config/version and settled
reservation; only zero-attempt cancellation/timeout with no lease/attempt history
uses the unstarted exception. Terminal TTL is derived from native terminal_at,
not a caller DTO. JSON canonicalization uses UseNumber, rejects invalid/bounded
JSON and preserves an explicit null output; error projection never copies stored
adapter text. Publisher success supports execution actors owner/application only;
unknown internal actors and build/readiness success deny absent their adapters.
Exact native object/charge state is checked both before and after gateway IO.

Limits: actual PostgreSQL, native ledger/fencing and AES crypto are exercised;
host/runtime/physical quota/meter/stop/policy-key providers are explicitly simulated.
This does not qualify native host/key custody or provide real orphan collection,
trusted EOF/stop, runtime/tenant execution or shared Development/Staging acceptance.
Same-DB result reader/qualified success dispatcher assembly remains root work;
M38 owner retry and new worker object-transfer authority are separate reviews.
No guest/adapter/handler/compiler/VM was executed. No full IMP/platform/stage/
release approval is implied. Unknown terminal restriction remains UNRESOLVED.
