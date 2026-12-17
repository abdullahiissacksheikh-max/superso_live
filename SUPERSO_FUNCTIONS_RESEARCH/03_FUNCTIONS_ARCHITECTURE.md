# Functions architecture

Updated 2026-12-06. Architecture proposal for owner review; no Functions feature has been implemented or runtime-verified. Existing claims are classified explicitly; all unqualified design requirements below are PROPOSED.

## Recommendation
Add a Go `internal/modules/functions` control-plane module using the existing handler → service → repository layering (E01–E03), separate private builder and runner executables, PostgreSQL durable jobs, and a private content-addressed artifact store. Build and run user code outside the API host. Do not introduce Kubernetes, Redis or a distributed workflow engine for the first release. Runtime adapters share protocol version 1; no language is currently supported by Superso Functions.

```mermaid
flowchart LR
 U[Dashboard / SDK] --> A[Existing Go API + proposed Functions module]
 A --> P[(PostgreSQL metadata / jobs / audit)]
 A --> S[Private source and artifact gateway]
 B[Build supervisor] --> W[Private worker control API]
 R[Execution supervisor] --> W
 W --> P
 B --> I[Disposable isolated build]
 I --> S
 R --> X[Disposable execution sandbox]
 S --> R
 X --> K[Execution service broker]
 K --> V[Authorized existing service adapters]
 K --> P
 W --> L[Bounded logs / metrics]
```

Worker control API is a separately bound private listener; public reverse proxy exposes none of it. Worker supervisors never expose host sockets to the sandbox. Build credentials and execution identities are disjoint. Sandboxes get no PostgreSQL, artifact-store master, provider or dashboard credentials.

## Isolation alternatives (D02)
| Alternative | Compatibility | Isolation / risk | Operations / resource trade-off | Recommendation |
|---|---|---|---|---|
| Ordinary OCI containers | Broad Linux language support | Shared host kernel; insufficient alone for arbitrary hostile tenants | Lowest setup; still needs cgroups, seccomp and network policy | Disposable developer fixtures only, never public hostile release |
| gVisor-backed OCI | Linux syscall emulation; test native modules and tools | Additional application-kernel boundary, residual host/sandbox vulnerabilities | Lower complexity than guest lifecycle; syscall/performance gaps possible | Private opt-in pilot only after compatibility/security tests and risk approval |
| Firecracker microVM | Linux guest supports all proposed languages; KVM prerequisite | Guest kernel boundary plus jailer and host controls; no escape-proof guarantee | Guest images, patching, networking, boot/storage orchestration and capacity reserve | Recommended public multi-tenant target on dedicated verified Linux/KVM workers |
| WASI component/runtime | Capability-oriented; language/package/API compatibility varies | Narrow host imports reduce exposure; runtime vulnerabilities remain | Efficient for compatible workloads; native FFI/network/filesystem ecosystem differs | Later constrained runtime; do not substitute for all five languages |

External basis checked 2026-12-06: [gVisor architecture](https://gvisor.dev/docs/), [Firecracker](https://firecracker-microvm.github.io/), [WASI](https://wasi.dev/). These are capability descriptions, not Superso benchmarks. Public release is BLOCKED until host support, threat model, operational ownership and measured budgets are approved (Q01–Q04 in 20). If KVM is unavailable, do not silently downgrade the public isolation model.

## Component responsibilities
Control service owns validation, ownership, immutable configuration revisions, idempotent admission, builds/deployments/executions and audit. Scheduler assigns eligible jobs fairly, reserves quotas and issues fenced leases. Build supervisor fetches only assigned source, resolves allowlisted registries in a disposable isolated build and submits integrity-checked artifacts. Execution supervisor verifies signed manifests and artifact digests, launches a sandbox with bounded input, monitors resources and forcefully destroys it at completion/deadline. Reconciler reclaims expired leases, marks uncertain side effects, reconciles orphan uploads and performs retention cleanup. Artifact gateway authorizes scoped upload/download, verifies size and digest, and keeps objects private. Broker validates per-attempt capabilities against current policy before service calls.

## Ownership, environments and compatibility (D03)
Every tenant entity has project_id and environment snapshot (`development` or `production`), every lookup is scoped by validated project identity and ancestry. Because E05 permits project relabeling, activation and invocation require snapshot == current project environment; mismatch returns ENVIRONMENT_CHANGED. Future project update must reject environment relabeling with 409 FUNCTIONS_ENVIRONMENT_LOCKED while any nondeleted Function exists; delete/drain first or use a new project. If an out-of-band legacy relabel is detected, revoke/cancel old execution authority and require restoration of the matching project label or creation of a new function/source/build under the intended environment. Existing immutable function/config/version records are never moved across environments. Existing running executions are canceled and capabilities revoked on detected relabel; future project-update guard must serialize with Functions admission/creation on the project row. Detection of bypassed updates is defense in depth, not an alternative to the guard. No new independently selectable environments are invented.

Node/TypeScript first, Go and Python next, Dart server runtime after adapter verification. Node/TypeScript share one execution adapter, but distinct build definitions. First release includes source upload/validation, isolated build, immutable versions, CAS activation, sync/async/manual invocation, ownership-filtered history/logs, permissions, secrets, quotas, cancellation, retries and rollback. HTTP invocation is the application API with JSON envelope. Raw/custom-domain HTTP, schedules and durable service events are later gated capabilities. No infrastructure is provisioned by these documents.

## Failure containment
If PostgreSQL, broker authorization, artifact integrity or secret service is unavailable, reject new work. Existing work may finish computation but cannot create fresh service side effects without authorization. Old leases cannot mutate state after fencing. Control-plane restart preserves jobs; runner loss does not promise exactly-once effects. Global runtime enable/revoke, worker certificate provisioning and operator ceilings are managed through audited operator provisioning/release tooling, outside tenant APIs. Add runtime definitions by signed manifest review and qualified release; revoke immediately through pool kill switch and registry status update with audit. There is no tenant runtime/worker administration endpoint. A failed deployment never replaces the active deployment. Disable fences new admissions immediately and requests cancellation of in-flight work; deletion is an auditable drain-and-purge operation.
