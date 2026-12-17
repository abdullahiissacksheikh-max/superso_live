# Object storage accounting checkpoint

Task ACCOUNTING-OBJECT-LEDGER: pending registered2026-12-11 → inprogress.
Author artifact_runtime. Ownership accounting/** + migration004 only. Parent
owns migration registration and coordinated integrations with source, execution,
worker engine, gateway and deletion. No legacy charge is guessed or backfilled.
Independent review, real custody/erase and integrated stage acceptance required.

Review candidate and registration

Register migration ID `functions_004_object_storage_accounting` with
`004_object_storage_accounting.sql`. It adds seven explicit accounting fields on
functions_objects, charged_storage_bytes on functions_reservations, and four
supplemental functions_oa001..004 constraints. No entity or canonical C001-C290
research definition is replaced. Existing rows default to unknown with null
markers; no size/kind/quarantine heuristic supplies a charge or known-zero state.
The consistency CHECK uses coalesce(false) so SQL NULL cannot bypass it.

Ledger APIs take the caller's existing *sql.Tx and never commit. The caller MUST
roll back after any error. Each public SQL method has a ten-second context cap.
Required ordering is owning project/function/worker authority locks, then quota,
reservation where applicable, and object IDs sorted. The engine must reconcile
its previous reservation-first settlement order before integration. This package
locks/rechecks current project environment and denies new charges on archive or
retained project deletion; releasing already held storage remains possible.
It does not authenticate owners/workers, qualify sandboxes or create quota policy
rows. Current shared platform limits remain authoritative for policy creation.

- InsertUncharged inserts only a fresh object ID with known-zero accounting;
  existing legacy IDs cannot be silently adopted. Upstream must verify actual
  immutable encrypted custody and complete object descriptors.
- ReserveDirect returns an opaque same-transaction DirectHold. ChargeDirect
  consumes that exact object-size hold once, converts reserved to used storage,
  and records direct provenance. CancelDirect releases only its own unused hold.
  Source and input publication use this path. Gateway physical/orphan holds are
  separate and must survive filesystem publication errors as its contract says.
- ChargeReserved consumes only known uncharged bytes from the existing lifetime
  reservation into used storage and object provenance. Reusing an already
  charged shared object costs zero. charged_storage_bytes never replenishes after
  an object is erased. Mandatory ReservationValidator must reuse exact pinned
  native budget checks; no recognisable-tag or arbitrary caller-integer default
  is provided. SettleReservation releases only total minus lifetime consumed,
  once. It does not update queued/running slots or usage telemetry.
- ReleaseErased requires a mandatory exact qualified ErasureVerifier and keeps
  its returned canonical evidence digest. Missing/incorrect proof and unknown
  ledger state deny refund. Shared multi-function objects and outbox references
  are rejected before verifier invocation. Known uncharged erasure refunds zero;
  duplicate same-evidence release refunds zero again. Other owner/retention
  ancestry and physical-proof policy remain mandatory upstream responsibilities.
- FinalizeUnreferenced runs after descendant SQL removal, verifies released state
  and the same evidence, preflights all reference edges, then removes old Core
  object rows. Canonical digest uniqueness stays intact. A future same digest
  uses a new UUID and gateway key containing that UUID; gateway's durable old-ID
  journal remains. Stale old-ID receipts cannot delete/refund the new row.
- Capture/Reconcile are private operator workflows, never dashboard/SDK models.
  Reconciliation requires an independently signed, expiring Ed25519 ticket over
  the exact current private snapshot, every unknown assignment and historical
  evidence. Existing quota used bytes must equal known charges plus the explicit
  assignments. Equal totals alone do not prove history. Known-zero assignments
  retain reconciliation origin/ticket provenance; audit records evidence,
  snapshot and signed-assignment digests. No real signer/key is shipped. Snapshots
  bound at10,000 objects; larger reconciliation requires a reviewed batching
  contract, not a guessed partial backfill.

Coordinated integration is still pending. Source/build/input/result/log writers
must create known ledger-aware objects. Worker success must stop adding its old
standalone NewStorageBytes delta on top of ledger charges, adopt validator and
lock order, and release the remaining hold with slot/usage terminal settlement in
the same lease-fenced transaction. Deletion must pass exact qualified erasure
proof into its storage adapter, release charges, remove descendants, then call
FinalizeUnreferenced before completing the operation. Caller adapters must retain
or deterministically derive the verifier's canonical evidence digest. Old frozen
writers still create unknown rows until those explicit integrations occur.
There is no live ReservationValidator or ErasureVerifier adapter here; missing
adapters fail closed. Physical encrypted storage, journal recovery, erasure and
native worker/runtime qualification are not proved by this ledger.

Author verification:9 real disposable-PostgreSQL race cases and go vet pass.
Coverage includes direct charge/cancel/rollback, opaque cross-transaction hold
rejection, overflow cap rejection, eight concurrent shared charges costing once,
remaining reservation release/replay, legacy unknown denial, explicit signed
charged/zero reconciliation, wrong snapshot/expiry/assignment rejection, SQL NULL
constraint bypass denial, corrupt budget denial, tenant-environment denial,
proof-required one-time erasure, shared-reference and post-sweep FK guards, fresh
same-digest incarnation and stale old-ID rejection. Synthetic verifier/budget/
operator-key fixtures prove local SQL and cryptographic binding only. No actual
private byte was published/erased and no native quota/runtime/provider adapter
was qualified. Independent review pending: approval, not passed/done. No shared
Development/Staging migration or Production action ran.

```sh
go test -race -count=1 ./internal/modules/functions/accounting
go vet ./internal/modules/functions/accounting
```

Independent review correction AC01: reservation charging previously skipped
lifecycle checks for an already charged object. The zero-delta shared-object fast
path now rejects deleting/deleted objects before inspecting accounting state;
erasure/refund paths continue to support retired objects. New author regression
covers both retired states for charged and uncharged objects and verifies all
quota/reservation counters stay unchanged. Root-owned review_test.go was not
modified. Fresh complete accounting run:11 race cases (10 author +1 independent
review regression) and go vet PASS. Source frozen again for root re-review;
independent approval is still open.

## Latest coordinated integration checkpoint

This supersedes the earlier standalone integration-gap paragraphs. Root approved
v2 build holds100MiB artifact +1MiB logs =101MiB combined, retaining the separate
100MiB artifact/1MiB log and1GiB project ceilings. Migration004/range validation
now permit101MiB lifetime consumption. Legacy v1 remains an exact100MiB combined
hold, not silently enlarged. No shared migration was applied by this author.

Source publication now uses actual direct ledger holds/known object markers;
legacy unknown source dedup, validation and new build admission fail unavailable.
Buildplane.BuildReservationValidator validates exact pinned v1/v2 fields without
requiring current host/gateway/runtime qualification for cancellation settlement.
New profile/admission digests bind resource allocations and v2 storage caps.
Inspect and LockScope are narrow private same-tx helpers for native adapters.

CommitVersion creates/verifies known ledger-aware artifact metadata and returns
exact StorageObjectIDs; the old standalone NewStorageBytes field is removed.
Its UnchargedStorageBytes is advisory only. Actual worker integration is assigned
to another author and must charge IDs/remaining hold with terminal slot/usage
settlement once. Execution/input/result/log native writer integration is also
separately owned; it is not claimed complete here.

Deletion now verifies actual signed drain BEFORE irreversible erasure, uses an
exact signed-snapshot ledger ErasureVerifier, refunds known charges and finalizes
released fully unreferenced Core IDs after the descendant sweep. A real gateway
Delete adapter is provided; separate qualified function-snapshot signer custody
remains required (existing gateway object/journal signer domains are unchanged).
SettleStorage is supplemental only, never a no-op substitute for the ledger.

Fresh integration evidence: accounting/buildplane41 race cases PASS; deletion9
current author cases PASS; all three-package vet PASS. The combined run had51
passes and1 historical reviewer assertion failure because that assertion expected
retaining an old deleted Core row; approved fresh-incarnation semantics remove it.
Reviewer adaptation/re-review is pending and was not edited by the author. Exact
full-suite acceptance remains open. Actual private PostgreSQL + real gateway AEAD,
filesystem sync/delete and durable old-ID journal were exercised together for
source→erase→sameSHA freshUUID. Host/key-policy/physical-quota/drain/signer authority
in that fixture is explicitly synthetic, so no operational custody/isolation or
Development/Staging acceptance follows.
