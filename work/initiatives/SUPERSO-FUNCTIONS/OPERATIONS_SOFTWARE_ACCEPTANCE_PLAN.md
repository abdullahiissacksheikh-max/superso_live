# Operations software acceptance contract proposal

A13; build_recovery; 2026-12-12. Documentation-only targeted source assessment.
No cleanup, deletion, PG/API/test/provider/host/runtime/network/cryptographic
operation ran. No held assembly/W10/proof/sourceguard/Auth-candidate/output was
inspected. No production or service source was changed.

## Verified current primitives

| Permitted source | Actual current software boundary |
| --- | --- |
| gateway/cleanup.go | CleanupOrphans handles only generated owned encrypted .tmp-UUID quarantine files older than24h, bounded request limit1..100, custody lock, owner/mode/inode checks and actual validation. It removes the owned temporary file, records Unreconciled when custody verification is unavailable, and calls Quota.Reconcile only with an authenticated ObjectSpec/presence observation. It is not published-object reachability or a native charge-release proof. |
| gateway/reconcile.go | ReconcilePublished scans bounded published objects/encrypted pending intents with cursor and10min..24h grace, default10min,30s overall context. CoreReferenceOracle.WithObjectGuard must hold native authority through the callback. Reachable/Held retains; Unknown/missing counts deny; Unreferenced requires explicit admission/live-lease zero counts and fresh checkedAt. Native guard precedes data lock. Header identity is rechecked before physical removal; encrypted recovery intent and revoke marker precede it. Quota.Erased/commit failure retains recovery work; successful callback is not assumed committed. |
| gateway/contracts.go | Quota's Reserve/Published/Aborted/Erased/Reconcile are scoped physical custody/orphan operations, idempotent by immutable ID. Publication is not a tenant logical charge. An adapter must use the caller's native transaction context and must not acquire a held project lock using another connection. |
| accounting/reconcile.go | Ledger.Capture locks quota and captures at most10000 exact native object/charge descriptors. Ledger.Reconcile requires a current exact snapshot, explicit assignments for unknown objects and independently signed historical evidence. Equal totals do not prove historical custody. This is legacy accounting reconciliation, not automatic orphan ownership inference or physical-erasure authorization. |
| deletion/cleanup.go | Native function cleanup holds project/function/operation authority, requires no unsettled jobs/reservations, builds bounded actual lease/object/reference snapshot and requires independent exact-snapshot drain and erasure proofs. Drain is authenticated before erasure; optional StorageSettlement cannot replace native ledger proof. Missing providers leave the durable operation pending/draining. Other functions/outbox/log/service-operation references can retain objects. |
| control/retention.go | Get/PutRetention enforce actual owner/project scope, policy bounds and replay. Put records retention_cleanup pending operation plus audit/idempotency atomically. It does not select/prune versions, erase bytes, prove stop, settle quota or run a maintenance worker. |

Targeted production-only searches for WithObjectGuard/CoreReferenceOracle within
the permitted gateway/accounting/deletion/control packages found the interface
and gateway caller, not a native SQL implementation there. This is a scoped
observation, not a repository-wide absence claim: held composition/provider files
were not searched. A historical README is not used as proof of current absence.

The inspected native schema directly retains object references from sources,
versions, execution input/result, outbox payloads, log chunks and service-operation
results. Jobs/builds/deployments/physical attempts can retain authority indirectly;
an FK-only object lookup is not complete physical reachability proof. No held
original-claim or worker guard implementation was inspected to fill that gap.

## Missing software responsibilities versus other gates

| Responsibility | Next actual software work and separate qualification |
| --- | --- |
| Native published-orphan oracle | Implement actual same-TX reference/admission/object/charge classification and current snapshots, plus mandatory trusted maintenance policy and physical-lease guard. Missing rows or provider failures yield Unknown, never implicit zero. This can advance as isolated software without KVM. |
| Physical custody quota/settlement | Bind gateway callbacks to exact native guarded context, immutable physical hold/object identity and idempotent result. Logical charge release requires existing qualified signed erasure/ledger semantics; do not substitute Ledger.Reconcile's different historical assignment ticket. Trusted signer/physical provider provisioning remains separate. |
| Retention cleanup consumer | Actual pending-operation selection, retention/reachability selection, native currentness, cancellation/drain, erasure/settlement and crash recovery are not implemented by the metadata PutRetention path. Reuse deletion primitives where their contract fits; do not report enqueue as purge. |
| Maintenance control loop | Bounded cursor/checkpoint, singleton/partition ownership, cancellation/backoff, per-project fairness, retry/unknown handling, operator kill switch and typed outcomes must be wired and reviewed. A loop must not turn Unreconciled into a skipped success. This is software, not a KVM limitation. |
| Usage/quota maintenance | Preserve typed native ledger/coverage definitions; enumerate and integrate actual prune/rollup entrypoints only in a separately approved narrow source scope. No claim is made that none exist outside this targeted read. Unknown legacy history and retained physical obligations cannot be repaired by totals or blind quota resets. |
| Alerts/observability | Export bounded Removed/Settled/PendingPhysical/Unreconciled counts, oldest outstanding intent/hold age, provider unavailability and retry/checkpoint lag without private paths or tenant payloads. Define actionable thresholds and operator acknowledgment; exact alert sink/config and current production metrics coverage were not inspected. |
| Restore | Preserve ciphertext, revocation markers, encrypted recovery intents, quota/charge/lease obligations, retained keys and reconciliation history. A restore/revocation/intent replay proof needs a separately authorized isolated rehearsal. Historical tests or backup files were not opened here. |
| Host/isolation | Actual stop/meter/physical lease and storage-loss claims require qualified providers and measured deployment behavior. They are distinct from completing the SQL oracle/control-loop software. No existing VPS/KVM action or capacity claim follows. |
| Restricted composition | Held assembly/W10/source/proof verification remains unresolved. New maintenance code must not access or retry it or imply those gates passed. Independently testable SQL classification is still useful; final activation waits the applicable real composition guarantees. |

