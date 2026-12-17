# Proposed database architecture

PROPOSED / UNAPPLIED. Generated from schema.proposed.json and DATABASE_CONSTRAINT_INVENTORY.json. 31 entities and290 explicit constraints. No migration/database test has run.

## Common rules
Every table declares its PK/timestamps below. Tenant tables have project_id/environment; global runtime/worker tables are operator-owned. FK constraints include tenant/environment and same-function/same-secret ancestry where appropriate; no implicit cross-tenant lookup. Public runtime keys map to internal registry UUIDs through unique runtime_key. Exact wire projections are in WIRE_DATABASE_PROJECTIONS.json.

Create all tables first, then all UNIQUE/CHECK constraints, then FKs (including deferred cycles), then indexes. illustrative_schema.sql is the exact generated DDL view. Future migration files must split that order at explicit dependency boundaries, run fresh/upgrade/restore fixtures and source conventions in02, then receive authorization before shared application. Startup runs migrations; do not boot API to inspect shared state.

Metadata retention is a minimum while referenced. Revoked secret payloads may be NULL only with purged_at and retained metadata. Function deletion honors ordinary retention; **physical project deletion overrides all tenant retention**, drains authority and removes every tenant Functions row/object before projects DELETE, as24 specifies. Internal cleanup failure preserves archived project and existing cleanup-incomplete retry behavior.

functions_job_leases is the universal physical-attempt identity; execution_attempt_id is execution-only, generic lease_id works for build/readiness too. Sealed claim replay lasts<=min(60s,lease expiry). Logs unique(lease_id,sequence), usage unique(lease_id,meter). Job current lease pointer is a mirror; immutable lease history provides retry metering and ordering.

Quota is one locked row per project, preserving reservations across environment labels. Project relabel is blocked while nondeleted Functions exist. Config retry_policy and grants are immutable snapshots; draft changes have no live effect. Activation reductions fence old authority; emergency disable/revoke is immediate.

Transaction gates: admission locks project/function/quota and atomically writes idempotency/execution/job/reservation/audit; activation CAS locks function and checks generation/runtime/env/config before pointer+audit; completion fences current lease and atomically terminalizes/meters/settles; outbox commits with producer domain mutation; cleanup clears function/secret active pointers and jobs.lease_id first, then removes reverse-FK dependents after all guests drain; ON DELETE RESTRICT is immediate even on a deferrable FK. Cross-service DB writes must use an approved shared transaction boundary, not sequential non-atomic calls.

Rollback is feature-disable or valid retained deployment reactivation, not destructive schema down migration. Failed migrations stop; forward-fix or isolated restore with explicit approval. Reconciler handles private-object quarantine/orphans and erasure/revocation journal before restored enablement. OP01–OP10 and T-DB/T-SCHEMA-SEMANTICS/T-RECOVERY define qualification.

## functions_runtimes
Qualified toolchain/image/adapter definitions and revocation status
Ownership: global/operator.
| Column | SQL type/default/nullability |
|---|---|
| `id` | `uuid PRIMARY KEY DEFAULT uuid_generate_v4()` |
| `created_at` | `timestamptz NOT NULL DEFAULT now()` |
| `updated_at` | `timestamptz NOT NULL DEFAULT now()` |
| `runtime_key` | `text NOT NULL` |
| `language` | `text NOT NULL` |
| `toolchain_version` | `text NOT NULL` |
| `image_digest` | `char(64) NOT NULL` |
| `adapter_digest` | `char(64) NOT NULL` |
| `os` | `text NOT NULL` |
| `arch` | `text NOT NULL` |
| `protocol` | `text NOT NULL` |
| `capabilities` | `jsonb NOT NULL` |
| `status` | `text NOT NULL` |
| `family` | `text NOT NULL` |
States: qualified → disabled|revoked. Retention/deletion: Retain referenced definitions indefinitely; revoke instead of delete.
Constraints: C001, C002, C003. Verification: T-DB, T-SCHEMA-SEMANTICS and entity requirement mappings.

## functions_workers
Trusted pool identity, certificate binding and liveness
Ownership: global/operator.
| Column | SQL type/default/nullability |
|---|---|
| `id` | `uuid PRIMARY KEY DEFAULT uuid_generate_v4()` |
| `created_at` | `timestamptz NOT NULL DEFAULT now()` |
| `updated_at` | `timestamptz NOT NULL DEFAULT now()` |
| `pool` | `text NOT NULL` |
| `certificate_fingerprint` | `char(64) NOT NULL` |
| `capabilities` | `jsonb NOT NULL` |
| `last_heartbeat_at` | `timestamptz` |
| `revoked_at` | `timestamptz` |
| `state` | `text NOT NULL DEFAULT 'active'` |
States: registered → active → draining|revoked. Retention/deletion: 30d after revocation and no live lease.
Constraints: C004, C005, C006. Verification: T-DB, T-SCHEMA-SEMANTICS and entity requirement mappings.

## functions_functions
Project-owned function identity, policy epoch and active deployment pointer
Ownership: project + environment snapshot.
| Column | SQL type/default/nullability |
|---|---|
| `id` | `uuid PRIMARY KEY DEFAULT uuid_generate_v4()` |
| `created_at` | `timestamptz NOT NULL DEFAULT now()` |
| `updated_at` | `timestamptz NOT NULL DEFAULT now()` |
| `project_id` | `uuid NOT NULL` |
| `environment` | `text NOT NULL` |
| `name` | `varchar(63) NOT NULL` |
| `description` | `varchar(500) NOT NULL DEFAULT ''` |
| `runtime_id` | `uuid NOT NULL` |
| `enabled` | `boolean NOT NULL DEFAULT false` |
| `state` | `text NOT NULL` |
| `generation` | `bigint NOT NULL DEFAULT 0` |
| `policy_epoch` | `bigint NOT NULL DEFAULT 0` |
| `retention_policy` | `jsonb NOT NULL DEFAULT '{}'` |
| `active_deployment_id` | `uuid` |
| `deleted_at` | `timestamptz` |
States: draft → enabled|disabled → deleting → deleted. Retention/deletion: Tombstone/audit90d; purge private data7d after drain.
Constraints: C007, C008, C009, C010, C011, C012, C013, C014, C015, C016, C017. Verification: T-DB, T-SCHEMA-SEMANTICS and entity requirement mappings.

## functions_objects
Private content-addressed source, artifact, result and log object metadata
Ownership: project + environment snapshot.
| Column | SQL type/default/nullability |
|---|---|
| `id` | `uuid PRIMARY KEY DEFAULT uuid_generate_v4()` |
| `created_at` | `timestamptz NOT NULL DEFAULT now()` |
| `updated_at` | `timestamptz NOT NULL DEFAULT now()` |
| `project_id` | `uuid NOT NULL` |
| `environment` | `text NOT NULL` |
| `kind` | `text NOT NULL` |
| `storage_key` | `text NOT NULL` |
| `sha256` | `char(64) NOT NULL` |
| `size_bytes` | `bigint NOT NULL` |
| `state` | `text NOT NULL` |
| `manifest_sha256` | `char(64)` |
| `signing_key_id` | `text` |
| `unreferenced_at` | `timestamptz` |
States: quarantined → verified|rejected → deleting → deleted. Retention/deletion: Quarantine orphans24h; reachable objects retained; source30d/artifacts30d after unreference.
Constraints: C018, C019, C020, C021, C022, C023, C024, C025, C026. Verification: T-DB, T-SCHEMA-SEMANTICS and entity requirement mappings.

## functions_sources
Immutable source revision and validation evidence
Ownership: project + environment snapshot.
| Column | SQL type/default/nullability |
|---|---|
| `id` | `uuid PRIMARY KEY DEFAULT uuid_generate_v4()` |
| `created_at` | `timestamptz NOT NULL DEFAULT now()` |
| `updated_at` | `timestamptz NOT NULL DEFAULT now()` |
| `project_id` | `uuid NOT NULL` |
| `environment` | `text NOT NULL` |
| `function_id` | `uuid NOT NULL` |
| `object_id` | `uuid NOT NULL` |
| `manifest` | `jsonb NOT NULL` |
| `state` | `text NOT NULL` |
| `diagnostics` | `jsonb NOT NULL DEFAULT '[]'` |
States: quarantined → validated|rejected. Retention/deletion: 30d after unreferenced; active build/version references prevent purge.
Constraints: C027, C028, C029, C030, C031, C032, C033, C034, C035. Verification: T-DB, T-SCHEMA-SEMANTICS and entity requirement mappings.

## functions_builds
Isolated build request, lifecycle and failure linkage
Ownership: project + environment snapshot.
| Column | SQL type/default/nullability |
|---|---|
| `id` | `uuid PRIMARY KEY DEFAULT uuid_generate_v4()` |
| `created_at` | `timestamptz NOT NULL DEFAULT now()` |
| `updated_at` | `timestamptz NOT NULL DEFAULT now()` |
| `project_id` | `uuid NOT NULL` |
| `environment` | `text NOT NULL` |
| `function_id` | `uuid NOT NULL` |
| `source_id` | `uuid NOT NULL` |
| `runtime_id` | `uuid NOT NULL` |
| `state` | `text NOT NULL` |
| `retry_of` | `uuid` |
| `error_code` | `text` |
| `logs_incomplete` | `boolean NOT NULL DEFAULT false` |
| `deadline_at` | `timestamptz NOT NULL` |
| `cancel_requested_at` | `timestamptz` |
States: queued → leased → running → succeeded|failed|canceled|timed_out; retry_wait → queued for safe infrastructure recovery. Retention/deletion: Metadata30d; logs7d; referenced build retained with version.
Constraints: C036, C037, C038, C039, C040, C041, C042, C043, C044, C045. Verification: T-DB, T-SCHEMA-SEMANTICS and entity requirement mappings.

## functions_versions
Immutable successful build output and per-function version number
Ownership: project + environment snapshot.
| Column | SQL type/default/nullability |
|---|---|
| `id` | `uuid PRIMARY KEY DEFAULT uuid_generate_v4()` |
| `created_at` | `timestamptz NOT NULL DEFAULT now()` |
| `updated_at` | `timestamptz NOT NULL DEFAULT now()` |
| `project_id` | `uuid NOT NULL` |
| `environment` | `text NOT NULL` |
| `function_id` | `uuid NOT NULL` |
| `build_id` | `uuid NOT NULL` |
| `runtime_id` | `uuid NOT NULL` |
| `object_id` | `uuid NOT NULL` |
| `number` | `bigint NOT NULL` |
| `manifest` | `jsonb NOT NULL` |
States: immutable; runtime revocation checked externally. Retention/deletion: Last5 successes + all active/inflight; unreferenced30d.
Constraints: C046, C047, C048, C049, C050, C051, C052, C053, C054, C055, C056, C057. Verification: T-DB, T-SCHEMA-SEMANTICS and entity requirement mappings.

## functions_configurations
Immutable nonsecret env, limits and invocation policy revisions
Ownership: project + environment snapshot.
| Column | SQL type/default/nullability |
|---|---|
| `id` | `uuid PRIMARY KEY DEFAULT uuid_generate_v4()` |
| `created_at` | `timestamptz NOT NULL DEFAULT now()` |
| `updated_at` | `timestamptz NOT NULL DEFAULT now()` |
| `project_id` | `uuid NOT NULL` |
| `environment` | `text NOT NULL` |
| `function_id` | `uuid NOT NULL` |
| `revision` | `bigint NOT NULL` |
| `environment_variables` | `jsonb NOT NULL` |
| `limits` | `jsonb NOT NULL` |
| `invocation_policy` | `jsonb NOT NULL` |
| `content_hash` | `char(64) NOT NULL` |
| `retry_policy` | `jsonb NOT NULL DEFAULT '{"mode":"none","max_attempts":1,"side_effects":"none"}'` |
States: immutable revision. Retention/deletion: Keep while deployment/execution references; otherwise30d.
Constraints: C058, C059, C060, C061, C062, C063, C064, C065, C066. Verification: T-DB, T-SCHEMA-SEMANTICS and entity requirement mappings.

