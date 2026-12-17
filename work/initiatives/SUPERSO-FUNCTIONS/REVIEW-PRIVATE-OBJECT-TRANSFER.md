# Independent private object authority and transfer review

Status: pending → in-progress → scoped passed after OT01/02/03 corrections, 2026-12-12. Author: root. Reviewer: independent
recovery QA. Initial root task confirmed scope FROZEN: new workerengine custody
authority, custody transfer budget/assigned reader, workerobjects download,
workerAPI object handlers and Options.Objects registration. Broker capability
source excluded. Reviewer owns only new *_recovery_review_test.go files and this
report/manifests. Original source/tests unchanged by reviewer.

Before-check snapshot: OBJECT_TRANSFER_RECOVERY_BEFORE.json. Recovered author
assigned-transfer-author.jsonl24passes/full4pkgpass; newer frozen-author log has
7executed passes but custody/objects/API builds failed transient new broker
dependency. Those failures remain historical, not transfer acceptance. Actual
M38 encrypted-input integration fixture recovered1pass and is independently
reviewed only for its test-only integration scope.

Unknown terminal restriction "This content can't be shown" remains UNRESOLVED;
affected verification UNKNOWN, no reproduction/reconstruction/bypass/retry.
No host executable, guest, adapter, handler, compiler, tenant source or VM runs.

## Independent confirmed findings (open)

All12before-snapshot source hashes remained unchanged during reproduction.
`.run/functions/private-object-independent-regressions.jsonl` preserves failures:

- OT01: real native claimed source + actual encrypted gateway Open accepted a
  same-TX hostile gateway changing storage_charge_ref. Assigned.ReadAssigned
  compared only accounting.Object before/after; native Charge provenance was
  omitted. It returned plaintext with nil error and committed the changed charge
  reference. Reviewer test TestAssignedRecoveryCipherCallbackCannotRewriteNativeCharge
  failed both byte-release and persisted-ledger assertions. This violates the
  read-only retained native accounting boundary; no cross-tenant bypass claimed.
- OT02: private object HTTP discarded a nonnil returned body on service error
  without Close, stranding owned buffers/budget for malformed adapters. A typed-nil
  io.ReadCloser passed body==nil and panicked during copy. Independent test
  TestObjectsRecoveryInvalidServiceBodyAlwaysFailsClosed reproduces each case.
  These are injected adapter robustness/lifetime failures, not mTLS bypass.

Root notified for author corrections; reviewer modified no production source.
Scoped approval remains withheld pending unchanged regressions against frozen
corrections. No restricted verification or runtime execution was attempted.

## OT01/OT02 correction and new HTTP composition finding

Root corrected Assigned.object to retain complete accounting.Charge and compare
it before/after cipher IO, including provenance/reference/timestamps. Root corrected
HTTP cleanup for a nonnil error body and typed-nil reader validation. Unchanged
OT01/OT02 reviewer regressions now pass in
`.run/functions/private-object-independent-corrected.jsonl`:34focused race
passes, zero failures/skips across custody/workerengine/objects/privateAPI; all
four package vets passed. This includes the actual encrypted-input M38 pipeline
fixture (one case), assigned cipher reads, budget lifetime and core gate checks.

OT03 independently reproduced in composed server handler:
`.run/functions/private-object-stream-abort-independent-regression.jsonl`.
A partial binary reader error makes the object route panic http.ErrAbortHandler,
but the shared outer recovery swallows that sentinel and appends generic JSON to
an already200binary response. Reviewer fixture observes status200, a one-byte
binary prefix followed by JSON and no abort sentinel reaching net/http. The body
is closed, but protocol termination is wrong. Root notified; no source correction
made by reviewer. Transfer approval remains open pending sentinel-preserving
recovery and unchanged regression plus generic panic-sanitization validation.

## Final independent correction review (scoped passed)

Root corrected only shared panic handling for OT03: re-panic the exact
http.ErrAbortHandler sentinel to net/http before generic sanitized503 recovery.
Unchanged binary-abort composition regression now passes. Generic panic masking
is retained and independently rechecked over real loopback mTLS/SQL worker
registry/rate fixtures; no sensitive panic marker is emitted.

`.run/functions/private-object-abort-and-registration-independent-final.jsonl`
passed22focused privateAPI race test/subtest cases, zero failures/skips, plus
privateAPI vet. This final source run covers short binary error abort propagation,
OT02 reader cleanup/typed-nil denial, all16original object transport cases, shared
real mTLS/online revocation/rate/generic-panic behavior and new W11 registration.
The earlier corrected34case/four-package-vet run covers OT01 actual encrypted
charge-provenance rollback, core authority, assigned source, transfer budget,
read body ownership and actual M38 cipher input pipeline. Counts overlap and are
not summed into a full-platform total. OT01/OT02 final source hashes remained
unchanged through the final abort correction; only shared server recovery and
separately reviewed W11 registration changed. Historical failure logs preserved.

Final exact source/fixture fingerprints:
[OBJECT_TRANSFER_RECOVERY_SOURCE.json](OBJECT_TRANSFER_RECOVERY_SOURCE.json).
Before/after source deltas are only the documented two OT production corrections
and server W11/OT03 changes; all other initial12source/test files unchanged.
Reviewer authored only new fixtures/reports/manifests, never production fixes.

Core authority gate independently verified9focused cases (also included in the
corrected34 run): project UPDATE→quota→current resource/physical lease locks,
current SQL minimum lease/job deadline with ten-second clamp, current native
profiles/peer/certificate/epoch/token/closed-log guards before and after callback,
same-TX rollback after revocation, and detached job/receipt/map/runtime/lease
snapshots. A trusted callback ignoring cancellation and returning nil after
physical expiry still cannot commit. Changing detached callback fields does not
poison subsequent native assignment. This is actual SQL software authority only.

Assigned source reader uses actual authenticated ciphertext and exact source/job
ancestry plus known native charge; readiness/execution artifacts similarly require
exact version/deployment/object/signing metadata ancestry. Full charge snapshot
post-IO now protects read-only provenance as well as object content. Original
build source cannot select execution artifact or omit physical token. Buffer
sizes are bounded10MiB source/100MiB artifact; no plaintext temporary files.
TransferBudget is explicit1..4slots; each download holds its injected slot through
HTTP writes and even EOF until Close, which clears backing bytes and releases
once. Upload/download assembly must share the same injected budget instance;
this slice installs no automatic/global unlimited budget or qualified provider.

HTTP W06/W07 routes validate current private identity, exact scoped job path,
empty body/query/encoding policy, one token/generation/lease header each, canonical
positive generation, service/output capability and bounded binary size. All
returned readers are now closed on success or error; invalid typed-nil readers
return unavailable, and partial binary output errors abort connection rather than
append a success-shaped or JSON body. Central Options.Objects registration
remains under existing verified private registry and durable limiter. Central
TLS/request limits are actual software fixtures; no real worker host is inferred.

The root's actual M38 encrypted-input fixture independently passes in the34run:
original input is encrypted, exactly charged once, physical source Claim/failed
Complete settles, M38 creates a linked current owner child using the same input,
cache replay reuses the child, and current key revocation creates no further
execution. Zero-byte synthetic metadata artifact is explicitly not runtime
qualification. This closes only that test-only cipher integration, not deployment.

No unresolved finding in this named scope. Qualified native host/key/physical
quota providers, source/artifact binary execution, EOF/teardown, artifactclosure,
broker capabilities, runtime/shared-stage and whole-platform/release gates remain
separate. No guest/adapter/tenant/compiler/VM ran. Unknown terminal-restricted
verification remains UNRESOLVED without reconstruction or bypass.
