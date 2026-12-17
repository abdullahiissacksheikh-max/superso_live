# M31 read-only retention planner — concrete source proposal

Status: approval requested for source authoring only. No implementation files, tests, migrations, module queries or tool probes were run. This refines [the initial gap report](RETENTION_CLEANUP_GAP_RECONCILIATION.md); it does not close the missing retention consumer.

Proposed files, neither created:

- `backend/internal/modules/functions/control/retention_plan.go`
- `backend/internal/modules/functions/control/retention_plan_test.go`

Types and the method live in the new Go file. No public endpoint, wire DTO, SDK method, table, main registration or worker loop changes.

## Approved basis

- [Chapter 06, state machines/activation](../../../SUPERSO_FUNCTIONS_RESEARCH/06_BUILD_AND_DEPLOYMENT_ENGINE.md#state-machines-and-activation), lines23–29: a version exists after a successful attested build, numbers are monotonic/unique per function, retain the last5 successes plus active/in-flight references, never delete reachable artifacts; object removal is asynchronous/idempotent. Superseded artifacts have a30-day minimum.
- [Chapter 08, functions_objects](../../../SUPERSO_FUNCTIONS_RESEARCH/08_DATABASE_SCHEMA.md#functions_objects), lines82–100: **`unreferenced_at` already exists**, nullable; source/artifact retention is after unreference. Native current source also declares it in `backend/internal/modules/functions/migrations/001_native_schema.sql:66`, with index `functions_c024` at1042. No live database was queried. This supersedes the initial report's unreviewed age-schema hypothesis; no new age column is proposed.
- [Chapter 08, functions_versions](../../../SUPERSO_FUNCTIONS_RESEARCH/08_DATABASE_SCHEMA.md#functions_versions),143–159: immutable successful version output, last5 successes plus active/in-flight. Deployments276 retain active/in-flight plus last5, others30d; executions304 retain input/result7d, metadata30d. A historical FK does not by itself resolve perpetual byte retention.
- [M30/M31](../../../SUPERSO_FUNCTIONS_RESEARCH/09_API_ENDPOINTS_CONTRACT.md#m30--get-retention-policy),469–492, and OpenAPI `RetentionPut`: exact `unreferenced_days`7..90 and `successful_versions`2..20, safe cleanup enqueue. M60,847–856, is an operation read, not execution authority. Existing operation states are pending/draining/purging/succeeded/failed; no invented planned state.
- [Chapter 24 project deletion](../../../SUPERSO_FUNCTIONS_RESEARCH/24_COMPATIBILITY_INTEGRATION_MAP.md#physical-project-deletion-takes-precedence-over-normal-retention),25–28: physical project deletion overrides ordinary retention under separate archive/drain/purge rules. [Chapter26](../../../SUPERSO_FUNCTIONS_RESEARCH/26_INFRASTRUCTURE_OPERATIONS_QUALIFICATION.md#retention-restore-and-owner-gates) OP04/OP09 and28–29 keep operational erasure/restore/backup/legal qualification separate from this metadata software.

## Exact internal call and bounds

`(*control.Store).PlanRetentionCleanup(ctx, p Principal, operationID uuid.UUID, options RetentionPlanOptions) (RetentionPlan,error)`.

Options are explicit: `Limit`1..100; `BeforeVersionNumber`0 for first page or positive for continuation; `ExpectedStamp`nil for first page and required for continuation. Negative numbers, mismatched pairing or malformed stamp deny. No caller-supplied function/environment or arbitrary filter. Principal/current project owner and environment are checked on every call, even continuation; function comes from the operation's resource ID. No fake owner, service credential or authorization-by-stamp.

Use a10-second context maximum preserving a shorter caller deadline,3-second lock timeout and existing project→function→operation ordering. The transaction needs row-lock capability but executes SELECTs only. Require current active/unarchived project, no project-delete fence, live non-deleting function, exact tenant/resource `retention_cleanup` operation in pending state. Other kind/state rejects. No claim, audit, policy, quota, operation status, reference, version or byte mutation.

Read the **latest current** stored function policy, because queued operations contain a function ID rather than a policy revision. Reuse `storedRetention`: untouched{} resolves30/5 without rewriting; corruption fails closed. Bound the raw policy to512bytes before transferring it, sufficient for the canonical two-field policy. Never resurrect an older queued request's policy.

Page versions by immutable `number DESC`, strict `< BeforeVersionNumber`, limit+1 (maximum101) to detect more. Numbers, not timestamps, determine ordering. Recompute the global protected successful window on every page, independent of the page boundary: newestN scoped version rows with matching native build ancestry and `build.state='succeeded'`, where N is the current2..20 policy. This is native success metadata, not renewed artifact/host qualification. Runtime revocation must not silently discard retained history. Non-success metadata cannot consume that window; invalid ancestry fails closed.

## Bounded result, internal only

| Field | Exact content |
|---|---|
| ProjectID, Environment, FunctionID, OperationID | Current scoped UUIDs/known logical environment |
| OperationState | Literal pending; no completion claim |
| ObservedAt | Current SQL clock normalized UTC |
| EffectivePolicy | Existing two-field Retention value |
| Stamp | IDs/environment, generation, policy epoch, SHA256 of canonical effective policy, max version number (or0), SHA256 of ordered successful-window IDs/numbers/build metadata |
| ProtectedSuccessfulVersionIDs | Ordered array0..20 |
| Versions | Array0..Limit with row schema below |
| HasMore, NextBeforeVersionNumber | From the extra row; next is last returned number, no subtraction, omitted unless more |
| ReferenceEvaluation | Literal partial |
| AgeEvaluation | Literal not_evaluated |

There is **no deletion eligibility/can-delete field**. Fixed IDs, enums and scalars bound internal serialized size to128KiB. No storage key, payload, manifest, signature/proof, secret, configuration value, credential or worker-private data is queried/returned.

Each version row has VersionID/BuildID/ArtifactObjectID, positive Number, BuildSuccessMetadata, optional stored object `unreferenced_at`, Protection, KnownReasons and UnknownChecks. Stored timestamp is unverified metadata, not a claim of current unreachability or a usable continuous-age epoch. Invalid/nonfinite/future timestamps fail closed; no substitution with created_at and no cutoff comparison here.

`Protection` is only `protected` or `unknown`. KnownReasons is a deterministic subset, in this order:

1. `successful_version_window`
2. `active_deployment`
3. `preparing_or_ready_deployment`
4. `nonterminal_execution`

The function's active pointer protects even while the function is disabled. Current preparing/ready deployments, including a rollback candidate, protect their version. Queued/leased/running/retry_wait executions protect their pinned deployment's version. Any such positive reason means protected. No positive reason means **unknown**, never unreachable/unreferenced/eligible.

Every row retains these explicit incomplete checks: `reference_graph_partial`, `unreference_epoch_unverified`, `physical_settlement_not_checked`. Historical superseded deployment metadata alone does not resolve strong/weak retention. Source/build relations, retained rollback semantics, dedup aliases, outbox/broker/logs, physical leases, unsettled reservations and holds are not replaced by a guessed oracle.

A continuation stamp must match fresh generation/epoch/effective policy/version head/successful window and scope; otherwise conflict/restart. It is not signed authority. Direct-reference observations remain fresh per page, not a claim of a complete reference graph frozen across pages. Any future destructive action needs its own fresh qualified check.

## Remaining full-consumer work

| Work | Can proceed without held source? |
|---|---|
| This scoped planner and pure protect-window evaluator; bounded current-policy/version/direct-reference SQL | Yes, after root source release; no custody/oracle/proof interface needed |
| Later bounded pending-operation discovery and SQL-only plan loop | Yes, separately scoped; leave operations pending, no fabricated claim or physical progress |
| Age arithmetic using approved `unreferenced_at` | Software work once minimum-policy semantics are resolved; arithmetic alone does not verify epoch maintenance |
| Actual reference withdrawal/reintroduction maintenance and admission interlock | Needs the approved native graph/writer contract and relevant source release; do not infer implementation absence or add a new age table |
| Complete strong/weak graph, retained rollback, dedup, live physical leases, unsettled charges/holds | Genuinely depends on currently unavailable/held reachability/oracle work; no replacement interface or fixture reconstruction |
| Actual byte erasure, authenticated proof, ledger settlement, reconciliation after partial failure | Needs existing qualified custody/proof/settlement contracts and source release; no fake provider, queued-delete success or invented proof wire |
| Durable consumer claim/progress/retry/async idempotence and service composition | Separate concrete software contract; M60's pending projection is not that protocol. Do not assume a new table is required before examining an approved contract |
| Actual guest/host/storage/restore/backup/stage qualification | Separate operational gates; not blanket blockers to planner/evaluator/SQL development |

One exact future-consumer policy issue remains: chapter06 says superseded artifacts30d minimum, while M31 accepts7..90. Root must define per-kind floor/override interpretation or amend the contract before physical eligibility. This planner reports configured policy only; it does not silently pick an erasure threshold. No owner interruption is required for the read-only source slice.

## Acceptance after source release

Authored cases must cover current owner/environment/kind/resource/state/archive/delete-fence isolation; latest policy for an older queued operation;{} default without writes; bounded corruption rejection;1/100 page edges and+1/number gaps/reversed timestamps;2/20 windows and revoked-runtime/non-success metadata; each known positive reason and all unknown outcomes; no age-from-created_at shortcut; policy/generation/epoch/head/window changes between pages; unchanged operation/audit/quota/version/object rows and no bytes touched.

Use the independently accepted explicit recovery-ledger fixture only after helper/module verification and root's exact release. No tests or held module query have run. Independent source review precedes any bounded functional verification. Full M31 consumer/erasure/OP/stage/release acceptance remains open.
