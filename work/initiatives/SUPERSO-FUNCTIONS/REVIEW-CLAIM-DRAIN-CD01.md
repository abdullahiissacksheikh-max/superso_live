# Corrected CD01 claim/drain independent review

SCOPED STATIC PASS. CD01 resolved for the local transfer-reuse contract; no new
finding. Exact242c5a66 production and0ba50d7c test hashes match the released
candidate. No tests, compiler/parser, module, OS/provider, guest or held verification
ran. Four methods remain authored NOTRUN. The original finding/report is preserved.

ClaimResult now carries an opaque Transfer with private shared delivery state.
NewTransfer snapshots the Host value once; copies of Transfer/ClaimResult share its
atomic used flag. RunOne reserves local capacity before invoking claim, then must
win CompareAndSwap(false,true) before touching the delivered Host. A reused transfer
fails with ErrUncertain before Host.Run or the physical stopper. The losing
reservation remains held, rather than fabricating proof about an uncertain duplicate.
Zero/missing transfers and missing/typednil stoppers continue to retain capacity.
The successful consumer still releases only after Host.Run returns with a successful
bounded physical-stop receipt, and never accepts contradictory/error claim output.

The new sequential/concurrent copied-result cases require exactly one physical
stop and one duplicate rejection. Their capacity assertions require one released
slot after confirmed teardown and one retained slot for duplicate uncertainty.
This directly addresses the prior copy/reuse gap. These are static assessments of
authored cases, not executed concurrency/race evidence. Existing empty-poll,
canceled-transfer cleanup and uncertainty cases remain present.

The guarantee is deliberately local and per minted transfer. NewTransfer is an
exported constructor for the trusted adapter, not a capability issuer: that adapter
must mint exactly one receipt per actual launch. Minting multiple independent
transfers for the same physical guest is not deduplicated here. Distributed lease
replay and native authority still require original durable fences/current guard;
shared local memory cannot replace them. Host dependency pointers/maps are not
made independently immutable by a shallow value snapshot; exclusive trusted adapter
ownership remains required. No stronger hostile caller/adapter guarantee is claimed.

LocalDrain admission/uncertain-retention semantics and guestbridge Host's ordinary
cleanup/current-authority contract remain unchanged from the initial review. No
version/execution completion, metering, durable settlement, reconciled restart,
host/KVM readiness or tenant/runtime qualification follows from local drain success.
All named held expected-tree/module/patch/CLI/oracle/custody/proof/assembly checks
remain untouched. This pass is source-only, not full implementation or operational
acceptance; functional/race/compile gates remain open.

The task preserves initial hashes/three-method wording as historical and records
the corrected four-method candidate in its correction/current fields; no prior
result is promoted to current execution evidence.

## Reviewed hashes

- `backend/internal/modules/functions/workerpool/claim.go`: `242c5a6643fee6ba044b867946b21443fd07d3bf360efd1ab415f6c8b22ab638`
- `backend/internal/modules/functions/workerpool/claim_test.go`: `0ba50d7ca374f6408419a5f93ef7246c16a47475e7ca9b621cfc8009752d0fb7`
- `work/initiatives/SUPERSO-FUNCTIONS/CLAIM_DRAIN_TASK.json`: `140f7fc2d579e2cf8c059a30ab90b72dbb788060d8063c6691b62c9d165a6603`
