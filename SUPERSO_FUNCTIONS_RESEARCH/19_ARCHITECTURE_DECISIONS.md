# Architecture decision register

Updated 2026-12-06. Architecture proposal for owner review; no Functions feature has been implemented or runtime-verified. Existing claims are classified explicitly; all unqualified design requirements below are PROPOSED.

## Decision status
All decisions are recommendations awaiting owner review. Source-backed constraints are not owner approvals of a new design. No decision here overrides existing approved platform ADRs;03/19 only propose Functions extensions.

### D01 — Durable orchestration and infrastructure cost
Existing evidence: E13–E15 PostgreSQL and notification-specific worker. Alternatives: Reuse notification queue; PostgreSQL Functions jobs; Redis/broker/workflow platform.

Recommended: Dedicated Functions jobs/leases in PostgreSQL, separate supervisors. Reasons: Reuse verified DB conventions without coupling notifications to arbitrary code. Trade-offs: Polling/DB write overhead; careful fairness/vacuum required.

Security: Atomic admission and fenced completion; no direct tenant queue writes. Operations: Single DB capacity and backup planning. Dependencies: IMP02/IMP07; measured load gate. Approval: **PROPOSED — awaiting owner review; no approval recorded**.

### D02 — Hostile multi-tenant code boundary
Existing evidence: E01/E28 existing API process; E31 host/KVM unknown; primary isolation references in 03. Alternatives: Plain OCI; gVisor; Firecracker microVM; WASI.

Recommended: MicroVM public target; risk-gated gVisor private pilot alternative; plain OCI never public hostile. Reasons: Separates guest kernel from API host and accommodates proposed native runtimes. Trade-offs: MicroVM image/network/patch orchestration and verified KVM host required.

Security: No escape-proof claim; independent hostile tests mandatory. Operations: Dedicated build/run pools, guest lifecycle and incident owner. Dependencies: Q01–Q03; IMP04/IMP13. Approval: **PROPOSED — awaiting owner review; no approval recorded**.

### D03 — Environment semantics and relabeling
Existing evidence: E04/E05 one mutable project environment enum. Alternatives: Invent environment resource; prefix isolation; bind project snapshot.

Recommended: Use current project environment snapshot; block normal project relabel while nondeleted Functions exist; detect bypassed relabel and fence/cancel old authority. Reasons: Preserve current model and prevent stale privileged execution. Trade-offs: Cross-project promotion explicit; project update extension required.

Security: Revalidate environment/epoch at broker; historical metadata remains scoped. Operations: Explain mismatch/redeploy flow in UI. Dependencies: IMP02/IMP08; Q06. Approval: **PROPOSED — awaiting owner review; no approval recorded**.

### D04 — Language scope and shared behavior
Existing evidence: E23/E25 only client SDKs exist; no execution adapter. Alternatives: Launch five languages together; Node first; WASI-only.

Recommended: Protocol1; Node+TypeScript first; Go/Python then Dart as independently qualified adapters. Reasons: Small initial build surface, future languages use same lifecycle/API. Trade-offs: Native deps/hooks/FFI initially rejected; exact versions qualified later.

Security: Fixed trusted build commands and separate execution enforcement. Operations: Per-digest registry and patch/revoke lifecycle. Dependencies: IMP05/IMP15; T-RUNTIME. Approval: **PROPOSED — awaiting owner review; no approval recorded**.

### D05 — Immutable deployments and concurrent activation
Existing evidence: E13 transactional PostgreSQL; no Functions deployment engine. Alternatives: Mutable latest image; automatic last-writer-wins; immutable versions + CAS.

Recommended: Pin version/config digests; explicit readiness and CAS activation; rollback creates new deployment. Reasons: Auditability and safe failure behavior. Trade-offs: Additional records/readiness latency; secret rotation requires deploy.

Security: Current grant/runtime/secret policy rechecked on rollback. Operations: Keep active/inflight artifacts reachable; garbage collector reconciliation. Dependencies: IMP06; T-DEPLOY/T-ROLLBACK. Approval: **PROPOSED — awaiting owner review; no approval recorded**.

### D06 — Execution identity and service authority
Existing evidence: E08/E09 key hierarchy; E12 project JWT; E20/E21 privileged providers. Alternatives: Inject API/admin keys; give DB access; dedicated broker capability.

Recommended: Short-lived attempt/fence/epoch-bound principal and least-privilege broker. Reasons: Existing external credentials are too broad for hostile execution. Trade-offs: New adapter authorization and operation idempotency required.

Security: No owner/provider/JWT secret in guest; online lease checks. Operations: Broker availability blocks new side effects; key rotation/revocation runbook. Dependencies: IMP07/IMP08; Q04. Approval: **PROPOSED — awaiting owner review; no approval recorded**.

### D07 — Artifact and secret storage reuse
Existing evidence: E11 dedicated AEAD key pattern; E18 Cloudinary not executable storage proof. Alternatives: Cloudinary artifact reuse; public bucket URLs; private gateway.

Recommended: Private immutable artifact gateway, dedicated encrypted vault/signing keys. Reasons: No claim current storage satisfies artifact integrity/retention. Trade-offs: Durable backend/key custody unresolved; isolated dev disk only qualified locally.