## functions_secrets
Project/environment secret identity and monotonic revocation policy
Ownership: project + environment snapshot.
| Column | SQL type/default/nullability |
|---|---|
| `id` | `uuid PRIMARY KEY DEFAULT uuid_generate_v4()` |
| `created_at` | `timestamptz NOT NULL DEFAULT now()` |
| `updated_at` | `timestamptz NOT NULL DEFAULT now()` |
| `project_id` | `uuid NOT NULL` |
| `environment` | `text NOT NULL` |
| `name` | `varchar(64) NOT NULL` |
| `active_version_id` | `uuid` |
| `revoked` | `boolean NOT NULL DEFAULT false` |
| `policy_epoch` | `bigint NOT NULL DEFAULT 0` |
| `deleted_at` | `timestamptz` |
States: active → revoked → deleting → deleted. Retention/deletion: Metadata90d; ciphertext purge7d after authorized drain.
Constraints: C067, C068, C069, C070, C071, C072. Verification: T-DB, T-SCHEMA-SEMANTICS and entity requirement mappings.

## functions_secret_versions
Encrypted immutable secret values and wrapping-key references
Ownership: project + environment snapshot.
| Column | SQL type/default/nullability |
|---|---|
| `id` | `uuid PRIMARY KEY DEFAULT uuid_generate_v4()` |
| `created_at` | `timestamptz NOT NULL DEFAULT now()` |
| `updated_at` | `timestamptz NOT NULL DEFAULT now()` |
| `project_id` | `uuid NOT NULL` |
| `environment` | `text NOT NULL` |
| `secret_id` | `uuid NOT NULL` |
| `number` | `bigint NOT NULL` |
| `ciphertext` | `bytea` |
| `wrapped_key` | `bytea` |
| `key_id` | `text NOT NULL` |
| `nonce` | `bytea` |
| `revoked` | `boolean NOT NULL DEFAULT false` |
| `purged_at` | `timestamptz` |
States: immutable value until revoked; encrypted payload becomes NULL only with purged_at and revoked=true; metadata remains while referenced. Retention/deletion: While referenced and usable; revoked encrypted value purge7d under backup policy.
Constraints: C073, C074, C075, C076, C077, C078, C079, C080, C081. Verification: T-DB, T-SCHEMA-SEMANTICS and entity requirement mappings.

## functions_secret_refs
Named configuration binding to one exact secret version
Ownership: project + environment snapshot.
| Column | SQL type/default/nullability |
|---|---|
| `id` | `uuid PRIMARY KEY DEFAULT uuid_generate_v4()` |
| `created_at` | `timestamptz NOT NULL DEFAULT now()` |
| `updated_at` | `timestamptz NOT NULL DEFAULT now()` |
| `project_id` | `uuid NOT NULL` |
| `environment` | `text NOT NULL` |
| `configuration_id` | `uuid NOT NULL` |
| `secret_id` | `uuid NOT NULL` |
| `version_id` | `uuid NOT NULL` |
| `name` | `varchar(64) NOT NULL` |
States: immutable binding; version must belong to referenced secret. Retention/deletion: Same as configuration; references block secret deletion.
Constraints: C082, C083, C084, C085, C086, C087, C088. Verification: T-DB, T-SCHEMA-SEMANTICS and entity requirement mappings.

## functions_grants
Configuration-scoped service action/resource ceilings
Ownership: project + environment snapshot.
| Column | SQL type/default/nullability |
|---|---|
| `id` | `uuid PRIMARY KEY DEFAULT uuid_generate_v4()` |
| `created_at` | `timestamptz NOT NULL DEFAULT now()` |
| `updated_at` | `timestamptz NOT NULL DEFAULT now()` |
| `project_id` | `uuid NOT NULL` |
| `environment` | `text NOT NULL` |
| `configuration_id` | `uuid NOT NULL` |
| `service` | `text NOT NULL` |
| `actions` | `jsonb NOT NULL` |
| `resources` | `jsonb NOT NULL` |
| `mode` | `text NOT NULL` |
| `limits` | `jsonb NOT NULL` |
States: immutable; effective authority intersects current ceiling/epoch. Retention/deletion: Same as configuration; audit summaries90d.
Constraints: C089, C090, C091, C092, C093, C094, C095. Verification: T-DB, T-SCHEMA-SEMANTICS and entity requirement mappings.

## functions_deployments
Version/config binding, readiness and activation history
Ownership: project + environment snapshot.
| Column | SQL type/default/nullability |
|---|---|
| `id` | `uuid PRIMARY KEY DEFAULT uuid_generate_v4()` |
| `created_at` | `timestamptz NOT NULL DEFAULT now()` |
| `updated_at` | `timestamptz NOT NULL DEFAULT now()` |
| `project_id` | `uuid NOT NULL` |
| `environment` | `text NOT NULL` |
| `function_id` | `uuid NOT NULL` |
| `version_id` | `uuid NOT NULL` |
| `configuration_id` | `uuid NOT NULL` |
| `state` | `text NOT NULL` |
| `activation_generation` | `bigint` |
| `expected_generation` | `bigint` |
| `rollback_of` | `uuid` |
| `error_code` | `text` |
| `cancel_requested_at` | `timestamptz` |
States: preparing → ready|failed|canceled; ready → active → superseded. Retention/deletion: All active/inflight + last5 versions; others30d.
Constraints: C096, C097, C098, C099, C100, C101, C102, C103, C104, C105, C106, C107, C108. Verification: T-DB, T-SCHEMA-SEMANTICS and entity requirement mappings.

## functions_executions
Logical invocation, actor ownership, pinned deployment and terminal result
Ownership: project + environment snapshot.
| Column | SQL type/default/nullability |
|---|---|
| `id` | `uuid PRIMARY KEY DEFAULT uuid_generate_v4()` |
| `created_at` | `timestamptz NOT NULL DEFAULT now()` |
| `updated_at` | `timestamptz NOT NULL DEFAULT now()` |
| `project_id` | `uuid NOT NULL` |
| `environment` | `text NOT NULL` |
| `function_id` | `uuid NOT NULL` |
| `deployment_id` | `uuid NOT NULL` |
| `actor_key_id` | `uuid` |
| `subject_id` | `text` |
| `actor_type` | `text NOT NULL` |
| `state` | `text NOT NULL` |
| `input_object_id` | `uuid` |
| `result_object_id` | `uuid` |
| `deadline_at` | `timestamptz NOT NULL` |
| `cancel_requested_at` | `timestamptz` |
| `retry_of` | `uuid` |
| `attempt_count` | `integer NOT NULL DEFAULT 0` |
| `error_code` | `text` |
| `terminal_at` | `timestamptz` |
| `logs_incomplete` | `boolean NOT NULL DEFAULT false` |
States: queued → leased → running → succeeded|failed|timed_out|canceled|dead_letter; retry_wait → queued. Retention/deletion: Input/result7d; metadata30d; redact subject on privacy erasure under policy.
Constraints: C109, C110, C111, C112, C113, C114, C115, C116, C117, C118, C119, C120, C296. Verification: T-DB, T-SCHEMA-SEMANTICS and entity requirement mappings.

## functions_attempts
One physical execution attempt with trusted metering and side-effect outcome
Ownership: project + environment snapshot.
| Column | SQL type/default/nullability |
|---|---|
| `id` | `uuid PRIMARY KEY DEFAULT uuid_generate_v4()` |
| `created_at` | `timestamptz NOT NULL DEFAULT now()` |
| `updated_at` | `timestamptz NOT NULL DEFAULT now()` |
| `project_id` | `uuid NOT NULL` |
| `environment` | `text NOT NULL` |
| `execution_id` | `uuid NOT NULL` |
| `number` | `integer NOT NULL` |
| `worker_id` | `uuid` |
| `lease_generation` | `bigint NOT NULL` |
| `state` | `text NOT NULL` |
| `started_at` | `timestamptz` |
| `completed_at` | `timestamptz` |
| `duration_ms` | `bigint` |
| `cpu_ms` | `bigint` |
| `peak_memory_bytes` | `bigint` |
| `side_effect_state` | `text NOT NULL DEFAULT 'none'` |
States: leased → running → succeeded|failed|timed_out|canceled|uncertain. Retention/deletion: 30d; metering aggregates retained separately.
Constraints: C121, C122, C123, C124, C125, C126, C127, C128, C129, C130, C131, C132, C133, C134. Verification: T-DB, T-SCHEMA-SEMANTICS and entity requirement mappings.

## functions_jobs
Durable build/readiness/execution scheduling and fenced worker leases
Ownership: project + environment snapshot.
| Column | SQL type/default/nullability |
|---|---|
| `id` | `uuid PRIMARY KEY DEFAULT uuid_generate_v4()` |
| `created_at` | `timestamptz NOT NULL DEFAULT now()` |
| `updated_at` | `timestamptz NOT NULL DEFAULT now()` |
| `project_id` | `uuid NOT NULL` |
| `environment` | `text NOT NULL` |
| `kind` | `text NOT NULL` |
| `function_id` | `uuid NOT NULL` |
| `build_id` | `uuid` |
| `deployment_id` | `uuid` |
| `execution_id` | `uuid` |
| `attempt_id` | `uuid` |
| `worker_id` | `uuid` |
| `state` | `text NOT NULL` |
| `generation` | `bigint NOT NULL DEFAULT 0` |
| `lease_expires_at` | `timestamptz` |
| `available_at` | `timestamptz NOT NULL` |
| `deadline_at` | `timestamptz NOT NULL` |
| `lease_id` | `uuid` |
| `attempt_count` | `integer NOT NULL DEFAULT 0` |
States: queued → leased → running → terminal|retry_wait; new lease_id and generation per assignment; execution attempt nullable for build/readiness. Retention/deletion: Terminal30d; active jobs never age-purged.
Constraints: C135, C136, C137, C138, C139, C140, C141, C142, C143, C144, C146, C147, C148, C149, C150, C151, C152, C153, C291. Verification: T-DB, T-SCHEMA-SEMANTICS and entity requirement mappings.

## functions_triggers
Versioned event/schedule/signed-ingress selection and enabled state
Ownership: project + environment snapshot.
| Column | SQL type/default/nullability |
|---|---|
| `id` | `uuid PRIMARY KEY DEFAULT uuid_generate_v4()` |
| `created_at` | `timestamptz NOT NULL DEFAULT now()` |
| `updated_at` | `timestamptz NOT NULL DEFAULT now()` |
| `project_id` | `uuid NOT NULL` |
| `environment` | `text NOT NULL` |
| `function_id` | `uuid NOT NULL` |
| `name` | `varchar(63) NOT NULL` |
| `type` | `text NOT NULL` |
| `enabled` | `boolean NOT NULL DEFAULT false` |
| `revision` | `bigint NOT NULL` |
| `event_type` | `text` |
| `resource_filter` | `text` |
| `input_template` | `jsonb` |
| `http_secret_version_id` | `uuid` |
| `deleted_at` | `timestamptz` |
States: mutable latest row with CAS revision; full before/after snapshots in audit; delivered trigger_snapshot and trigger_revision immutable. Retention/deletion: Tombstone90d; deliveries follow separate retention.
Constraints: C154, C155, C156, C157, C158, C159, C160, C161, C162. Verification: T-DB, T-SCHEMA-SEMANTICS and entity requirement mappings.

