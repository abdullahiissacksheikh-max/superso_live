# Functions candidate qualification

This is a gated nonproduction procedure. The physical target is Linux amd64 with KVM API 12 and cgroup v2. The Ubuntu Firecracker infrastructure evidence covers a separate boot workload. It supplies no Superso worker, guest, timing, service or recovery acceptance. No part of this procedure authorizes a deployment, shared migration, external provider request or production operation.

## Integrated startup and authority boundaries

ENG-047 supersedes the earlier separate-branch handoff to implement Core registration. The supervised path is linked in backend/cmd/api/main.go and functions_runtime.go. FUNCTIONS_NATIVE_RUNTIME_ENABLED requires explicit enablement of FUNCTIONS_CONTROL_PLANE_ENABLED, infrastructure workers, FUNCTIONS_NATIVE_PROFILE_FILE and its independently approved FUNCTIONS_NATIVE_PROFILE_SHA256. Keep activation off outside authorized qualification. The authenticated owner and application surfaces share one native assembly and the existing project access controls. Startup rejects an incomplete profile. Do not register a parallel control process or fall back to a different authority.

The API owns private mTLS worker control, broker access to canonical services, optional private signed HTTP ingress and bounded recovery sweeps. Never proxy the internal listener or grant a worker any SQL or provider credential. TestNativeProfileStartsAndDrains and TestAuthorityServiceControlLifecycle cover local wiring. Their evidence excludes live guests and operator qualification. Independently provision actual role-separated peer and job approval, policy decisions, keys, scanner, sealer, EOF and recovery authorization before admission. No synthetic test signer or receipt may be transferred to a running cohort.

Development and Staging must have independent, approved target records, keys, pool IDs, certificates, service accounts, gateway roots and database handles. Deployment stage is separate from project environment. Use only an isolated development project environment in each acceptance stage. Production is held. No production authority is accepted by these worker and gateway activation formats. Do not weaken validation to enable it.

## Binary and image preparation

From the exact candidate root with a trusted Go 1.25.0 toolchain, complete local module cache and two fresh absolute output paths, run

    deploy/functions/build-linux.sh "$FIRST"
    deploy/functions/build-linux.sh "$SECOND"
    cmp "$FIRST/SHA256SUMS" "$SECOND/SHA256SUMS"
    (cd "$FIRST" && sha256sum -c SHA256SUMS)