## Recommended next standalone slice

Propose NEW `custody/gateway_reference.go` and dedicated new tests/evidence,
implementing the EXISTING gateway.CoreReferenceOracle contract. Custody already
owns native SQL/custody adapters; avoid making the physical gateway a Core DB
client or adding an architecture layer. Exact import/dependency/file ownership
must be checked on source release; no existing source edit is authorized here.
Root owns any later shared admission/physical-authority integration seam.

Proposed constructor requires explicit DB, current maintenance-purpose policy,
same-DB physical/admission guard and bounded options. No owner/API-key/guest
fallback, permissive provider, default zero count or installed cleanup loop.
The callback and context are the existing interface; no endpoint/schema/table
or public DTO is invented by this contract.

1. Validate bounded ObjectObservation identity (project/env/object/kind/storage
   key/digest/size, authenticated header identity and timestamp), caller context
   and explicit native maintenance purpose. The trusted gateway supplies the
   observation; arbitrary guest metadata is never erasure authority.
2. Begin only on the configured DB. Establish the approved existing native lock
   order before callback: project admission serialization first, then quota/
   object/reference/obligation guards in the same order as publication and native
   accounting. Do not wait on a global admission fence after taking a project
   lock. The exact existing writer predicates/lock order must be proved before
   selecting SQL; this document does not invent a global lock or bypass.
3. Check actual current project/environment and deletion/lifecycle policy.
   Initial conservative scope can refuse archived/deleting/absent projects as
   Unknown; those remain the separate project/function deletion workflow. A
   native missing object row, unknown charge provenance or scope mismatch is
   also Unknown. Do not adopt historical unknown objects by kind/size or create
   metadata for a physical orphan as if it had been committed originally.
4. For known native objects, inspect every retained inbound reference and
   indirect job/build/deployment/log/service-result obligation under guards.
   Reachable is a positive retained-reference finding. Held is a known current
   admission/reservation/lease obligation. Project-wide positive obligations can
   conservatively retain an object while finer original-job correlation is not
   qualified; project-wide SQL zero alone is not physical proof.
5. Require exact nonnil counts from an actual current admission/physical-lease
   guard before Unreferenced. Lease expiry, terminal SQL state and lack of a row
   do not prove sandbox stop. Missing/uncertain physical guard or incomplete
   ancestry stays Unknown. Earliest software review can prove conservative
   Reachable/Held/Unknown with synthetic physical qualification; it cannot claim
   real Unreferenced safety before the complete mandatory guards are installed.
6. Provide current SQL checkedAt and an unforgeable callback context binding DB,
   exact transaction, observation/current native snapshot and active lifetime.
   Policy/quota adapters consume that context on the same transaction; no
   arbitrary-Tx adopter, nested Core connection or exported fake maintenance
   capability. Context must cease to authorize after callback/commit/rollback.
7. Snapshot/recheck complete bounded native authority before/after every provider
   and gateway callback, including exact object/charge provenance, references,
   quota and unsettled obligations. Prevent callback rewriting guard state to
   manufacture zeroes or remove a newly retained reference. Recheck current
   policy/SQL time/deadline; cap callback duration to existing freshness rules.
8. Invoke the callback at most once, retain guards throughout, commit only after
   callback success/currentness and deactivate context on every outcome/panic.
   Preserve gateway encrypted intent on physical removal followed by logical
   failure. Quota.Erased must be native-context/idempotency safe; no logical
   release occurs merely because the physical file is absent.

The smallest first code milestone is this guarded classification/context oracle,
not a process that deletes objects periodically. Actual signed erasure and quota
adapter production integration is a named next dependency; it must be reviewed
before any physical callback can settle charged native objects. No test-only
guard/signing provider can qualify production cleanup.

## Future acceptance criteria after source and test approval

Use new exact owned-disposable SQL fixtures and trusted static byte metadata:
cross-tenant/env/key/object mismatch; every reference family; known/unknown charge
provenance; positive admission/physical hold, nil/uncertain counts and expired
lease retention; concurrent reference/admission races under real locks; DB clock
freshness; callback once/nil/context escape/cancel/panic; before/after object,
reference, quota, reservation or provider-policy mutation rollback; nested-DB
deadlock prevention; and post-removal commit-failure intent retention through a
qualified fake gateway callback. No tenant/VM/provider/real deletion is necessary
for the classification milestone. Physical-loss/signature/restore integration
tests require separate explicit scope and current qualified adapters.

Independent source/security review must assess actual SQL completeness and lock
order, not just positive fixtures. Freeze hashes/evidence on that future code
slice; keep simulated providers and unresolved restrictions explicit. A later
bounded control-loop milestone adds cursor/fairness/retry/alert behavior without
changing erasure authority. No operational activation or implementation approval
is requested implicitly: root contract decision and exact ownership release are
the next steps.