## functions_schedules
Cron occurrence cursor, timezone, overlap and misfire policy
Ownership: project + environment snapshot.
| Column | SQL type/default/nullability |
|---|---|
| `id` | `uuid PRIMARY KEY DEFAULT uuid_generate_v4()` |
| `created_at` | `timestamptz NOT NULL DEFAULT now()` |
| `updated_at` | `timestamptz NOT NULL DEFAULT now()` |
| `project_id` | `uuid NOT NULL` |
| `environment` | `text NOT NULL` |
| `trigger_id` | `uuid NOT NULL` |
| `cron` | `text NOT NULL` |
| `timezone` | `text NOT NULL` |
| `overlap` | `text NOT NULL` |
| `misfire` | `text NOT NULL` |
| `revision` | `bigint NOT NULL` |
| `next_due_at` | `timestamptz NOT NULL` |
| `last_due_at` | `timestamptz` |
States: enabled via trigger; CAS next_due_at in admission transaction. Retention/deletion: Delete after trigger disabled/drained; occurrence history30d.
Constraints: C163, C164, C165, C166, C167, C168, C169, C170. Verification: T-DB, T-SCHEMA-SEMANTICS and entity requirement mappings.

## functions_deliveries
Trigger event/occurrence deduplication and admission history
Ownership: project + environment snapshot.
| Column | SQL type/default/nullability |
|---|---|
| `id` | `uuid PRIMARY KEY DEFAULT uuid_generate_v4()` |
| `created_at` | `timestamptz NOT NULL DEFAULT now()` |
| `updated_at` | `timestamptz NOT NULL DEFAULT now()` |
| `project_id` | `uuid NOT NULL` |
| `environment` | `text NOT NULL` |
| `trigger_id` | `uuid NOT NULL` |
| `event_id` | `uuid NOT NULL` |
| `payload_hash` | `char(64) NOT NULL` |
| `execution_id` | `uuid` |
| `scheduled_at` | `timestamptz` |
| `state` | `text NOT NULL` |
| `attempts` | `integer NOT NULL DEFAULT 0` |
| `next_attempt_at` | `timestamptz` |
| `reason` | `text` |
| `trigger_revision` | `bigint NOT NULL` |
| `trigger_snapshot` | `jsonb NOT NULL` |
States: pending → admitted|skipped|dead_letter. Retention/deletion: 30d; unresolved dead-letter30d minimum.
Constraints: C171, C172, C173, C174, C175, C176, C177, C178, C179, C180, C181. Verification: T-DB, T-SCHEMA-SEMANTICS and entity requirement mappings.

## functions_outbox
Transactionally recorded producer events for durable delivery
Ownership: project + environment snapshot.
| Column | SQL type/default/nullability |
|---|---|
| `id` | `uuid PRIMARY KEY DEFAULT uuid_generate_v4()` |
| `created_at` | `timestamptz NOT NULL DEFAULT now()` |
| `updated_at` | `timestamptz NOT NULL DEFAULT now()` |
| `project_id` | `uuid NOT NULL` |
| `environment` | `text NOT NULL` |
| `event_id` | `uuid NOT NULL` |
| `event_type` | `text NOT NULL` |
| `resource_id` | `uuid` |
| `schema_version` | `integer NOT NULL` |
| `payload_object_id` | `uuid` |
| `occurred_at` | `timestamptz NOT NULL` |
| `origin_execution_id` | `uuid` |
| `depth` | `integer NOT NULL DEFAULT 0` |
| `published_at` | `timestamptz` |
States: pending → published; transactionally inserted by future producer integration. Retention/deletion: 7d after publication; unpublished backlog alerts and explicit retention decisions.
Constraints: C182, C183, C184, C185, C186, C187, C188, C189, C190, C191. Verification: T-DB, T-SCHEMA-SEMANTICS and entity requirement mappings.

## functions_quotas
One project-wide admission/resource policy and locked counters
Ownership: project + environment snapshot.
| Column | SQL type/default/nullability |
|---|---|
| `id` | `uuid PRIMARY KEY DEFAULT uuid_generate_v4()` |
| `created_at` | `timestamptz NOT NULL DEFAULT now()` |
| `updated_at` | `timestamptz NOT NULL DEFAULT now()` |
| `project_id` | `uuid NOT NULL` |
| `environment` | `text NOT NULL` |
| `revision` | `bigint NOT NULL` |
| `max_concurrency` | `integer NOT NULL` |
| `max_queue` | `integer NOT NULL` |
| `max_storage_bytes` | `bigint NOT NULL` |
| `running` | `integer NOT NULL DEFAULT 0` |
| `queued` | `integer NOT NULL DEFAULT 0` |
| `reserved_storage_bytes` | `bigint NOT NULL DEFAULT 0` |
| `policy` | `jsonb NOT NULL` |
| `storage_bytes` | `bigint NOT NULL DEFAULT 0` |
States: CAS revision; row lock serializes admission/reservation. Retention/deletion: Project lifetime; audit changes90d.
Constraints: C192, C193, C194, C195, C196, C197, C198, C199, C200, C201, C202, C203, C204, C205. Verification: T-DB, T-SCHEMA-SEMANTICS and entity requirement mappings.

## functions_reservations
Outstanding execution/build budget reservations and settlement
Ownership: project + environment snapshot.
| Column | SQL type/default/nullability |
|---|---|
| `id` | `uuid PRIMARY KEY DEFAULT uuid_generate_v4()` |
| `created_at` | `timestamptz NOT NULL DEFAULT now()` |
| `updated_at` | `timestamptz NOT NULL DEFAULT now()` |
| `project_id` | `uuid NOT NULL` |
| `environment` | `text NOT NULL` |
| `execution_id` | `uuid` |
| `build_id` | `uuid` |
| `kind` | `text NOT NULL` |
| `budget` | `jsonb NOT NULL` |
| `settled_at` | `timestamptz` |
| `expires_at` | `timestamptz NOT NULL` |
States: reserved → settled|released; reconciler recovers expired jobs. Retention/deletion: 30d after settlement.
Constraints: C206, C207, C208, C209, C210, C211, C212, C213, C214. Verification: T-DB, T-SCHEMA-SEMANTICS and entity requirement mappings.

## functions_usage_records
Unique per-attempt/build measurements for durable accounting
Ownership: project + environment snapshot.
| Column | SQL type/default/nullability |
|---|---|
| `id` | `uuid PRIMARY KEY DEFAULT uuid_generate_v4()` |
| `created_at` | `timestamptz NOT NULL DEFAULT now()` |
| `updated_at` | `timestamptz NOT NULL DEFAULT now()` |
| `project_id` | `uuid NOT NULL` |
| `environment` | `text NOT NULL` |
| `attempt_id` | `uuid` |
| `build_id` | `uuid` |
| `meter` | `text NOT NULL` |
| `quantity` | `bigint NOT NULL` |
| `occurred_at` | `timestamptz NOT NULL` |
| `lease_id` | `uuid NOT NULL` |
States: append-only metering; corrections explicit compensating records in later extension. Retention/deletion: 30d per physical lease; aggregate13months; build/readiness/execute retries each meter separately; no inferred zero for uncertain attempts.
Constraints: C215, C216, C217, C218, C219, C221, C224, C225, C293, C294. Verification: T-DB, T-SCHEMA-SEMANTICS and entity requirement mappings.

## functions_usage_daily
Idempotently aggregated daily per-function usage
Ownership: project + environment snapshot.
| Column | SQL type/default/nullability |
|---|---|
| `id` | `uuid PRIMARY KEY DEFAULT uuid_generate_v4()` |
| `created_at` | `timestamptz NOT NULL DEFAULT now()` |
| `updated_at` | `timestamptz NOT NULL DEFAULT now()` |
| `project_id` | `uuid NOT NULL` |
| `environment` | `text NOT NULL` |
| `function_id` | `uuid NOT NULL` |
| `day` | `date NOT NULL` |
| `meter` | `text NOT NULL` |
| `quantity` | `bigint NOT NULL` |
States: daily aggregation idempotent by watermark; project total calculated from function rows. Retention/deletion: 13months.
Constraints: C226, C227, C228, C229, C230, C231, C232. Verification: T-DB, T-SCHEMA-SEMANTICS and entity requirement mappings.

## functions_log_chunks
Ordered integrity-checked bounded log-object references
Ownership: project + environment snapshot.
| Column | SQL type/default/nullability |
|---|---|
| `id` | `uuid PRIMARY KEY DEFAULT uuid_generate_v4()` |
| `created_at` | `timestamptz NOT NULL DEFAULT now()` |
| `updated_at` | `timestamptz NOT NULL DEFAULT now()` |
| `project_id` | `uuid NOT NULL` |
| `environment` | `text NOT NULL` |
| `build_id` | `uuid` |
| `deployment_id` | `uuid` |
| `attempt_id` | `uuid` |
| `object_id` | `uuid NOT NULL` |
| `sequence` | `bigint NOT NULL` |
| `sha256` | `char(64) NOT NULL` |
| `truncated` | `boolean NOT NULL DEFAULT false` |
| `lease_id` | `uuid NOT NULL` |
States: append-only sequence per lease_id; aggregate UI ordered by lease generation then sequence; same sequence/digest replay accepted. Retention/deletion: 7d; metadata flags retained30d.
Constraints: C233, C234, C235, C236, C237, C238, C239, C240, C244, C292, C295. Verification: T-DB, T-SCHEMA-SEMANTICS and entity requirement mappings.

## functions_audit
Append-only sanitized actor/action/outcome records
Ownership: project + environment snapshot.
| Column | SQL type/default/nullability |
|---|---|
| `id` | `uuid PRIMARY KEY DEFAULT uuid_generate_v4()` |
| `created_at` | `timestamptz NOT NULL DEFAULT now()` |
| `updated_at` | `timestamptz NOT NULL DEFAULT now()` |
| `project_id` | `uuid NOT NULL` |
| `environment` | `text NOT NULL` |
| `actor_id` | `text NOT NULL` |
| `actor_type` | `text NOT NULL` |
| `action` | `text NOT NULL` |
| `resource_id` | `uuid` |
| `request_id` | `uuid NOT NULL` |
| `outcome` | `text NOT NULL` |
| `metadata` | `jsonb NOT NULL` |
States: append-only; sanitized metadata and epoch changes. Retention/deletion: 90d, extend only under approved compliance policy.
Constraints: C245, C246, C247, C248, C249. Verification: T-DB, T-SCHEMA-SEMANTICS and entity requirement mappings.

## functions_idempotency
Actor/operation-key request hash and durable replay references
Ownership: project + environment snapshot.
| Column | SQL type/default/nullability |
|---|---|
| `id` | `uuid PRIMARY KEY DEFAULT uuid_generate_v4()` |
| `created_at` | `timestamptz NOT NULL DEFAULT now()` |
| `updated_at` | `timestamptz NOT NULL DEFAULT now()` |
| `project_id` | `uuid NOT NULL` |
| `environment` | `text NOT NULL` |
| `actor_hash` | `char(64) NOT NULL` |
| `operation` | `text NOT NULL` |
| `function_id` | `uuid` |
| `key` | `uuid NOT NULL` |
| `request_hash` | `char(64) NOT NULL` |
| `response_status` | `integer` |
| `response_metadata` | `jsonb` |
| `expires_at` | `timestamptz NOT NULL` |
States: reserved → committed; same transaction as resource/job admission. Retention/deletion: 24h; response metadata never secret plaintext or output payload (use execution reference).
Constraints: C250, C251, C252, C253, C254, C255, C256. Verification: T-DB, T-SCHEMA-SEMANTICS and entity requirement mappings.

## functions_dead_letters
Terminal unprocessable or uncertain invocation/delivery records
Ownership: project + environment snapshot.
| Column | SQL type/default/nullability |
|---|---|
| `id` | `uuid PRIMARY KEY DEFAULT uuid_generate_v4()` |
| `created_at` | `timestamptz NOT NULL DEFAULT now()` |
| `updated_at` | `timestamptz NOT NULL DEFAULT now()` |
| `project_id` | `uuid NOT NULL` |
| `environment` | `text NOT NULL` |
| `execution_id` | `uuid` |
| `delivery_id` | `uuid` |
| `reason` | `text NOT NULL` |
| `last_attempt_id` | `uuid` |
| `resolved_at` | `timestamptz` |
| `resolution` | `text` |
States: open → resolved; retry creates new execution not reopening terminal. Retention/deletion: 30d; manual reconciliation may extend within approved privacy policy.
Constraints: C257, C258, C259, C260, C261, C262, C263, C264, C265, C266. Verification: T-DB, T-SCHEMA-SEMANTICS and entity requirement mappings.

