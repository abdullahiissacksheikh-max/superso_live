# Dependency-aware implementation roadmap

17 implementation tasks. Status comes from IMPLEMENTATION_TASK_INVENTORY.json; assignment and evidence are in ../work/initiatives/SUPERSO-FUNCTIONS/TASK_EXECUTION.json. Current owner authorization is recorded in MISSION_STATUS.json; historical research completion is separate. Preserve decision/infrastructure/review gates. IMP14 is first release only; IMP17 requires IMP14,IMP15,IMP16.
| Task | Objective | Dependencies | Status |
|---|---|---|---|
| IMP01 | Approve architecture, scope and operating model | none | in-progress |
| IMP02 | Schema and tenant-aware control plane | IMP01 | in-progress |
| IMP03 | Private artifact and secret services | IMP02 | in-progress |
| IMP04 | Worker identity and runtime isolation infrastructure | IMP01, IMP03 | in-progress |
| IMP05 | Node and TypeScript build engine | IMP02, IMP03, IMP04 | in-progress |
| IMP06 | Deployment and rollback engine | IMP05 | in-progress |
| IMP07 | Execution, broker and recovery engine | IMP06 | in-progress |
| IMP08 | Public API contract and existing-service integration | IMP07 | in-progress |
| IMP09 | Dashboard integration | IMP08 | in-progress |
| IMP10 | npm integration | IMP08 | in-progress |
| IMP11 | Flutter integration | IMP08 | in-progress |
| IMP12 | Observability, quotas and operational readiness | IMP07 | in-progress |
| IMP13 | Independent security and end-to-end QA | IMP09, IMP10, IMP11, IMP12 | in-progress |
| IMP14 | Controlled first release | IMP13 | pending |
| IMP15 | Additional Go/Python/Dart runtimes | IMP07, IMP12 | in-progress |
| IMP16 | Durable event, schedule and signed HTTP triggers | IMP08, IMP12 | in-progress |
| IMP17 | Final full-platform acceptance and handover | IMP14, IMP15, IMP16 | pending |

## IMP01 — Approve architecture, scope and operating model
Objective: Approve architecture, scope and operating model.
Scope: Research19/20 + owner decision record.
Dependencies: .
Source modules: Research19/20 + owner decision record.
Database: None.
Api: Approve first-release endpoint subset.
Sdk: Approve additive module plan.
Dashboard: Approve existing-token integration.
Security: Resolve D02/Q01–Q05; name independent reviewers.
Tests: Static21 review.
Acceptance: Owner records choices/limits/retention, operator and funding; no silent approval.
Rollback: Keep Functions disabled; revise proposal.
Approvals: Owner architecture approval in a separate implementation mission.
Status: in-progress.

## IMP02 — Schema and tenant-aware control plane
Objective: Schema and tenant-aware control plane.
Scope: backend/internal/modules/functions/{model,dto,repository,service,handler,routes,migrations}; future main registration.
Dependencies: IMP01.
Source modules: backend/internal/modules/functions/{model,dto,repository,service,handler,routes,migrations}; future main registration.
Database: Core31 entities subset with dependencies from08.
Api: M01–M12,M19–M23,M48–M60 except worker-dependent mutations return unavailable.
Sdk: None yet.
Dashboard: None yet.
Security: Owner/ancestor/env guards; safe project relabel/delete integration.
Tests: T-UNIT,T-DB,T-AUTH,T-TENANT.
Acceptance: Fresh/upgrade fixtures pass; no source changes outside approved integration scope; all mutations audited.
Rollback: Disable Functions route flag; preserve additive tables; no down-migration deletion.
Approvals: Owner approves migration application to disposable target; shared-stage application separately.
Status: in-progress.

## IMP03 — Private artifact and secret services
Objective: Private artifact and secret services.
Scope: functions artifact gateway, vault resolver, signing service and backup tooling.
Dependencies: IMP02.
Source modules: functions artifact gateway, vault resolver, signing service and backup tooling.
Database: objects,secrets,secret_versions,secret_refs; encrypted key metadata.
Api: M09,M48–M54,M62; W05–W08,W11.
Sdk: No client secret reads.
Dashboard: Write-only secret workflow later.
Security: Dedicated keys, scoped streams, archive validation, signature/digest verification.
Tests: T-SEC,T-BUILD,T-RECOVERY.
Acceptance: Wrong tenant/digest/lease fails; secret value never persisted in logs/artifacts; restore preserves revocation.
Rollback: Deny new object/secret operations; quarantine uncertain uploads.
Approvals: Owner approves key custody, backup/retention and storage backing.
Status: in-progress.

