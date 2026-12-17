# Source/build mutation boundary

This package implements the service-level M09 upload/quarantine, M12 layout
validation, M13 durable build admission, M17 cancellation, M18 explicit retry and
M62 original source-byte retrieval. M10/M11/M14/M15/M19/M20 JSON reads remain in
the native catalog. There is no HTTP registration, local storage fallback,
dependency tool invocation, archive filesystem extraction or function execution.
M16 log collection, worker build execution, supply-chain scanning and real
artifact gateway operations remain separate implementation/qualification work.

Owner principals originate in the existing dashboard authentication layer.
Transactions lock the native project and function, enforce ancestry/current
environment/archive/delete state, and commit public metadata, safe audit and
24-hour request-bound replay together. Source ZIPs are limited by the existing
artifact validator to10MiB compressed/50MiB expanded/2,000entries/100x/depth20.
Bounded decompression follows owner and runtime-policy validation and uses one
process-wide expansion slot; there is no extraction into the workstation/API
filesystem. Validated source means profile layout and lockfile presence only,
not successful dependency resolution, build, runtime or isolation qualification.

New work requires an injected encrypted private Gateway and externally signed
tenant/object/kind/digest/size/storage-key custody receipt. Dedicated trusted
gateway public keys verify the receipt purpose, freshness and encryption
protocol; no boolean setting or receipt supplied by an owner can qualify it.
Missing gateway/custody denies work. Gateway implementations must hash streams,
honor context deadlines, prove encrypted durable storage and reconcile orphan
uploads after SQL rollback within the required retention window. Those actual
implementations and recovery/erase evidence are not supplied by this package.

Runtime/build policy requires a separate externally signed receipt binding the
runtime registry UUID/key, exact image/adapter/profile digests, language/family,
architecture, operator evidence and admission ceilings. Use ProfileSHA256 and
AdmissionPolicySHA256 for exact canonical digests. Current runtime revocation and
durable project-deletion fencing and ancestry are checked again before admitting queued work. No worker host
or runtime is qualified by these interfaces or by locally generated fixture keys.

Build admission locks advisory8125873034943996961 **before** the project row,
matching worker recovery's global→pool→project order. Pending builds are counted
under that serialization, with signed project/global ceilings and the current
project queue ceiling. A durable rolling five-builds/minute project budget uses
one bounded private internal_build_rate replay-table row, separate from owner
and execution counters. It survives function deletion, owner transfer and
environment relabel, charges successful new admissions once, and never refunds
on cancel; exact request replays do not consume it. ErrRate/RateError provide
a positive ceil RetryAfterSeconds for the HTTP429 mapper. The execution-only quotas.queued/running counters are not
repurposed for builds. Workers must enforce one live build/project at claim time.
Source object storage reserve/settlement is atomic. Every queued build reserves
100MiB worst-case artifact storage in functions_reservations, kind build:

```json
{"schema":"superso.functions.build-reservation/1","artifact_storage_bytes":104857600,"build_slots":1,"charged_artifact_bytes":0,"admission_policy_sha256":"<digest>","build_profile_sha256":"<digest>","runtime_image_sha256":"<digest>","adapter_sha256":"<digest>","source_sha256":"<digest>","source_manifest_sha256":"<digest>"}
```

Queued cancellation releases that reservation only when no current physical
lease exists. Leased/running cancellation records intent and retains the reserve
until qualified teardown/completion/recovery proves it safe to settle. Retry
requires explicit duplicate-risk acknowledgment, a terminal old build and no
nonterminal old job/lease; it creates a new ID pinned to the original source/key.
Emergency cancellation needs no artifact gateway or policy issuer.

CommitVersion is a private, injected worker-finish callback using the engine's
already authenticated/fenced SQL transaction. It requires an ArtifactVerifier,
canonical artifact-manifest signature and separately signed encrypted object and
source/build/physical-lease/file-verification receipts. A compiler exit or guest
protocol success is insufficient. Missing verification denies publication. The
hook verifies pinned reservation hashes, promotes quarantined metadata only on
that evidence, serializes immutable version numbering, and inserts version/audit
using clock_timestamp after locks. It never activates deployment pointers.

