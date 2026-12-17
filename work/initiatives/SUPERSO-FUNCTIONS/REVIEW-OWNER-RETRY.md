# Independent M38 owner retry review

Status: pending → in-progress → scoped passed after OR01 correction (2026-12-12). Author: result_delivery plus root
route registration. Reviewer: independent recovery QA. Scope: five frozen files
in execution/OWNER_RETRY_EVIDENCE.json and root RegisterOwner retry line only.
Own reviewer-only execution/control owner_retry_recovery_review_test.go files,
this report and hash manifest. Actual encrypted retry pipeline is separately
root-authored and excluded until frozen. All five author hashes initially match;
288 author race cases/zero failures/skips are saved historical evidence, not new
independent proof.

Acceptance: explicit risk acknowledgement/current owner, seven-day eligible
fully drained source/four native meter markers or truly pristine unstarted,
retained charged input/cipher/post-IO ledger+quota checks, current qualified
configuration/grants, committed preflight attempt rates, distinct exact M38
idempotency binding/retry_of and no source resend or app impersonation.

Unknown terminal restriction "This content can't be shown" remains UNRESOLVED;
affected verification UNKNOWN, no retry/reproduction/bypass or hidden-content
reconstruction. No guest, adapter, tenant source, compiler, handler or VM runs.

## OR01: typed-nil native authority (historical finding, corrected)

Independent regression `.run/functions/owner-retry-independent-capability-regression.jsonl`
reproduced a typed-nil execution.Authority panic through new RetryOwner. The
shared Store.authorize checked only interface==nil before Authorize, so a typed
nil pointer reached its method and panicked instead of returning ErrUnavailable.
Nil publisher, typed-nil publisher and nil authority cases already deny before
custody. Source/authorization owner notified; reviewer did not fix production.
Control canonical registration body duplicate/case-alias/query negatives passed
without manually re-registering the route. Scoped approval remains withheld
until the exact unchanged negative passes after author correction.

## Correction and final independent verification

Root corrected the shared execution.Store.authorize interface-capability check
using missingExecutionCapability for nil and typed-nil values. The same helper
now guards legacy Admit.Inputs; default nativeauth.Authority value semantics stay
unchanged and mandatory runtime Qualify still denies absent qualification.
Reviewer did not edit production source.

An author/root message crossing briefly added then removed an owner_retry-local
guard. Its hash38ab588... was observed; owner_retry.go was restored exactly to
frozen3944dcbca51aa9041ad379549b24b01cab5e132cd7324ec0c2b5675b402e0d20.
The incidental `.run/functions/owner-retry-independent-corrected.jsonl` may have
compiled that transient source and is deliberately excluded from acceptance.
Historical failure and incidental logs remain intact. Final review ran after
author reconfirmed source freeze; original owner retry/admission tests were not
changed by this reviewer.

`.run/functions/owner-retry-independent-shared-correction-final.jsonl` passed16
focused race test/subtest cases across execution/control, zero failures/skips;
vet passed both packages. This includes all nine author M38 checks and seven
independent reviewer cases. An additional independent shared legacy typed-nil
Input reader regression passed one race case plus execution vet in
`.run/functions/owner-retry-independent-shared-input-correction.jsonl`.
Final owner_retry.go hash is unchanged before/after; root shared store/admission
correction is separately captured. Exact source/reviewer/registration hashes:
[OWNER_RETRY_RECOVERY_SOURCE.json](OWNER_RETRY_RECOVERY_SOURCE.json).

Unchanged OR01 typed-nil negative now returns ErrUnavailable before custody and
creates no child. Independent namespace check proves the same idempotency UUID
can identify distinct M38/M32/A01 admissions; clearing the persisted child's
retry_of makes M38 cache replay unavailable without another input read. Canonical
RegisterOwner route (without manual route registration) rejects duplicate JSON,
case aliases and queries and creates no execution. Existing native JWT/Origin/
body/risk/idempotency checks pass.

Source review confirms only eligible failed/timed_out/canceled/dead_letter
sources within terminal_at+7 days may produce a fresh execution. Source reservation
must be settled and structurally validated; physical lease/attempt history must
be fully closed, with exact four retained meter markers, or canceled/timed_out
history must be genuinely pristine and unstarted. Raw usage may be retained away
without inventing missing meter markers. Input must retain a known native charge
and pass current owner's cipher verification. Original source never reopens;
child gets current owner identity and current deployment/configuration/grants,
not the old application subject. Durable preflight attempt budgets survive cipher
failure; global admission fence, current quotas/rates/qualification, and exact
post-IO input/quota/source checks precede the new linked admission. Strict free
cache replay returns only the authorized historical handle with current immutable
SQL parent/input/retry_of binding, even after function disable; it never resends.

No unresolved finding in this scoped M38 review. Fake input publisher/runtime
qualification are explicitly simulated; PostgreSQL, native admission, physical
Claim/failed Complete, four-meter settlement and request accounting are actual
isolated software fixtures. Root's actual encrypted-input M38 pipeline remains a
separate integration review. New custody-transfer/W11 source, qualified host/key/
EOF/stop, runtime execution, shared stages and full IMP/platform/release gates
remain open. No tenant/guest/adapter/compiler/VM ran. Unknown terminal-restricted
verification remains UNRESOLVED without reproduction or bypass.