## IMP04 — Worker identity and runtime isolation infrastructure
Objective: Worker identity and runtime isolation infrastructure.
Scope: new private worker-control executable, builder and runner supervisor skeletons, deployment templates.
Dependencies: IMP01, IMP03.
Source modules: new private worker-control executable, builder and runner supervisor skeletons, deployment templates.
Database: workers + lease fields/jobs.
Api: W01–W04,W10–W12 guarded private listener.
Sdk: None.
Dashboard: No public runtime advertised yet.
Security: MicroVM qualification; cert/pool isolation; guest host-denial tests.
Tests: T-ISOLATION,T-SEC,T-RESOURCE,T-NETWORK.
Acceptance: Independent review verifies controls on approved host; no public routing to worker APIs.
Rollback: Stop pools, revoke worker certs/epochs, disable admissions.
Approvals: Owner infrastructure/security approval and independent security reviewer.
Status: in-progress.

## IMP05 — Node and TypeScript build engine
Objective: Node and TypeScript build engine.
Scope: runtime registry/node adapters, isolated builder, artifact attestation.
Dependencies: IMP02, IMP03, IMP04.
Source modules: runtime registry/node adapters, isolated builder, artifact attestation.
Database: sources,builds,versions,jobs,logs.
Api: M13–M20,W05–W08.
Sdk: None.
Dashboard: Build API ready for later UI.
Security: No user scripts/native deps; registry proxy; immutable signed artifacts.
Tests: T-BUILD,T-RUNTIME,T-LANG-JAVASCRIPT,T-LANG-TYPESCRIPT (build portion).
Acceptance: Locked isolated build creates verifiable version; bad dependencies fail safely.
Rollback: Disable runtime/build admissions; retain last valid versions.
Approvals: Runtime digest qualification review.
Status: in-progress.

## IMP06 — Deployment and rollback engine
Objective: Deployment and rollback engine.
Scope: deployment service, readiness jobs, activation CAS and reconciler.
Dependencies: IMP05.
Source modules: deployment service, readiness jobs, activation CAS and reconciler.
Database: deployments,configurations,active pointers and audit.
Api: M24–M31,M61.
Sdk: None.
Dashboard: Prepare/activate/rollback contract.
Security: Readiness has no real service secrets; revoked digest/config rejected.
Tests: T-DEPLOY,T-ROLLBACK,T-CONCURRENCY.
Acceptance: Failed readiness leaves active deployment; one generation wins; rollback revalidates.
Rollback: Feature flag prevents activation; reactivate known safe retained deployment.
Approvals: Owner approves deployment behavior; no production activation yet.
Status: in-progress.

## IMP07 — Execution, broker and recovery engine
Objective: Execution, broker and recovery engine.
Scope: admission scheduler, execution supervisor, broker adapters, lease reconciler.
Dependencies: IMP06.
Source modules: admission scheduler, execution supervisor, broker adapters, lease reconciler.
Database: executions,attempts,jobs,reservations,usage,service_operations,dead_letters,idempotency.
Api: M32–M38,A01–A04,W01–W04,W09–W12.
Sdk: Wire fixtures stable for both clients.
Dashboard: Execution states ready for later UI.
Security: Exact scopes; actor filtering; epoch checks; limited DB/storage/realtime grants.
Tests: T-INTEGRATION,T-CRASH,T-CANCEL,T-RETRY,T-TIMEOUT,T-RESOURCE.
Acceptance: Durable202; correct200/202; stale leases fail; uncertain effects not blindly repeated; bounded fair queues.
Rollback: Stop admissions, revoke capabilities, drain/kill; preserve metadata for reconciliation.
Approvals: Security review of principal/broker scopes before enabled adapters.
Status: in-progress.