Security: Independent digest verification, signed manifest, project/lease fetch authorization. Operations: Backups, object orphans, retention and revocation restoration. Dependencies: IMP03; Q04/Q05/Q07. Approval: **PROPOSED — awaiting owner review; no approval recorded**.

### D08 — Delivery and retry semantics
Existing evidence: E16/E17 transient events and dropped local subscribers. Alternatives: Exactly-once promise; transient bus triggers; outbox+dedup.

Recommended: Durable admission/leases; opt-in bounded retries; later outbox at-least-once triggers. Reasons: Crash-aware and realistic about external side effects. Trade-offs: Producer transaction hooks and uncertain-effect reconciliation.

Security: Fenced broker and stable operation IDs; no silent paid resend. Operations: Dead-letter queue and manual duplicate-risk acknowledgement. Dependencies: IMP07/IMP16; T-CRASH/T-DUPLICATE. Approval: **PROPOSED — awaiting owner review; no approval recorded**.

### D09 — Public SDK authority
Existing evidence: E23/E25 shared transports; E09 coarse key scope. Alternatives: One SDK exposes all admin/worker ops; browser-safe module; separate future admin package.

Recommended: Five bounded public methods; dashboard owner APIs; defer admin package. Reasons: Matches client runtime and avoids privileged keys in applications. Trade-offs: No SDK list/log/deploy methods; owners use dashboard management surface.

Security: Exact functions scopes and actor-owned result filtering. Operations: Same wire fixtures for npm/Flutter, additive minor release later. Dependencies: IMP10/IMP11; Q08. Approval: **PROPOSED — awaiting owner review; no approval recorded**.

### D10 — Quota, logging and operational cost
Existing evidence: E27 module-specific observability; E31 unmeasured capacity. Alternatives: Unlimited work/logs; Kubernetes autoscaling immediately; bounded pools.

Recommended: Hard admission/runtime/log caps, measured slot sizing and structured bounded logs. Reasons: Protect existing services and make cost reviewable. Trade-offs: No SLA/billing commitments until measurements.

Security: DoS budgets, redaction, no sensitive payload by default. Operations: No new SaaS initially; operator ownership/alerts must be assigned. Dependencies: IMP12; Q02/Q05. Approval: **PROPOSED — awaiting owner review; no approval recorded**.

### D11 — HTTP behavior and triggers
Existing evidence: E02/E03 platform JSON APIs; no Functions HTTP ingress. Alternatives: Raw HTTP arbitrary headers/custom domains; JSON invoke first.

Recommended: First release JSON invoke with key/user policy; later signed trigger ingress H01. Reasons: Keeps SDK envelope and limits; durable trigger integration explicit. Trade-offs: No streaming/raw HTTP/custom domains in initial release.

Security: Raw-body HMAC, replay window, event dedup; provider adapters separately qualified. Operations: Trigger secrets/version rotation and signature failure monitoring. Dependencies: IMP08/IMP16; Q09. Approval: **PROPOSED — awaiting owner review; no approval recorded**.

### D12 — Runtime reuse and cold starts
Existing evidence: No verified Functions process pool or isolation measurements. Alternatives: Cross-tenant warm reuse; same-deployment reuse; fresh sandbox.

Recommended: Fresh sandbox per invocation, verified read-only artifact/image cache only. Reasons: Minimize state/credential leakage for initial release. Trade-offs: Higher cold-start/compute cost; measure before warm optimization.

Security: No tenant process-state cache sharing. Operations: Later warm reuse requires new ADR and zeroization tests. Dependencies: IMP04/IMP12; T-ISOLATION/T-PERFORMANCE. Approval: **PROPOSED — awaiting owner review; no approval recorded**.

## Preparation versus authorization
All12decision analyses are documentation-complete. ARCHITECTURE_DECISION_INVENTORY.json includes decision criteria, required evidence and separate authorization_status pending. Current user authorized finishing engineering preparation, not selecting an infrastructure purchase, qualifying a sandbox or releasing code.

## Implementation authorization record — 2026-12-11

Owner authorizes isolated worktree implementation using the existing blueprint, PostgreSQL orchestration, separate build/run planes and qualified microVM target, all five final languages and native service/SDK integration. No downgrade to host or ordinary container hostile execution is approved. Actual nonproduction host, storage/key custody, retention/operator budget and measured SLO decisions remain unevidenced pending qualification. No blanket closure of D01–D12 or Q01–Q13 is implied.

## Owner current-infrastructure continuation — 2026-12-11

Owner retains the existing Contabo VPS for the remainder of this month, with future KVM-capable infrastructure planned. No purchase, subscription upgrade, isolation downgrade or Production execution is authorized. Complete independent software now; explicitly isolated test workers qualify orchestration only. Production execution fails closed without qualified workers. Future activation is provisioning/configuration plus actual security and five-language lifecycle acceptance, not an API/SDK redesign. Read-only VPS investigation is already reconciled; do not repeat it without new evidence. Development/Staging require verified targets and isolated data; coordinated integration and owner release approval still precede deployment or publication.