The hook does not commit, terminalize jobs/leases or settle budgets. The private
engine must perform its post-callback fence/deadline checks and terminal CAS,
subtract100MiB reserved storage, add CommittedVersion.NewStorageBytes, and settle
the reservation atomically. If a future W07 upload charges storage earlier, it
must update charged_artifact_bytes in this same reservation ledger, avoiding
double charging. Gateway verification must check actual file bytes, SBOM and
provenance in its approved isolated target; a signature alone does not measure
those properties. There is no concrete live ArtifactVerifier implementation here.

Tests use private disposable PostgreSQL and explicit **SIMULATED** signing-key,
gateway and artifact-verification fixtures. The positive version test verifies
software transaction/receipt boundaries; its synthetic blob/file/SBOM/provenance
are not a real build, encrypted service, worker or language acceptance. Native
SQL tests cover replay/concurrency, valid foreign ancestry denial, policy/digest
tampering, storage/queue caps, cancellation/retry, held live reservations, original
source bytes and post-lock creation timestamps for catalog snapshots. Real
Development/Staging, orphan recovery, supply-chain, artifact durability/restore,
worker failure and every complete language lifecycle remain unverified.

```sh
go test -race -count=1 ./internal/modules/functions/buildplane
go vet ./internal/modules/functions/buildplane
```

Post-review corrections enforce exact five manifest keys (case aliases, absent
keys and null are rejected), retain projectwide quota counters when retagging
historical environment labels, and reject mutations and version promotion while
the durable internal_project_delete fence exists even if native project status
was restored active. Reviewer-owned regression tests remain independently owned.

## Latest ledger and build-hold integration

This supersedes earlier100MiB-only/new-byte-delta descriptions. New admissions
use exact11-key superso.functions.build-reservation/2: artifact_storage_bytes
104857600, log_storage_bytes1048576, storage_bytes105906176, build_slots1 and the
seven existing schema/pinned-hash identity fields (charged_artifact_bytes is not
part of v2). Resource/profile and admission digests bind the approved allocations
and caps. The artifact itself remains <=100MiB, logs <=1MiB and project <=1GiB.
Legacy exact10-key v1 keeps its original100MiB combined hold; no implicit rewrite
or additional reservation occurs. Ambiguous legacy nonzero charged_artifact_bytes
fails closed rather than inventing the new generic lifetime counter.

M09 uses native ReserveDirect→InsertUncharged→ChargeDirect, and shared existing
sources require a known complete charge. Unknown legacy source publication,
validation and new build admission require explicit reconciliation. Cancellation
uses actual SettleReservation with BuildReservationValidator and can release a
valid historical hold after runtime revocation or absent gateway qualification.

CommitVersion now establishes quota-before-reservation/object ordering, requires
known ledger artifact state, and inserts new artifact metadata as uncharged.
It returns StorageObjectIDs plus non-authoritative UnchargedStorageBytes; the
old NewStorageBytes API is removed so old callback adapters must be migrated.
The private worker must call ledger.ChargeReserved and SettleReservation in its
lease-fenced terminal transaction, without another standalone byte addition.
Native worker/execution integration is separately owned and remains pending here.

Fresh accounting/buildplane combined41 race cases and vet PASS includes full
100MiB artifact plus16x64KiB log chunks fitting exactly101MiB, no remaining hold,
legacy v1 cancellation without live qualification, strict mixed-version/alias
rejection, unknown legacy source rejection and real fenced version+ledger SQL.
Synthetic artifact/log metadata tests do not publish those actual bytes or prove
build/runtime qualification. An additional deletion integration uses actual
private encrypted gateway FS and PostgreSQL for sameSHA freshUUID reincarnation;
its operational policy/drain/signers are explicitly synthetic fixtures.