## IMP08 — Public API contract and existing-service integration
Objective: Public API contract and existing-service integration.
Scope: functions routes + apikey validator/policy/types; project lifecycle hooks.
Dependencies: IMP07.
Source modules: functions routes + apikey validator/policy/types; project lifecycle hooks.
Database: Outbox deferred; lifecycle drain references.
Api: All first-release M/A/W inventory; H and later trigger APIs unavailable.
Sdk: Contract fixtures for five methods.
Dashboard: API client types generated/reviewed.
Security: CSRF/origin and exact-scope compatibility; default-deny legacy keys.
Tests: All first-release T-API-*,T-AUTH,T-TENANT,T-COMPAT,T-REG-*.
Acceptance: Approved OpenAPI parity, full auth matrix, legacy services unchanged.
Rollback: Disable Functions routes; preserve original key hierarchy and old wire contracts.
Approvals: Owner approves explicit additive scopes and API contract.
Status: in-progress.

## IMP09 — Dashboard integration
Objective: Dashboard integration.
Scope: frontend pages/projects/functions, components/functions, services/functions.service.ts; future ProjectLayout/router edits.
Dependencies: IMP08.
Source modules: frontend pages/projects/functions, components/functions, services/functions.service.ts; future ProjectLayout/router edits.
Database: None.
Api: M01–M62 per UI matrix; later capabilities disabled.
Sdk: No SDK dependency.
Dashboard: UI01–UI20; no fake trigger success.
Security: No secrets in cache; hostile text escaped; server ownership authoritative.
Tests: T-UI,T-E2E dashboard portion.
Acceptance: Every screen/state/keyboard/theme/narrow view verified; mutations match backend state.
Rollback: Hide Functions navigation/route flag without altering existing services.
Approvals: Owner UX review of concrete preview.
Status: in-progress.

## IMP10 — npm integration
Objective: npm integration.
Scope: supersosdk/src/functions, root index and additive transport fixes.
Dependencies: IMP08.
Source modules: supersosdk/src/functions, root index and additive transport fixes.
Database: None.
Api: A01–A04.
Sdk: Five methods in10; type exports/docs/examples.
Dashboard: No direct effect.
Security: No management/internal surfaces; signal+timeout compose.
Tests: T-NPM,T-COMPAT.
Acceptance: Five exact mappings build/typecheck/test/package dry-run; no publication.
Rollback: Revert optional module release; keep API backward compatible.
Approvals: Owner package release approval separately.
Status: in-progress.

## IMP11 — Flutter integration
Objective: Flutter integration.
Scope: superso_flutter_sdk/lib/src/functions and root exports.
Dependencies: IMP08.
Source modules: superso_flutter_sdk/lib/src/functions and root exports.
Database: None.
Api: A01–A04.
Sdk: Five methods in11, decoders and Future models.
Dashboard: No direct effect.
Security: Public scopes only; explicit cancellation distinction.
Tests: T-FLUTTER,T-COMPAT.
Acceptance: Mobile/web/desktop builds and wire fixtures pass; existing clients unchanged.
Rollback: Revert optional module release; keep API backward compatible.
Approvals: Owner package release approval separately.
Status: in-progress.

## IMP12 — Observability, quotas and operational readiness
Objective: Observability, quotas and operational readiness.
Scope: functions metering/logging/reconciler and operator dashboards/runbooks.
Dependencies: IMP07.
Source modules: functions metering/logging/reconciler and operator dashboards/runbooks.
Database: logs,usage_daily,audit,quotas,operations,cleanup.
Api: M30,M31,M55–M61,W03.
Sdk: Safe status/errors only.
Dashboard: Metrics,usage,audit and incomplete logs.
Security: Bounded logs/redaction; backup revocation consistency.
Tests: T-PERFORMANCE,T-CONCURRENCY,T-RECOVERY,T-RESOURCE.
Acceptance: Measured pool capacity, approved budgets/alarms, restore rehearsal and teardown evidence.
Rollback: Lower ceilings/stop admission; retain audit and active artifacts.
Approvals: Owner/operator signs measured limits and incident ownership.
Status: in-progress.

## IMP13 — Independent security and end-to-end QA
Objective: Independent security and end-to-end QA.
Scope: Isolated acceptance fixtures; no feature expansion.
Dependencies: IMP09, IMP10, IMP11, IMP12.
Source modules: Isolated acceptance fixtures; no feature expansion.
Database: Verification fixtures only.
Api: All first-release endpoints.
Sdk: Both clients against same release candidate.
Dashboard: Real browser candidate preview.
Security: Independent SEC01–SEC12 review.
Tests: T-SEC,T-ISOLATION,T-E2E,T-REG-*,all required cases.
Acceptance: Independent report with exact candidate digests; zero unresolved critical/high defects; all mandatory criteria evidenced.
Rollback: Return candidate to implementation; no release.
Approvals: Independent reviewer sign-off; no fabricated evidence.
Status: in-progress.

