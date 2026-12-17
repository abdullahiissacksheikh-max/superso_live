# Protected staging smoke preparation

ENG-047 prepares an offline handoff. The application commit and the operator tooling commit are distinct. Do not install this directory as a service. The generated units are review inputs for the staging custodian. No service automatically consumes the checkout. Neither the old intake nor a GitHub job may switch it directly.

1. Require trusted source, approval and isolated build environments. Use eligibility.py with the RC branch, 40-character revision and run ID to demand a real successful GitHub job. Skipped jobs and partial evidence fail closed. This check does not confer deployment rights. Confirm included usage before scheduling paid infrastructure.
2. Run dashboard.sh with the reviewed revision and an absent absolute output directory. Use offline npm dependencies. Compare a second clean build. Do not ship default production Vite settings to staging. Render into an absent directory via render.py with output directory, revision and independently verified numeric API UID. Include health.py, probe.py and package.sh as operator inputs. Use portable transfers with no OS extended attributes or hidden sidecars.
3. Linux review directory must be named by revision with clean source/ checkout, bin/ containing eleven commands with matching Go VCS identities, REVISION and SHA256SUMS, and inputs5/ containing rendered units, stage.conf, health.py, probe.py, package.sh and dashboard/. Run probe.py as the unprivileged rehearsal owner in a clean environment. It starts a private PostgreSQL fixture, restricted API and loopback ingress using disposable mutual TLS. The client certificate and account disappear at shutdown. Use package.sh with the revision to create the deterministic archive and inventory. Its systemd validation uses temporary paths for the uninstalled executables.
4. Check independently reviewed binaries and hashes on a protected copy. The enrolled staging reviewer must sign the exact bytes emitted by verify.message for the reviewed release. Use RSA SHA-256 with an independently pinned public key. Run verify.py as an isolated reader with arguments revision, protected archive, inventory, public key and detached signature. Do not use deploy-owned code or keys as root. check.sh uses a temporary fixture key and grants no authority. This smoke verifier intentionally accepts only the current 28-file layout and rejects the previous contaminated digest. A new layout requires review. Verification performs no extraction.
5. Require infrastructure approval of identity, grant isolation, private TLS trust, loopback process restrictions and immutable paths. Inspect units and individually approve them before installation. Keep ingress restricted to read-only smoke routes. Exclude production secrets, billing access, storage identities and paid test flags. Smoke cannot qualify interactive sign-in, SDK mutations, Media, WebSockets or Functions execution. Expand access only via reviewed application and host policy.
6. Require direct staging plan, recoverable snapshot, independent restore, exact approval, application and empty replay before starting services. Check active revision, process identity, loaded conditions, mTLS and actual health, including after restart. Readiness requires HTTP 200 on both API probes. First deployment has no previous service target. Stop ingress and new services on failed first activation and retain the database for recovery review. Later deployments require a previously signed, schema-compatible target. Never treat a missing symlink as a successful rollback. Existing ci/qualification.py provides the offline switch rehearsal. A trusted receiver and the live adapters remain external to this tooling.

No SDK or portable skill contract changes. A change to these scripts does not alter a previously generated artifact.

## Separately approved native Functions unit

The ordinary smoke renderer intentionally selects only management workers. The native runtime also requires the infrastructure worker. For an independently approved Functions staging review, produce a separate candidate in a fresh directory as follows.

```sh
python3 -I deploy/staging/render.py "$REVIEW_DIR" "$REVISION" "$API_UID" --native-functions "$APPROVED_PROFILE_SHA256"
```

Use only the independently authorized SHA-256 pin for the exact staging profile. Never pass the profile contents in arguments, environment variables, reports or rendered units. Provision a single regular file `/etc/superso/staging/functions/REVISION/PIN.profile`, mode 0400 owned by the approved superso-stg-api UID under trusted nonsymlink root-only 0700 ancestors. The manager bind-mounts just that file read-only at `/run/superso-stg-native/profile` inside a private read-only mount. Confirm in the unit mount namespace that the API can open it, its mode remains 0400, and no other service can access the underlying directory. Avoid ACL-based credential copies because the loader rejects any group bits. Do not relax those checks. Require restricted file permissions compatible with nativeassembly.ReadProfile, distinct stage paths, independent issuer enrollment and the existing loopback-only API network policy. The custodian must approve the signed unit bytes, the additional API group for the issuer sockets, profile, permissions, snapshot and recovery path before issuing the protected marker `/etc/superso/staging/functions-approved/REVISION/PIN`. Retain both existing API approval markers. A marker is an operator gate and cannot substitute for external signature verification.

