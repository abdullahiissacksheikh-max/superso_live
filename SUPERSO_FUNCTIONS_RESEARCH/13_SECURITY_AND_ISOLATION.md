# Security and runtime isolation

Updated 2026-12-06. Architecture proposal for owner review; no Functions feature has been implemented or runtime-verified. Existing claims are classified explicitly; all unqualified design requirements below are PROPOSED.

## Threat model and trust boundaries
Untrusted: tenants, function source, uploaded paths, dependencies/install hooks, handler input/output/logs, external event payloads and function network destinations. Trusted but compromise-sensitive: API authorization, database, worker supervisor, artifact verifier, signing service and capability broker. Boundaries: Internet→API; API→tenant metadata; builder→sandbox; artifact quarantine→verified store; runner→sandbox; sandbox→broker/egress; worker→private control endpoint. An authenticated tenant is not trusted to execute host code.

| Control ID | Threat | Required mitigation | Residual risk / verification |
|---|---|---|---|
| SEC01 | Cross-project/IDOR/environment access | Derive tenant from identity; composite ancestry predicates/FKs; owner checks every endpoint; environment/epoch binding | Handler omissions; T-AUTH/T-TENANT matrix |
| SEC02 | Escape / host filesystem / privilege escalation | Dedicated workers, microVM target; patched guest+host, jailer, nonroot workload, read-only root, no host mounts/devices/socket, drop caps, seccomp, mandatory access policy where available | Hypervisor/kernel bugs; independent penetration review required |
| SEC03 | Host exhaustion / fork bomb / log flood | Hard cgroup/VM CPU+RAM+PID/disk limits, admission budgets, output/log byte caps, deadlines, preallocated control-plane reserve | Shared-cache/IO contention; T-RESOURCE load and abuse tests |
| SEC04 | SSRF / private metadata / exfiltration | Default deny egress; broker-only services, DNS-aware allowlist proxy; block loopback, private, link-local, metadata, IPv6/mapped equivalents; revalidate redirects and DNS | Approved endpoints can exfiltrate intentionally granted data; no promise of DLP |
| SEC05 | Archive traversal / malicious artifact | Bounded extraction in sandbox, reject links/devices/collisions, signed immutable manifest, independent digest verification, no privileged tar | Parser flaws; fuzz archives and TOCTOU tests |
| SEC06 | Dependency compromise / cache poisoning | Locked hashes, pinned toolchain/image, SBOM/scans, isolated build, registry proxy, immutable verified cache | Signed malicious dependencies remain possible; maintenance and revocation required |
| SEC07 | Secrets / log injection | Dedicated encryption/signing keys, per-execution references, redaction+bounds, structured escaped UI text, no HTML terminal rendering, no auth headers in traces | Code receiving secret can leak it; grant only intended authority |
| SEC08 | Worker spoof/replay / stale completion | Private listener, mTLS worker pool identities, fenced hashed lease token, cert rotation, revoke compromised worker, scoped artifact stream | Supervisor compromise affects assigned jobs; limited blast radius and incident plan |
| SEC09 | Unauthorized invocation / replay | Exact functions scope plus write, project policy, JWT subject, actor-filtered execution reads; mandatory idempotency and quotas | Public key not a user identity; anonymous mode opt-in only |
| SEC10 | Cancellation race / duplicate paid effect | Epoch checks and lease fences at broker; durable operation idempotency; uncertain effects dead-letter | Already committed external effect cannot be undone |
| SEC11 | Supply-chain / runtime drift | Signed digests, toolchain/runtime allowlist, patch qualification, no floating tags, runtime kill switch | Zero-days; emergency disable and credential revocation |
| SEC12 | Management CSRF / browser leak | Existing dashboard session/origin machinery plus explicit mutation-origin validation; no-store secret/results; secure cookies; logs restricted to owner | Browser compromise; UI never stores execution or management secrets in source examples |

## Isolation decision
D02 recommends Firecracker microVMs for arbitrary public code. Verify Linux KVM, guest image provenance, syscall/device restrictions, no nested host privileges, network namespaces, per-VM resource enforcement and emergency teardown before approval. gVisor is an alternative private pilot with owner risk acceptance and full language compatibility test, not an automatically equivalent public guarantee. Plain containers alone are insufficient for public hostile tenants. WASI later constrains host imports; runtime implementation still needs patching, fuel/time/memory controls and capability tests. See03 for source links and alternatives.

Build pool cannot reach execution broker, database, metadata endpoints or API administration. Execution pool cannot reach build credentials or registry. Management signing keys and secret unwrap keys live only in trusted services. Guest clocks/usage/status are untrusted; host-side wall deadlines and metering authoritative. Do not accept tenant container images or privileged Docker-in-Docker.

## Security operations and release gate
Audit all grant/config/runtime changes, invocation denials, lease issuance, artifact promotion, activation/rollback/disable/delete, secret reference changes and emergency actions without payloads. Rotate worker certificates and keys with overlap; remove compromised issuer/worker, revoke epochs, stop admissions, destroy relevant sandboxes, quarantine artifacts, preserve metadata and follow incident runbook. Restoring metadata must not restore expired broker tokens.

No hostile-code execution occurred. Isolation is a design recommendation awaiting proof. Public release BLOCKED by Q01–Q04 and T-SEC/T-ISOLATION. Owner approval of an architecture cannot replace independent security verification.