## IMP14 — Controlled first release
Objective: Controlled first release.
Scope: Release manifest, signed artifacts, staged rollout/rollback runbook.
Dependencies: IMP13.
Source modules: Release manifest, signed artifacts, staged rollout/rollback runbook.
Database: Approved additive migrations after restore/preflight.
Api: Only qualified first-release capabilities exposed.
Sdk: Owner-approved package versions/publication.
Dashboard: Owner-approved feature flag rollout.
Security: Kill switch, operator response and public boundary approved.
Tests: Controlled isolated-stage acceptance then authorized rollout evidence.
Acceptance: Explicit release authorization and measured stage acceptance; release manifest matches tested digests.
Rollback: Stop admissions, revoke affected grants; restore known safe artifact pointer; no destructive down migrations.
Approvals: Separate owner authorization for shared data migration, deployment and each publication.
Status: pending.

## IMP15 — Additional Go/Python/Dart runtimes
Objective: Additional Go/Python/Dart runtimes.
Scope: Runtime adapters/toolchains and dependency profiles in05.
Dependencies: IMP07, IMP12.
Source modules: Runtime adapters/toolchains and dependency profiles in05.
Database: Runtime registry definitions only.
Api: No public API redesign.
Sdk: Existing generic clients unchanged.
Dashboard: Runtime picker lists only newly qualified definitions.
Security: Native ABI/hook restrictions; per-image isolation requalification.
Tests: T-RUNTIME,T-LANG-GO,T-LANG-PYTHON,T-LANG-DART,T-ISOLATION.
Acceptance: Each runtime independently passes full lifecycle and negative/security cases before list enablement.
Rollback: Disable new runtime digest; retain prior deployment metadata.
Approvals: Owner runtime enablement after qualification; can run before IMP14 if included in release scope.
Status: in-progress.

## IMP16 — Durable event, schedule and signed HTTP triggers
Objective: Durable event, schedule and signed HTTP triggers.
Scope: producer transaction outbox hooks per service, dispatcher, scheduler, signed ingress.
Dependencies: IMP08, IMP12.
Source modules: producer transaction outbox hooks per service, dispatcher, scheduler, signed ingress.
Database: triggers,schedules,deliveries,outbox and deadletters; semantic producer transaction integration.
Api: M39–M47,H01.
Sdk: Public five methods unchanged.
Dashboard: Enable UI12/UI13 only with qualified producer.
Security: Signature/replay/recursion and paid-effect safeguards.
Tests: T-DUPLICATE,T-NETWORK,T-RETRY,T-REG-*,later T-API-*.
Acceptance: Producer crash atomicity; at-least-once/dedup/DST semantics evidenced; no claim every service automatically compatible.
Rollback: Disable triggers/scheduler ingress, retain outbox for audited reconciliation.
Approvals: Owner approves each producer extension; independent event/security review.
Status: in-progress.

## IMP17 — Final full-platform acceptance and handover
Objective: Prove complete Functions scope after initial release, all five languages and triggers.
Scope: Final candidate, isolated full-stack qualification, independent review, complete operator/SDK/dashboard handover.
Dependencies: IMP14, IMP15, IMP16.
Source modules: Future acceptance runners and docs; all implemented integration modules.
Database: Fresh+upgrade+restore tests of all31 entities and every constraint; no unapproved shared migration.
Api: All79 operations including later trigger paths; exact method/path/ID parity.
Sdk: Both5-method clients against all5 language runtime adapters.
Dashboard: All20 workflows and7states, including live trigger/schedule controls.
Security: Requalify hostile isolation, lease/broker/secret controls and all producer/egress boundaries.
Tests: ALL test inventory cases including T-PLATFORM-FULL, all language, trigger, regression and operations cases.
Acceptance: Every final-scope case passes against exact candidate digests; independent security+QA sign-off; all5 languages and authenticated HTTP/manual/sync/async/event/schedule flows; no unresolved mandatory criteria; first-release flag alone is insufficient.
Rollback: Disable new triggers/runtime digests and admissions; retain tested safe deployment; reconcile uncertain effects; no destructive down-migration.
Approvals: Independent final platform acceptance; separate owner authorization for any deployment, publication, infrastructure spend or shared migration.
Status: pending.