This variant selects management and infrastructure workers including the transactional TTL and document event processing responsibilities. It leaves notification and media background jobs disabled. Verify the stage dataset permits those mutations. Start the measured artifact gateway and separate physical and policy authorities under their approved identities before requesting API startup. The API requires those units already running and never starts them. Follow [the Functions approval procedure](../functions/QUALIFY_CANDIDATE.md) for the separate runtime overlay, signed worker pools and root-owned launcher. Loopback-only control and gateway addresses must have matching mTLS identities. Keep unregistered trigger migrations excluded. Preserve smoke ingress, storage and provider restrictions. The renderer alone grants no traffic, installation or database authority.

If reverting, first stop new work and drain leases under their original authorities. Stop the native API before revoking its profile and approval. Removing a marker cannot stop an already running process. Restore a separately verified compatible smoke unit and confirm its original management-only selection. Re-verify health and any unresolved jobs before enabling traffic.

The native profile reader accepts only explicit development or staging. Production native execution remains unavailable and requires a separately reviewed deployment contract across API, pool, launcher, authorities, gateway and guest qualification. Never relabel production or reuse this stage profile.

### Restricted profile qualification

Allow project creation only with the corresponding project fence trigger permission. The AFTER INSERT trigger writes db_collection_project_fences.project_id as the runtime role. Verify the dependent column grant when granting INSERT on projects. For native DocumentEvents, the dispatcher uses FOR SHARE on both functions_functions and functions_triggers. PostgreSQL requires SELECT and UPDATE permission on at least one column of each for this lock projection. The disposable test selects updated_at as the narrowly scoped update column. This is not a complete grant manifest. Delivery, mutation, worker recovery and ledger access have separate requirements. Keep schema ownership, schema creation and ledger mutation outside of the runtime role.

Run `go test -race -count=1 -v -run '^TestRestrictedNativeProfile$' ./cmd/api` under backend with the reviewed PostgreSQL tools first on PATH. Require the logged server version, no skip and successful startup after both deliberate missing-grant refusals. The test creates a private Unix-only cluster, uses distinct migration and runtime identities, applies the reviewed catalog through Functions 010, checks zero pending migrations and verifies a native authority process, metadata publication and revocation. It does not execute Functions 011–013, enroll a live observer or run a guest.

## CI evidence for future protected switches

The original three-argument eligibility command reports candidate CI only. Each later switch attempt needs a fresh observation of the reviewed push run. In a trusted controller checkout, call the following once immediately before that attempt.

```sh
python3 -I -B deploy/staging/eligibility.py issue-switch "$branch" "$revision" "$run"
```

Use the reviewed branch rc/platform- followed by the first 12 revision digits. This command reads GitHub and requires a completed successful push, one successful verification job, matching attempt and step, then checks the run and branch again. Preserve the exact returned revision, run, attempt, job, checked Unix second and eligibility result. A controller must record one SWITCH_CI line with that JSON and pass the same observation to the protected host. Require the independently reviewed host to validate freshness at intake and after restore, both under 180 seconds, bind the exact sidecar bytes in its result and return the digest for one SWITCH_BINDING line. The controller and host remain under infrastructure custody. A repository update does not install or enable them.

Collect the complete transcript, controller exit code and trusted host files from the same attempt. Use independently confirmed identifiers and protected copies. Run this offline check before accepting a switch receipt.

```sh
python3 -I -B deploy/staging/eligibility.py audit-switch "$revision" "$run" "$attempt" "$job" \
  "$controller_exit" "$sidecar" "$transcript" "$restore" "$outcome"
```

Require exit zero from both the original controller and this command, plus the existing independent runtime, identity, backup and approval checks. Retain the four raw files without newline conversion. The audit uses the recorded host times. Never substitute the current clock or a separate preflight record. No historical retry timestamp can be reconstructed. Missing evidence keeps that acceptance criterion open.

The version 1 validator in ci_record.py matches the independent infrastructure reference with SHA-256 3dcac7d20d51a1743a66f356cc882017d995addfa4e7385edd318ae29f76e54a. Review future changes with infrastructure. The offline audit checks consistency only. It cannot authenticate the collector or grant release rights. Candidate CI exercises this protocol on synthetic data. No SDK or skill contract changes.
