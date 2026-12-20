# Service review copies

The authority, worker, launcher and encrypted gateway have Linux commands. The control and broker templates are historical design records excluded from rendering. The private listener and native broker are supplied by the Core composition path described in [candidate qualification](../QUALIFY_CANDIDATE.md). That entry still needs integration. No unit is approved for installation.

Use a separately reviewed JSON object with exactly authority, worker, launcher and gateway members. Each has binary and template fields containing lowercase SHA256 of the executable and original .service.in bytes, and values mapping every uppercase template token without @ delimiters to a string. Obtain the input SHA256 independently from the approved release record. The test fixture is synthetic, intentionally incapable of launching Jailer. Never promote it.

    python3 -I deploy/functions/systemd/test_render.py
    python3 -I deploy/functions/systemd/render.py "$ROLE_SPEC" "$APPROVED_SPEC_SHA256" "$BIN" "$NEW_REVIEW_DIR"

The destination must be fresh and outside system unit search paths. Use an independently reviewed trusted source tree and immutable binaries. A hash comparison cannot establish issuer authority. Role owners verify the signed activation, stage, host and image ancestry, public keys, effective permissions, addresses, resource limits, syscall list and exact paths separately. Verify the rendered files as a set on the approved Linux image with systemd-analyze verify after provisioning the matching executables. Never enable a partial output.

* Worker instance %i is the numeric, nonzero, dedicated pool UID, distinct from the gateway, jailer and other workers. No KVM, ambient privilege, DB, control signing, vault or provider credential is assigned. Worker and gateway groups are distinct. For a remote control peer, use a single RFC1918 or ULA host with /32 or /128 as applicable. For single-host control, use the loopback setting below.
* Only the launcher runs as root with /dev/kvm access, local Unix sockets, reviewed Jailer-only capabilities and cgroup paths. It reads independently installed public approvals, checks its peer UID and signed assignment, and transfers only the fixed guest channels. Keep assets immutable and the bounded executable work tmpfs separate. No worker private key goes to the launcher.
* The gateway is nonroot, with dedicated data and revocation journal roots and separate role credentials. Ordinary Storage is outside this boundary.

Type=exec establishes process creation only. Verify readiness through private authenticated work and independently observed teardown. Measure IP filtering, namespaces, cgroup controllers, device policy, capacity and shutdown on the target. On any failure, contain only the affected owned units and reservations through the approved recovery process. Avoid blanket process or filesystem cleanup.

## Independent authority

The additional template is instantiated separately for physical and policy decisions. The two instances need separate UIDs, signing material, observer directories and deployment-specific public pins. Only the API and issuer services may use the dedicated socket group. Exclude workers and guests. Use distinct deployment UUIDs and keys across stages. The template selects a stage-specific absolute profile and independently provisioned PROFILE_SHA256 pin. The process accepts canonical JSON as defined by backend/cmd/functions-authority/main.go, private file mode, a protected observer directory and separate socket parent. Only Development and Staging are admitted. The template uses Type=notify and signals readiness after the private socket is bound. Order the API after both approved instances. This proves listener readiness only.

Each observation file is named purpose-binding.json where binding is lowercase SHA-256 over the consumer’s canonical subject. It contains a canonical supervisorproof.Envelope with an empty challenge signed by the independent observer for that deployment and purpose, valid at most 300 seconds. Replace records atomically. Removing one denies subsequent requests. The service verifies each original signature and exact binding on every request, then signs the current challenge with its own key without extending expiry. Missing, stale or cross-role evidence fails closed. Log drainage requires independently observed final EOF and exact retained chunk digests. A worker completion flag cannot issue a receipt. Never let client, worker or API identities write evidence. Local fixture signers do not establish physical supervisor qualification.

Run TestAuthorityProcess and TestAuthorityServiceControlLifecycle to verify recovery, metering, log proof, authority startup and revocation in disposable processes. Exercise both rendered stage and pin mismatches before qualification.

### Approved inventory timer

