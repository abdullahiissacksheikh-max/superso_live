# Worker bootstrap and installation contract

A03 is a documentation contract awaiting independent review. It implements no daemon, launcher, loader, provider, service unit or host operation. Only this document and its task/evidence record are owned. No held assembly/W10/proof source or output was inspected, reproduced or wrapped; no installation, secret resolution, network/provider request, host inspection or guest/compiler execution occurred.

The [A03 actionability record](SOFTWARE_ACCEPTANCE_ACTIONABILITY.json) classifies the next work as DEPENDS_ON_UNFINISHED_SOFTWARE and requires a reviewed native factory, readiness and approved-host lifecycle evidence for the full gate. [Actionability](SOFTWARE_ACCEPTANCE_ACTIONABILITY.md) distinguishes missing software from genuine KVM/capacity/custody gates. Older runbook statements about a wholly pending composition are planning text, not this task's inspection of held current source. This contract neither declares that held code absent nor promotes it to reviewed integration.

## Roles and authority boundaries

| Role | Required responsibility | Explicit boundary |
|---|---|---|
| Bootstrap coordinator | Load one bounded declaration; bind candidate/stage/role/pool/host/assets/public trust; verify mandatory provider availability; keep disabled/draining until current qualification, measured limits and separate release authorization exist | Configuration validity, process start and an operator filename are not activation authority. No implicit migration or credential/environment fallback. |
| Fixed-pool daemon | Nonroot control loop for one enrolled worker identity and fixed build/readiness/execution pool; current native authentication/claim, bounded capacity, original scope, deadline/cancel/revoke checks, telemetry and exact owned-work containment | No guest-selected pool/identity; no tenant code/compiler in its host process; no Core database/provider/root-CA credentials. No persistent warm tenant process. |
| Privileged launcher | Small separately authorized helper for exact reviewed namespace/cgroup/device/jailer setup and teardown; validate authenticated local caller and immutable launch plan, identify exact owned guest/cgroup | Not a general command/shell/file/network service. Do not make the daemon root, remove hardening or grant blanket capabilities to compensate for missing delegation. |
| Config/public trust loader | Strict finite bounded syntax, immutable copied metadata, no unknown/duplicate keys/placeholders, role/purpose restrictions and approved numeric private bind declaration | Syntax-only loader does not read secret files, attest a host, verify unreviewed signed byte formats, stage images, start a listener or claim a healthy runtime. |
| Qualification providers | Current independently issued host/runtime/pool/trust/capacity/registry/dependency checks; exact purpose/key/candidate binding and expiry/revocation before every admission/effect | No default success, synthetic receipts, mutable capability JSON or cached forever approval. Private qualification signer stays outside worker custody. |
| Native control/gateway/broker/vault services | Actual reviewed original authority, durable SQL/ledger/idempotency/uncertainty, authenticated ciphertext, scoped tenant release and named service policy | Assembly and consumers remain separate reviewed dependencies. Worker/guest cannot bypass them with local state or a health flag. |

