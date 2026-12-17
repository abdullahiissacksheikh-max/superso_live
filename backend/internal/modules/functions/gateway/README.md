# Private encrypted object gateway implementation

Status: approval (author software checkpoint; independent review pending). Owner: Database/Execution
specialist. Independent reviewer: unassigned. File ownership: gateway/** only.
Root owns native auth/main/transport integration; no public route is authorized.

Canonical evidence read:03_FUNCTIONS_ARCHITECTURE.md (private narrow object custody),
06_BUILD_AND_DEPLOYMENT_ENGINE.md (encrypted source/artifact/log, recomputed digest,
quarantine/orphans, immutable promotion, reachability retention),
14_SECRETS_AND_PERMISSIONS.md (dedicated keys, current revocation, no engineering
credentials exposed),26_INFRASTRUCTURE_OPERATIONS_QUALIFICATION.md (OP04/05/07/09,
erasure journal, current revocation reconciliation and disabled restore).

## Backing and proof design checkpoint

Reuse buildplane.ObjectSpec, Signed, ObjectReceipt and the exact
superso.functions.private-object/1 receipt signing purpose; no competing metadata,
authentication, cloud service or receipt format. Buildplane.Gateway client adapter
uses the same underlying custody implementation. Receipt encryption protocol stays
superso.functions.envelope-aes256gcm/1. Artifact digest/signing primitives are reused
where their defined signing purpose applies; object receipts retain their separate
canonical signature purpose.

Go1.25 os.Root anchors descriptor-relative operations beneath an existing private
owned directory on qualified Linux (Darwin fixtures only). Initial directory
identity/mode/ownership and opened descriptor identity must match. No caller path
is interpreted: derive a private content key from full tenant/env/kind/digest/object
identity. Only flat generated names, regular files and private0600 files allowed;
no guest mount, symlink following, arbitrary path, special file or overwrite. The
qualified host policy must exclude untrusted same-user writers, bind mounts/device
injection and writable parent/host control. os.Root confinement alone is not that
qualification and does not claim hostile-tenant filesystem isolation.

Envelope uses a fresh random per-object256bit data key and independently wrapped
key, bounded64KiB AES-GCM records, authenticated header and record index/length.
AAD binds project/environment/object/kind/digest/size/storagekey. Dedicated injected
vault key custody and current key policy are mandatory, with no environment reads
or JWT/engineering key fallback. Streaming encryption verifies actual byte count
and SHA256 before any immutable publish; read verifies every encrypted record,
length and full digest before exposing a plaintext reader. Consumers must verify
the complete signed expected digest before unpacking/execution; no partial bytes
constitute executable artifact acceptance.

Writes use random exclusive encrypted quarantine, fsync file, atomic hardlink CAS
(no overwrite), unlink quarantine and fsync containing directory. Crash leftovers
remain encrypted and require bounded orphan reconciliation. Independent authorization
and quota reservation must bind the current actor/job/policy/object before writes;
missing gates deny. Atomic publication and the caller's PostgreSQL metadata commit
remain separate, with explicit orphan accounting/reconciliation rather than a fake
cross-filesystem transaction.

The gateway issues a receipt only after actual durability/digest verification and
an externally qualified gateway/host/key/backup-capacity policy authorizes the exact
operation. Qualification evidence and receipt validity are bounded and checked
again before signing. Local fixture gates are explicit simulations and cannot
establish OP or public storage readiness. No keys or ciphertext values enter logs.

Deletion first writes a durable immutable erasure tombstone/journal, then removes
payload and fsyncs. Current externally protected revocation journal remains
authoritative across restore; restoring stale filesystem bytes cannot re-enable
read/signing without reconciliation. Backup/restore must preserve encrypted bytes,
manifest and key references, verify digests, reconcile current external revocation
before enabling access, and remain disabled on incomplete evidence. Approved backup
location, custody, legal retention and real RPO/RTO remain owner qualification gates.

Planned evidence: actual owned temp-directory streaming/ciphertext/digest/CAS/race,
symlink/path/partial-write/tamper/cap/missing-key/policy/quota/erasure/restore tests.
No user function, dependency script, provider, shared database, paid infrastructure
or Production environment will be accessed. At this initial design checkpoint no gateway source had been written; the
author implementation and verification checkpoint is recorded below.

## Author implementation checkpoint 2026-12-11T18:44:00Z

Lifecycle: pending registered before source → inprogress design/implementation and
actual failure correction → approval submitted (independent review pending).
No passed/done or public storage qualification is recorded.

Actual source files: contracts.go, keys.go, filesystem.go, envelope.go, store.go,
backup.go, cleanup.go and gateway_test.go. Store implements the existing
buildplane.Gateway interface directly. Actual AESVault/EdSigner require dedicated
injected keys plus current key policy; Attestor signatures are verified under
separately pinned policy keys and bind measured root descriptors, operation,
canonical object, evidence, finite storage limits and expiry at most60seconds.
Nil/typed-nil gates and unsupported hosts deny. There is no environment loader,
JWT-derived key, global development bypass, network listener or public route.

The private content key includes tenant/environment/kind/digest/object UUID. Its
flat physical filename is derived from tenant/environment/object UUID; immutable
CAS and authenticated expected content reject changed content at the same ID.
A new UUID with the same digest gets an independent key. Delayed old-ID deletion
cannot unlink the new incarnation. Project erasure journal entries cover every
environment snapshot for the physical project UUID, including stale relabel backups.

Put/Stat/Open recheck full digest and fsync object plus directory before receipt;
new writes publish only after complete encrypted upload/digest validation. Open
first verifies all records/full digest into a discard hash, then streams a second
bounded decrypt pass. Consumers must still verify the complete expected signed
digest before unpacking/execution; a partial stream never qualifies an artifact.
Reader checks current native policy, key revocation and protected erasure journal
and closes its file/shared lock at original signed authorization expiry. Supplied
input/output streams and external adapters must honor context/transport deadlines;
arbitrary blocked io.Reader implementations cannot be forcibly interrupted by a
Go library without detached work. No detached reader goroutine is created here.

Quota hooks represent physical custody/orphan holds, not logical tenant charges.
Logical charging belongs to the coordinated accounting module's same-transaction
per-object ledger. Published files never cause automatic native counter release
on later failures. Quota hooks must be idempotent by immutable ID and bind current
native intent without reacquiring an already-held Core project lock on a second
connection. No live quota adapter is supplied; fixture counters count calls only.

Delete records a signed independently rooted erasure marker before physical unlink.
The protected journal is excluded from object backups. Restore verifies signed
manifest/ciphertext/full digest, consults current journal, skips revoked old IDs,
and persists an incomplete-restore fence until all checks and reconciliation finish.
That fence denies ordinary reads/writes across interruption/restart. This software
supports fresh data-root restore against the same protected current journal root.
Whole-host loss, verified journal replication/transfer to a new root identity,
independent backup durability, approved location/legal retention and real RPO/RTO
remain unqualified external prerequisites. Old journal verification keys must remain
available for every retained tombstone/backup; old wrap keys remain until all live
objects/backups are reconciled under approved custody. Go heap crypto internals
are not a secure-zeroization guarantee.

Cleanup removes only generated owned encrypted quarantine files older24hours under
exclusive lock. It reconciles known object proofs through the quota seam; unknown
keys/partial bytes report Unreconciled and never invent native reservation release.
Actual orphan scheduling, retention policy, ledger adapters and operator response
remain integration gates. Directory entry scans are bounded by signed object count
plus16 temporary/control entries; capacity also checks conservative encrypted size
and actual filesystem free blocks. Production throughput/P95, power-loss durability,
mount/same-UID isolation and hostile-storage qualification remain unverified.

Author validation: gateway/buildplane/application `go test -race -count=1` PASS58
combined test/subtest cases, zero skips/failures; targeted gateway go vet PASS.
Gateway has12 actual FS tests: streaming ciphertext/receipt/digest/CAS; missing
capability/caps/quota; tamper/cross-tenant AAD/symlink denial; current opened-reader
key revocation; encrypted backup/restore/current object and project erasure;
failed restore disabled; abandoned-reader lease expiry; orphan known/unknown proof;
old-delete/new-ID same-content isolation; nil gates/privacy mode change; actual
SIGKILL of this test's freshly spawned trusted Go helper during quarantine; and
cross-environment physical-project erasure. That helper runs only trusted test code
with owned temp paths and a minimal test-only environment; no other process or
user function is touched. Local policy/key/quota/backup fixtures explicitly simulate
qualification and cannot prove OP04/05/07/09 or public hostile-tenant storage readiness.

Next contracts: independent code/security review; actual native scoped authority
attestor and qualified host evidence; dedicated production-grade key custody and
protected journal durability; coordinated Core accounting adapter; durable backup
sink/operator reconciliation; and reuse of the existing private mTLS boundary
before any gateway transport is enabled. Root owns auth/main/transport integration.

## Security review corrections 2026-12-11T19:06:12Z

Independent review requested changes GW01–GW04; lifecycle returned to inprogress.
The following corrected software is resubmitted for approval, not self-approved.
Earlier format1 author evidence above is historical and is not accepted storage.

GW01: private storage format2 carries only opaque immutable-ID binding plus
metadata key ID, nonce and ciphertext outside encryption. The complete object
spec/digest, wrapped data key and nonce prefix are AEAD-encrypted under a
purpose-derived dedicated vault metadata key. Metadata is padded4KiB, data
records64KiB; physical quota/reserve/free-disk and restore/copy caps include worst
case padding/header/record overhead. The backup's signed payload is an encrypted
padded manifest under a random snapshot UUID; plaintext manifest exists only in
trusted gateway memory. Authorized Core ObjectReceipt remains its exact canonical
DTO. Journal/lock/temp/cursor filenames contain no payload-derived fingerprint;
erasure records bind immutable IDs, and incomplete restore hashes ciphertext.
Plaintext format1 is rejected rather than silently served or upgraded.

GW02: after stream consumption, Put reopens and verifies encrypted quarantine
under CURRENT metadata/wrap key policy before CAS publication. Current key policy
is checked again before and after receipt signing, together with fresh object
policy/journal checks. A key revoked at reader EOF never yields a new receipt.
A postpublication failure retains physical/orphan holds for reconciliation.

GW03: logical object/project journal revocation does not wait for an opened
reader's data lock. Signed marker fsync commits first; every subsequent Read
checks it. Physical object unlink waits separately and can remain pending/error;
that is not reported as completed erasure. No journal lock is held while waiting
for data custody. Project revocation is logical only; physical cleanup is separate.

GW04: journal signer responses must equal the exact requested canonical tombstone
bytes and verify under the expected purpose/key before any marker write/unlink.
A valid signature over another scope, an empty response or missing retained key
cannot substitute erasure authority. Metadata-key/journal-signer rotation fixtures
retain old verification/custody references; missing metadata keys fail closed.

Fresh author gateway race suite PASS20 cases, including four independent reviewer
regressions and16 author FS cases; gateway vet PASS. Combined gateway/buildplane/
application race PASS66 before the final test-only journal-signer rotation addition;
final scoped20 rerun includes that addition. New tests verify encrypted headers,
backup/control/journal metadata reveal no plaintext fingerprint, true/false have
same padded ciphertext size, padding is physically reserved, object revocation
commits while unlink is pending, empty signer denies, and key rotation preserves
current erasure reconciliation. Independent re-review remains required.

Published `.object` files orphaned after a Core transaction rollback are NOT
covered by temporary-file cleanup. Mandatory current Core reference/admission-hold/
live-lease oracle and guarded published reconciliation are the next implementation
slice; absence of that native oracle is a blocked integration, never no-reference
proof. OP04 orphan completeness is not claimed by the temporary SIGKILL fixture.

GW05 correction checkpoint 2026-12-11T19:17:29Z: restore now enforces fresh-root
or exact signed-ciphertext snapshot resume. A root without an incomplete fence may
contain only its custody lock; even pre-existing same-manifest data is denied.
A fenced resume permits only that snapshot's published object IDs plus generated
restore quarantine. Unexpected published/control state cannot become operational.
Precondition checks precede marker creation, preserving an existing working root
on rejected overlays; failed resume preserves its disabled fence. Actual tests
prove empty/same-manifest overlay denial, existing object readability, unexpected
resume rejection and successful exact-fence retry after one verified object was
published and the next source failed. Gateway race PASS24 cases (19 author plus5
reviewer), zero skips/failures; targeted vet PASS. Independent hash/re-review
confirmation is pending; existing implementation source is frozen before the
published-orphan reconciler is added as a separate candidate.

## Coordinated nonproduction maintenance

ENG-047 adds a one-shot gateway command for a separately authorized scheduler. The ordinary gateway RPC cannot invoke it. Use functions-gateway reconcile for Development or reconcile-staging for Staging, followed by the absolute private profile path and an independently supplied approved profile SHA-256. No ambient PG configuration is accepted. A local Unix socket on port 5432, exact database and current role, non-recovery state, a fresh controller profile and a Development project scope are required. Staging refers to isolated infrastructure running development-scope synthetic projects. Neither command permits production objects.

The canonical maintenanceProfile structure lives in cmd/functions-gateway/maintenance.go. It binds the data and journal directories, database identity, separate observer and inventory pins, exact maintenance permit and signed host policies for reconciliation and that object. The bounded local profile uses key identifiers vault, journal, policy and receipt. The process receives no publication signing key. Keep profile files and the approval digest under separate trusted control. Never accept them from a job, caller or data-plane credential. The private inventory inspector reads authenticated metadata under a dedicated inventory-object authorization. Signed inventory must attest explicit zero admissions and leases after fencing new work. Unknown ancestry, references and missing ledger evidence preserve the object.

The command rechecks the pinned profile during the transaction. Success requires an actual settlement including completion of any existing intent. Exit 75 reports a single young item retained by the scan. Other nonzero outcomes require inspection and fresh approval, never automatic refund. Retain the erasure journal and audit when retrying. The local test TestMaintenanceProcess checks refusal by default. Set SUPERSO_MAINTENANCE_AGING=1 only for the disposable ten-minute minimum-age exercise and allow at least fifteen minutes. A scheduler must request a fresh authorization for each distinct object and each retry. Activation, independent physical observation, key rotation and host operations remain separately controlled.

### ENG-047 supervised inventory slot

The nonproduction timer uses the same approval and settlement path as the manual command. See the [timer and credential procedure](../../../../../deploy/functions/systemd/README.md). The operator pins an exact canonical profile and an independently signed observation. The process checks stage, role, current database, lifetime and key separation before consuming the monotonic ticket. It inspects only the nominated identity within the bounded object and pending-intent lists. Absence is never proof of erasure. A live project lock, physical fence, native reference graph, signed journal and same-transaction charge settlement remain mandatory. The data service receives no maintenance command over RPC.

TestMaintenanceProcess uses another project's ciphertext and a real subprocess through the timer command. The normal run proves minimum-age refusal and replay suppression. The optional SUPERSO_MAINTENANCE_AGING=1 run waits through the grace period and checks the physical and SQL outcomes. TestCheckpoint covers concurrent exclusion, stale and equal timestamps, successful rotation and damaged state refusal.