Render the two maintenance units with the gateway role. Both template digests must be present in its maintenance map. Review the units alongside the binary and approval target before enabling anything. The timer is inert until activated. It polls every ten seconds, even when no profile was present at startup. A missing approval slot should skip the service. Treat 78 and any failure as an operator alert. Exit 75 means retained or previously attempted.

Keep the approval directory operator-controlled. Place one canonical profile at /run/superso-functions-approval-STAGE/profile as a private regular file readable by the gateway UID. The data service and workers must have no access to the slot or checkpoint directory. Supply its exact 64 lowercase hexadecimal SHA-256 bytes without a newline in /etc/superso-functions/STAGE/maintenance.pin via the separate root credential channel. Atomically replace profile first and pin last. The digest is sampled at launch. Remove the profile itself to withdraw live authority. Never include the profile, its keys or credentials in an evidence bundle.

The independent authority must fence one exact object, observe zero admissions and leases and issue a fresh signed permit and matching policy approvals. Maximum lifetime is 60 seconds. Stage selection is explicit. The database must be a disposable, local, peer-authenticated Unix socket and a synthetic development project. The command enforces the same project, custody, reference and erasure guards as the manual path. Filesystem enumeration is still bounded by the approved inventory limit. Only the permitted identity is inspected. A directory lock and fsynced high-water timestamp survive process restarts. Issue a strictly newer permit after any failed, young or interrupted attempt. Never roll back a checkpoint to force a retry. Inspect journal and quota evidence before retrying. No timer issues its own authority.

When rendering Staging, the authority template orders the issuer before superso-stg-api.service. Development retains superso-api.service. This orders units already selected by the operator and does not start an API or request activation.

## Native staging identity check

For vmi3850216, run this command under the infrastructure operator after rendering in a new private review directory and before installation.

    python3 -I deploy/functions/systemd/check_stage_roles.py "$ROLE_SPEC" "$APPROVED_SPEC_SHA256" "$BIN" "$NEW_REVIEW_DIR"

Require the reviewed UID and GID map and all seven output files to match. Preserve the nested instance drop-in. Only superso-functions-authority@stg-physical.service receives sfn-stg-observers through 20-observer.conf. Its peer is superso-functions-authority@stg-policy.service. Keep profile Role values physical and policy. Profile and pin filenames use the full instance name, including stg-. Both use the client group. Requisite and After on the native staging API require previously activated services. The default smoke profile has no native dependency.

Check the effective Linux unit text, supplementary group lists and observed process credentials independently on the host before accepting any run. The offline renderer cannot establish effective systemd overrides, credential custody or a genuine challenge. A map change requires review. Never renumber users to satisfy this check.

For single-host control, set PRIVATE_CONTROL_CIDR to the exact loopback host route `127.0.0.1/32` or `::1/128`. Both units already allow localhost. This avoids adding an unrelated private host. Match the separately verified numeric listener and client certificates. These settings do not authenticate the client or permit activation.

### Launcher placement and cleanup

Use the enrolled worker UID as the systemd instance. The launcher must see its exact manager subgroup under /system.slice/superso-functions-launcher@UID.service with CPU, memory, IO and PID controllers delegated. No writes to the global Firecracker hierarchy are required. The instance must have a private executable tmpfs mounted at its work root with noswap, nosuid, nodev and mode 0700. Only the fresh jail device mount permits device nodes. Keep network access denied and allow only node creation for TUN.

The Jailer must retain the initial directory ownership until device setup finishes and transfer ownership before the VMM starts. Unmodified 1.18.0 has an incompatible ownership sequence on the restricted host. Hold activation until a compatible binary has been built, measured, reviewed, pinned and approved. Do not compensate with broader host access. Allow the reviewed filesystem identity operations for opening the exact VMM executable and private socket. Preserve the process, digest and peer checks.

The launcher sets and verifies the exact leaf limits, including zero swap. Failed termination or missing cleanup evidence prevents a clean receipt. An unreaped jail requires service containment and operator recovery. Confirm the entire service cgroup is empty before clearing residual private mounts and retrying. No automatic restart or reuse of a failed jail.
