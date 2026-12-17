# Private worker engine checkpoint

This package provides a concrete PostgreSQL foundation for W01 claim, W02
heartbeat and W10 assignment, W04 terminal settlement and proof-gated expired-lease recovery. It is not a qualified execution service. The private
mTLS transport supplies Peer; request bodies cannot select worker identity.
Missing dedicated replay custody, signed host/job qualifications, assignment
custody, configured pool capacity, current worker registration or live authority
fails closed. No environment loader, tenant handler, dependency script or VMM is
executed by this package.

Claim serializes each pool with advisory locks (1398097486,2001–2003), then
locks projects before function/resource/job rows. Project selection orders by
last physical assignment and skips locked tenants; this is initial equal-weight
fairness, not weighted scheduling qualification. Live-state physical leases count
against capacity even after expiry: expiry does not prove sandbox teardown.
Execution claims move one queued slot to running and create a physical attempt.
Build/readiness currently permit one physical lease per project/pool. Absolute
job deadlines bound initial 15-second leases and renewal.

A dedicated injected AES-GCM key seals the immutable original job and admission
policy epoch together with the public lease. Public claim replay ends at the
initial lease expiry (within the specified min(60 seconds, lease) bound). The
sealed control context remains available internally until the original absolute
deadline for token-authenticated heartbeat/assignment; public replay cannot be
extended. Key custody must retain old keys until every referencing live/unsettled physical
lease is durably reconciled, including deadline grace and delayed recovery backlog.
A deadline alone never permits discarding required recovery custody. Missing keys
fail closed and retain reservations; recovery never assumes a stopped guest. Tokens
are stored only as hashes or encrypted payloads and diagnostic String methods
redact them. Requests with an old epoch never acquire today's function epoch.

`Service` is the stable boundary consumed by the separate workerapi listener.
`Qualifications` must verify actual signed worker/runtime/source/artifact and
policy evidence, including pinned reservation integrity; static test hooks are
not qualification. `Assignments` must resolve tenant-scoped encrypted finite
input/configuration and secret/grant restrictions. Existing assignment validation
is a structural boundary; the resolver remains responsible for exact authenticated
configuration, runtime and actor binding. No live implementations are installed.

## Verification scope and remaining work

Tests use actual disposable Unix-socket PostgreSQL and explicitly trusted static
fixture qualifiers. They exercise concurrent same-request claim replay, exactly
one physical lease, ciphertext storage and redaction, assignment, original-epoch
heartbeat, replay expiry distinct from live authority, forged/expired proof denial,
missing capability denial and retention of an expired physical project's slot
while a genuine competing queued job exists. They do not launch any source or
qualify isolation, runtime support or Development/Staging infrastructure.

Complete performs a physical-pointer/token/generation/owner transaction. Success
requires current live effect authority, immutable original epoch and qualified
transactional Successes proof; build versions must actually reference the pinned
runtime/build and the submitted verified artifact, and execution results must be
verified private tenant objects. Mandatory Metering resolves authenticated pinned
allocation and supervisor observations; memory_mib_ms uses allocated MiB times
trusted duration, never peak memory. Missing Metering or exact Teardown proof
denies every new terminal outcome. Build allocation must equal the canonical fixed profile1024MiB/1000CPU
millis/300000ms; a qualifier cannot redefine smaller accounting limits. Nonbuild
allocation must equal immutable configuration limits. No live proof adapters are installed.

Physical usage rows are unique per lease/meter. Reservation settlement, quota
release, parent/attempt/job/lease terminal states, audit and terminal replay record
commit together. Full execution reservation profile fields match pinned limits;
native build/execution reservation validators check exact immutable source,
runtime, manifest/profile and pinned configuration budgets. Historical buildv1
is an exact100MiB combined hold; newv2 is100MiB artifact+1MiB logs=101MiB. The
historical admission-policy digest remains syntactically pinned, not independently
re-derived during canceled settlement. Signed infrastructure qualification remains
separate. Only verified StorageObjectIDs enter the native accounting ledger;
legacy advisory NewStorageBytes is rejected when nonzero. ChargeReserved moves
fresh known bytes from held budget into used quota and tracks lifetime consumed
bytes; SettleReservation releases only the remaining hold. Unknown legacy object
markers never become free or implicitly charged, and retained shared charged
objects are not charged twice.
Exact replay uses a keyed fingerprint derived from the high-entropy submitted
lease token, and checks current registered peer plus original physical pointer.
Terminal commit clears claim ciphertext and key metadata. It therefore needs no
expired claim decryption key or stored plaintext result/token. Changed replay
returns conflict; terminal replay records expire after7days. Pool revocation
still denies worker requests; trusted recovery can reconcile revoked workers.

