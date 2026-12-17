# End-to-end Functions lifecycle

Updated 2026-12-06. Architecture proposal for owner review; no Functions feature has been implemented or runtime-verified. Existing claims are classified explicitly; all unqualified design requirements below are PROPOSED.

## Lifecycle specification
Existing prerequisites: project create/update and owner identity are E04–E06; everything from opening Functions onward is proposed. Environment selection means choosing a project with the intended environment, not a new environment switcher.

| Steps | Success path | Failure / recovery |
|---|---|---|
| 1–3 | Create/select owned active project, confirm environment badge, open Functions sidebar | Missing ownership gives nonrevealing 404; archived project denies mutation; Functions capability absent shows unavailable |
| 4–8 | Create function draft, select approved runtime definition, upload/write source, set entry point and locked dependencies | Unknown runtime/invalid entry/unsafe archive rejects before build; keep last valid draft |
| 9–10 | Set nonsecret env, secret references, broker service grants, invocation policy and bounded resources in immutable configuration revision | Reserved env name, unavailable secret, excess permission or quota rejects; never echo secret |
| 11–16 | Validate immutable source, create build, isolated dependency/build steps, compute digest, verify artifact and persist immutable version | Validation/build failure preserves logs; bad digest quarantines object; no version becomes deployable |
| 17–19 | Create deployment from successful version + config snapshot; isolated readiness probe; CAS activate pointer | Probe failure leaves previous pointer; stale expected generation produces 409; no automatic last-writer-wins |
| 20–23 | Authorized invoke, tenant/subject/function policy checked, quotas reserved, execution and durable job committed together | Bad auth 401/403; invisible resource 404; saturation 429; disabled 409; no partial job |
| 24–26 | Lease assigned, manifest verified, sandbox runs one input, broker grants controlled service calls, response stored and returned | OOM/crash/timeout classified; sync disconnect does not imply cancellation; retry only if explicitly eligible |
| 27–29 | Bounded logs and aggregate measurements persisted with execution/build/deployment correlation; owner inspects history | Log loss/truncation is visible; permission filters hide other subjects; do not turn monitoring failures into unauthorized retries |
| 30 | Update creates new source/build/version/config/deployment; activate, rollback, disable or tombstone/delete | Invalid rollback is rejected; disabled function cannot admit new work; purge waits for drains and retention |

```mermaid
sequenceDiagram
 participant D as Developer
 participant A as Control API
 participant P as PostgreSQL
 participant B as Builder
 participant R as Runner
 D->>A: create + source + config
 A->>P: persist validated source/build job
 B->>A: private claim build lease
 B->>B: isolated build and artifact attestation
 B->>A: complete (lease token + digest)
 A->>P: immutable version
 D->>A: deployment + activate(expected_generation)
 A->>P: CAS active pointer + audit
 D->>A: invoke(mode, idempotency key)
 A->>P: quota + execution + job transaction
 R->>A: claim execution lease
 R->>R: verify artifact, start sandbox
 R->>A: fenced result
 A->>P: terminal result + usage; release reservation
 A-->>D: sync outcome or async accepted ID
```

```mermaid
stateDiagram-v2
 [*] --> draft
 draft --> building
 building --> build_failed
 build_failed --> building: new build request
 building --> version_ready
 version_ready --> deployment_preparing
 deployment_preparing --> deployment_failed
 deployment_preparing --> deployment_ready
 deployment_ready --> active: compare and swap
 active --> superseded: another deployment activated
 superseded --> active: explicit rollback activation
 active --> disabled: disable function
 disabled --> active: enable plus valid active deployment
 disabled --> deleting
 deleting --> deleted: drain then purge
```

Build/deployment/function states are distinct entities; the overview diagram combines their progression only for explanation. Formal execution states: queued → leased → running → succeeded|failed|timed_out|canceled|dead_letter; leased/running → retry_wait → queued only under retry eligibility; unknown lost-worker side effects set attempt outcome uncertain. Terminal execution never reopens; manual retry creates a new execution linked to original.

## Invocation modes
Synchronous: same durable admission as async; wait at most 20s including queue/boot/run. Terminal success returns 200; accepted but not finished returns 202 with execution handle, including when the server wait window expires. The SDK returns a discriminated completed/accepted outcome. A function failure returns HTTP 200 with failed execution outcome; infrastructure/auth failures use error envelopes. Request-specific timeout never restarts execution.

Asynchronous: respond 202 only after durable commit. Execution deadline begins at admission and is 30s by default, at most 60s; queue age may exhaust it before execution. Default max attempts 1; opt-in idempotent work at most 3 within the same absolute deadline.

HTTP: first release POST application invoke path, JSON input/output, mandatory key and user/function policy. No arbitrary public URL, raw headers, cookies or status passthrough. Later signed provider HTTP triggers require raw-body signature validation, replay window, request-size/time bounds and durable ingestion before acknowledgement. Manual dashboard invocation uses owner session through management endpoint, records actor and cannot bypass grants or limits.

Schedules: later cron + IANA timezone, default UTC. Compute occurrence key from scheduled UTC instant; fall-back DST runs each distinct instant, skipped local times do not run. Misfires coalesce to at most one latest occurrence within 5 min; overlap defaults skip, explicit queue allowed within quota. Record skipped/coalesced deliveries. Database transaction inserts delivery + execution + advances schedule cursor.

Events: later transactional outbox per producer, stable event_id, at-least-once delivery and consumer deduplication. Project and environment from trusted outbox row. Origin execution ID and depth <= 3 prevent self-trigger storms. Delivery history is first-class; source mutation must not depend on a remote Functions worker being up.

## Cancellation, rollback and removal
Cancel queued work atomically terminalizes and releases quota. Running cancel sets cancel_requested_at, revokes broker grant, signals sandbox, then force kills after 2s. Completion/cancel race resolved with one fenced terminal CAS: first committed terminal state wins. Side effects already committed remain. Cancellation API returns 202 while termination is pending; repeated request returns same state.

Rollback is a new deployment referring to a prior verified artifact/config snapshot, followed by activation at expected generation; validate current runtime revocation, secrets, permission ceilings and environment. No re-use of expired plaintext credentials. Disable serializes with admission on function row, increments policy epoch and enqueues cancellation. Re-enable does not resurrect canceled jobs. Delete tombstones, disables triggers, drains leases and returns operation handle; source/artifact reference cleanup waits for reachability checks and retention. Project deletion needs a future pre-delete drain integration: do not cascade past live workers.

## Finalized lifecycle acceptance
REQUIREMENT_INVENTORY.json LIFE01–LIFE40 specifies success/failure/recovery/state/security/acceptance mappings for every lifecycle. Runtime keys/upgrades and generic per-physical-attempt lease_id follow25; deadline telemetry/recovery follows26. Project deletion overrides normal tenant retention and preserves current cleanup-incomplete semantics per24. Each phase remains unimplemented until its future tests pass.