## functions_operations
Auditable drain/purge/retention cleanup progress
Ownership: project + environment snapshot.
| Column | SQL type/default/nullability |
|---|---|
| `id` | `uuid PRIMARY KEY DEFAULT uuid_generate_v4()` |
| `created_at` | `timestamptz NOT NULL DEFAULT now()` |
| `updated_at` | `timestamptz NOT NULL DEFAULT now()` |
| `project_id` | `uuid NOT NULL` |
| `environment` | `text NOT NULL` |
| `kind` | `text NOT NULL` |
| `resource_id` | `uuid NOT NULL` |
| `state` | `text NOT NULL` |
| `error_code` | `text` |
| `completed_at` | `timestamptz` |
States: pending → draining → purging → succeeded|failed. Retention/deletion: 90d; no secret values.
Constraints: C267, C268, C269, C270, C271. Verification: T-DB, T-SCHEMA-SEMANTICS and entity requirement mappings.

## functions_service_operations
Broker service-call idempotency, result and uncertainty ledger
Ownership: project + environment snapshot.
| Column | SQL type/default/nullability |
|---|---|
| `id` | `uuid PRIMARY KEY DEFAULT uuid_generate_v4()` |
| `created_at` | `timestamptz NOT NULL DEFAULT now()` |
| `updated_at` | `timestamptz NOT NULL DEFAULT now()` |
| `project_id` | `uuid NOT NULL` |
| `environment` | `text NOT NULL` |
| `execution_id` | `uuid NOT NULL` |
| `attempt_id` | `uuid NOT NULL` |
| `operation_id` | `uuid NOT NULL` |
| `service` | `text NOT NULL` |
| `action` | `text NOT NULL` |
| `resource` | `text NOT NULL` |
| `request_hash` | `char(64) NOT NULL` |
| `state` | `text NOT NULL` |
| `result_object_id` | `uuid` |
States: pending → succeeded|failed|uncertain; never blindly repeat uncertain paid effect. Retention/deletion: 30d metadata; result7d; downstream idempotency retention documented by each adapter.
Constraints: C272, C273, C274, C275, C276, C277, C278, C279. Verification: T-DB, T-SCHEMA-SEMANTICS and entity requirement mappings.

## functions_job_leases
Immutable physical build/readiness/execution attempt identity, replay and trusted metering; resolves generic worker attempt lifetime
Ownership: project + environment snapshot.
| Column | SQL type/default/nullability |
|---|---|
| `id` | `uuid PRIMARY KEY DEFAULT uuid_generate_v4()` |
| `created_at` | `timestamptz NOT NULL DEFAULT now()` |
| `updated_at` | `timestamptz NOT NULL DEFAULT now()` |
| `project_id` | `uuid NOT NULL` |
| `environment` | `text NOT NULL` |
| `job_id` | `uuid NOT NULL` |
| `worker_id` | `uuid NOT NULL` |
| `generation` | `bigint NOT NULL` |
| `kind` | `text NOT NULL` |
| `execution_id` | `uuid` |
| `execution_attempt_id` | `uuid` |
| `claim_request_id` | `uuid NOT NULL` |
| `lease_token_hash` | `char(64) NOT NULL` |
| `claim_reply_sealed` | `bytea` |
| `claim_reply_key_id` | `text` |
| `claim_reply_expires_at` | `timestamptz` |
| `lease_expires_at` | `timestamptz NOT NULL` |
| `leased_at` | `timestamptz NOT NULL` |
| `sandbox_started_at` | `timestamptz` |
| `adapter_ready_at` | `timestamptz` |
| `finished_at` | `timestamptz` |
| `state` | `text NOT NULL` |
| `duration_ms` | `bigint` |
| `cold_start_ms` | `bigint` |
| `cpu_ms` | `bigint` |
| `peak_memory_bytes` | `bigint` |
| `memory_mib_ms` | `bigint` |
States: leased → running → succeeded|failed|timed_out|canceled|uncertain; historical physical attempts never overwritten. Retention/deletion: 30d metadata; sealed claim reply at most60s and no later than lease expiry; clear sealed bytes after expiry; retained referenced rows prevent premature deletion.
Constraints: C280, C281, C282, C283, C284, C285, C286, C287, C288, C289, C290, C297. Verification: T-DB, T-SCHEMA-SEMANTICS and entity requirement mappings.