These boundaries follow [activation prerequisites](../../../docs/operations/functions-worker-activation.md#software-prerequisites-before-host-activation), [service-policy templates](../../../deploy/functions/systemd/README.md), and [configuration plans](../../../config/functions/README.md). In particular the capless/NoNewPrivileges worker plan cannot perform direct privileged jailer preparation. A launcher is unfinished software plus later privileged-host qualification, not a reason to weaken the worker unit.

## Declaration, immutable assets and key roots

Deployment stage is distinct from project environment. A deployment declaration may select Development or later Staging/Production installation targets only under their separate authorization; it cannot relabel a project or infer database isolation from a stage/Infisical name. Operational target attestation and any process that can migrate require separate approval. See [configuration boundaries](../../../config/functions/README.md).

A role declaration must identify schema/version, disabled default, candidate/release hash, fixed role/pool and host identity, declared OS/architecture, explicit slot budget, private control peer/server name, immutable asset inventory and purpose-scoped public trust/credential references. These are proposed loader semantics; no new public API or currently parsed configuration format is claimed. Unknown fields, duplicate aliases, unresolved @...@ placeholders, credential-bearing URLs, inline secrets, shell text/custom commands, ambiguous paths/binds and contradictory roles deny. Do not silently repair, normalize a bad reference into authority or choose another stage/host when a value fails.

Assets must be digest-addressed, versioned and read-only: matched Firecracker/jailer release, guest kernel/rootfs, agent, adapter, runtime/toolchain/dependency inventory, read-only application image, scratch seed when applicable and build policy/cache/profile provenance. BUILD-root and TARGET runtime images are separate identities. Actual authenticated build-root evidence cannot be invented from guest reports or from a target-image hash. No floating latest tags or in-place runtime/image retagging. Exact versions and upstream acquisition/verification are a later approved window; this contract supplies none. [Immutable asset requirements](../../../docs/operations/functions-worker-activation.md#immutable-asset-and-runtime-qualification-inputs) and [runtime upgrades](../../../SUPERSO_FUNCTIONS_RESEARCH/25_RUNTIME_ADAPTER_ENGINEERING.md#upgrade-semantics) are authoritative.

An OS asset verifier must open approved owned roots without symlink/writable replacement, bind the actual opened file/disk handles to expected digests and retain those handles through launch. Path-string validation or a hash checked before reopening is insufficient against replacement. The pure declaration decoder proposed below does NOT provide this verifier or touch host paths. Image distribution, publisher authenticity/provenance, local rehash, installer permissions and TOCTOU handling are separate software/host gates.

Public trust roots are immutable purpose/issuer/key-ID snapshots with explicit rotation/retention policy. Separate qualification signer, worker CA, worker leaf, replay cipher, assignment/boot-policy, offline build attestor, artifact manifest, scanner, gateway receipt/encryption, broker signer, operation MAC and vault wrapping/data/redaction purposes. Never reuse an engineering session/JWT/provider key as a root. Worker images carry only role-appropriate public verification trust; worker leaf private material uses protected role-scoped credential injection. No worker image holds qualification signer/root CA/private gateway/vault/broker/provider authority. Guests never receive lease/capability/worker/control/provider credentials; execution secrets require separately qualified scoped resolution, while build/readiness get no tenant secrets or service grants. [Enrollment and separation](../../../docs/operations/functions-worker-activation.md#private-enrollment-and-key-separation).

The existing planning receipt contract is dedicated Ed25519 over canonical Go Qualification bytes with domain superso.functions.host-qualification/1 plus one NUL byte. It is at most24h, binds exact host/kernel/architecture/pool/runtime/assets and OP01–OP09 evidence, and cannot outlive current revocation. File encoding of the current Go byte fields still needs a separately reviewed loader; this document invents no alternate receipt/signature/assignment format. Build/private-object receipts have their own domains/keys and shorter validity. A provider must use the actual compatible codec when that code is released for review. [Receipt-loader gap](../../../config/functions/README.md).

## Proposed native interfaces, not implemented APIs

The next software phases should expose small typed boundaries rather than one mutable map of trusted booleans. The names below are a proposed contract for root review; they do not assert matching methods already exist in held packages.

    DeclarationDecoder.Decode(io.Reader) (CheckedDeclaration, error)
    PublicTrustSnapshot.VerifyPurpose(ctx, Purpose, KeyID, PublicReceipt, DBNow) (TrustWindow, error)
    AssetVerifier.OpenPinned(ctx, AssetPin) (ReadOnlyAssetHandle, error)
    CredentialResolver.Resolve(ctx, Role, Purpose, ApprovedReference) (OpaqueCredentialHandle, error)
    QualificationGate.Check(ctx, CandidateIdentity, Role, Pool, Host, AssetIDs) (QualificationWindow, error)
    DependencyGate.Check(ctx, CandidateIdentity, Role) (DependencyWindow, error)
    NativeFactory.Construct(ctx, CheckedActivation, RoleHandles, MandatoryProviders) (NativeService, error)
    PrivilegedLauncher.PrepareAndLaunch(ctx, AuthorizedLaunchPlan) (OwnedGuestHandle, error)
    PrivilegedLauncher.StopExact(ctx, OwnedGuestHandle, StopReason) (PhysicalStopEvidence, error)

CheckedDeclaration means bounded syntactic/semantic metadata only, not qualified activation. CheckedActivation must be constructed only after all current native gates and separate operational authorization, with immutable copied data; callers cannot create one from a JSON bool or arbitrary struct. PublicReceipt/AuthorizedLaunchPlan are opaque contracts here: no new private endpoint, signed-proof transport or held assignment field reconstruction. A future NativeFactory must use the actual separately reviewed composition/providers, not a new parallel engine/authenticator.

Credential handles must not stringify/marshal/log private values or expose them through a declaration dump. Resolve only separately authorized references after role/target selection; no bulk secret inventory, environment dump, .env fallback, engineering-owner session or interactive clipboard recovery. Nonsecret check-only operation must not resolve references at all. Retain public key IDs/digests and sanitized failure codes in evidence, never credential payloads. Exact role file descriptor/credential injection support and cleanup require later OS/installer tests.

Every mandatory interface is nil/typed-nil/error/expired/unknown deny. There is no pretend-success Stop/Meter/LogFlush, scanner, receipt or readiness provider. Current native factory/readiness, actual trusted metering, stop, final-log drain, object/vault/broker availability and durable reconciliation are software dependencies, not optional logging. A host can be present and still unusable because any of these are missing. Independent provider qualification is distinct from construction. [Prerequisite matrix](../../../docs/operations/functions-worker-activation.md#software-prerequisites-before-host-activation).

Before launch and each new authority-bearing effect, recheck current candidate/host/runtime/pool/trust/online worker registry, revocation/cancel/epoch, native original lease/deadline, asset handles, available capacity and dependencies through the actual native interfaces. Clamp authorization to the earliest real deadline/receipt expiry; never extend work to accommodate telemetry. Failure atomically closes new admissions/effects and invokes exact owned containment where actual stop authority is available. Preserve uncertainty and physical history if proof is missing; do not publish success or mark erasure merely because a timeout elapsed.

## Launcher and daemon lifecycle

The daemon operates with a fixed pool role and bounded concurrent slots. A received job cannot change its host identity, credentials, root directories, binary path, arguments, UID/GID, mounts, device policy or service role. The launcher accepts only a platform-authorized fixed plan over a later reviewed local authenticated OS boundary. It must reject arbitrary commands, host paths/PIDs, tenant archives, caller-selected credentials or root network rules. Its privileged scope is exact cgroup/namespace/device/jailer preparation; code/dependencies execute only inside the later qualified guest, never via ordinary host subprocess. The local launcher protocol/peer credentials/authorization format must be specified and independently reviewed before any implementation/install; this document adds no endpoint.

Guest preparation yields fresh owned guest/disk/tmp/cgroup identity. Execution runs once with bounded framed transport and guest-local broker handle, then revokes service authority, completes actual meter/final-log/stop evidence, destroys exact guest resources and wipes temporary storage. No warm cross-tenant reuse. Meter/CPU/memory/duration/stop observations originate outside the guest; guest exit, stdout, an EOF or a successful service process are not trusted success/physical closure. Unknown effects remain uncertain and must not be resent blindly. The frame/channel/isolation boundaries are [adapter lifecycle25](../../../SUPERSO_FUNCTIONS_RESEARCH/25_RUNTIME_ADAPTER_ENGINEERING.md#host-enforced-protocol-and-sandbox-lifecycle), not permission to run a handler/compiler here.

Startup state progression must be explicit:

1. **Declared-disabled:** parse metadata only; no resolver, listener, lease, migration or launcher call.
2. **Provisioned-disabled:** separately authorized verified binaries/assets, service identities, protected credential files/public roots and target installed; still no claims/effects.
3. **Qualified-draining:** current approved-host OP evidence, trust/registry, limits and native dependencies pass; enroll fingerprint/pool through the reviewed privileged path, remaining draining by default.
4. **Serving:** separately approved activation for the exact artifact/config/qualification/target opens only the selected role/pool. Process Type=exec or a file named approved.json never does this.
5. **Draining/contained:** stop new work/effects first; prove exact owned teardown and final accounting/uncertainty/log closure. Revocation/outage cannot be overridden by restart or auto-reenable.

Restart must not adopt an unknown running guest, revive an expired/revoked identity, or reconstruct authority from a PID/file. Reconcile exact owned physical records/reservations with native authority before resuming. On DB/control outage, close claims/effects and enforce absolute deadlines; on custody/artifact outage deny work needing verified bytes. Preserve the old valid deployment on failed build/readiness, and apply current trust/grants/secrets on rollback. [Acceptance, recovery and rollback](../../../docs/operations/functions-worker-activation.md#acceptance-monitoring-and-recovery).

## Installation and operational acceptance

An installer is unfinished software, not an instruction in this document. Later lifecycle requirements are: bind an authorized isolated target/candidate; verify compatible immutable binaries/assets/provenance; render role-specific protected configuration and disabled units with no placeholders; verify target OS unit/delegation support; provision only authorized credential references; enroll dedicated TLS identity in draining state; run measured qualification under its own approval; retain sanitized results; obtain independent review and owner activation. No automatic API startup/migrations, public listener, broad capability grant, environment-secret fallback or host-process/Docker fallback.

Private listener binds only an approved numeric loopback/private address, separate from public Core; TLS1.3 validates client chain/SAN/EKU/expiry with online registry/pool checks and no insecure skip. Workers have their leaf/private role credential only, not Core SQL access. Actual listener/enrollment/rotation behavior must be qualified over existing connections and recovery; this contract does not choose a new public route or alter SDK URLs. [Private enrollment](../../../docs/operations/functions-worker-activation.md#private-enrollment-and-key-separation).

Readiness must expose truthful structured role/pool/candidate/qualification/dependency/drain/capacity status to a later operator interface; no new /health endpoint, systemd notification/watchdog or CLI exit-code meaning is invented. A declaration check can report metadata-valid/activation-pending only. Continuous serving checks must close authority on stale key/receipt, host/runtime mismatch, insufficient reserves, dependency loss, revocation or drain state. Logs/metrics use bounded metadata and sanitized codes, not source/input/output/secrets/full assignments/high-cardinality private labels.

Operational gates remain [OP01–OP10](../../../SUPERSO_FUNCTIONS_RESEARCH/26_INFRASTRUCTURE_OPERATIONS_QUALIFICATION.md): real isolation and deny corpus, measured mixed-tenant capacity, stale/partition/replay/effect fencing, durable object/key/restore/revocation rehearsal, egress/incident containment, lifecycle cleanup and final platform scope. Configured minima or arithmetic do not establish capacity/SLO; restore durations remain provisional until owner-approved measured rehearsals. Never infer qualification from unit tests or copied synthetic receipts.

## Missing software versus host dependencies

| Dependency | Software still required / held distinction | Separate host/operations evidence |
|---|---|---|
| Commands/bootstrap | Complete fixed-role daemon/control/gateway/broker/validator processes, config loader and installer/render lifecycle are unfinished per A03/planning | Approved target/window, OS service support, target isolation and explicit activation |
| Native provider wiring | Reviewed real factory/readiness/success dispatch and mandatory policy/key/scanner/meter/stop/final-drain providers; held current source/verification is not reexamined here | Actual provider custody/availability and measured failure behavior |
| Launcher | Narrow typed authorization, owned-resource bookkeeping, safe setup/stop/teardown protocol and implementation | Privileged delegation, namespace/cgroup/device/KVM behavior and actual isolation corpus |
| Images/toolchains | Compatible loader/asset verifier/issuer/distribution tooling and genuine BUILD-root measurement integration | Publisher authenticity, immutable media, approved root/kernel/jailer/toolchain and real boot/transport/isolation |
| Identity/keys | Dedicated purpose loader/rotation/online revocation/enrollment/diagnostics; missing codec cannot be replaced with a handwritten receipt | Authorized trust custody, protected credential injection, TLS/CA/operator and recovery practices |
| Capacity/maintenance | Slot/fairness/drain/reconcile/cleanup/health/alert control code, not generic healthy booleans | Measured OP02 capacity, disk/IO pressure, actual backup/restore and alarm delivery |

No row is labeled hardware-only. Conversely a pure parser cannot qualify KVM, image authenticity, privileged containment, a receipt issuer or native readiness. Existing code presence and earlier scoped evidence remain distinct from complete installation/host acceptance.

## Next safe standalone code slice after contract review

Propose **only** a new standard-library metadata package, without importing held composition, supervisor, W10/assignment or native service/factory code:

- NEW backend/internal/modules/functions/workerconfig/types.go
- NEW backend/internal/modules/functions/workerconfig/decode.go
- NEW backend/internal/modules/functions/workerconfig/validate.go
- NEW backend/internal/modules/functions/workerconfig/decode_test.go
- NEW backend/internal/modules/functions/workerconfig/README.md
- NEW backend/internal/modules/functions/workerconfig/IMPLEMENTATION_EVIDENCE.json

The root must first approve its exact schema/limits and register a new pending implementation task. Initial scope: bounded strict UTF8/finite JSON declaration decode with unknown/duplicate key refusal; proposed64KiB input cap and explicitly reviewed entry-count/string limits; fixed role/pool and stage-versus-project-environment separation; no unknown role, placeholders, inline credential material, arbitrary command/URL or enabled-by-default mode; nonsecret immutable copied pin/public-purpose/opaque-reference metadata and sanitized diagnostics. Only metadata-disabled/checkable state is representable; no serving flag/activation token factory or operational-ready claim. Exact declaration compatibility with the disabled planning examples is reviewed, not guessed. Test malicious/trailing/duplicate/invalid Unicode/oversized input, role confusion, missing pins, aliases/placeholders, reference redaction, copy/alias safety and disabled defaults using in-memory synthetic data.

No filesystem open, symlink traversal, environment read, credential resolution, network/TLS/SQL, process exec, Linux/KVM/syscall, image measurement, cryptographic receipt reimplementation or actual runtime entrypoint belongs to that first slice. No CLI/systemd/template rendering/installation yet. This can advance missing software independently of held verification; it must not become an alternate route to run the held factory or tests. Later root-reviewed tasks separately release compatible receipt/credential/file loaders, actual service composition, privileged launcher and daemon/installer, each with exact disjoint ownership and qualification boundaries.

## Review and evidence disposition

This contract used only A03/actionability and permitted operations/planning references linked above, plus the handover security/upgrade/lifecycle requirements. Those references establish planning obligations, not implementation or live proof. No held source/output was opened. No tests were executed. Independent reviewer must assess authority separation, disabled state transitions, immutable asset/purpose roots, daemon/launcher distinction, truthful software/host gaps and attainability of the proposed pure decoder slice. Status is approval for contract review only; A03/IMP04/IMP15/full platform, runtime/provider/host qualification, release and deployment remain open.