On the separately approved Linux target run the following read-only checks. Compare the environment to approved host receipts. Exit 3 means unavailable or incompatible with the Linux amd64 guest bundle. Exit 0 only indicates basic capabilities. Run `python3 -I deploy/functions/test_qualify_host.py` for the synthetic architecture and KVM response matrix.

    deploy/functions/qualify-host.sh
    (cd "$BIN" && sha256sum -c SHA256SUMS)
    systemd-analyze verify "$NEW_REVIEW_DIR"/*.service

Follow [unit review](systemd/README.md). Before verification, independently provision the binaries referenced by the templates and verify the inventory against the trusted release record. Use three isolated pool instances for build, readiness and execution. Reconcile the approved image, kernel, Firecracker, Jailer and adapter digests with each immutable role. Bind the qualified guest root to /superso/init from guest/init.sh, /superso/guest-agent, /superso/guest-unpack, /superso/builder for build, /superso/adapter, /superso/boot-authority.pub and signed /superso/boot-profile.json. Use [the guest installation contract](guest/README.md) for the selected entry.sh and module paths. Set broker_pipes=true for Dart execution only and omit it in every other profile. Include the matching runtime and offline toolchain for that profile. Never run guest init or tenant handlers on the host. Check /app read-only after unpack, build scratch isolation, guest UID 10000, tmpfs limits, egress denial, per-VM cgroups and unique vsock paths. Keep every guest single-use.

Use role-owned 0700 directories, private 0400 or 0600 files, no links, independent trust provisioning and read-only credential mounts. Enforce the exact payload structs in workerconfig/pool.go and gatewayrpc/activation.go. Sign the canonical payload with the corresponding domain prefix and NUL separator, using independent Ed25519 authorities. Both activation lifetimes are at most 24 hours. OP01–09 receipts and the actual deployment approval are separate gates.

* Worker directory /etc/superso-functions/STAGE/workers/UID contains activation.pub, activation.json, worker-cert.pem, worker-key.pem and control-ca.pem. Use superso.functions.pool-activation/1. Bind the DER leaf, CA bytes, exact worker, launcher, role IDs, stage, pool, control endpoint, assets, qualification and independent assignment and artifact keys.
* Launcher directory /etc/superso-functions/launchers/UID is separately root-owned with activation.pub and activation.json. The measured profile also requires the separate root-only observation.seed described below. Verify SO_PEERCRED and current SQL lease confirmation before any VM. Verify the second launch-consumption fence and cleanup before releasing capacity.
* Gateway directory /etc/superso-functions/STAGE/gateway contains activation.pub, activation.json, gateway-cert.pem, gateway-key.pem, control-ca.pem, vault.key, receipt.seed and journal.seed. Use superso.functions.gateway-activation/1. The three symmetric or seed files and raw public activation key are each 32 bytes. Keep dedicated AES-GCM and Ed25519 custody. Do not use the general Storage backend. Qualify retention, revocation, restore and key rotation independently.

## Measured launcher profile

Use a new deployment UUID in each stage. Include Observation in the signed pool activation with ReaderGID, Deployment and Key. Use a unique Ed25519 public key per worker certificate. Mount its 32-byte observation.seed in the matching root-only launcher credential directory with mode 0400. Never place the seed in worker configuration, an environment variable or test evidence. Verify launcher and authority binary identities and the exact activation before granting access.

Provision /var/lib/superso-functions/observations/DEPLOYMENT_UUID as root-owned mode 02750 with a dedicated reader group and trusted nonsymlink ancestors. Give only the nonroot physical authority supplementary membership in that group, distinct from its primary socket group and all worker, API, guest and policy groups. Render OBSERVATION_ROOT as this exact absolute path. The launcher sandbox grants only that observation subtree additional write access. The optional systemd path prefix supports older disabled profiles. A measured launcher requires the real directory. The physical authority reads through the same path under ProtectSystem=strict. Pin ReaderGID in both profiles. In the physical authority profile set Launchers to a map from each lower-case worker certificate SHA-256 to its Pool, Runtime and Key. Keep the independent control-observer Directory and signing keys separate. A missing launcher pin cannot fall back to an ordinary meter file in this mode.

The API seals the token-free physical digest and allocation deadline into the launch ticket. After cgroup reclamation, process reaping and application cleanup the launcher publishes a signed, no-replace launcher-stop record. A worker disconnect follows the same cleanup path. The authority checks the exact physical challenge, stage, deployment, certificate, runtime, pool, attempt and job before signing meter or stopped. A stop alone does not establish recovery approval, guest success, image qualification or log EOF. Recovery requires a fresh independent recover decision and actual lease expiry. Records expire after at most 300 seconds or at activation expiry. Missing, expired or inconsistent evidence keeps settlement blocked. Escalate to independent physical reconciliation instead of reissuing old evidence.

For independently measured EOF set LauncherEOF on the pinned native profile with compatible launcher and physical authority binaries. The launcher mediates the build or execution control descriptor, verifies the original assignment bytes, nonce, sequence, result and actual guest EOF, and holds back the worker-facing EOF during capture. The signed record distinguishes a witnessed empty list from missing proof. For unconfigured and variable-only output the launcher attests only ordered filtered digests and lengths. When there are variables and no secret bindings, Core includes the nonsecret variables inside the private sealed launch packet. The launcher checks the signed settings digest with an empty secret-version map, then repeats the same ordered filtering across both streams. Variable values never enter the observation. Nonempty streams with secret bindings or legacy missing variable witnesses require a separate signed drained-eof summary after independent redaction. Never forward W11 secret material to the launcher to fill that gap. TestSealCoversLaunchAndGuest and TestObservedControlRelay cover witness substitution, variable removal across frame boundaries and fallback with secret references. Update the launcher and worker before switching the private issuer to packets with log_variables. Older binaries may reject an unknown field or seal. Raw content, credential values and guest results are excluded. No incomplete or mismatched summary can mark logs complete. Missing mandatory evidence holds settlement. Readiness has its own policy. Upgrade the verifier before the launcher and drain outstanding leases before changing the signed profile.

TestObservedControlRelay uses local socketpairs and synthetic guest frames. TestIndependentLauncherMeterAndRecovery exercises the physical challenge and isolated SQL log index. TestSupervisedTerminalAndRestart runs the authority executable with ephemeral keys and a disposable PostgreSQL worker claim, verifies rollback on missing evidence and changed counters, restarts the authority and checks replay or expired-worker recovery with late completion denial. These tests cover the private runtime contract. Neither SDK nor any public skill changed. Actual VMM and live observer acceptance remain separate.

Monitor observation capacity and unresolved leases. Outside the runtime, preserve signed originals and inventories under approved restricted retention before rotating expired files. Never rotate an outstanding attempt or overwrite a record. Drain before rotating deployment, key or certificate pins and preserve the original verification keys for review.

Run `node deploy/functions/acceptance-roundtrip.mjs` from the checkout with the local Go toolchain and module cache available. It uses a fresh ephemeral key and synthetic counters, verifies a Go-published record through the Node harness and rejects a reordered envelope payload. This checks the private evidence format only. The JavaScript SDK, Flutter SDK and both portable skills have no public contract change.

## Authorized acceptance

Use the same candidate throughout. Record the approved inventory digest outside the binary directory. Prepare on the authorized Linux operator host, with BIN and CASE set to absolute paths, CASE absent, and RUNTIME the exact qualified JavaScript runtime key.

    deploy/functions/acceptance.sh prepare "$BIN" "$APPROVED_INVENTORY_SHA256" "$RUNTIME" "$CASE"
    (cd "$CASE" && sha256sum -c SHA256SUMS)

Obtain independent approval of the fixture source SHA256 by reproducing the package from the reviewed fixture executable and same runtime key. Use a fresh input for each run. In an authorized operator harness with the dashboard service exports and SDK already bound to the isolated target, use the following module calls. The helper cannot infer the actual target from a caller's stage label. Verify the nonproduction origin, database stage marker, development project identity and account scopes independently **before** passing any client or making a mutation. Use the dashboard harness with secure-context Web Crypto and an explicit approved VITE_API_URL. Never rely on a production or development fallback. Keep the owner session separate from the scoped trusted-server SDK. Do not load that SDK key in a browser. Do not embed credentials or persist client objects. Bind archive to a File for source.zip, challenge to the sole value in input.json and serverKeyID to an approved identifier only. Preserve returned metadata without raw session data.

```js
import {deployFixture} from './deploy/functions/acceptance.mjs'
const deploymentReceipt = await deployFixture({
  functionsService, functionsWorkspaceService, stage, project, runtime, name,
  archive, sourceSHA256: approvedSourceSHA256,
  configuration: {
    environment_variables: {}, secrets: [], grants: [],
    limits: {memory_mib:256, cpu_millis:500, deadline_seconds:30, tmp_mib:32},
    retry_policy: {mode:'none',max_attempts:1,side_effects:'none'},
    invocation_policy: {mode:'server',allowed_key_ids:[serverKeyID],max_per_minute:10}
  }
})
```

End the dashboard harness. Transfer only nonsecret IDs. Use a separate authorized server harness with global Web Crypto and AbortSignal.timeout support, such as the tested Node 24 runtime.

```js
import {qualify} from './deploy/functions/acceptance.mjs'
const {fn, deployment} = deploymentReceipt
const receipt = await qualify({client,stage,project,fn,deployment,challenge})
```

The owner path uses /api/v1/projects/{project}/functions. It requires a generation-zero draft, multipart source with manifest and digest, validation, successful build and version, pinned configuration, readiness, generation-checked activation and an enabled readback. The application path under /v1/functions invokes asynchronously twice with one idempotency key, pins the execution scope and checks a terminal result. After any error reconcile scoped state before retrying. Never continue against a different project, runtime or generation.

Save only receipt.output as output.json in the case directory. Verify against IDs independently obtained from owner and execution records.

    deploy/functions/acceptance.sh check "$BIN" "$APPROVED_INVENTORY_SHA256" "$CASE/input.json" "$PROJECT" "$FUNCTION" "$DEPLOYMENT" "$EXECUTION" "$CASE/output.json"

Immediately correlate the unchanged, parsed launcher envelope with the dashboard deployment and SDK receipt in an isolated operator process. Use independent inventory values for the authority deployment UUID, expected runtime, worker certificate digest, raw launcher public key in base64 and runtime image digest. Obtain job, lease, generation, attempt and the token-free physical binding digest from the independently verified control record. Never derive expected fields from the observation being verified. Preserve the Go JSON field order. Verify the returned VM ID against the qualified host inventory and the source ID against the validated upload. Complete verification before the signed expiry. The check targets the fixed 256 MiB, 500 millicore, 30 second fixture.

```js
import {verifyMeasuredExecution} from './deploy/functions/acceptance.mjs'
const measured = await verifyMeasuredExecution({
  deployment: deploymentReceipt, receipt, observation,
  expected: {stage, runtime, authorityDeployment, certificateSHA256, launcherPublicKey,
    imageSHA256, physicalSHA256, job, lease, generation, attempt}
})
```

A matching digest proves a computation for a challenge. It cannot identify the executor. Require separate signed, clock-correlated host evidence for build, readiness and execution covering project, source, version, deployment, artifact digest, execution, attempt, lease generation, worker, VM ID, image, resource limits, measurements, log drain, terminal outcome, accounting, stop and reclamation. Verify actual ciphertext, immutable signatures and no leftover guest, descriptors, workspace or running reservation before marking a pass.

Repeat with JS sync and Flutter sync/async using the frozen packages. Use fresh challenges and an approved separate broker configuration for service tests. For AI use an isolated project Gateway with an explicitly authorized non-billable provider fixture, the ai.chat grant and ai/chat resource. Add ai=true and one fresh UUID operation_id to the invocation input. Compare the two calls in the handler to exactly one provider record and one accounted operation. Validate reply separately and export only ids and digest for the offline check. Repeat with denied, expired and cross-project grants and confirm no downstream effect. Exercise the approved Database, Realtime and Storage metadata actions separately against scoped fixtures.

Run cancellation before claim and during execution, deadline exhaustion, permitted retry, worker interruption, fenced restart, duplicate completion and deployment rollback. Verify one durable outcome per identity, no stale writes and no retry before verified stop. Verify split-literal filtering, ordered chunks, independent drain and authorized log reads. When physical evidence is missing, keep the reservation blocked and reconcile through the approved operator process. Do not force a terminal SQL state.

## Trigger and release gates

The ordinary registry stops at 010. The isolated candidate supports schedule admission with 011, private signed HTTP with 012 and metadata-only database.document.created with 013. The latter requires the Database graph and a qualified producer. Keep TriggerInput, HTTPInput, HTTPTransport, DocumentEvents and DocumentInput disabled unless separately authorized for the exact graph. Check the candidate SQL bytes against TriggerDigest, HTTPDigest and DocumentDigest in the Functions migrations package. Verify ordered upgrade, collision rollback, replay and inactive catalog protection in TestHeldGraphAtomicUpgradeAndReplay. TestDisposableTriggerProfile exercises the combined private startup with a disposable catalog. No shared or production registration follows from these tests. Do not edit historical SQL or treat unrelated service events as qualified.

Repeat all authorized checks in Staging on unchanged candidate bytes. Record the operator decision, stop the isolated cohort, verify teardown and revoke short-lived qualifications. Production, publication, DNS, shared migration and VDS activity require separate approval.

### Separate operator tooling

The reproducibility build includes the authority, gateway, worker, launcher, three guest commands and operator-only functions-fixture. Compare both eight-entry inventories before preparing a source archive. The fixture must stay outside the installable release package. Never use the build script's unversioned reproducibility outputs as release provenance. Use the operator fixture only to prepare and check a one-time synthetic challenge. Require the installed authority binary to match the reviewed release manifest.

## Independent execution policy authoring

The optional `ExecutionPolicy` field belongs to the pinned physical functions-authority profile. It requires the measured launcher pins described above. Omission preserves exact per-request observer receipts. Enabling it requires explicit independent deployment approvals for execution job qualification and for recovery. It cannot authorize source scanning, artifact signing, readiness, a broker operation, key use, storage or deployment. Those decisions retain their own authorities. Build and readiness jobs retain exact per-request proofs.

Use the reviewed functions-authority binary from the installable inventory. On a trusted, isolated operator system prepare canonical Go JSON matching `PolicyInput` in backend/cmd/functions-authority/prepare.go. Use independent control records from the intended nonproduction stage, never a guest or worker report. Keep approval inputs private even though they contain no bearer credentials. Never feed in a whole profile or lease.

- Set Stage and Deployment to the pinned stage and deployment UUID. Pin contains the execution pool, qualified runtime key and raw launcher public key encoded as base64.
- Subject contains Peer and Job as defined by supervisorproof.QualifiedJob. Reconcile the exact registered worker ID, certificate fingerprint, capabilities, project, development environment, function, actor and subject, deployment, configuration, version, source, artifact, build, runtime details and policy epoch. Retain every field in Go encoding order. For a pre-admission template set Job.ID and Job.ResourceID to zero UUIDs, Job.ExecutionID to null and Job.DeadlineAt to the zero Go time. Alternatively use a complete, independently checked, token-free QualifiedJob. Both produce the same scope. Never reuse one project's or actor's policy for another.
- Set Issued and Expires to UTC Unix seconds with at most 300 seconds of validity. Approval must cover the actual job deadline. The issuer checks a maximum remaining deadline of 60 seconds. Renew before the deadline window closes. Use distinct unpublished staging and development keys, certificates, directories and socket ACLs.

For each purpose independently review the exact input. In an empty private review directory create the unsigned messages using the approved binary path in BIN.

    umask 077
    "$BIN/functions-authority" prepare peer < policy-input.json > peer.msg
    "$BIN/functions-authority" prepare execution-job < policy-input.json > execution-job.msg
    "$BIN/functions-authority" prepare execution-recover < policy-input.json > execution-recover.msg

Only approve peer after verifying actual host and runtime qualification. Peer is scoped to the exact worker and runtime. The two execution decisions separately bind the stage, deployment, launcher pin, peer and normalized job. Neither grants the other. The independent observer must verify the resulting subject digest, purpose, times and deployment against approved records and sign the exact binary message, including its domain prefix, via its approved Ed25519 custody. Do not generate a local substitute. No runtime supplies that private key. For each purpose package the resulting detached signature and independently pinned raw observer public key with the exact message. For example, set PURPOSE to one of the three strings above and use the corresponding .sig file and observer.pub in the private directory.

    python3 -I - "$PURPOSE" <<'PY' > checked-input.json
    import base64, json, pathlib, sys
    purpose = sys.argv[1]
    if purpose not in ('peer', 'execution-job', 'execution-recover'):
        raise SystemExit(1)
    def encoded(name):
        return base64.b64encode(pathlib.Path(name).read_bytes()).decode('ascii')
    print(json.dumps(dict(Message=encoded(purpose+'.msg'), Signature=encoded(purpose+'.sig'),
                          Observer=encoded('observer.pub')), separators=(',', ':')))
    PY
    "$BIN/functions-authority" assemble < checked-input.json > reviewed.json

Assembly verifies signature, canonical form, purpose and freshness. The daemon independently rechecks the pinned observer, exact scope and deployment. Provision the reviewed envelope using the approved credential manager with the filename formed from the exact Purpose, a hyphen, Binding and .json. Use the authority's protected observer Directory with regular files readable by its role and no group or world write. Never edit a live decision in place. Atomically rotate or withdraw it to revoke further use. Keep the launcher output directory separate.

After separate host and stage approval, verify the physical profile under the actual authority identity with its supplementary reader group. PROFILE is the absolute protected profile path. PIN is the approved digest provisioned independently of that file.

    "$BIN/functions-authority" check "$PROFILE" "$PIN"

The approved authority service uses `functions-authority run` with those same arguments. Start the authorized physical and policy roles before the supervised API, wait for the private readiness notification and verify the exact worker, launcher and gateway activations. Use the fixed SDK challenge procedure above. Confirm job qualification rejects changed identities and a withdrawn peer. Test recovery only after a measured stop and lease expiry plus the SQL grace period. Receipt expiry and missing evidence must block release of resources. Validate that the terminal state is uncertain, a late report is rejected and usage is charged once. A revoked worker cannot claim again. Loss of an active worker does not prevent verified recovery when both independent intent and fresh physical evidence exist.

Local reproduction uses TestExactExecutionCohortRequiresIndependentEvidence and TestSupervisedTerminalAndRestart/author-policy. These tests bind ephemeral evidence and actual disposable SQL job metadata. They make no statement about operator signatures or live infrastructure. The private operator commands do not change the JavaScript or Flutter SDKs or portable skill contracts.

### Independent readiness admission and measured completion

The optional readiness issuer is for development projects on independently qualified development or isolated staging hosts. The stage-specific policy authority can now answer the random deployment and job identifiers generated inside the transaction. A prewritten profile for another deployment will fail validation.

1. Independently verify the signed application manifest, source and artifact custody, runtime image and adapter, configuration snapshot including live secret and grant policy, policy epoch and expected generation. Preserve the actual verification evidence and its SHA-256. An unsigned digest or a successful import cannot establish any of these facts.
2. In the privately pinned policy authority configuration use the optional `Readiness` object with `KeyID`, dedicated `Seed` delivered by the approved credential service, `MaxProjectPending`, `MaxGlobalPending` and `EvidenceSHA256`. Keep the profile key separate from the challenge issuer, observer and all worker keys. Pin its public key under the matching native `ReadinessKeys` identifier and pin `ReadinessDigest` from `deployments.AdmissionPolicySHA256` for those limits. Never put the private configuration in the review input or receipts.
3. Prepare canonical compact JSON in Go field order for `Scope`, `Issued`, `Expires`. Times are Unix seconds with a lifetime of at most 300 seconds covering the request deadline. Use the public `ReadinessScope` in `backend/cmd/functions-authority/readiness.go`. Set Stage, supervisor Deployment UUID, KeyID, Public (base64), MaxProjectPending, MaxGlobalPending, EvidenceSHA256 and the exact locked Candidate in that order. Only the candidate's deployment_id and job_id use zero UUIDs and deadline_at uses the Go zero time. Keep the remaining fields identical to `deployments.Candidate`, including resources, generation, epoch and every identity and hash. Scope is immutable after signing.
4. Run `functions-authority prepare readiness-admit` and `functions-authority prepare readiness-finish` separately with that input on stdin. Review each scope independently, sign each binary message under approved observer custody and use the detached `assemble` procedure above. Install each envelope under its own purpose and binding in the policy directory. With the issuer configured, missing admission evidence denies admission. The Core transaction rechecks the signed profile, locks, native policy, quotas and deadline before insertion.
5. Enable `LauncherReadiness` only in an independently pinned native profile with measured readiness launcher pins. The launcher owns the guest descriptor and observes the exact assignment, a log-free successful import response and real terminal EOF. It signs the acknowledgement only after teardown. An error response, trailing bytes, cancellation, wrong image, wrong artifact or missing observation cannot authorize success. The physical authority verifies the signed acknowledgement separately. The policy authority requires the matching recorded profile digest and a live, separately revocable finish approval. The prior exact `readiness-complete` path remains for profiles without this opt-in.

Retain independent physical job, assignment and recovery approvals, signed build policy, actual artifact inspection and sealing, and deployment activation controls. No approval here enables guest network access, secret delivery, capabilities, promotion or production. Exercise both negative and positive challenges with `TestIndependentReadinessIssuerAndMeasuredRelease` and `TestObservedControlRelay`. These cover real local sockets and in-test keys. Actual Linux isolation, host observations, key custody and live import still require host qualification.

### Assignment and readiness claim approvals

Enable `DispatchPolicy` independently on the physical and policy authorities only after approving worker inventory. The physical role requires measured launcher pins. It uses distinct `prepare readiness-peer` and `prepare readiness-job` grants for readiness jobs. The former produces a normal `peer` envelope for that approved worker and runtime. The policy role uses `prepare readiness-assignment` and `prepare execution-assignment` grants for the exact artifact signature key. Use the designated independent observer for each role and the same detached review, assembly, installation and withdrawal process above. No approval for an artifact key replaces the signed manifest, current deployment or charged custody checks.

Use canonical `Scope`, `Issued`, `Expires` input with the `DispatchScope` type in `backend/cmd/functions-authority/dispatch.go`. Scope contains Stage, Deployment, Subject (Peer and fully hydrated Job) and ArtifactKeyID, which is empty for physical decisions. Preserve worker capabilities, stage, project, runtime, exact key and certificate, policy epoch, caller and immutable content. A pre-admission template uses zero Job ID, ResourceID and DeadlineAt, and nil ExecutionID. For readiness alone use nil Job DeploymentID, empty ReadinessProfileDigest and zero profile timestamps and candidate deployment ID, job ID and deadline. Retain all fixed import profile fields. For execution retain the actual activated DeploymentID. Only the SQL transaction generates changing identifiers, deadline and lease fields. Check `TestIndependentReadinessIssuerAndMeasuredRelease` and `TestExactExecutionCohortRequiresIndependentEvidence` for executable authoring and revocation examples.

The opt-in changes qualification of readiness jobs and artifact assignments only. Execution job and recovery policy are separately configured. Missing, stale or mismatched scoped grants fail closed. Re-qualify the approved worker, artifact and caller set whenever credentials, policy, capabilities, deployment or content change. The two SDK contracts and skills are unaffected by these private authority profiles.

### Authority for encrypted private gateway operations

The optional `Gateway` entry in a pinned **policy** functions-authority profile uses independent approvals for one exact content digest and length. This covers local development objects on separately qualified development or isolated staging hosts. It does not grant access to production objects or activate the host. With this profile enabled, an unavailable scoped grant cannot fall back to an exact legacy decision. Keep the native source or custody transaction, private mutual TLS gateway checks, authenticated subject and SQL accounting mandatory.

Provision the stage-specific directory `/var/lib/superso-functions-authority-STAGE-policy` before startup. Its non-root policy service owner needs mode 0700. Keep root-owned trusted parents without group or other writes. Use a dedicated directory separate from observer decisions, sockets, encrypted content and erasure journals. Pin the directory in Gateway.Profile.LedgerRoot using the SHA-256 of the UTF-8 decimal device, inode and owner UID separated by single colons, as in `gateway.OpenPrivateRoot`. The service unit grants write access only to the corresponding stage and role state subtree. A missing directory or changed pin must prevent gateway issuer startup.

Configure the private Gateway.Profile in Go field order from `cmd/functions-authority/gateway.go`. Independently measure the storage Host OS, architecture, data and journal root fingerprints. Bind EvidenceSHA256 to current qualification of that specific installation, keys and capacity. Pin KeyID and Public to the gateway's approved policy verification key. Supply the corresponding dedicated Gateway.Seed through approved private credential delivery. Keep it separate from the challenge issuer, observer, readiness, wrapping and receipt keys. Use the matching VaultID and ReceiptID from the gateway activation. Set MaxStoredBytes, MinFreeBytes and MaxObjects to approved physical ceilings. The gateway enforces aggregate encrypted bytes, object counts and filesystem free space under its existing lock. The new ledger holds individual physical allocations. Tenant charges remain in the native transaction.

For each object prepare canonical compact JSON with Scope, Ticket, Issued and Expires in that order. Scope is the public `GatewayScope` with stage, supervisor deployment UUID, approved public profile and Object. Set the object ID to the zero UUID and storage key to an empty string. Supply the actual project, development environment, kind, digest and exact size. Ticket is a fresh supervisor-assigned UUID. Use Unix seconds with an approval window of at most 300 seconds. Run `functions-authority prepare` separately for `custody-put`, `custody-capacity`, `custody-stat` and `custody-open` with this input on stdin as needed. Follow the independent review, detached signature and assembly steps above. Only one current ticket per content scope is selected by the signed decision files. Put requires a matching capacity ticket. Missing or mismatched tickets deny access.

The first reservation durably binds that ticket to the exact generated object identity and conservative encrypted size before allowing encryption. Restart may replay that binding, never redirect the ticket to another object. Stat and open require both their own current grants and matching recorded publication. Renew the same ticket for an existing object. Aborted, partial or expired holds never authorize refunds or reads. Keep journal files across deployments and preserve them with the other private custody evidence. After a crash reconcile content, native references, reservations and revocations through the authenticated maintenance procedure. Never infer absence from a missing ticket or erase ledger entries to force a retry.

`TestScopedGatewayAdmissionAndRestart` runs PostgreSQL source admission, actual envelope encryption, the authority socket, immutable storage, duplicate charge protection, validation and read revocation with in-test signing keys. `TestQuotaLedgerRecovery` and `TestGatewayApprovalBinding` cover partial records, competing reservations, replay, role and purpose boundaries, binding changes and aborts. These private operational contracts do not alter either SDK or skill.

### Pristine job expiry and signed recovery

A private native sweep now checks queued builds and readiness probes with no lease history, in addition to execution timeouts and measured physical recovery. This path covers logical development only. Use an independently reviewed `functions-authority prepare expire-preparation` message on the physical role with canonical input fields Deployment, Subject, Issued and Expires. Deployment is the supervisor installation UUID. Subject follows `workerengine.PreparationExpiry` in field order with ProjectID, FunctionID, ResourceID (build or deployment ID), JobID, Environment, Kind and the exact original database Deadline normalized to UTC. Use the native audit and queue records. The approval must cover the timeout, with the usual 300 second maximum and independent detached signature. Assemble and install the exact envelope using the procedure above. A different job, deadline, role or project requires its own approval.

The service checks the actual database clock and locks the parent and job again. It retains unknown or already-used reservations, missing historical signatures and any lease history for separately qualified recovery. A pristine build becomes timed_out and releases its unused hold through the native ledger. An expired import probe fails with TIMEOUT and cannot activate a deployment. Each terminal change and its audit commit together. No meter or synthetic execution is generated. The physical lease, execution and preparation scans each have an independent in-memory cursor. They advance past blocked identities and wrap. Restart discards these scheduling hints, so all authority and physical evidence must remain durable.

The authority socket sends only a digest for private subjects such as activation, invocation, trigger and expiry decisions. It accepts the JSON null projection only for these digest-only purposes, verifies the independent observer's exact digest and binds the reply to the fresh challenge. Explicit projections such as measured lease and gateway subjects still require the complete matching wire body. Review with `TestPrivateDecisionOverAuthoritySocket`, `TestExactPreparationDecision`, `TestPreparationBuildTimeoutSettlement`, `TestPreparationRequiresNoPhysicalHistory`, `TestPreparationReadinessDeadline` and `TestPreparationSweepRotatesBlockedHead`. No public endpoint or SDK contract changed.

### Broker policy and operation fingerprint approvals

Enable `BrokerProfiles` only on an independently pinned development or isolated staging native profile. This applies to logical development execution jobs. It requires separate physical and policy sockets and issuer keys for the same supervisor deployment. Under this option a missing decision never falls back to the prior exact scope. Leave the switch off to use the existing exact decisions. Update both issuers and the API before enabling it.

1. Prepare the peer and execution-job approvals described above. The physical issuer receives the current token-free job at each callback. Core separately verifies the live lease, worker, capability, tenant, execution, actor, configuration, SQL grants and current native service policies.
2. Supply canonical compact JSON to `functions-authority prepare broker-profile` on stdin. The ordered fields are Deployment, Profile, Snapshot, Issued and Expires. Use the supervisor deployment UUID and a positive Unix seconds window of at most 300 seconds. Profile contains Stage, Subject, ConfigurationSHA256, PolicySHA256 and OperationKeyID. Subject is the exact execution template used above with job ID, resource ID and deadline zeroed and execution ID null. ConfigurationSHA256 is the canonical configuration content hash. Leave the remaining two strings empty. Do not include configuration values or bearer material.
3. Snapshot is the independently reviewed normalized `broker.PolicySnapshot`, including evidence digest, all four grant layers and explicit call, outstanding and byte ceilings. Sort layers by service and their actions and resources lexically. The preparer accepts at most 2048 canonical snapshot bytes. Envelope assembly retains its 4096-byte input ceiling. Oversized policies need separate review. Never truncate a grant layer.
4. Prepare a separate `broker-fingerprint` decision for each permitted operation MAC key. Use the same Profile with PolicySHA256 set to the lowercase SHA-256 of that canonical snapshot and OperationKeyID set to the dedicated active or retained key ID. Use null Snapshot. This approval alone cannot issue a capability or authorize a service operation.
5. Sign and assemble each decision separately via the offline reviewer procedure. Install both in the policy role directory. The policy socket sees only the binding digest for each purpose. Removal denies the next dependent access. Reissue before expiry and after any worker, policy, caller, configuration, stage or deployment change.

`TestBrokerProfileRequiresLiveJob` exercises both challenge sockets, signing and withdrawal with ephemeral fixtures. SQL capability, revocation, encrypted replay and trigger regressions run separately. This verifies internal authority wiring only. It changes neither SDK, portable skill nor public contract. Nonempty secret-bearing log evidence remains a separate qualification.

### Offline staging correlation

Run immediately within the signed stop validity window. The operator collecting the independent private host and database records prepares a restricted JSON projection containing `revision` (full approved SHA), `expected` (the existing verifyMeasuredExecution trust projection), `challenge` (the synthetic request nonce), `execution`, `artifactSHA256` and `attempts`. Deliver the SHA-256 of those exact bytes independently. Never derive this projection from the response packet. A second collector stores only `deployment`, `receipt` and `observation` in the packet. Preserve field order within Stop. Do not include credentials, logs or customer inputs.

    node deploy/functions/check-staging.mjs "$REVISION" "$APPROVED_PROJECTION_SHA256" "$PROJECTION" "$PACKET"

Require exit zero and retain the emitted digests. This correlates a signed teardown and counters with independent pins, challenge output and the SDK log status. Separately verify source and image provenance, observed guest launch, durable settlement and the contents of authorized redacted logs. A positive offline result alone cannot qualify Firecracker. Exercise the synthetic validator with `node deploy/functions/check-staging.test.mjs`.

### Detached redaction receipts

For nonempty execution logs requiring independent filtering, the separately enrolled observer may use `functions-authority prepare drained-eof` and `functions-authority assemble`. The preparer is an offline metadata formatter. It has no signing key, no raw stream or W11 access and no authority to attest to capture. Never use worker reports or a list reconstructed from persisted chunks as the independent observation.

Pass canonical JSON for `cmd/functions-authority.DrainInput` over a private pipe. Select Stage, Deployment and Pin from independently verified enrollment. Supply the token-free Physical claim, its launcher-signed Evidence envelope and the independently filtered ordered Chunks array. Each entry contains SHA256 and Bytes only. This preparation path supports the guest transport filter only, bounded by 256 chunks and 1 MiB total. Do not apply this limit to a generic capture session or truncate a longer list to fit. Require an explicit array, including when filtering removed all bytes. Reject incomplete capture, unverified EOF, missing patterns, stale lease, truncation or missing independent enrollment before preparation. Never forward any secret material to the launcher or command.

The command validates the detached launcher signature, stop scope, redaction requirement, bounds and freshness. Its unsigned domain-prefixed output binds the original stop window and the exact flush subject including worker, generation and policy epoch. The external signer must compare that output with its independently established identity, filter results and current authorization before signing. Do not sign caller-supplied messages automatically. Use the existing detached assembly format. Publish the resulting envelope through the approved observer-only channel as drained-eof-&lt;binding&gt;.json. The online authority still checks live publication and the independently enrolled observer key. Settlement requires exact SQL sequence and custody agreement.

TestIndependentLauncherMeterAndRecovery exercises the preparation and assembly boundary, mismatch refusal against an empty index, and an explicit empty redacted summary. This test does not qualify a live independent capture service.

Run `go test -race -count=2 -run '^TestDetachedRedactedExecution$' ./internal/modules/functions/custody` from backend with tools for disposable PostgreSQL available. Both runs must pass without skips. The test splits a synthetic marker across three frames and checks the result against independently selected safe bytes. It uses actual prepare, assemble and run subprocesses, encrypted append replay and SQL settlement. With the issuer stopped after receipt publication it requires refused settlement, an open log and no usage record. After restart a new challenge must permit the same lease to close with one chunk. The witness keys, stop, counters and independent observation are synthetic. A continuous microVM run and independent live observer remain required.

### Staging control enrollment

The API checks a short-lived control decision against the local native profile digest and its actual SQL session. The policy authority verifies the independently enrolled observer signature. The following commands never sign, activate, register a key, install a record or contact a database. Run them in a private operator workspace with independently selected public enrollment records. Do not pass any actual profile, DSN, token or private signing material to these commands.

1. Verify deployment UUID, approved configuration digest, database and serving role through independent staging records. Supply canonical Go JSON for `cmd/functions-authority.ControlInput` in the order Deployment, Subject, Issued, Expires. Subject is the exact `supervisorproof.ControlScope` in order Stage, ConfigSHA256, Database, Role, Server, Port. The only accepted tuple is staging, the approved nonzero lowercase 64-hex profile SHA-256, superso_staging, superso_stage_local, 127.0.0.1 and 5432. The future production, DDL, proxy and disposable Unix-socket tuples are excluded. Use integer Unix seconds, a current decision and a window of at most 300 seconds.
2. With umask 077 and fresh output paths run `functions-authority prepare control < control-input.json > control.msg`. The independent custodian must validate the entire input, the deployment enrollment, domain-separated message and exact scope binding before any detached approval. Never sign an opaque caller-selected message. Retain the normal observer custody boundary.
3. Supply canonical JSON with Input (the complete reviewed ControlInput), Observer (base64 raw public key) and Signature (base64 detached Ed25519 signature). The verifier requires a public pin delivered separately from that response. Run `functions-authority assemble-control "$POLICY_OBSERVER_SHA256" < approval-response.json > approved.json`. The pin is lowercase SHA-256 of the 32 raw enrolled observer public-key bytes. The online policy challenge issuer has a different identity. Assembly reconstructs the message and checks that the signed scope is still current. The general assembly command cannot authorize control.
4. Only the independent observer publisher may atomically publish the approved envelope as control-&lt;binding&gt;.json in its approved policy records directory. Verify the challenge and continuous readiness. The same checks run during supervision. Arrange independent revalidation and renewal before expiry. If the record is missing, withdrawn or stale, permit the control plane to refuse startup or drain. Never extend a signed timestamp, copy approval from another environment or enable an automatic signer.

TestStageControlCLI uses an isolated Unix socket and ephemeral synthetic keys. It checks exact message compatibility, approval rejection, publication, a fresh challenge, profile mismatch and withdrawal. It proves no live authority enrollment or guest execution.