## Concrete constraint register
| ID | Table | Kind | Normative SQL expression | Future verification |
|---|---|---|---|---|
| C001 | functions_runtimes | UNIQUE | `UNIQUE(runtime_key)` | T-DB, T-SCHEMA-SEMANTICS |
| C002 | functions_runtimes | INDEX | `INDEX(status,language)` | T-DB, T-SCHEMA-SEMANTICS |
| C003 | functions_runtimes | CHECK | `CHECK(status IN ('qualified','disabled','revoked'))` | T-DB, T-SCHEMA-SEMANTICS |
| C004 | functions_workers | UNIQUE | `UNIQUE(certificate_fingerprint)` | T-DB, T-SCHEMA-SEMANTICS |
| C005 | functions_workers | INDEX | `INDEX(pool,last_heartbeat_at)` | T-DB, T-SCHEMA-SEMANTICS |
| C006 | functions_workers | CHECK | `CHECK(state IN ('active','draining','revoked'))` | T-DB, T-SCHEMA-SEMANTICS |
| C007 | functions_functions | FOREIGN KEY | `FOREIGN KEY(project_id) REFERENCES projects(id) ON DELETE RESTRICT` | T-DB, T-SCHEMA-SEMANTICS |
| C008 | functions_functions | CHECK | `CHECK(environment IN ('development','production'))` | T-DB, T-SCHEMA-SEMANTICS |
| C009 | functions_functions | UNIQUE | `UNIQUE(project_id,environment,id)` | T-DB, T-SCHEMA-SEMANTICS |
| C010 | functions_functions | UNIQUE | `UNIQUE(project_id,environment,name)` | T-DB, T-SCHEMA-SEMANTICS |
| C011 | functions_functions | FOREIGN KEY | `FOREIGN KEY(runtime_id) REFERENCES functions_runtimes(id) ON DELETE RESTRICT` | T-DB, T-SCHEMA-SEMANTICS |
| C012 | functions_functions | FOREIGN KEY | `FOREIGN KEY(project_id,environment,id,active_deployment_id) REFERENCES functions_deployments(project_id,environment,function_id,id) ON DELETE RESTRICT DEFERRABLE INITIALLY DEFERRED` | T-DB, T-SCHEMA-SEMANTICS |
| C013 | functions_functions | INDEX | `INDEX(project_id,environment,created_at,id)` | T-DB, T-SCHEMA-SEMANTICS |
| C014 | functions_functions | CHECK | `CHECK(state IN ('draft','enabled','disabled','deleting','deleted'))` | T-DB, T-SCHEMA-SEMANTICS |
| C015 | functions_functions | CHECK | `CHECK(generation IS NULL OR generation >= 0)` | T-DB, T-SCHEMA-SEMANTICS |
| C016 | functions_functions | CHECK | `CHECK(policy_epoch IS NULL OR policy_epoch >= 0)` | T-DB, T-SCHEMA-SEMANTICS |
| C017 | functions_functions | CHECK | `CHECK((state='enabled' AND enabled) OR (state IN ('draft','disabled','deleting','deleted') AND NOT enabled))` | T-DB, T-SCHEMA-SEMANTICS |
| C018 | functions_objects | FOREIGN KEY | `FOREIGN KEY(project_id) REFERENCES projects(id) ON DELETE RESTRICT` | T-DB, T-SCHEMA-SEMANTICS |
| C019 | functions_objects | CHECK | `CHECK(environment IN ('development','production'))` | T-DB, T-SCHEMA-SEMANTICS |
| C020 | functions_objects | UNIQUE | `UNIQUE(project_id,environment,id)` | T-DB, T-SCHEMA-SEMANTICS |
| C021 | functions_objects | UNIQUE | `UNIQUE(storage_key)` | T-DB, T-SCHEMA-SEMANTICS |
| C022 | functions_objects | UNIQUE | `UNIQUE(project_id,environment,kind,sha256)` | T-DB, T-SCHEMA-SEMANTICS |
| C023 | functions_objects | CHECK | `CHECK(size_bytes>=0)` | T-DB, T-SCHEMA-SEMANTICS |
| C024 | functions_objects | INDEX | `INDEX(state,unreferenced_at)` | T-DB, T-SCHEMA-SEMANTICS |
| C025 | functions_objects | CHECK | `CHECK(state IN ('quarantined','verified','rejected','deleting','deleted'))` | T-DB, T-SCHEMA-SEMANTICS |
| C026 | functions_objects | CHECK | `CHECK(size_bytes IS NULL OR size_bytes >= 0)` | T-DB, T-SCHEMA-SEMANTICS |
| C027 | functions_sources | FOREIGN KEY | `FOREIGN KEY(project_id) REFERENCES projects(id) ON DELETE RESTRICT` | T-DB, T-SCHEMA-SEMANTICS |
| C028 | functions_sources | CHECK | `CHECK(environment IN ('development','production'))` | T-DB, T-SCHEMA-SEMANTICS |
| C029 | functions_sources | UNIQUE | `UNIQUE(project_id,environment,id)` | T-DB, T-SCHEMA-SEMANTICS |
| C030 | functions_sources | UNIQUE | `UNIQUE(project_id,environment,function_id,id)` | T-DB, T-SCHEMA-SEMANTICS |
| C031 | functions_sources | FOREIGN KEY | `FOREIGN KEY(project_id,environment,function_id) REFERENCES functions_functions(project_id,environment,id) ON DELETE RESTRICT` | T-DB, T-SCHEMA-SEMANTICS |
| C032 | functions_sources | FOREIGN KEY | `FOREIGN KEY(project_id,environment,object_id) REFERENCES functions_objects(project_id,environment,id) ON DELETE RESTRICT` | T-DB, T-SCHEMA-SEMANTICS |
| C033 | functions_sources | UNIQUE | `UNIQUE(project_id,environment,function_id,object_id)` | T-DB, T-SCHEMA-SEMANTICS |
| C034 | functions_sources | INDEX | `INDEX(project_id,environment,function_id,created_at,id)` | T-DB, T-SCHEMA-SEMANTICS |
| C035 | functions_sources | CHECK | `CHECK(state IN ('quarantined','validated','rejected'))` | T-DB, T-SCHEMA-SEMANTICS |
| C036 | functions_builds | FOREIGN KEY | `FOREIGN KEY(project_id) REFERENCES projects(id) ON DELETE RESTRICT` | T-DB, T-SCHEMA-SEMANTICS |
| C037 | functions_builds | CHECK | `CHECK(environment IN ('development','production'))` | T-DB, T-SCHEMA-SEMANTICS |
| C038 | functions_builds | UNIQUE | `UNIQUE(project_id,environment,id)` | T-DB, T-SCHEMA-SEMANTICS |
| C039 | functions_builds | UNIQUE | `UNIQUE(project_id,environment,function_id,id)` | T-DB, T-SCHEMA-SEMANTICS |
| C040 | functions_builds | FOREIGN KEY | `FOREIGN KEY(project_id,environment,function_id) REFERENCES functions_functions(project_id,environment,id) ON DELETE RESTRICT` | T-DB, T-SCHEMA-SEMANTICS |
| C041 | functions_builds | FOREIGN KEY | `FOREIGN KEY(project_id,environment,function_id,source_id) REFERENCES functions_sources(project_id,environment,function_id,id) ON DELETE RESTRICT` | T-DB, T-SCHEMA-SEMANTICS |
| C042 | functions_builds | FOREIGN KEY | `FOREIGN KEY(runtime_id) REFERENCES functions_runtimes(id) ON DELETE RESTRICT` | T-DB, T-SCHEMA-SEMANTICS |
| C043 | functions_builds | FOREIGN KEY | `FOREIGN KEY(project_id,environment,function_id,retry_of) REFERENCES functions_builds(project_id,environment,function_id,id) ON DELETE RESTRICT` | T-DB, T-SCHEMA-SEMANTICS |
| C044 | functions_builds | INDEX | `INDEX(project_id,environment,function_id,state,created_at,id)` | T-DB, T-SCHEMA-SEMANTICS |
| C045 | functions_builds | CHECK | `CHECK(state IN ('queued','leased','running','succeeded','failed','canceled','timed_out','retry_wait'))` | T-DB, T-SCHEMA-SEMANTICS |
| C046 | functions_versions | FOREIGN KEY | `FOREIGN KEY(project_id) REFERENCES projects(id) ON DELETE RESTRICT` | T-DB, T-SCHEMA-SEMANTICS |
| C047 | functions_versions | CHECK | `CHECK(environment IN ('development','production'))` | T-DB, T-SCHEMA-SEMANTICS |
| C048 | functions_versions | UNIQUE | `UNIQUE(project_id,environment,id)` | T-DB, T-SCHEMA-SEMANTICS |
| C049 | functions_versions | UNIQUE | `UNIQUE(project_id,environment,function_id,id)` | T-DB, T-SCHEMA-SEMANTICS |
| C050 | functions_versions | FOREIGN KEY | `FOREIGN KEY(project_id,environment,function_id) REFERENCES functions_functions(project_id,environment,id) ON DELETE RESTRICT` | T-DB, T-SCHEMA-SEMANTICS |
| C051 | functions_versions | FOREIGN KEY | `FOREIGN KEY(project_id,environment,function_id,build_id) REFERENCES functions_builds(project_id,environment,function_id,id) ON DELETE RESTRICT` | T-DB, T-SCHEMA-SEMANTICS |
| C052 | functions_versions | FOREIGN KEY | `FOREIGN KEY(runtime_id) REFERENCES functions_runtimes(id) ON DELETE RESTRICT` | T-DB, T-SCHEMA-SEMANTICS |
| C053 | functions_versions | FOREIGN KEY | `FOREIGN KEY(project_id,environment,object_id) REFERENCES functions_objects(project_id,environment,id) ON DELETE RESTRICT` | T-DB, T-SCHEMA-SEMANTICS |
| C054 | functions_versions | UNIQUE | `UNIQUE(function_id,number)` | T-DB, T-SCHEMA-SEMANTICS |
| C055 | functions_versions | UNIQUE | `UNIQUE(build_id)` | T-DB, T-SCHEMA-SEMANTICS |
| C056 | functions_versions | CHECK | `CHECK(number IS NULL OR number >= 0)` | T-DB, T-SCHEMA-SEMANTICS |
| C057 | functions_versions | CHECK | `CHECK(number>=1)` | T-DB, T-SCHEMA-SEMANTICS |
| C058 | functions_configurations | FOREIGN KEY | `FOREIGN KEY(project_id) REFERENCES projects(id) ON DELETE RESTRICT` | T-DB, T-SCHEMA-SEMANTICS |
| C059 | functions_configurations | CHECK | `CHECK(environment IN ('development','production'))` | T-DB, T-SCHEMA-SEMANTICS |
| C060 | functions_configurations | UNIQUE | `UNIQUE(project_id,environment,id)` | T-DB, T-SCHEMA-SEMANTICS |
| C061 | functions_configurations | UNIQUE | `UNIQUE(project_id,environment,function_id,id)` | T-DB, T-SCHEMA-SEMANTICS |
| C062 | functions_configurations | FOREIGN KEY | `FOREIGN KEY(project_id,environment,function_id) REFERENCES functions_functions(project_id,environment,id) ON DELETE RESTRICT` | T-DB, T-SCHEMA-SEMANTICS |
| C063 | functions_configurations | UNIQUE | `UNIQUE(function_id,revision)` | T-DB, T-SCHEMA-SEMANTICS |
| C064 | functions_configurations | INDEX | `INDEX(project_id,environment,function_id,created_at,id)` | T-DB, T-SCHEMA-SEMANTICS |
| C065 | functions_configurations | CHECK | `CHECK(revision IS NULL OR revision >= 0)` | T-DB, T-SCHEMA-SEMANTICS |
| C066 | functions_configurations | CHECK | `CHECK(jsonb_typeof(environment_variables)='object' AND jsonb_typeof(limits)='object' AND jsonb_typeof(invocation_policy)='object' AND jsonb_typeof(retry_policy)='object')` | T-DB, T-SCHEMA-SEMANTICS |
| C067 | functions_secrets | FOREIGN KEY | `FOREIGN KEY(project_id) REFERENCES projects(id) ON DELETE RESTRICT` | T-DB, T-SCHEMA-SEMANTICS |
| C068 | functions_secrets | CHECK | `CHECK(environment IN ('development','production'))` | T-DB, T-SCHEMA-SEMANTICS |
| C069 | functions_secrets | UNIQUE | `UNIQUE(project_id,environment,id)` | T-DB, T-SCHEMA-SEMANTICS |
| C070 | functions_secrets | UNIQUE | `UNIQUE(project_id,environment,name)` | T-DB, T-SCHEMA-SEMANTICS |
| C071 | functions_secrets | FOREIGN KEY | `FOREIGN KEY(project_id,environment,id,active_version_id) REFERENCES functions_secret_versions(project_id,environment,secret_id,id) ON DELETE RESTRICT DEFERRABLE INITIALLY DEFERRED` | T-DB, T-SCHEMA-SEMANTICS |
| C072 | functions_secrets | CHECK | `CHECK(policy_epoch IS NULL OR policy_epoch >= 0)` | T-DB, T-SCHEMA-SEMANTICS |
| C073 | functions_secret_versions | FOREIGN KEY | `FOREIGN KEY(project_id) REFERENCES projects(id) ON DELETE RESTRICT` | T-DB, T-SCHEMA-SEMANTICS |
| C074 | functions_secret_versions | CHECK | `CHECK(environment IN ('development','production'))` | T-DB, T-SCHEMA-SEMANTICS |
| C075 | functions_secret_versions | UNIQUE | `UNIQUE(project_id,environment,id)` | T-DB, T-SCHEMA-SEMANTICS |
| C076 | functions_secret_versions | UNIQUE | `UNIQUE(project_id,environment,secret_id,id)` | T-DB, T-SCHEMA-SEMANTICS |
| C077 | functions_secret_versions | FOREIGN KEY | `FOREIGN KEY(project_id,environment,secret_id) REFERENCES functions_secrets(project_id,environment,id) ON DELETE RESTRICT` | T-DB, T-SCHEMA-SEMANTICS |
| C078 | functions_secret_versions | UNIQUE | `UNIQUE(secret_id,number)` | T-DB, T-SCHEMA-SEMANTICS |
| C079 | functions_secret_versions | INDEX | `INDEX(project_id,environment,secret_id,created_at)` | T-DB, T-SCHEMA-SEMANTICS |
| C080 | functions_secret_versions | CHECK | `CHECK(number IS NULL OR number >= 0)` | T-DB, T-SCHEMA-SEMANTICS |
| C081 | functions_secret_versions | CHECK | `CHECK((purged_at IS NULL AND ciphertext IS NOT NULL AND wrapped_key IS NOT NULL AND nonce IS NOT NULL) OR (purged_at IS NOT NULL AND revoked AND ciphertext IS NULL AND wrapped_key IS NULL AND nonce IS NULL))` | T-DB, T-SCHEMA-SEMANTICS |
| C082 | functions_secret_refs | FOREIGN KEY | `FOREIGN KEY(project_id) REFERENCES projects(id) ON DELETE RESTRICT` | T-DB, T-SCHEMA-SEMANTICS |
| C083 | functions_secret_refs | CHECK | `CHECK(environment IN ('development','production'))` | T-DB, T-SCHEMA-SEMANTICS |
| C084 | functions_secret_refs | UNIQUE | `UNIQUE(project_id,environment,id)` | T-DB, T-SCHEMA-SEMANTICS |
| C085 | functions_secret_refs | FOREIGN KEY | `FOREIGN KEY(project_id,environment,configuration_id) REFERENCES functions_configurations(project_id,environment,id) ON DELETE RESTRICT` | T-DB, T-SCHEMA-SEMANTICS |
| C086 | functions_secret_refs | FOREIGN KEY | `FOREIGN KEY(project_id,environment,secret_id) REFERENCES functions_secrets(project_id,environment,id) ON DELETE RESTRICT` | T-DB, T-SCHEMA-SEMANTICS |
| C087 | functions_secret_refs | FOREIGN KEY | `FOREIGN KEY(project_id,environment,secret_id,version_id) REFERENCES functions_secret_versions(project_id,environment,secret_id,id) ON DELETE RESTRICT` | T-DB, T-SCHEMA-SEMANTICS |
| C088 | functions_secret_refs | UNIQUE | `UNIQUE(configuration_id,name)` | T-DB, T-SCHEMA-SEMANTICS |
| C089 | functions_grants | FOREIGN KEY | `FOREIGN KEY(project_id) REFERENCES projects(id) ON DELETE RESTRICT` | T-DB, T-SCHEMA-SEMANTICS |
| C090 | functions_grants | CHECK | `CHECK(environment IN ('development','production'))` | T-DB, T-SCHEMA-SEMANTICS |
| C091 | functions_grants | UNIQUE | `UNIQUE(project_id,environment,id)` | T-DB, T-SCHEMA-SEMANTICS |
| C092 | functions_grants | FOREIGN KEY | `FOREIGN KEY(project_id,environment,configuration_id) REFERENCES functions_configurations(project_id,environment,id) ON DELETE RESTRICT` | T-DB, T-SCHEMA-SEMANTICS |
| C093 | functions_grants | UNIQUE | `UNIQUE(configuration_id,service)` | T-DB, T-SCHEMA-SEMANTICS |
| C094 | functions_grants | INDEX | `INDEX(project_id,environment,configuration_id)` | T-DB, T-SCHEMA-SEMANTICS |
| C095 | functions_grants | CHECK | `CHECK(mode IN ('service','caller') AND service IN ('database','storage','realtime','auth','media','notification','payment','ai'))` | T-DB, T-SCHEMA-SEMANTICS |
| C096 | functions_deployments | FOREIGN KEY | `FOREIGN KEY(project_id) REFERENCES projects(id) ON DELETE RESTRICT` | T-DB, T-SCHEMA-SEMANTICS |
| C097 | functions_deployments | CHECK | `CHECK(environment IN ('development','production'))` | T-DB, T-SCHEMA-SEMANTICS |
| C098 | functions_deployments | UNIQUE | `UNIQUE(project_id,environment,id)` | T-DB, T-SCHEMA-SEMANTICS |
| C099 | functions_deployments | UNIQUE | `UNIQUE(project_id,environment,function_id,id)` | T-DB, T-SCHEMA-SEMANTICS |
| C100 | functions_deployments | FOREIGN KEY | `FOREIGN KEY(project_id,environment,function_id) REFERENCES functions_functions(project_id,environment,id) ON DELETE RESTRICT` | T-DB, T-SCHEMA-SEMANTICS |
| C101 | functions_deployments | FOREIGN KEY | `FOREIGN KEY(project_id,environment,function_id,version_id) REFERENCES functions_versions(project_id,environment,function_id,id) ON DELETE RESTRICT` | T-DB, T-SCHEMA-SEMANTICS |
| C102 | functions_deployments | FOREIGN KEY | `FOREIGN KEY(project_id,environment,function_id,configuration_id) REFERENCES functions_configurations(project_id,environment,function_id,id) ON DELETE RESTRICT` | T-DB, T-SCHEMA-SEMANTICS |
| C103 | functions_deployments | FOREIGN KEY | `FOREIGN KEY(project_id,environment,function_id,rollback_of) REFERENCES functions_deployments(project_id,environment,function_id,id) ON DELETE RESTRICT` | T-DB, T-SCHEMA-SEMANTICS |
| C104 | functions_deployments | UNIQUE | `UNIQUE(function_id,activation_generation)` | T-DB, T-SCHEMA-SEMANTICS |
| C105 | functions_deployments | INDEX | `INDEX(project_id,environment,function_id,created_at,id)` | T-DB, T-SCHEMA-SEMANTICS |
| C106 | functions_deployments | CHECK | `CHECK(state IN ('preparing','ready','failed','canceled','active','superseded'))` | T-DB, T-SCHEMA-SEMANTICS |
| C107 | functions_deployments | CHECK | `CHECK(activation_generation IS NULL OR activation_generation >= 0)` | T-DB, T-SCHEMA-SEMANTICS |
| C108 | functions_deployments | CHECK | `CHECK(expected_generation IS NULL OR expected_generation >= 0)` | T-DB, T-SCHEMA-SEMANTICS |
| C109 | functions_executions | FOREIGN KEY | `FOREIGN KEY(project_id) REFERENCES projects(id) ON DELETE RESTRICT` | T-DB, T-SCHEMA-SEMANTICS |
| C110 | functions_executions | CHECK | `CHECK(environment IN ('development','production'))` | T-DB, T-SCHEMA-SEMANTICS |
| C111 | functions_executions | UNIQUE | `UNIQUE(project_id,environment,id)` | T-DB, T-SCHEMA-SEMANTICS |
| C112 | functions_executions | FOREIGN KEY | `FOREIGN KEY(project_id,environment,function_id) REFERENCES functions_functions(project_id,environment,id) ON DELETE RESTRICT` | T-DB, T-SCHEMA-SEMANTICS |
| C113 | functions_executions | FOREIGN KEY | `FOREIGN KEY(project_id,environment,function_id,deployment_id) REFERENCES functions_deployments(project_id,environment,function_id,id) ON DELETE RESTRICT` | T-DB, T-SCHEMA-SEMANTICS |
| C114 | functions_executions | FOREIGN KEY | `FOREIGN KEY(project_id,environment,input_object_id) REFERENCES functions_objects(project_id,environment,id) ON DELETE RESTRICT` | T-DB, T-SCHEMA-SEMANTICS |
| C115 | functions_executions | FOREIGN KEY | `FOREIGN KEY(project_id,environment,result_object_id) REFERENCES functions_objects(project_id,environment,id) ON DELETE RESTRICT` | T-DB, T-SCHEMA-SEMANTICS |
| C116 | functions_executions | FOREIGN KEY | `FOREIGN KEY(project_id,environment,retry_of) REFERENCES functions_executions(project_id,environment,id) ON DELETE RESTRICT` | T-DB, T-SCHEMA-SEMANTICS |
| C117 | functions_executions | INDEX | `INDEX(project_id,environment,function_id,created_at,id)` | T-DB, T-SCHEMA-SEMANTICS |
| C118 | functions_executions | INDEX | `INDEX(project_id,actor_key_id,subject_id,created_at)` | T-DB, T-SCHEMA-SEMANTICS |
| C119 | functions_executions | CHECK | `CHECK(state IN ('queued','leased','running','retry_wait','succeeded','failed','timed_out','canceled','dead_letter'))` | T-DB, T-SCHEMA-SEMANTICS |
| C120 | functions_executions | CHECK | `CHECK(attempt_count IS NULL OR attempt_count >= 0)` | T-DB, T-SCHEMA-SEMANTICS |
| C121 | functions_attempts | FOREIGN KEY | `FOREIGN KEY(project_id) REFERENCES projects(id) ON DELETE RESTRICT` | T-DB, T-SCHEMA-SEMANTICS |
| C122 | functions_attempts | CHECK | `CHECK(environment IN ('development','production'))` | T-DB, T-SCHEMA-SEMANTICS |
| C123 | functions_attempts | UNIQUE | `UNIQUE(project_id,environment,id)` | T-DB, T-SCHEMA-SEMANTICS |
| C124 | functions_attempts | UNIQUE | `UNIQUE(project_id,environment,execution_id,id)` | T-DB, T-SCHEMA-SEMANTICS |
| C125 | functions_attempts | FOREIGN KEY | `FOREIGN KEY(project_id,environment,execution_id) REFERENCES functions_executions(project_id,environment,id) ON DELETE RESTRICT` | T-DB, T-SCHEMA-SEMANTICS |
| C126 | functions_attempts | FOREIGN KEY | `FOREIGN KEY(worker_id) REFERENCES functions_workers(id) ON DELETE RESTRICT` | T-DB, T-SCHEMA-SEMANTICS |
| C127 | functions_attempts | UNIQUE | `UNIQUE(execution_id,number)` | T-DB, T-SCHEMA-SEMANTICS |
| C128 | functions_attempts | INDEX | `INDEX(project_id,environment,execution_id)` | T-DB, T-SCHEMA-SEMANTICS |
| C129 | functions_attempts | CHECK | `CHECK(state IN ('leased','running','succeeded','failed','timed_out','canceled','uncertain'))` | T-DB, T-SCHEMA-SEMANTICS |
| C130 | functions_attempts | CHECK | `CHECK(number IS NULL OR number >= 0)` | T-DB, T-SCHEMA-SEMANTICS |
| C131 | functions_attempts | CHECK | `CHECK(lease_generation IS NULL OR lease_generation >= 0)` | T-DB, T-SCHEMA-SEMANTICS |
| C132 | functions_attempts | CHECK | `CHECK(duration_ms IS NULL OR duration_ms >= 0)` | T-DB, T-SCHEMA-SEMANTICS |
| C133 | functions_attempts | CHECK | `CHECK(cpu_ms IS NULL OR cpu_ms >= 0)` | T-DB, T-SCHEMA-SEMANTICS |
| C134 | functions_attempts | CHECK | `CHECK(peak_memory_bytes IS NULL OR peak_memory_bytes >= 0)` | T-DB, T-SCHEMA-SEMANTICS |
| C135 | functions_jobs | FOREIGN KEY | `FOREIGN KEY(project_id) REFERENCES projects(id) ON DELETE RESTRICT` | T-DB, T-SCHEMA-SEMANTICS |
| C136 | functions_jobs | CHECK | `CHECK(environment IN ('development','production'))` | T-DB, T-SCHEMA-SEMANTICS |
| C137 | functions_jobs | UNIQUE | `UNIQUE(project_id,environment,id)` | T-DB, T-SCHEMA-SEMANTICS |
| C138 | functions_jobs | FOREIGN KEY | `FOREIGN KEY(project_id,environment,function_id) REFERENCES functions_functions(project_id,environment,id) ON DELETE RESTRICT` | T-DB, T-SCHEMA-SEMANTICS |
| C139 | functions_jobs | FOREIGN KEY | `FOREIGN KEY(project_id,environment,function_id,build_id) REFERENCES functions_builds(project_id,environment,function_id,id) ON DELETE RESTRICT` | T-DB, T-SCHEMA-SEMANTICS |
| C140 | functions_jobs | FOREIGN KEY | `FOREIGN KEY(project_id,environment,function_id,deployment_id) REFERENCES functions_deployments(project_id,environment,function_id,id) ON DELETE RESTRICT` | T-DB, T-SCHEMA-SEMANTICS |
| C141 | functions_jobs | FOREIGN KEY | `FOREIGN KEY(project_id,environment,function_id,execution_id) REFERENCES functions_executions(project_id,environment,function_id,id) ON DELETE RESTRICT` | T-DB, T-SCHEMA-SEMANTICS |
| C142 | functions_jobs | FOREIGN KEY | `FOREIGN KEY(project_id,environment,execution_id,attempt_id) REFERENCES functions_attempts(project_id,environment,execution_id,id) ON DELETE RESTRICT` | T-DB, T-SCHEMA-SEMANTICS |
| C143 | functions_jobs | FOREIGN KEY | `FOREIGN KEY(worker_id) REFERENCES functions_workers(id) ON DELETE RESTRICT` | T-DB, T-SCHEMA-SEMANTICS |
| C144 | functions_jobs | CHECK | `CHECK(num_nonnulls(build_id,deployment_id,execution_id)=1)` | T-DB, T-SCHEMA-SEMANTICS |
| C146 | functions_jobs | INDEX | `INDEX(state,available_at,project_id)` | T-DB, T-SCHEMA-SEMANTICS |
| C147 | functions_jobs | INDEX | `INDEX(lease_expires_at) WHERE state IN ('leased','running')` | T-DB, T-SCHEMA-SEMANTICS |
| C148 | functions_jobs | CHECK | `CHECK(state IN ('queued','leased','running','retry_wait','terminal'))` | T-DB, T-SCHEMA-SEMANTICS |
| C149 | functions_jobs | CHECK | `CHECK(generation IS NULL OR generation >= 0)` | T-DB, T-SCHEMA-SEMANTICS |
| C150 | functions_jobs | CHECK | `CHECK(attempt_count IS NULL OR attempt_count >= 0)` | T-DB, T-SCHEMA-SEMANTICS |
| C151 | functions_jobs | UNIQUE | `UNIQUE(lease_id)` | T-DB, T-SCHEMA-SEMANTICS |
| C152 | functions_jobs | CHECK | `CHECK((kind='execution' AND execution_id IS NOT NULL AND build_id IS NULL AND deployment_id IS NULL) OR (kind='build' AND build_id IS NOT NULL AND execution_id IS NULL AND deployment_id IS NULL) OR (kind='readiness' AND deployment_id IS NOT NULL AND build_id IS NULL AND execution_id IS NULL))` | T-DB, T-SCHEMA-SEMANTICS |
| C153 | functions_jobs | CHECK | `CHECK((kind='execution') OR attempt_id IS NULL)` | T-DB, T-SCHEMA-SEMANTICS |
| C154 | functions_triggers | FOREIGN KEY | `FOREIGN KEY(project_id) REFERENCES projects(id) ON DELETE RESTRICT` | T-DB, T-SCHEMA-SEMANTICS |
| C155 | functions_triggers | CHECK | `CHECK(environment IN ('development','production'))` | T-DB, T-SCHEMA-SEMANTICS |
| C156 | functions_triggers | UNIQUE | `UNIQUE(project_id,environment,id)` | T-DB, T-SCHEMA-SEMANTICS |
| C157 | functions_triggers | FOREIGN KEY | `FOREIGN KEY(project_id,environment,function_id) REFERENCES functions_functions(project_id,environment,id) ON DELETE RESTRICT` | T-DB, T-SCHEMA-SEMANTICS |
| C158 | functions_triggers | FOREIGN KEY | `FOREIGN KEY(project_id,environment,http_secret_version_id) REFERENCES functions_secret_versions(project_id,environment,id) ON DELETE RESTRICT` | T-DB, T-SCHEMA-SEMANTICS |
| C159 | functions_triggers | UNIQUE | `UNIQUE(function_id,name)` | T-DB, T-SCHEMA-SEMANTICS |
| C160 | functions_triggers | INDEX | `INDEX(project_id,environment,event_type,enabled)` | T-DB, T-SCHEMA-SEMANTICS |
| C161 | functions_triggers | CHECK | `CHECK(type IN ('event','schedule','signed_http'))` | T-DB, T-SCHEMA-SEMANTICS |
| C162 | functions_triggers | CHECK | `CHECK(revision IS NULL OR revision >= 0)` | T-DB, T-SCHEMA-SEMANTICS |
| C163 | functions_schedules | FOREIGN KEY | `FOREIGN KEY(project_id) REFERENCES projects(id) ON DELETE RESTRICT` | T-DB, T-SCHEMA-SEMANTICS |
| C164 | functions_schedules | CHECK | `CHECK(environment IN ('development','production'))` | T-DB, T-SCHEMA-SEMANTICS |
| C165 | functions_schedules | UNIQUE | `UNIQUE(project_id,environment,id)` | T-DB, T-SCHEMA-SEMANTICS |
| C166 | functions_schedules | FOREIGN KEY | `FOREIGN KEY(project_id,environment,trigger_id) REFERENCES functions_triggers(project_id,environment,id) ON DELETE RESTRICT` | T-DB, T-SCHEMA-SEMANTICS |
| C167 | functions_schedules | UNIQUE | `UNIQUE(trigger_id)` | T-DB, T-SCHEMA-SEMANTICS |
| C168 | functions_schedules | INDEX | `INDEX(next_due_at)` | T-DB, T-SCHEMA-SEMANTICS |
| C169 | functions_schedules | CHECK | `CHECK(revision IS NULL OR revision >= 0)` | T-DB, T-SCHEMA-SEMANTICS |
| C170 | functions_schedules | CHECK | `CHECK(overlap IN ('skip','queue') AND misfire='coalesce_latest' AND revision>=1)` | T-DB, T-SCHEMA-SEMANTICS |
| C171 | functions_deliveries | FOREIGN KEY | `FOREIGN KEY(project_id) REFERENCES projects(id) ON DELETE RESTRICT` | T-DB, T-SCHEMA-SEMANTICS |
| C172 | functions_deliveries | CHECK | `CHECK(environment IN ('development','production'))` | T-DB, T-SCHEMA-SEMANTICS |
| C173 | functions_deliveries | UNIQUE | `UNIQUE(project_id,environment,id)` | T-DB, T-SCHEMA-SEMANTICS |
| C174 | functions_deliveries | FOREIGN KEY | `FOREIGN KEY(project_id,environment,trigger_id) REFERENCES functions_triggers(project_id,environment,id) ON DELETE RESTRICT` | T-DB, T-SCHEMA-SEMANTICS |
| C175 | functions_deliveries | FOREIGN KEY | `FOREIGN KEY(project_id,environment,execution_id) REFERENCES functions_executions(project_id,environment,id) ON DELETE RESTRICT` | T-DB, T-SCHEMA-SEMANTICS |
| C176 | functions_deliveries | UNIQUE | `UNIQUE(trigger_id,event_id)` | T-DB, T-SCHEMA-SEMANTICS |
| C177 | functions_deliveries | UNIQUE | `UNIQUE(trigger_id,scheduled_at)` | T-DB, T-SCHEMA-SEMANTICS |
| C178 | functions_deliveries | INDEX | `INDEX(state,next_attempt_at)` | T-DB, T-SCHEMA-SEMANTICS |
| C179 | functions_deliveries | CHECK | `CHECK(state IN ('pending','admitted','skipped','dead_letter'))` | T-DB, T-SCHEMA-SEMANTICS |
| C180 | functions_deliveries | CHECK | `CHECK(attempts IS NULL OR attempts >= 0)` | T-DB, T-SCHEMA-SEMANTICS |
| C181 | functions_deliveries | CHECK | `CHECK(trigger_revision IS NULL OR trigger_revision >= 0)` | T-DB, T-SCHEMA-SEMANTICS |
| C182 | functions_outbox | FOREIGN KEY | `FOREIGN KEY(project_id) REFERENCES projects(id) ON DELETE RESTRICT` | T-DB, T-SCHEMA-SEMANTICS |
| C183 | functions_outbox | CHECK | `CHECK(environment IN ('development','production'))` | T-DB, T-SCHEMA-SEMANTICS |
| C184 | functions_outbox | UNIQUE | `UNIQUE(project_id,environment,id)` | T-DB, T-SCHEMA-SEMANTICS |
| C185 | functions_outbox | FOREIGN KEY | `FOREIGN KEY(project_id,environment,payload_object_id) REFERENCES functions_objects(project_id,environment,id) ON DELETE RESTRICT` | T-DB, T-SCHEMA-SEMANTICS |
| C186 | functions_outbox | FOREIGN KEY | `FOREIGN KEY(project_id,environment,origin_execution_id) REFERENCES functions_executions(project_id,environment,id) ON DELETE RESTRICT` | T-DB, T-SCHEMA-SEMANTICS |
| C187 | functions_outbox | UNIQUE | `UNIQUE(event_id)` | T-DB, T-SCHEMA-SEMANTICS |
| C188 | functions_outbox | CHECK | `CHECK(depth BETWEEN 0 AND 3)` | T-DB, T-SCHEMA-SEMANTICS |
| C189 | functions_outbox | INDEX | `INDEX(occurred_at) WHERE published_at IS NULL` | T-DB, T-SCHEMA-SEMANTICS |
| C190 | functions_outbox | CHECK | `CHECK(schema_version IS NULL OR schema_version >= 0)` | T-DB, T-SCHEMA-SEMANTICS |
| C191 | functions_outbox | CHECK | `CHECK(depth IS NULL OR depth >= 0)` | T-DB, T-SCHEMA-SEMANTICS |
| C192 | functions_quotas | FOREIGN KEY | `FOREIGN KEY(project_id) REFERENCES projects(id) ON DELETE RESTRICT` | T-DB, T-SCHEMA-SEMANTICS |
| C193 | functions_quotas | CHECK | `CHECK(environment IN ('development','production'))` | T-DB, T-SCHEMA-SEMANTICS |
| C194 | functions_quotas | UNIQUE | `UNIQUE(project_id,environment,id)` | T-DB, T-SCHEMA-SEMANTICS |
| C195 | functions_quotas | UNIQUE | `UNIQUE(project_id)` | T-DB, T-SCHEMA-SEMANTICS |
| C196 | functions_quotas | CHECK | `CHECK(running>=0 AND queued>=0 AND reserved_storage_bytes>=0)` | T-DB, T-SCHEMA-SEMANTICS |
| C197 | functions_quotas | CHECK | `CHECK(revision IS NULL OR revision >= 0)` | T-DB, T-SCHEMA-SEMANTICS |
| C198 | functions_quotas | CHECK | `CHECK(max_concurrency IS NULL OR max_concurrency >= 0)` | T-DB, T-SCHEMA-SEMANTICS |
| C199 | functions_quotas | CHECK | `CHECK(max_queue IS NULL OR max_queue >= 0)` | T-DB, T-SCHEMA-SEMANTICS |
| C200 | functions_quotas | CHECK | `CHECK(max_storage_bytes IS NULL OR max_storage_bytes >= 0)` | T-DB, T-SCHEMA-SEMANTICS |
| C201 | functions_quotas | CHECK | `CHECK(running IS NULL OR running >= 0)` | T-DB, T-SCHEMA-SEMANTICS |
| C202 | functions_quotas | CHECK | `CHECK(queued IS NULL OR queued >= 0)` | T-DB, T-SCHEMA-SEMANTICS |
| C203 | functions_quotas | CHECK | `CHECK(reserved_storage_bytes IS NULL OR reserved_storage_bytes >= 0)` | T-DB, T-SCHEMA-SEMANTICS |
| C204 | functions_quotas | CHECK | `CHECK(storage_bytes IS NULL OR storage_bytes >= 0)` | T-DB, T-SCHEMA-SEMANTICS |
| C205 | functions_quotas | CHECK | `CHECK(max_concurrency BETWEEN 1 AND 4 AND max_queue BETWEEN 1 AND 100 AND max_storage_bytes BETWEEN 1048576 AND 1073741824)` | T-DB, T-SCHEMA-SEMANTICS |
| C206 | functions_reservations | FOREIGN KEY | `FOREIGN KEY(project_id) REFERENCES projects(id) ON DELETE RESTRICT` | T-DB, T-SCHEMA-SEMANTICS |
| C207 | functions_reservations | CHECK | `CHECK(environment IN ('development','production'))` | T-DB, T-SCHEMA-SEMANTICS |
| C208 | functions_reservations | UNIQUE | `UNIQUE(project_id,environment,id)` | T-DB, T-SCHEMA-SEMANTICS |
| C209 | functions_reservations | FOREIGN KEY | `FOREIGN KEY(project_id,environment,execution_id) REFERENCES functions_executions(project_id,environment,id) ON DELETE RESTRICT` | T-DB, T-SCHEMA-SEMANTICS |
| C210 | functions_reservations | FOREIGN KEY | `FOREIGN KEY(project_id,environment,build_id) REFERENCES functions_builds(project_id,environment,id) ON DELETE RESTRICT` | T-DB, T-SCHEMA-SEMANTICS |
| C211 | functions_reservations | CHECK | `CHECK(num_nonnulls(execution_id,build_id)=1)` | T-DB, T-SCHEMA-SEMANTICS |
| C212 | functions_reservations | UNIQUE | `UNIQUE(execution_id,kind)` | T-DB, T-SCHEMA-SEMANTICS |
| C213 | functions_reservations | UNIQUE | `UNIQUE(build_id,kind)` | T-DB, T-SCHEMA-SEMANTICS |
| C214 | functions_reservations | INDEX | `INDEX(expires_at) WHERE settled_at IS NULL` | T-DB, T-SCHEMA-SEMANTICS |
| C215 | functions_usage_records | FOREIGN KEY | `FOREIGN KEY(project_id) REFERENCES projects(id) ON DELETE RESTRICT` | T-DB, T-SCHEMA-SEMANTICS |
| C216 | functions_usage_records | CHECK | `CHECK(environment IN ('development','production'))` | T-DB, T-SCHEMA-SEMANTICS |
| C217 | functions_usage_records | UNIQUE | `UNIQUE(project_id,environment,id)` | T-DB, T-SCHEMA-SEMANTICS |
| C218 | functions_usage_records | FOREIGN KEY | `FOREIGN KEY(project_id,environment,attempt_id) REFERENCES functions_attempts(project_id,environment,id) ON DELETE RESTRICT` | T-DB, T-SCHEMA-SEMANTICS |
| C219 | functions_usage_records | FOREIGN KEY | `FOREIGN KEY(project_id,environment,build_id) REFERENCES functions_builds(project_id,environment,id) ON DELETE RESTRICT` | T-DB, T-SCHEMA-SEMANTICS |
| C221 | functions_usage_records | CHECK | `CHECK(quantity>=0)` | T-DB, T-SCHEMA-SEMANTICS |
| C224 | functions_usage_records | INDEX | `INDEX(project_id,environment,occurred_at)` | T-DB, T-SCHEMA-SEMANTICS |
| C225 | functions_usage_records | CHECK | `CHECK(quantity IS NULL OR quantity >= 0)` | T-DB, T-SCHEMA-SEMANTICS |
| C226 | functions_usage_daily | FOREIGN KEY | `FOREIGN KEY(project_id) REFERENCES projects(id) ON DELETE RESTRICT` | T-DB, T-SCHEMA-SEMANTICS |
| C227 | functions_usage_daily | CHECK | `CHECK(environment IN ('development','production'))` | T-DB, T-SCHEMA-SEMANTICS |
| C228 | functions_usage_daily | UNIQUE | `UNIQUE(project_id,environment,id)` | T-DB, T-SCHEMA-SEMANTICS |
| C229 | functions_usage_daily | FOREIGN KEY | `FOREIGN KEY(project_id,environment,function_id) REFERENCES functions_functions(project_id,environment,id) ON DELETE RESTRICT` | T-DB, T-SCHEMA-SEMANTICS |
| C230 | functions_usage_daily | UNIQUE | `UNIQUE(project_id,environment,function_id,day,meter)` | T-DB, T-SCHEMA-SEMANTICS |
| C231 | functions_usage_daily | INDEX | `INDEX(project_id,environment,day)` | T-DB, T-SCHEMA-SEMANTICS |
| C232 | functions_usage_daily | CHECK | `CHECK(quantity IS NULL OR quantity >= 0)` | T-DB, T-SCHEMA-SEMANTICS |
| C233 | functions_log_chunks | FOREIGN KEY | `FOREIGN KEY(project_id) REFERENCES projects(id) ON DELETE RESTRICT` | T-DB, T-SCHEMA-SEMANTICS |
| C234 | functions_log_chunks | CHECK | `CHECK(environment IN ('development','production'))` | T-DB, T-SCHEMA-SEMANTICS |
| C235 | functions_log_chunks | UNIQUE | `UNIQUE(project_id,environment,id)` | T-DB, T-SCHEMA-SEMANTICS |
| C236 | functions_log_chunks | FOREIGN KEY | `FOREIGN KEY(project_id,environment,build_id) REFERENCES functions_builds(project_id,environment,id) ON DELETE RESTRICT` | T-DB, T-SCHEMA-SEMANTICS |
| C237 | functions_log_chunks | FOREIGN KEY | `FOREIGN KEY(project_id,environment,deployment_id) REFERENCES functions_deployments(project_id,environment,id) ON DELETE RESTRICT` | T-DB, T-SCHEMA-SEMANTICS |
| C238 | functions_log_chunks | FOREIGN KEY | `FOREIGN KEY(project_id,environment,attempt_id) REFERENCES functions_attempts(project_id,environment,id) ON DELETE RESTRICT` | T-DB, T-SCHEMA-SEMANTICS |
| C239 | functions_log_chunks | FOREIGN KEY | `FOREIGN KEY(project_id,environment,object_id) REFERENCES functions_objects(project_id,environment,id) ON DELETE RESTRICT` | T-DB, T-SCHEMA-SEMANTICS |
| C240 | functions_log_chunks | CHECK | `CHECK(num_nonnulls(build_id,deployment_id,attempt_id)=1)` | T-DB, T-SCHEMA-SEMANTICS |
| C244 | functions_log_chunks | CHECK | `CHECK(sequence IS NULL OR sequence >= 0)` | T-DB, T-SCHEMA-SEMANTICS |
| C245 | functions_audit | FOREIGN KEY | `FOREIGN KEY(project_id) REFERENCES projects(id) ON DELETE RESTRICT` | T-DB, T-SCHEMA-SEMANTICS |
| C246 | functions_audit | CHECK | `CHECK(environment IN ('development','production'))` | T-DB, T-SCHEMA-SEMANTICS |
| C247 | functions_audit | UNIQUE | `UNIQUE(project_id,environment,id)` | T-DB, T-SCHEMA-SEMANTICS |
| C248 | functions_audit | INDEX | `INDEX(project_id,environment,created_at,id)` | T-DB, T-SCHEMA-SEMANTICS |
| C249 | functions_audit | INDEX | `INDEX(request_id)` | T-DB, T-SCHEMA-SEMANTICS |
| C250 | functions_idempotency | FOREIGN KEY | `FOREIGN KEY(project_id) REFERENCES projects(id) ON DELETE RESTRICT` | T-DB, T-SCHEMA-SEMANTICS |
| C251 | functions_idempotency | CHECK | `CHECK(environment IN ('development','production'))` | T-DB, T-SCHEMA-SEMANTICS |
| C252 | functions_idempotency | UNIQUE | `UNIQUE(project_id,environment,id)` | T-DB, T-SCHEMA-SEMANTICS |
| C253 | functions_idempotency | FOREIGN KEY | `FOREIGN KEY(project_id,environment,function_id) REFERENCES functions_functions(project_id,environment,id) ON DELETE RESTRICT` | T-DB, T-SCHEMA-SEMANTICS |
| C254 | functions_idempotency | UNIQUE | `UNIQUE(project_id,environment,actor_hash,operation,key)` | T-DB, T-SCHEMA-SEMANTICS |
| C255 | functions_idempotency | INDEX | `INDEX(expires_at)` | T-DB, T-SCHEMA-SEMANTICS |
| C256 | functions_idempotency | CHECK | `CHECK(response_status IS NULL OR response_status >= 0)` | T-DB, T-SCHEMA-SEMANTICS |
| C257 | functions_dead_letters | FOREIGN KEY | `FOREIGN KEY(project_id) REFERENCES projects(id) ON DELETE RESTRICT` | T-DB, T-SCHEMA-SEMANTICS |
| C258 | functions_dead_letters | CHECK | `CHECK(environment IN ('development','production'))` | T-DB, T-SCHEMA-SEMANTICS |
| C259 | functions_dead_letters | UNIQUE | `UNIQUE(project_id,environment,id)` | T-DB, T-SCHEMA-SEMANTICS |
| C260 | functions_dead_letters | FOREIGN KEY | `FOREIGN KEY(project_id,environment,execution_id) REFERENCES functions_executions(project_id,environment,id) ON DELETE RESTRICT` | T-DB, T-SCHEMA-SEMANTICS |
| C261 | functions_dead_letters | FOREIGN KEY | `FOREIGN KEY(project_id,environment,delivery_id) REFERENCES functions_deliveries(project_id,environment,id) ON DELETE RESTRICT` | T-DB, T-SCHEMA-SEMANTICS |
| C262 | functions_dead_letters | FOREIGN KEY | `FOREIGN KEY(project_id,environment,last_attempt_id) REFERENCES functions_attempts(project_id,environment,id) ON DELETE RESTRICT` | T-DB, T-SCHEMA-SEMANTICS |
| C263 | functions_dead_letters | CHECK | `CHECK(num_nonnulls(execution_id,delivery_id)=1)` | T-DB, T-SCHEMA-SEMANTICS |
| C264 | functions_dead_letters | UNIQUE | `UNIQUE(execution_id)` | T-DB, T-SCHEMA-SEMANTICS |
| C265 | functions_dead_letters | UNIQUE | `UNIQUE(delivery_id)` | T-DB, T-SCHEMA-SEMANTICS |
| C266 | functions_dead_letters | INDEX | `INDEX(project_id,environment,created_at)` | T-DB, T-SCHEMA-SEMANTICS |
| C267 | functions_operations | FOREIGN KEY | `FOREIGN KEY(project_id) REFERENCES projects(id) ON DELETE RESTRICT` | T-DB, T-SCHEMA-SEMANTICS |
| C268 | functions_operations | CHECK | `CHECK(environment IN ('development','production'))` | T-DB, T-SCHEMA-SEMANTICS |
| C269 | functions_operations | UNIQUE | `UNIQUE(project_id,environment,id)` | T-DB, T-SCHEMA-SEMANTICS |
| C270 | functions_operations | INDEX | `INDEX(project_id,environment,state,created_at)` | T-DB, T-SCHEMA-SEMANTICS |
| C271 | functions_operations | CHECK | `CHECK(state IN ('pending','draining','purging','succeeded','failed'))` | T-DB, T-SCHEMA-SEMANTICS |
| C272 | functions_service_operations | FOREIGN KEY | `FOREIGN KEY(project_id) REFERENCES projects(id) ON DELETE RESTRICT` | T-DB, T-SCHEMA-SEMANTICS |
| C273 | functions_service_operations | CHECK | `CHECK(environment IN ('development','production'))` | T-DB, T-SCHEMA-SEMANTICS |
| C274 | functions_service_operations | UNIQUE | `UNIQUE(project_id,environment,id)` | T-DB, T-SCHEMA-SEMANTICS |
| C275 | functions_service_operations | FOREIGN KEY | `FOREIGN KEY(project_id,environment,execution_id) REFERENCES functions_executions(project_id,environment,id) ON DELETE RESTRICT` | T-DB, T-SCHEMA-SEMANTICS |
| C276 | functions_service_operations | FOREIGN KEY | `FOREIGN KEY(project_id,environment,execution_id,attempt_id) REFERENCES functions_attempts(project_id,environment,execution_id,id) ON DELETE RESTRICT` | T-DB, T-SCHEMA-SEMANTICS |
| C277 | functions_service_operations | FOREIGN KEY | `FOREIGN KEY(project_id,environment,result_object_id) REFERENCES functions_objects(project_id,environment,id) ON DELETE RESTRICT` | T-DB, T-SCHEMA-SEMANTICS |
| C278 | functions_service_operations | UNIQUE | `UNIQUE(execution_id,operation_id)` | T-DB, T-SCHEMA-SEMANTICS |
| C279 | functions_service_operations | CHECK | `CHECK(state IN ('pending','succeeded','failed','uncertain'))` | T-DB, T-SCHEMA-SEMANTICS |
| C280 | functions_job_leases | UNIQUE | `UNIQUE(project_id,environment,id)` | T-DB, T-SCHEMA-SEMANTICS |
| C281 | functions_job_leases | FOREIGN KEY | `FOREIGN KEY(project_id) REFERENCES projects(id) ON DELETE RESTRICT` | T-DB, T-SCHEMA-SEMANTICS |
| C282 | functions_job_leases | FOREIGN KEY | `FOREIGN KEY(project_id,environment,job_id) REFERENCES functions_jobs(project_id,environment,id) ON DELETE RESTRICT` | T-DB, T-SCHEMA-SEMANTICS |
| C283 | functions_job_leases | FOREIGN KEY | `FOREIGN KEY(worker_id) REFERENCES functions_workers(id) ON DELETE RESTRICT` | T-DB, T-SCHEMA-SEMANTICS |
| C284 | functions_job_leases | FOREIGN KEY | `FOREIGN KEY(project_id,environment,execution_id,execution_attempt_id) REFERENCES functions_attempts(project_id,environment,execution_id,id) ON DELETE RESTRICT` | T-DB, T-SCHEMA-SEMANTICS |
| C285 | functions_job_leases | UNIQUE | `UNIQUE(job_id,generation)` | T-DB, T-SCHEMA-SEMANTICS |
| C286 | functions_job_leases | UNIQUE | `UNIQUE(worker_id,claim_request_id)` | T-DB, T-SCHEMA-SEMANTICS |
| C287 | functions_job_leases | CHECK | `CHECK(environment IN ('development','production') AND kind IN ('build','execution','readiness'))` | T-DB, T-SCHEMA-SEMANTICS |
| C288 | functions_job_leases | CHECK | `CHECK((kind='execution' AND execution_id IS NOT NULL AND execution_attempt_id IS NOT NULL) OR (kind IN ('build','readiness') AND execution_id IS NULL AND execution_attempt_id IS NULL))` | T-DB, T-SCHEMA-SEMANTICS |
| C289 | functions_job_leases | CHECK | `CHECK(state IN ('leased','running','succeeded','failed','timed_out','canceled','uncertain'))` | T-DB, T-SCHEMA-SEMANTICS |
| C290 | functions_job_leases | INDEX | `INDEX(lease_expires_at)` | T-DB, T-SCHEMA-SEMANTICS |
| C291 | functions_jobs | FOREIGN KEY | `FOREIGN KEY(project_id,environment,id,lease_id) REFERENCES functions_job_leases(project_id,environment,job_id,id) ON DELETE RESTRICT DEFERRABLE INITIALLY DEFERRED` | T-DB, T-SCHEMA-SEMANTICS |
| C292 | functions_log_chunks | FOREIGN KEY | `FOREIGN KEY(project_id,environment,lease_id) REFERENCES functions_job_leases(project_id,environment,id) ON DELETE RESTRICT` | T-DB, T-SCHEMA-SEMANTICS |
| C293 | functions_usage_records | FOREIGN KEY | `FOREIGN KEY(project_id,environment,lease_id) REFERENCES functions_job_leases(project_id,environment,id) ON DELETE RESTRICT` | T-DB, T-SCHEMA-SEMANTICS |
| C294 | functions_usage_records | UNIQUE | `UNIQUE(lease_id,meter)` | T-DB, T-SCHEMA-SEMANTICS |
| C295 | functions_log_chunks | UNIQUE | `UNIQUE(lease_id,sequence)` | T-DB, T-SCHEMA-SEMANTICS |
| C296 | functions_executions | UNIQUE | `UNIQUE(project_id,environment,function_id,id)` | T-DB, T-SCHEMA-SEMANTICS |
| C297 | functions_job_leases | UNIQUE | `UNIQUE(project_id,environment,job_id,id)` | T-DB, T-SCHEMA-SEMANTICS |
