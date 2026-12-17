# Functions worker software successor

The reported 2,841-file combined source candidate is the coordination target. This successor consists of new Functions package files. Its packaging does not create, rebuild or authenticate a combined tree. Resolve the maintainer's exact combined fingerprint and review these additions against that candidate before composition.

## Executables and adapters

| Service | Current successor coverage | Missing before an executable can be accepted |
|---|---|---|
| Worker-control | Owned private HTTP listener lifecycle with bounded graceful shutdown and required backends. Dedicated TLS 1.3 configuration from injected PEM with fixed server identity and verified client CA trust. | Protected credential/config loader, signed activation verification, actual stage database target and least-privilege connection, qualification/inventory and replay custody, assignments/settlement/teardown adapters, instantiated private listener and process signal wiring. |
| Build, execution and readiness pool worker | Existing process-local slot ownership. A bounded polling and drain loop was authored and is held out of the reviewed package after an unexplained source-inspection abort. | Authenticated actual claim, lease and assignment transport, one transfer per physical launch, correlation with durable settlement, definite absence and reconciliation, trusted host capacity configuration, actual image and asset provider and launch/teardown integration. |
| Artifact gateway | No new executable in this successor. | Private authenticated service with durable encrypted byte custody, signed receipts, bounded streaming transfers, lease-scoped source and artifact authority, quarantine and recovery. |
| Broker and vault bridge | No new executable in this successor. | Private transport registration with actual current-lease checks, protected tenant-key resolution, scoped service adapters, revocation, budgets and safe provider-specific retries. |
| Activation validator and enrollment | No new executable in this successor. | Protected role configuration, signed authorization and expiry validation, asset digest pins, operator-issued receipts and deterministic systemd rendering. Check templates against the qualified target. |

The local readiness assessment requires fresh trusted observations for process reachability, scoped DB, mTLS, registry and revocation, clock, runtime assets, gateway, custody, broker, measured capacity and drain. Its result is process-local. An operator-facing endpoint and actual trusted probe issuance remain open. HTTP transport shutdown does not prove lease settlement or physical guest teardown.

## Host qualification

Keep Firecracker and Jailer on an authorized isolated Linux/KVM worker. Apply the existing activation runbook and OP gates to one candidate. Qualify asset and image pins, the narrow launcher privilege boundary, cgroup CPU/memory/PID limits and measured reserve, scratch and disk containment, network denial, vsock and guest result framing, actual teardown and fault recovery. Use all five runtime lifecycle suites after the trusted build and launch paths are ready. The current nonroot systemd templates remain disabled. Their capability and namespace settings cannot support the existing direct privileged Jailer preparation without a qualified narrow launcher. The Production VPS remains outside the qualification scope.

## Impact and verification

The new source is private to worker packages. No public API, migration registration, dashboard route, SDK export, package version or scope change. Combined regression still needs control-plane flag-off/on behavior, all W01–W12 data paths, lease and effect fencing, source and result custody, log closure, cancellation, lost response and worker death, and existing dashboard and paired SDK behavior. Use isolated fixtures and approved qualified hosts. Standalone pinned gofmt establishes source parsing and formatting only. Go, PostgreSQL and actual transport/Firecracker verification remain open under their existing conditions.