Ordinary heartbeat expiry is stale. Only leases reaching the exact absolute
admission deadline permit5seconds of timeout/canceled/uncertain telemetry; success
and generic failed outcomes never gain grace. Recovery scans current leases only
after expiry plus5seconds, serializes with pool claims and project locks, requires
trusted RecoveryAuthority observations, metering and exact physical teardown,
and settles once. Unknown observations retain held resources and report Blocked.
Uncertain execution effects become dead_letter and are never automatically retried.
Build uncertainty terminalizes failed; readiness uncertainty terminalizes failed.
No retry scheduler, operator replay, log upload, artifact/input/result gateway,
clock-skew host qualification, rolling usage aggregation or event producer is
provided here.

Additional real disposable-PG tests exercise concurrent finish replay, unique
meters and one settlement; changed/forged replay denial; expired-key-independent
terminal replay and ciphertext erasure; corrupt budgets/unproven teardown rollback;
canceled revoked-epoch teardown; transactional fixture version/object rollback
and commit; bounded absolute-deadline telemetry; concurrent recovery of a revoked
crashed worker with proof missing/present and no retry. Version tests use explicitly
trusted static fixture hooks, not an actual build or signed artifact qualification.
Execution/readiness terminal branches still need their full independent adversarial
matrix and real qualified adapters. No API/source runtime, public endpoint or
Development/Staging execution-plane acceptance is claimed by these tests.

## Independent review corrections

WE01: replay key custody lasts until every referencing live/unsettled lease is
actually reconciled, including deadline grace and recovery backlog. Loss remains
fail-closed; terminal replay needs no old key after durable ciphertext erasure.
WE02: build metering must equal the canonical immutable initial allocation:
1024MiB,1000CPU millis,300000ms. An injected qualifier cannot understate that profile.

WE03: an invalid earliest project cannot monopolize every claim. Per-job
qualification receives a250ms child deadline under a5second outer request. Failed
verification is rolled back to a savepoint before durable30second queued deferral;
held reservations and zero physical attempts are preserved. If canceled SQL makes
the transaction unusable, rollback releases its locks and a fresh authenticated
pool→project transaction records deferral. No detached/unbounded work is launched.
The request skips already-inspected IDs and processes at most8 invalid candidates,
with separate transactions so no cross-project locks accumulate.

A real deferral advances a logical fair turn using its system job.claim_deferred
audit timestamp and controlled pool metadata. Project ranking combines latest
logical turn with latest actual physical assignment; no fake lease is created.
This prevents repeatedly eligible denied projects with null assignment history
from starving previously served qualified projects. Migration003 adds partial
logical-turn and physical-turn indexes. Each turn lookup uses ORDER BY DESC LIMIT1
through its purpose index, rather than aggregating/scanning whole audit history.
EXPLAIN tests force index consideration to prove predicates support both indexes;
they are not production latency, capacity or P95 qualification.

Author tests additionally cover per-job context cancellation, real PostgreSQL
pg_sleep timeout/aborted transaction, retained budget/zero attempts and good tenant
progress. Reviewer fixtures exercise single and repeated multi-project eligibility.
These corrections still require independent re-review; no author self-approval.

## Native accounting integration checkpoint 2026-12-11T19:57:45Z

Author integration submitted for independent review; source frozen. Successes now
returns exact StorageObjectIDs: one verified version artifact for build, one result
object for execution, none for readiness. Advisory NewStorageBytes is retained only
for source compatibility and nonzero values are rejected; it never increments quota.
The same fenced terminal transaction locks quota before reservation/object work,
charges IDs through accounting.Ledger.ChargeReserved and releases only the remaining
hold through SettleReservation. Slots, physical meters, lease/attempt/job/parent
state, audit and exact terminal replay still commit atomically. No automatic legacy
object adoption, inferred zero charge or storage counter refund is performed.

Native build validator supports exact historical v1 100MiB combined budgets and
v2 100MiB artifact+1MiB logs=101MiB with immutable source/runtime/manifest/profile
bindings. Generic charged_storage_bytes is lifetime consumed storage; historical
charged_artifact_bytes must be zero, never silently translated. Execution validator
checks exact pinned deployment/configuration limits and retry policy. Cleanup after
runtime/policy revocation requires immutable accounting and exact teardown, not new
runtime qualification. Unknown objects/budgets/counters remain held for reconciliation.

Fresh workerengine+execution race suite PASS55 test/subtest cases, zero skips/failures;
targeted two-package vet PASS. Added actual disposable-PostgreSQL ledger tests prove
16 distinct bounded64KiB log objects/chunks plus100MiB artifact fit v2 exactly once;
legacy v1 rejects that combined overspend without losing previous log charge;
canceled epoch/runtime-revoked build settles only unused hold and retains charged
logs; unknown artifact markers roll back version/object/meter/charge writes. Test
artifact/custody/teardown qualification is explicitly simulated; no code/VM/provider
runs and no billable action is performed. Independent reviewer owns separate fixture
adaptation/review. Daily usage rollups and logical execution_count are a separate
root-owned005 SQL-trigger integration; this checkpoint still inserts existing four
physical raw meters and makes no legacy rollup/backfill claim.

## Native readiness profile consumption —2026-12-11

Registered pending → inprogress → approval under the root's native readiness assignment. Store now requires `ReadinessKeys` and `ReadinessPolicyHash` for new readiness authority. It parses the actual immutable006 stored signed deployment profile; legacy NULL/unknown profiles and missing keys cannot create a physical lease. Native checks bind exact project/environment/function/job/deployment/version/configuration/artifact/runtime identities, charged verified artifact and succeeded build, manifest/runtime digests, canonical configuration+secret/grant snapshot, current function generation/epoch, pinned configuration resources and actual job absolute deadline. Host/runtime `Qualifications` remain independently mandatory. Invalid candidates retain the existing bounded durable deferral/fairness behavior; a deferred claim is not an accepted lease.

The verified profile and digest are sealed with the original job before physical claim. Claim replay, assignment, heartbeat authority and success recheck current immutable/current-policy bindings. W10 keeps its canonical JSON shape: `Assignment.PhysicalResources` is Go-only (`json:"-"`), derived from the native signed profile, while wire `Configuration.Limits` must match exactly. The readiness configuration must preserve actual nonsecret variables/policies/revision/timestamp, with no secret/grant references, arbitrary input, subject or execution identities. Existing host-supplied assignment/probe qualification is still mandatory; this is not a native readiness runner.

Failed/canceled/recovery settlement verifies the original stored signature/digest and sealed immutable resource allocation. It does not require a fresh host qualification, current policy hash, current epoch or qualified runtime merely to settle proven physical cleanup. Exact original `Metering` and `Teardown` remain mandatory. Historical profile verification keys must be retained until every referencing live/unsettled physical lease is durably reconciled, including recovery backlog; unavailable keys block settlement rather than guessing allocation. No new reservation kind or readiness storage/log capacity is invented.

Software evidence: focused readiness17 race cases and full workerengine48/deployments31/persistence19 =98 combined race cases,0 failures/skips; vet all3 passed. New fixtures use actual native Prepare and signed immutable profiles with synthetic signing, charged metadata, qualification, custody, metering and teardown, never an actual build or VMM. Tests cover non-default384MiB/700CPU/9MiBtmp, exact canonical W10 keys/no allocation extension, legacy NULL, missing keys/current drift denial, wrong assignment resources/input/manifest, original allocation after cancellation/runtime+epoch+policy revocation, and smaller-allocation refusal. An initial author import edit malformed a JSON tag; vet caught it, the tag was corrected and an exact W10-key assertion was added before final checks. Root/SDK owns independent review; no author approval is claimed.

Actual native profile-qualified host adapter, readiness import/probe execution, signed guest acknowledgment, log custody/quotas, physical cancellation settlement adapter and full runtime/Development/Staging acceptance remain separate open gates. Guestbridge and other packages were not modified by this slice.

Independent RE01 correction: a resolver could mutate the shared ReadinessProfile pointer in its by-value Job argument before the engine validated returned limits. All external job/lease/finish hook inputs now receive detached profile/UUID-pointer/string-pointer/raw-byte snapshots, including qualification, assignment, metering, success, teardown, recovery and WithAuthority callbacks. Native validation/fencing always retains the original authority. The independent reviewer added actual callback-mutation regressions; corrected combined capture passed107 race cases (worker57/deployments31/persistence19),0 failures/skips, plus vet. Author source refrozen in READINESS_EVIDENCE.json; final independent approval remains reviewer-owned.

Independent RE02 correction: after rejecting nonempty authority lists, readiness response copies Configuration and normalizes empty Secrets/Grants to required nonnullable arrays. A provider's nil empty slices cannot emit secrets:null/grants:null. The independent reviewer fixture was not changed. Corrected full3-package capture passed108 reported race cases,0 failures/skips, plus vet; exact refreshed author hashes are in READINESS_EVIDENCE.json. Independent final approval remains reviewer-owned.
