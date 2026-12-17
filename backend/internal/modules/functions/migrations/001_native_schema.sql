-- functions_001_native_schema: additive native Functions persistence.
-- Requires project/admin migrations (projects and uuid_generate_v4).
-- Transaction ownership belongs to the native migration runner.
-- No runtime is qualified or enabled by this schema migration.

CREATE TABLE functions_runtimes (
  id uuid PRIMARY KEY DEFAULT uuid_generate_v4(),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now(),
  runtime_key text NOT NULL,
  language text NOT NULL,
  toolchain_version text NOT NULL,
  image_digest char(64) NOT NULL,
  adapter_digest char(64) NOT NULL,
  os text NOT NULL,
  arch text NOT NULL,
  protocol text NOT NULL,
  capabilities jsonb NOT NULL,
  status text NOT NULL,
  family text NOT NULL
);

CREATE TABLE functions_workers (
  id uuid PRIMARY KEY DEFAULT uuid_generate_v4(),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now(),
  pool text NOT NULL,
  certificate_fingerprint char(64) NOT NULL,
  capabilities jsonb NOT NULL,
  last_heartbeat_at timestamptz,
  revoked_at timestamptz,
  state text NOT NULL DEFAULT 'active'
);

CREATE TABLE functions_functions (
  id uuid PRIMARY KEY DEFAULT uuid_generate_v4(),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now(),
  project_id uuid NOT NULL,
  environment text NOT NULL,
  name varchar(63) NOT NULL,
  description varchar(500) NOT NULL DEFAULT '',
  runtime_id uuid NOT NULL,
  enabled boolean NOT NULL DEFAULT false,
  state text NOT NULL,
  generation bigint NOT NULL DEFAULT 0,
  policy_epoch bigint NOT NULL DEFAULT 0,
  retention_policy jsonb NOT NULL DEFAULT '{}',
  active_deployment_id uuid,
  deleted_at timestamptz
);

CREATE TABLE functions_objects (
  id uuid PRIMARY KEY DEFAULT uuid_generate_v4(),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now(),
  project_id uuid NOT NULL,
  environment text NOT NULL,
  kind text NOT NULL,
  storage_key text NOT NULL,
  sha256 char(64) NOT NULL,
  size_bytes bigint NOT NULL,
  state text NOT NULL,
  manifest_sha256 char(64),
  signing_key_id text,
  unreferenced_at timestamptz
);

CREATE TABLE functions_sources (
  id uuid PRIMARY KEY DEFAULT uuid_generate_v4(),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now(),
  project_id uuid NOT NULL,
  environment text NOT NULL,
  function_id uuid NOT NULL,
  object_id uuid NOT NULL,
  manifest jsonb NOT NULL,
  state text NOT NULL,
  diagnostics jsonb NOT NULL DEFAULT '[]'
);

CREATE TABLE functions_builds (
  id uuid PRIMARY KEY DEFAULT uuid_generate_v4(),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now(),
  project_id uuid NOT NULL,
  environment text NOT NULL,
  function_id uuid NOT NULL,
  source_id uuid NOT NULL,
  runtime_id uuid NOT NULL,
  state text NOT NULL,
  retry_of uuid,
  error_code text,
  logs_incomplete boolean NOT NULL DEFAULT false,
  deadline_at timestamptz NOT NULL,
  cancel_requested_at timestamptz
);

CREATE TABLE functions_versions (
  id uuid PRIMARY KEY DEFAULT uuid_generate_v4(),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now(),
  project_id uuid NOT NULL,
  environment text NOT NULL,
  function_id uuid NOT NULL,
  build_id uuid NOT NULL,
  runtime_id uuid NOT NULL,
  object_id uuid NOT NULL,
  number bigint NOT NULL,
  manifest jsonb NOT NULL
);

CREATE TABLE functions_configurations (
  id uuid PRIMARY KEY DEFAULT uuid_generate_v4(),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now(),
  project_id uuid NOT NULL,
  environment text NOT NULL,
  function_id uuid NOT NULL,
  revision bigint NOT NULL,
  environment_variables jsonb NOT NULL,
  limits jsonb NOT NULL,
  invocation_policy jsonb NOT NULL,
  content_hash char(64) NOT NULL,
  retry_policy jsonb NOT NULL DEFAULT '{"mode":"none","max_attempts":1,"side_effects":"none"}'
);

CREATE TABLE functions_secrets (
  id uuid PRIMARY KEY DEFAULT uuid_generate_v4(),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now(),
  project_id uuid NOT NULL,
  environment text NOT NULL,
  name varchar(64) NOT NULL,
  active_version_id uuid,
  revoked boolean NOT NULL DEFAULT false,
  policy_epoch bigint NOT NULL DEFAULT 0,
  deleted_at timestamptz
);

CREATE TABLE functions_secret_versions (
  id uuid PRIMARY KEY DEFAULT uuid_generate_v4(),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now(),
  project_id uuid NOT NULL,
  environment text NOT NULL,
  secret_id uuid NOT NULL,
  number bigint NOT NULL,
  ciphertext bytea,
  wrapped_key bytea,
  key_id text NOT NULL,
  nonce bytea,
  revoked boolean NOT NULL DEFAULT false,
  purged_at timestamptz
);

CREATE TABLE functions_secret_refs (
  id uuid PRIMARY KEY DEFAULT uuid_generate_v4(),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now(),
  project_id uuid NOT NULL,
  environment text NOT NULL,
  configuration_id uuid NOT NULL,
  secret_id uuid NOT NULL,
  version_id uuid NOT NULL,
  name varchar(64) NOT NULL
);

CREATE TABLE functions_grants (
  id uuid PRIMARY KEY DEFAULT uuid_generate_v4(),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now(),
  project_id uuid NOT NULL,
  environment text NOT NULL,
  configuration_id uuid NOT NULL,
  service text NOT NULL,
  actions jsonb NOT NULL,
  resources jsonb NOT NULL,
  mode text NOT NULL,
  limits jsonb NOT NULL
);

CREATE TABLE functions_deployments (
  id uuid PRIMARY KEY DEFAULT uuid_generate_v4(),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now(),
  project_id uuid NOT NULL,
  environment text NOT NULL,
  function_id uuid NOT NULL,
  version_id uuid NOT NULL,
  configuration_id uuid NOT NULL,
  state text NOT NULL,
  activation_generation bigint,
  expected_generation bigint,
  rollback_of uuid,
  error_code text,
  cancel_requested_at timestamptz
);

CREATE TABLE functions_executions (
  id uuid PRIMARY KEY DEFAULT uuid_generate_v4(),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now(),
  project_id uuid NOT NULL,
  environment text NOT NULL,
  function_id uuid NOT NULL,
  deployment_id uuid NOT NULL,
  actor_key_id uuid,
  subject_id text,
  actor_type text NOT NULL,
  state text NOT NULL,
  input_object_id uuid,
  result_object_id uuid,
  deadline_at timestamptz NOT NULL,
  cancel_requested_at timestamptz,
  retry_of uuid,
  attempt_count integer NOT NULL DEFAULT 0,
  error_code text,
  terminal_at timestamptz,
  logs_incomplete boolean NOT NULL DEFAULT false
);

CREATE TABLE functions_attempts (
  id uuid PRIMARY KEY DEFAULT uuid_generate_v4(),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now(),
  project_id uuid NOT NULL,
  environment text NOT NULL,
  execution_id uuid NOT NULL,
  number integer NOT NULL,
  worker_id uuid,
  lease_generation bigint NOT NULL,
  state text NOT NULL,
  started_at timestamptz,
  completed_at timestamptz,
  duration_ms bigint,
  cpu_ms bigint,
  peak_memory_bytes bigint,
  side_effect_state text NOT NULL DEFAULT 'none'
);

CREATE TABLE functions_jobs (
  id uuid PRIMARY KEY DEFAULT uuid_generate_v4(),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now(),
  project_id uuid NOT NULL,
  environment text NOT NULL,
  kind text NOT NULL,
  function_id uuid NOT NULL,
  build_id uuid,
  deployment_id uuid,
  execution_id uuid,
  attempt_id uuid,
  worker_id uuid,
  state text NOT NULL,
  generation bigint NOT NULL DEFAULT 0,
  lease_expires_at timestamptz,
  available_at timestamptz NOT NULL,
  deadline_at timestamptz NOT NULL,
  lease_id uuid,
  attempt_count integer NOT NULL DEFAULT 0
);

CREATE TABLE functions_triggers (
  id uuid PRIMARY KEY DEFAULT uuid_generate_v4(),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now(),
  project_id uuid NOT NULL,
  environment text NOT NULL,
  function_id uuid NOT NULL,
  name varchar(63) NOT NULL,
  type text NOT NULL,
  enabled boolean NOT NULL DEFAULT false,
  revision bigint NOT NULL,
  event_type text,
  resource_filter text,
  input_template jsonb,
  http_secret_version_id uuid,
  deleted_at timestamptz
);

CREATE TABLE functions_schedules (
  id uuid PRIMARY KEY DEFAULT uuid_generate_v4(),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now(),
  project_id uuid NOT NULL,
  environment text NOT NULL,
  trigger_id uuid NOT NULL,
  cron text NOT NULL,
  timezone text NOT NULL,
  overlap text NOT NULL,
  misfire text NOT NULL,
  revision bigint NOT NULL,
  next_due_at timestamptz NOT NULL,
  last_due_at timestamptz
);

CREATE TABLE functions_deliveries (
  id uuid PRIMARY KEY DEFAULT uuid_generate_v4(),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now(),
  project_id uuid NOT NULL,
  environment text NOT NULL,
  trigger_id uuid NOT NULL,
  event_id uuid NOT NULL,
  payload_hash char(64) NOT NULL,
  execution_id uuid,
  scheduled_at timestamptz,
  state text NOT NULL,
  attempts integer NOT NULL DEFAULT 0,
  next_attempt_at timestamptz,
  reason text,
  trigger_revision bigint NOT NULL,
  trigger_snapshot jsonb NOT NULL
);

CREATE TABLE functions_outbox (
  id uuid PRIMARY KEY DEFAULT uuid_generate_v4(),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now(),
  project_id uuid NOT NULL,
  environment text NOT NULL,
  event_id uuid NOT NULL,
  event_type text NOT NULL,
  resource_id uuid,
  schema_version integer NOT NULL,
  payload_object_id uuid,
  occurred_at timestamptz NOT NULL,
  origin_execution_id uuid,
  depth integer NOT NULL DEFAULT 0,
  published_at timestamptz
);

CREATE TABLE functions_quotas (
  id uuid PRIMARY KEY DEFAULT uuid_generate_v4(),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now(),
  project_id uuid NOT NULL,
  environment text NOT NULL,
  revision bigint NOT NULL,
  max_concurrency integer NOT NULL,
  max_queue integer NOT NULL,
  max_storage_bytes bigint NOT NULL,
  running integer NOT NULL DEFAULT 0,
  queued integer NOT NULL DEFAULT 0,
  reserved_storage_bytes bigint NOT NULL DEFAULT 0,
  policy jsonb NOT NULL,
  storage_bytes bigint NOT NULL DEFAULT 0
);

CREATE TABLE functions_reservations (
  id uuid PRIMARY KEY DEFAULT uuid_generate_v4(),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now(),
  project_id uuid NOT NULL,
  environment text NOT NULL,
  execution_id uuid,
  build_id uuid,
  kind text NOT NULL,
  budget jsonb NOT NULL,
  settled_at timestamptz,
  expires_at timestamptz NOT NULL
);

CREATE TABLE functions_usage_records (
  id uuid PRIMARY KEY DEFAULT uuid_generate_v4(),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now(),
  project_id uuid NOT NULL,
  environment text NOT NULL,
  attempt_id uuid,
  build_id uuid,
  meter text NOT NULL,
  quantity bigint NOT NULL,
  occurred_at timestamptz NOT NULL,
  lease_id uuid NOT NULL
);

CREATE TABLE functions_usage_daily (
  id uuid PRIMARY KEY DEFAULT uuid_generate_v4(),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now(),
  project_id uuid NOT NULL,
  environment text NOT NULL,
  function_id uuid NOT NULL,
  day date NOT NULL,
  meter text NOT NULL,
  quantity bigint NOT NULL
);

CREATE TABLE functions_log_chunks (
  id uuid PRIMARY KEY DEFAULT uuid_generate_v4(),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now(),
  project_id uuid NOT NULL,
  environment text NOT NULL,
  build_id uuid,
  deployment_id uuid,
  attempt_id uuid,
  object_id uuid NOT NULL,
  sequence bigint NOT NULL,
  sha256 char(64) NOT NULL,
  truncated boolean NOT NULL DEFAULT false,
  lease_id uuid NOT NULL
);

CREATE TABLE functions_audit (
  id uuid PRIMARY KEY DEFAULT uuid_generate_v4(),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now(),
  project_id uuid NOT NULL,
  environment text NOT NULL,
  actor_id text NOT NULL,
  actor_type text NOT NULL,
  action text NOT NULL,
  resource_id uuid,
  request_id uuid NOT NULL,
  outcome text NOT NULL,
  metadata jsonb NOT NULL
);

CREATE TABLE functions_idempotency (
  id uuid PRIMARY KEY DEFAULT uuid_generate_v4(),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now(),
  project_id uuid NOT NULL,
  environment text NOT NULL,
  actor_hash char(64) NOT NULL,
  operation text NOT NULL,
  function_id uuid,
  key uuid NOT NULL,
  request_hash char(64) NOT NULL,
  response_status integer,
  response_metadata jsonb,
  expires_at timestamptz NOT NULL
);

CREATE TABLE functions_dead_letters (
  id uuid PRIMARY KEY DEFAULT uuid_generate_v4(),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now(),
  project_id uuid NOT NULL,
  environment text NOT NULL,
  execution_id uuid,
  delivery_id uuid,
  reason text NOT NULL,
  last_attempt_id uuid,
  resolved_at timestamptz,
  resolution text
);

CREATE TABLE functions_operations (
  id uuid PRIMARY KEY DEFAULT uuid_generate_v4(),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now(),
  project_id uuid NOT NULL,
  environment text NOT NULL,
  kind text NOT NULL,
  resource_id uuid NOT NULL,
  state text NOT NULL,
  error_code text,
  completed_at timestamptz
);

CREATE TABLE functions_service_operations (
  id uuid PRIMARY KEY DEFAULT uuid_generate_v4(),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now(),
  project_id uuid NOT NULL,
  environment text NOT NULL,
  execution_id uuid NOT NULL,
  attempt_id uuid NOT NULL,
  operation_id uuid NOT NULL,
  service text NOT NULL,
  action text NOT NULL,
  resource text NOT NULL,
  request_hash char(64) NOT NULL,
  state text NOT NULL,
  result_object_id uuid
);

CREATE TABLE functions_job_leases (
  id uuid PRIMARY KEY DEFAULT uuid_generate_v4(),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now(),
  project_id uuid NOT NULL,
  environment text NOT NULL,
  job_id uuid NOT NULL,
  worker_id uuid NOT NULL,
  generation bigint NOT NULL,
  kind text NOT NULL,
  execution_id uuid,
  execution_attempt_id uuid,
  claim_request_id uuid NOT NULL,
  lease_token_hash char(64) NOT NULL,
  claim_reply_sealed bytea,
  claim_reply_key_id text,
  claim_reply_expires_at timestamptz,
  lease_expires_at timestamptz NOT NULL,
  leased_at timestamptz NOT NULL,
  sandbox_started_at timestamptz,
  adapter_ready_at timestamptz,
  finished_at timestamptz,
  state text NOT NULL,
  duration_ms bigint,
  cold_start_ms bigint,
  cpu_ms bigint,
  peak_memory_bytes bigint,
  memory_mib_ms bigint
);

ALTER TABLE functions_runtimes ADD CONSTRAINT functions_c001 UNIQUE(runtime_key);

ALTER TABLE functions_workers ADD CONSTRAINT functions_c004 UNIQUE(certificate_fingerprint);

ALTER TABLE functions_functions ADD CONSTRAINT functions_c009 UNIQUE(project_id,environment,id);

ALTER TABLE functions_functions ADD CONSTRAINT functions_c010 UNIQUE(project_id,environment,name);

ALTER TABLE functions_objects ADD CONSTRAINT functions_c020 UNIQUE(project_id,environment,id);

ALTER TABLE functions_objects ADD CONSTRAINT functions_c021 UNIQUE(storage_key);

ALTER TABLE functions_objects ADD CONSTRAINT functions_c022 UNIQUE(project_id,environment,kind,sha256);

ALTER TABLE functions_sources ADD CONSTRAINT functions_c029 UNIQUE(project_id,environment,id);

ALTER TABLE functions_sources ADD CONSTRAINT functions_c030 UNIQUE(project_id,environment,function_id,id);

ALTER TABLE functions_sources ADD CONSTRAINT functions_c033 UNIQUE(project_id,environment,function_id,object_id);

ALTER TABLE functions_builds ADD CONSTRAINT functions_c038 UNIQUE(project_id,environment,id);

ALTER TABLE functions_builds ADD CONSTRAINT functions_c039 UNIQUE(project_id,environment,function_id,id);

ALTER TABLE functions_versions ADD CONSTRAINT functions_c048 UNIQUE(project_id,environment,id);

ALTER TABLE functions_versions ADD CONSTRAINT functions_c049 UNIQUE(project_id,environment,function_id,id);

ALTER TABLE functions_versions ADD CONSTRAINT functions_c054 UNIQUE(function_id,number);

ALTER TABLE functions_versions ADD CONSTRAINT functions_c055 UNIQUE(build_id);

ALTER TABLE functions_configurations ADD CONSTRAINT functions_c060 UNIQUE(project_id,environment,id);

ALTER TABLE functions_configurations ADD CONSTRAINT functions_c061 UNIQUE(project_id,environment,function_id,id);

ALTER TABLE functions_configurations ADD CONSTRAINT functions_c063 UNIQUE(function_id,revision);

ALTER TABLE functions_secrets ADD CONSTRAINT functions_c069 UNIQUE(project_id,environment,id);

ALTER TABLE functions_secrets ADD CONSTRAINT functions_c070 UNIQUE(project_id,environment,name);

ALTER TABLE functions_secret_versions ADD CONSTRAINT functions_c075 UNIQUE(project_id,environment,id);

ALTER TABLE functions_secret_versions ADD CONSTRAINT functions_c076 UNIQUE(project_id,environment,secret_id,id);

ALTER TABLE functions_secret_versions ADD CONSTRAINT functions_c078 UNIQUE(secret_id,number);

ALTER TABLE functions_secret_refs ADD CONSTRAINT functions_c084 UNIQUE(project_id,environment,id);

ALTER TABLE functions_secret_refs ADD CONSTRAINT functions_c088 UNIQUE(configuration_id,name);

ALTER TABLE functions_grants ADD CONSTRAINT functions_c091 UNIQUE(project_id,environment,id);

ALTER TABLE functions_grants ADD CONSTRAINT functions_c093 UNIQUE(configuration_id,service);

ALTER TABLE functions_deployments ADD CONSTRAINT functions_c098 UNIQUE(project_id,environment,id);

ALTER TABLE functions_deployments ADD CONSTRAINT functions_c099 UNIQUE(project_id,environment,function_id,id);

ALTER TABLE functions_deployments ADD CONSTRAINT functions_c104 UNIQUE(function_id,activation_generation);

ALTER TABLE functions_executions ADD CONSTRAINT functions_c111 UNIQUE(project_id,environment,id);

ALTER TABLE functions_attempts ADD CONSTRAINT functions_c123 UNIQUE(project_id,environment,id);

ALTER TABLE functions_attempts ADD CONSTRAINT functions_c124 UNIQUE(project_id,environment,execution_id,id);

ALTER TABLE functions_attempts ADD CONSTRAINT functions_c127 UNIQUE(execution_id,number);

ALTER TABLE functions_jobs ADD CONSTRAINT functions_c137 UNIQUE(project_id,environment,id);

ALTER TABLE functions_jobs ADD CONSTRAINT functions_c151 UNIQUE(lease_id);

ALTER TABLE functions_triggers ADD CONSTRAINT functions_c156 UNIQUE(project_id,environment,id);

ALTER TABLE functions_triggers ADD CONSTRAINT functions_c159 UNIQUE(function_id,name);

ALTER TABLE functions_schedules ADD CONSTRAINT functions_c165 UNIQUE(project_id,environment,id);

ALTER TABLE functions_schedules ADD CONSTRAINT functions_c167 UNIQUE(trigger_id);

ALTER TABLE functions_deliveries ADD CONSTRAINT functions_c173 UNIQUE(project_id,environment,id);

ALTER TABLE functions_deliveries ADD CONSTRAINT functions_c176 UNIQUE(trigger_id,event_id);

ALTER TABLE functions_deliveries ADD CONSTRAINT functions_c177 UNIQUE(trigger_id,scheduled_at);

ALTER TABLE functions_outbox ADD CONSTRAINT functions_c184 UNIQUE(project_id,environment,id);

ALTER TABLE functions_outbox ADD CONSTRAINT functions_c187 UNIQUE(event_id);

ALTER TABLE functions_quotas ADD CONSTRAINT functions_c194 UNIQUE(project_id,environment,id);

ALTER TABLE functions_quotas ADD CONSTRAINT functions_c195 UNIQUE(project_id);

ALTER TABLE functions_reservations ADD CONSTRAINT functions_c208 UNIQUE(project_id,environment,id);

ALTER TABLE functions_reservations ADD CONSTRAINT functions_c212 UNIQUE(execution_id,kind);

ALTER TABLE functions_reservations ADD CONSTRAINT functions_c213 UNIQUE(build_id,kind);

ALTER TABLE functions_usage_records ADD CONSTRAINT functions_c217 UNIQUE(project_id,environment,id);

ALTER TABLE functions_usage_daily ADD CONSTRAINT functions_c228 UNIQUE(project_id,environment,id);

ALTER TABLE functions_usage_daily ADD CONSTRAINT functions_c230 UNIQUE(project_id,environment,function_id,day,meter);

ALTER TABLE functions_log_chunks ADD CONSTRAINT functions_c235 UNIQUE(project_id,environment,id);

ALTER TABLE functions_audit ADD CONSTRAINT functions_c247 UNIQUE(project_id,environment,id);

ALTER TABLE functions_idempotency ADD CONSTRAINT functions_c252 UNIQUE(project_id,environment,id);

ALTER TABLE functions_idempotency ADD CONSTRAINT functions_c254 UNIQUE(project_id,environment,actor_hash,operation,key);

ALTER TABLE functions_dead_letters ADD CONSTRAINT functions_c259 UNIQUE(project_id,environment,id);

ALTER TABLE functions_dead_letters ADD CONSTRAINT functions_c264 UNIQUE(execution_id);

ALTER TABLE functions_dead_letters ADD CONSTRAINT functions_c265 UNIQUE(delivery_id);

ALTER TABLE functions_operations ADD CONSTRAINT functions_c269 UNIQUE(project_id,environment,id);

ALTER TABLE functions_service_operations ADD CONSTRAINT functions_c274 UNIQUE(project_id,environment,id);

ALTER TABLE functions_service_operations ADD CONSTRAINT functions_c278 UNIQUE(execution_id,operation_id);

ALTER TABLE functions_job_leases ADD CONSTRAINT functions_c280 UNIQUE(project_id,environment,id);

ALTER TABLE functions_job_leases ADD CONSTRAINT functions_c285 UNIQUE(job_id,generation);

ALTER TABLE functions_job_leases ADD CONSTRAINT functions_c286 UNIQUE(worker_id,claim_request_id);

ALTER TABLE functions_usage_records ADD CONSTRAINT functions_c294 UNIQUE(lease_id,meter);

ALTER TABLE functions_log_chunks ADD CONSTRAINT functions_c295 UNIQUE(lease_id,sequence);

ALTER TABLE functions_executions ADD CONSTRAINT functions_c296 UNIQUE(project_id,environment,function_id,id);

ALTER TABLE functions_job_leases ADD CONSTRAINT functions_c297 UNIQUE(project_id,environment,job_id,id);

ALTER TABLE functions_runtimes ADD CONSTRAINT functions_c003 CHECK(status IN ('qualified','disabled','revoked'));

ALTER TABLE functions_workers ADD CONSTRAINT functions_c006 CHECK(state IN ('active','draining','revoked'));

ALTER TABLE functions_functions ADD CONSTRAINT functions_c008 CHECK(environment IN ('development','production'));

ALTER TABLE functions_functions ADD CONSTRAINT functions_c014 CHECK(state IN ('draft','enabled','disabled','deleting','deleted'));

ALTER TABLE functions_functions ADD CONSTRAINT functions_c015 CHECK(generation IS NULL OR generation >= 0);

ALTER TABLE functions_functions ADD CONSTRAINT functions_c016 CHECK(policy_epoch IS NULL OR policy_epoch >= 0);

ALTER TABLE functions_functions ADD CONSTRAINT functions_c017 CHECK((state='enabled' AND enabled) OR (state IN ('draft','disabled','deleting','deleted') AND NOT enabled));

ALTER TABLE functions_objects ADD CONSTRAINT functions_c019 CHECK(environment IN ('development','production'));

ALTER TABLE functions_objects ADD CONSTRAINT functions_c023 CHECK(size_bytes>=0);

ALTER TABLE functions_objects ADD CONSTRAINT functions_c025 CHECK(state IN ('quarantined','verified','rejected','deleting','deleted'));

ALTER TABLE functions_objects ADD CONSTRAINT functions_c026 CHECK(size_bytes IS NULL OR size_bytes >= 0);

ALTER TABLE functions_sources ADD CONSTRAINT functions_c028 CHECK(environment IN ('development','production'));

ALTER TABLE functions_sources ADD CONSTRAINT functions_c035 CHECK(state IN ('quarantined','validated','rejected'));

ALTER TABLE functions_builds ADD CONSTRAINT functions_c037 CHECK(environment IN ('development','production'));

ALTER TABLE functions_builds ADD CONSTRAINT functions_c045 CHECK(state IN ('queued','leased','running','succeeded','failed','canceled','timed_out','retry_wait'));

ALTER TABLE functions_versions ADD CONSTRAINT functions_c047 CHECK(environment IN ('development','production'));

ALTER TABLE functions_versions ADD CONSTRAINT functions_c056 CHECK(number IS NULL OR number >= 0);

ALTER TABLE functions_versions ADD CONSTRAINT functions_c057 CHECK(number>=1);

ALTER TABLE functions_configurations ADD CONSTRAINT functions_c059 CHECK(environment IN ('development','production'));

ALTER TABLE functions_configurations ADD CONSTRAINT functions_c065 CHECK(revision IS NULL OR revision >= 0);

ALTER TABLE functions_configurations ADD CONSTRAINT functions_c066 CHECK(jsonb_typeof(environment_variables)='object' AND jsonb_typeof(limits)='object' AND jsonb_typeof(invocation_policy)='object' AND jsonb_typeof(retry_policy)='object');

ALTER TABLE functions_secrets ADD CONSTRAINT functions_c068 CHECK(environment IN ('development','production'));

ALTER TABLE functions_secrets ADD CONSTRAINT functions_c072 CHECK(policy_epoch IS NULL OR policy_epoch >= 0);

ALTER TABLE functions_secret_versions ADD CONSTRAINT functions_c074 CHECK(environment IN ('development','production'));

ALTER TABLE functions_secret_versions ADD CONSTRAINT functions_c080 CHECK(number IS NULL OR number >= 0);

ALTER TABLE functions_secret_versions ADD CONSTRAINT functions_c081 CHECK((purged_at IS NULL AND ciphertext IS NOT NULL AND wrapped_key IS NOT NULL AND nonce IS NOT NULL) OR (purged_at IS NOT NULL AND revoked AND ciphertext IS NULL AND wrapped_key IS NULL AND nonce IS NULL));

ALTER TABLE functions_secret_refs ADD CONSTRAINT functions_c083 CHECK(environment IN ('development','production'));

ALTER TABLE functions_grants ADD CONSTRAINT functions_c090 CHECK(environment IN ('development','production'));

ALTER TABLE functions_grants ADD CONSTRAINT functions_c095 CHECK(mode IN ('service','caller') AND service IN ('database','storage','realtime','auth','media','notification','payment','ai'));

ALTER TABLE functions_deployments ADD CONSTRAINT functions_c097 CHECK(environment IN ('development','production'));

ALTER TABLE functions_deployments ADD CONSTRAINT functions_c106 CHECK(state IN ('preparing','ready','failed','canceled','active','superseded'));

ALTER TABLE functions_deployments ADD CONSTRAINT functions_c107 CHECK(activation_generation IS NULL OR activation_generation >= 0);

ALTER TABLE functions_deployments ADD CONSTRAINT functions_c108 CHECK(expected_generation IS NULL OR expected_generation >= 0);

ALTER TABLE functions_executions ADD CONSTRAINT functions_c110 CHECK(environment IN ('development','production'));

ALTER TABLE functions_executions ADD CONSTRAINT functions_c119 CHECK(state IN ('queued','leased','running','retry_wait','succeeded','failed','timed_out','canceled','dead_letter'));

ALTER TABLE functions_executions ADD CONSTRAINT functions_c120 CHECK(attempt_count IS NULL OR attempt_count >= 0);

ALTER TABLE functions_attempts ADD CONSTRAINT functions_c122 CHECK(environment IN ('development','production'));

ALTER TABLE functions_attempts ADD CONSTRAINT functions_c129 CHECK(state IN ('leased','running','succeeded','failed','timed_out','canceled','uncertain'));

ALTER TABLE functions_attempts ADD CONSTRAINT functions_c130 CHECK(number IS NULL OR number >= 0);

ALTER TABLE functions_attempts ADD CONSTRAINT functions_c131 CHECK(lease_generation IS NULL OR lease_generation >= 0);

ALTER TABLE functions_attempts ADD CONSTRAINT functions_c132 CHECK(duration_ms IS NULL OR duration_ms >= 0);

ALTER TABLE functions_attempts ADD CONSTRAINT functions_c133 CHECK(cpu_ms IS NULL OR cpu_ms >= 0);

ALTER TABLE functions_attempts ADD CONSTRAINT functions_c134 CHECK(peak_memory_bytes IS NULL OR peak_memory_bytes >= 0);

ALTER TABLE functions_jobs ADD CONSTRAINT functions_c136 CHECK(environment IN ('development','production'));

ALTER TABLE functions_jobs ADD CONSTRAINT functions_c144 CHECK(num_nonnulls(build_id,deployment_id,execution_id)=1);

ALTER TABLE functions_jobs ADD CONSTRAINT functions_c148 CHECK(state IN ('queued','leased','running','retry_wait','terminal'));

ALTER TABLE functions_jobs ADD CONSTRAINT functions_c149 CHECK(generation IS NULL OR generation >= 0);

ALTER TABLE functions_jobs ADD CONSTRAINT functions_c150 CHECK(attempt_count IS NULL OR attempt_count >= 0);

ALTER TABLE functions_jobs ADD CONSTRAINT functions_c152 CHECK((kind='execution' AND execution_id IS NOT NULL AND build_id IS NULL AND deployment_id IS NULL) OR (kind='build' AND build_id IS NOT NULL AND execution_id IS NULL AND deployment_id IS NULL) OR (kind='readiness' AND deployment_id IS NOT NULL AND build_id IS NULL AND execution_id IS NULL));

ALTER TABLE functions_jobs ADD CONSTRAINT functions_c153 CHECK((kind='execution') OR attempt_id IS NULL);

ALTER TABLE functions_triggers ADD CONSTRAINT functions_c155 CHECK(environment IN ('development','production'));

ALTER TABLE functions_triggers ADD CONSTRAINT functions_c161 CHECK(type IN ('event','schedule','signed_http'));

ALTER TABLE functions_triggers ADD CONSTRAINT functions_c162 CHECK(revision IS NULL OR revision >= 0);

ALTER TABLE functions_schedules ADD CONSTRAINT functions_c164 CHECK(environment IN ('development','production'));

ALTER TABLE functions_schedules ADD CONSTRAINT functions_c169 CHECK(revision IS NULL OR revision >= 0);

ALTER TABLE functions_schedules ADD CONSTRAINT functions_c170 CHECK(overlap IN ('skip','queue') AND misfire='coalesce_latest' AND revision>=1);

ALTER TABLE functions_deliveries ADD CONSTRAINT functions_c172 CHECK(environment IN ('development','production'));

ALTER TABLE functions_deliveries ADD CONSTRAINT functions_c179 CHECK(state IN ('pending','admitted','skipped','dead_letter'));

ALTER TABLE functions_deliveries ADD CONSTRAINT functions_c180 CHECK(attempts IS NULL OR attempts >= 0);

ALTER TABLE functions_deliveries ADD CONSTRAINT functions_c181 CHECK(trigger_revision IS NULL OR trigger_revision >= 0);

ALTER TABLE functions_outbox ADD CONSTRAINT functions_c183 CHECK(environment IN ('development','production'));

ALTER TABLE functions_outbox ADD CONSTRAINT functions_c188 CHECK(depth BETWEEN 0 AND 3);

ALTER TABLE functions_outbox ADD CONSTRAINT functions_c190 CHECK(schema_version IS NULL OR schema_version >= 0);

ALTER TABLE functions_outbox ADD CONSTRAINT functions_c191 CHECK(depth IS NULL OR depth >= 0);

ALTER TABLE functions_quotas ADD CONSTRAINT functions_c193 CHECK(environment IN ('development','production'));

ALTER TABLE functions_quotas ADD CONSTRAINT functions_c196 CHECK(running>=0 AND queued>=0 AND reserved_storage_bytes>=0);

ALTER TABLE functions_quotas ADD CONSTRAINT functions_c197 CHECK(revision IS NULL OR revision >= 0);

ALTER TABLE functions_quotas ADD CONSTRAINT functions_c198 CHECK(max_concurrency IS NULL OR max_concurrency >= 0);

ALTER TABLE functions_quotas ADD CONSTRAINT functions_c199 CHECK(max_queue IS NULL OR max_queue >= 0);

ALTER TABLE functions_quotas ADD CONSTRAINT functions_c200 CHECK(max_storage_bytes IS NULL OR max_storage_bytes >= 0);

ALTER TABLE functions_quotas ADD CONSTRAINT functions_c201 CHECK(running IS NULL OR running >= 0);

ALTER TABLE functions_quotas ADD CONSTRAINT functions_c202 CHECK(queued IS NULL OR queued >= 0);

ALTER TABLE functions_quotas ADD CONSTRAINT functions_c203 CHECK(reserved_storage_bytes IS NULL OR reserved_storage_bytes >= 0);

ALTER TABLE functions_quotas ADD CONSTRAINT functions_c204 CHECK(storage_bytes IS NULL OR storage_bytes >= 0);

ALTER TABLE functions_quotas ADD CONSTRAINT functions_c205 CHECK(max_concurrency BETWEEN 1 AND 4 AND max_queue BETWEEN 1 AND 100 AND max_storage_bytes BETWEEN 1048576 AND 1073741824);

ALTER TABLE functions_reservations ADD CONSTRAINT functions_c207 CHECK(environment IN ('development','production'));

ALTER TABLE functions_reservations ADD CONSTRAINT functions_c211 CHECK(num_nonnulls(execution_id,build_id)=1);

ALTER TABLE functions_usage_records ADD CONSTRAINT functions_c216 CHECK(environment IN ('development','production'));

ALTER TABLE functions_usage_records ADD CONSTRAINT functions_c221 CHECK(quantity>=0);

ALTER TABLE functions_usage_records ADD CONSTRAINT functions_c225 CHECK(quantity IS NULL OR quantity >= 0);

ALTER TABLE functions_usage_daily ADD CONSTRAINT functions_c227 CHECK(environment IN ('development','production'));

ALTER TABLE functions_usage_daily ADD CONSTRAINT functions_c232 CHECK(quantity IS NULL OR quantity >= 0);

ALTER TABLE functions_log_chunks ADD CONSTRAINT functions_c234 CHECK(environment IN ('development','production'));

ALTER TABLE functions_log_chunks ADD CONSTRAINT functions_c240 CHECK(num_nonnulls(build_id,deployment_id,attempt_id)=1);

ALTER TABLE functions_log_chunks ADD CONSTRAINT functions_c244 CHECK(sequence IS NULL OR sequence >= 0);

ALTER TABLE functions_audit ADD CONSTRAINT functions_c246 CHECK(environment IN ('development','production'));

ALTER TABLE functions_idempotency ADD CONSTRAINT functions_c251 CHECK(environment IN ('development','production'));

ALTER TABLE functions_idempotency ADD CONSTRAINT functions_c256 CHECK(response_status IS NULL OR response_status >= 0);

ALTER TABLE functions_dead_letters ADD CONSTRAINT functions_c258 CHECK(environment IN ('development','production'));

ALTER TABLE functions_dead_letters ADD CONSTRAINT functions_c263 CHECK(num_nonnulls(execution_id,delivery_id)=1);

ALTER TABLE functions_operations ADD CONSTRAINT functions_c268 CHECK(environment IN ('development','production'));

ALTER TABLE functions_operations ADD CONSTRAINT functions_c271 CHECK(state IN ('pending','draining','purging','succeeded','failed'));

ALTER TABLE functions_service_operations ADD CONSTRAINT functions_c273 CHECK(environment IN ('development','production'));

ALTER TABLE functions_service_operations ADD CONSTRAINT functions_c279 CHECK(state IN ('pending','succeeded','failed','uncertain'));

ALTER TABLE functions_job_leases ADD CONSTRAINT functions_c287 CHECK(environment IN ('development','production') AND kind IN ('build','execution','readiness'));

ALTER TABLE functions_job_leases ADD CONSTRAINT functions_c288 CHECK((kind='execution' AND execution_id IS NOT NULL AND execution_attempt_id IS NOT NULL) OR (kind IN ('build','readiness') AND execution_id IS NULL AND execution_attempt_id IS NULL));

ALTER TABLE functions_job_leases ADD CONSTRAINT functions_c289 CHECK(state IN ('leased','running','succeeded','failed','timed_out','canceled','uncertain'));

ALTER TABLE functions_functions ADD CONSTRAINT functions_c007 FOREIGN KEY(project_id) REFERENCES projects(id) ON DELETE RESTRICT;

ALTER TABLE functions_functions ADD CONSTRAINT functions_c011 FOREIGN KEY(runtime_id) REFERENCES functions_runtimes(id) ON DELETE RESTRICT;

ALTER TABLE functions_functions ADD CONSTRAINT functions_c012 FOREIGN KEY(project_id,environment,id,active_deployment_id) REFERENCES functions_deployments(project_id,environment,function_id,id) ON DELETE RESTRICT DEFERRABLE INITIALLY DEFERRED;

ALTER TABLE functions_objects ADD CONSTRAINT functions_c018 FOREIGN KEY(project_id) REFERENCES projects(id) ON DELETE RESTRICT;

ALTER TABLE functions_sources ADD CONSTRAINT functions_c027 FOREIGN KEY(project_id) REFERENCES projects(id) ON DELETE RESTRICT;

ALTER TABLE functions_sources ADD CONSTRAINT functions_c031 FOREIGN KEY(project_id,environment,function_id) REFERENCES functions_functions(project_id,environment,id) ON DELETE RESTRICT;

ALTER TABLE functions_sources ADD CONSTRAINT functions_c032 FOREIGN KEY(project_id,environment,object_id) REFERENCES functions_objects(project_id,environment,id) ON DELETE RESTRICT;

ALTER TABLE functions_builds ADD CONSTRAINT functions_c036 FOREIGN KEY(project_id) REFERENCES projects(id) ON DELETE RESTRICT;

ALTER TABLE functions_builds ADD CONSTRAINT functions_c040 FOREIGN KEY(project_id,environment,function_id) REFERENCES functions_functions(project_id,environment,id) ON DELETE RESTRICT;

ALTER TABLE functions_builds ADD CONSTRAINT functions_c041 FOREIGN KEY(project_id,environment,function_id,source_id) REFERENCES functions_sources(project_id,environment,function_id,id) ON DELETE RESTRICT;

ALTER TABLE functions_builds ADD CONSTRAINT functions_c042 FOREIGN KEY(runtime_id) REFERENCES functions_runtimes(id) ON DELETE RESTRICT;

ALTER TABLE functions_builds ADD CONSTRAINT functions_c043 FOREIGN KEY(project_id,environment,function_id,retry_of) REFERENCES functions_builds(project_id,environment,function_id,id) ON DELETE RESTRICT;

ALTER TABLE functions_versions ADD CONSTRAINT functions_c046 FOREIGN KEY(project_id) REFERENCES projects(id) ON DELETE RESTRICT;

ALTER TABLE functions_versions ADD CONSTRAINT functions_c050 FOREIGN KEY(project_id,environment,function_id) REFERENCES functions_functions(project_id,environment,id) ON DELETE RESTRICT;

ALTER TABLE functions_versions ADD CONSTRAINT functions_c051 FOREIGN KEY(project_id,environment,function_id,build_id) REFERENCES functions_builds(project_id,environment,function_id,id) ON DELETE RESTRICT;

ALTER TABLE functions_versions ADD CONSTRAINT functions_c052 FOREIGN KEY(runtime_id) REFERENCES functions_runtimes(id) ON DELETE RESTRICT;

ALTER TABLE functions_versions ADD CONSTRAINT functions_c053 FOREIGN KEY(project_id,environment,object_id) REFERENCES functions_objects(project_id,environment,id) ON DELETE RESTRICT;

ALTER TABLE functions_configurations ADD CONSTRAINT functions_c058 FOREIGN KEY(project_id) REFERENCES projects(id) ON DELETE RESTRICT;

ALTER TABLE functions_configurations ADD CONSTRAINT functions_c062 FOREIGN KEY(project_id,environment,function_id) REFERENCES functions_functions(project_id,environment,id) ON DELETE RESTRICT;

ALTER TABLE functions_secrets ADD CONSTRAINT functions_c067 FOREIGN KEY(project_id) REFERENCES projects(id) ON DELETE RESTRICT;

ALTER TABLE functions_secrets ADD CONSTRAINT functions_c071 FOREIGN KEY(project_id,environment,id,active_version_id) REFERENCES functions_secret_versions(project_id,environment,secret_id,id) ON DELETE RESTRICT DEFERRABLE INITIALLY DEFERRED;

ALTER TABLE functions_secret_versions ADD CONSTRAINT functions_c073 FOREIGN KEY(project_id) REFERENCES projects(id) ON DELETE RESTRICT;

ALTER TABLE functions_secret_versions ADD CONSTRAINT functions_c077 FOREIGN KEY(project_id,environment,secret_id) REFERENCES functions_secrets(project_id,environment,id) ON DELETE RESTRICT;

ALTER TABLE functions_secret_refs ADD CONSTRAINT functions_c082 FOREIGN KEY(project_id) REFERENCES projects(id) ON DELETE RESTRICT;

ALTER TABLE functions_secret_refs ADD CONSTRAINT functions_c085 FOREIGN KEY(project_id,environment,configuration_id) REFERENCES functions_configurations(project_id,environment,id) ON DELETE RESTRICT;

ALTER TABLE functions_secret_refs ADD CONSTRAINT functions_c086 FOREIGN KEY(project_id,environment,secret_id) REFERENCES functions_secrets(project_id,environment,id) ON DELETE RESTRICT;

ALTER TABLE functions_secret_refs ADD CONSTRAINT functions_c087 FOREIGN KEY(project_id,environment,secret_id,version_id) REFERENCES functions_secret_versions(project_id,environment,secret_id,id) ON DELETE RESTRICT;

ALTER TABLE functions_grants ADD CONSTRAINT functions_c089 FOREIGN KEY(project_id) REFERENCES projects(id) ON DELETE RESTRICT;

ALTER TABLE functions_grants ADD CONSTRAINT functions_c092 FOREIGN KEY(project_id,environment,configuration_id) REFERENCES functions_configurations(project_id,environment,id) ON DELETE RESTRICT;

ALTER TABLE functions_deployments ADD CONSTRAINT functions_c096 FOREIGN KEY(project_id) REFERENCES projects(id) ON DELETE RESTRICT;

ALTER TABLE functions_deployments ADD CONSTRAINT functions_c100 FOREIGN KEY(project_id,environment,function_id) REFERENCES functions_functions(project_id,environment,id) ON DELETE RESTRICT;

ALTER TABLE functions_deployments ADD CONSTRAINT functions_c101 FOREIGN KEY(project_id,environment,function_id,version_id) REFERENCES functions_versions(project_id,environment,function_id,id) ON DELETE RESTRICT;

ALTER TABLE functions_deployments ADD CONSTRAINT functions_c102 FOREIGN KEY(project_id,environment,function_id,configuration_id) REFERENCES functions_configurations(project_id,environment,function_id,id) ON DELETE RESTRICT;

ALTER TABLE functions_deployments ADD CONSTRAINT functions_c103 FOREIGN KEY(project_id,environment,function_id,rollback_of) REFERENCES functions_deployments(project_id,environment,function_id,id) ON DELETE RESTRICT;

ALTER TABLE functions_executions ADD CONSTRAINT functions_c109 FOREIGN KEY(project_id) REFERENCES projects(id) ON DELETE RESTRICT;

ALTER TABLE functions_executions ADD CONSTRAINT functions_c112 FOREIGN KEY(project_id,environment,function_id) REFERENCES functions_functions(project_id,environment,id) ON DELETE RESTRICT;

ALTER TABLE functions_executions ADD CONSTRAINT functions_c113 FOREIGN KEY(project_id,environment,function_id,deployment_id) REFERENCES functions_deployments(project_id,environment,function_id,id) ON DELETE RESTRICT;

ALTER TABLE functions_executions ADD CONSTRAINT functions_c114 FOREIGN KEY(project_id,environment,input_object_id) REFERENCES functions_objects(project_id,environment,id) ON DELETE RESTRICT;

ALTER TABLE functions_executions ADD CONSTRAINT functions_c115 FOREIGN KEY(project_id,environment,result_object_id) REFERENCES functions_objects(project_id,environment,id) ON DELETE RESTRICT;

ALTER TABLE functions_executions ADD CONSTRAINT functions_c116 FOREIGN KEY(project_id,environment,retry_of) REFERENCES functions_executions(project_id,environment,id) ON DELETE RESTRICT;

ALTER TABLE functions_attempts ADD CONSTRAINT functions_c121 FOREIGN KEY(project_id) REFERENCES projects(id) ON DELETE RESTRICT;

ALTER TABLE functions_attempts ADD CONSTRAINT functions_c125 FOREIGN KEY(project_id,environment,execution_id) REFERENCES functions_executions(project_id,environment,id) ON DELETE RESTRICT;

ALTER TABLE functions_attempts ADD CONSTRAINT functions_c126 FOREIGN KEY(worker_id) REFERENCES functions_workers(id) ON DELETE RESTRICT;

ALTER TABLE functions_jobs ADD CONSTRAINT functions_c135 FOREIGN KEY(project_id) REFERENCES projects(id) ON DELETE RESTRICT;

ALTER TABLE functions_jobs ADD CONSTRAINT functions_c138 FOREIGN KEY(project_id,environment,function_id) REFERENCES functions_functions(project_id,environment,id) ON DELETE RESTRICT;

ALTER TABLE functions_jobs ADD CONSTRAINT functions_c139 FOREIGN KEY(project_id,environment,function_id,build_id) REFERENCES functions_builds(project_id,environment,function_id,id) ON DELETE RESTRICT;

ALTER TABLE functions_jobs ADD CONSTRAINT functions_c140 FOREIGN KEY(project_id,environment,function_id,deployment_id) REFERENCES functions_deployments(project_id,environment,function_id,id) ON DELETE RESTRICT;

ALTER TABLE functions_jobs ADD CONSTRAINT functions_c141 FOREIGN KEY(project_id,environment,function_id,execution_id) REFERENCES functions_executions(project_id,environment,function_id,id) ON DELETE RESTRICT;

ALTER TABLE functions_jobs ADD CONSTRAINT functions_c142 FOREIGN KEY(project_id,environment,execution_id,attempt_id) REFERENCES functions_attempts(project_id,environment,execution_id,id) ON DELETE RESTRICT;

ALTER TABLE functions_jobs ADD CONSTRAINT functions_c143 FOREIGN KEY(worker_id) REFERENCES functions_workers(id) ON DELETE RESTRICT;

ALTER TABLE functions_triggers ADD CONSTRAINT functions_c154 FOREIGN KEY(project_id) REFERENCES projects(id) ON DELETE RESTRICT;

ALTER TABLE functions_triggers ADD CONSTRAINT functions_c157 FOREIGN KEY(project_id,environment,function_id) REFERENCES functions_functions(project_id,environment,id) ON DELETE RESTRICT;

ALTER TABLE functions_triggers ADD CONSTRAINT functions_c158 FOREIGN KEY(project_id,environment,http_secret_version_id) REFERENCES functions_secret_versions(project_id,environment,id) ON DELETE RESTRICT;

ALTER TABLE functions_schedules ADD CONSTRAINT functions_c163 FOREIGN KEY(project_id) REFERENCES projects(id) ON DELETE RESTRICT;

ALTER TABLE functions_schedules ADD CONSTRAINT functions_c166 FOREIGN KEY(project_id,environment,trigger_id) REFERENCES functions_triggers(project_id,environment,id) ON DELETE RESTRICT;

ALTER TABLE functions_deliveries ADD CONSTRAINT functions_c171 FOREIGN KEY(project_id) REFERENCES projects(id) ON DELETE RESTRICT;

ALTER TABLE functions_deliveries ADD CONSTRAINT functions_c174 FOREIGN KEY(project_id,environment,trigger_id) REFERENCES functions_triggers(project_id,environment,id) ON DELETE RESTRICT;

ALTER TABLE functions_deliveries ADD CONSTRAINT functions_c175 FOREIGN KEY(project_id,environment,execution_id) REFERENCES functions_executions(project_id,environment,id) ON DELETE RESTRICT;

ALTER TABLE functions_outbox ADD CONSTRAINT functions_c182 FOREIGN KEY(project_id) REFERENCES projects(id) ON DELETE RESTRICT;

ALTER TABLE functions_outbox ADD CONSTRAINT functions_c185 FOREIGN KEY(project_id,environment,payload_object_id) REFERENCES functions_objects(project_id,environment,id) ON DELETE RESTRICT;

ALTER TABLE functions_outbox ADD CONSTRAINT functions_c186 FOREIGN KEY(project_id,environment,origin_execution_id) REFERENCES functions_executions(project_id,environment,id) ON DELETE RESTRICT;

ALTER TABLE functions_quotas ADD CONSTRAINT functions_c192 FOREIGN KEY(project_id) REFERENCES projects(id) ON DELETE RESTRICT;

ALTER TABLE functions_reservations ADD CONSTRAINT functions_c206 FOREIGN KEY(project_id) REFERENCES projects(id) ON DELETE RESTRICT;

ALTER TABLE functions_reservations ADD CONSTRAINT functions_c209 FOREIGN KEY(project_id,environment,execution_id) REFERENCES functions_executions(project_id,environment,id) ON DELETE RESTRICT;

ALTER TABLE functions_reservations ADD CONSTRAINT functions_c210 FOREIGN KEY(project_id,environment,build_id) REFERENCES functions_builds(project_id,environment,id) ON DELETE RESTRICT;

ALTER TABLE functions_usage_records ADD CONSTRAINT functions_c215 FOREIGN KEY(project_id) REFERENCES projects(id) ON DELETE RESTRICT;

ALTER TABLE functions_usage_records ADD CONSTRAINT functions_c218 FOREIGN KEY(project_id,environment,attempt_id) REFERENCES functions_attempts(project_id,environment,id) ON DELETE RESTRICT;

ALTER TABLE functions_usage_records ADD CONSTRAINT functions_c219 FOREIGN KEY(project_id,environment,build_id) REFERENCES functions_builds(project_id,environment,id) ON DELETE RESTRICT;

ALTER TABLE functions_usage_daily ADD CONSTRAINT functions_c226 FOREIGN KEY(project_id) REFERENCES projects(id) ON DELETE RESTRICT;

ALTER TABLE functions_usage_daily ADD CONSTRAINT functions_c229 FOREIGN KEY(project_id,environment,function_id) REFERENCES functions_functions(project_id,environment,id) ON DELETE RESTRICT;

ALTER TABLE functions_log_chunks ADD CONSTRAINT functions_c233 FOREIGN KEY(project_id) REFERENCES projects(id) ON DELETE RESTRICT;

ALTER TABLE functions_log_chunks ADD CONSTRAINT functions_c236 FOREIGN KEY(project_id,environment,build_id) REFERENCES functions_builds(project_id,environment,id) ON DELETE RESTRICT;

ALTER TABLE functions_log_chunks ADD CONSTRAINT functions_c237 FOREIGN KEY(project_id,environment,deployment_id) REFERENCES functions_deployments(project_id,environment,id) ON DELETE RESTRICT;

ALTER TABLE functions_log_chunks ADD CONSTRAINT functions_c238 FOREIGN KEY(project_id,environment,attempt_id) REFERENCES functions_attempts(project_id,environment,id) ON DELETE RESTRICT;

ALTER TABLE functions_log_chunks ADD CONSTRAINT functions_c239 FOREIGN KEY(project_id,environment,object_id) REFERENCES functions_objects(project_id,environment,id) ON DELETE RESTRICT;

ALTER TABLE functions_audit ADD CONSTRAINT functions_c245 FOREIGN KEY(project_id) REFERENCES projects(id) ON DELETE RESTRICT;

ALTER TABLE functions_idempotency ADD CONSTRAINT functions_c250 FOREIGN KEY(project_id) REFERENCES projects(id) ON DELETE RESTRICT;

ALTER TABLE functions_idempotency ADD CONSTRAINT functions_c253 FOREIGN KEY(project_id,environment,function_id) REFERENCES functions_functions(project_id,environment,id) ON DELETE RESTRICT;

ALTER TABLE functions_dead_letters ADD CONSTRAINT functions_c257 FOREIGN KEY(project_id) REFERENCES projects(id) ON DELETE RESTRICT;

ALTER TABLE functions_dead_letters ADD CONSTRAINT functions_c260 FOREIGN KEY(project_id,environment,execution_id) REFERENCES functions_executions(project_id,environment,id) ON DELETE RESTRICT;

ALTER TABLE functions_dead_letters ADD CONSTRAINT functions_c261 FOREIGN KEY(project_id,environment,delivery_id) REFERENCES functions_deliveries(project_id,environment,id) ON DELETE RESTRICT;

ALTER TABLE functions_dead_letters ADD CONSTRAINT functions_c262 FOREIGN KEY(project_id,environment,last_attempt_id) REFERENCES functions_attempts(project_id,environment,id) ON DELETE RESTRICT;

ALTER TABLE functions_operations ADD CONSTRAINT functions_c267 FOREIGN KEY(project_id) REFERENCES projects(id) ON DELETE RESTRICT;

ALTER TABLE functions_service_operations ADD CONSTRAINT functions_c272 FOREIGN KEY(project_id) REFERENCES projects(id) ON DELETE RESTRICT;

ALTER TABLE functions_service_operations ADD CONSTRAINT functions_c275 FOREIGN KEY(project_id,environment,execution_id) REFERENCES functions_executions(project_id,environment,id) ON DELETE RESTRICT;

ALTER TABLE functions_service_operations ADD CONSTRAINT functions_c276 FOREIGN KEY(project_id,environment,execution_id,attempt_id) REFERENCES functions_attempts(project_id,environment,execution_id,id) ON DELETE RESTRICT;

ALTER TABLE functions_service_operations ADD CONSTRAINT functions_c277 FOREIGN KEY(project_id,environment,result_object_id) REFERENCES functions_objects(project_id,environment,id) ON DELETE RESTRICT;

ALTER TABLE functions_job_leases ADD CONSTRAINT functions_c281 FOREIGN KEY(project_id) REFERENCES projects(id) ON DELETE RESTRICT;

ALTER TABLE functions_job_leases ADD CONSTRAINT functions_c282 FOREIGN KEY(project_id,environment,job_id) REFERENCES functions_jobs(project_id,environment,id) ON DELETE RESTRICT;

ALTER TABLE functions_job_leases ADD CONSTRAINT functions_c283 FOREIGN KEY(worker_id) REFERENCES functions_workers(id) ON DELETE RESTRICT;

ALTER TABLE functions_job_leases ADD CONSTRAINT functions_c284 FOREIGN KEY(project_id,environment,execution_id,execution_attempt_id) REFERENCES functions_attempts(project_id,environment,execution_id,id) ON DELETE RESTRICT;

ALTER TABLE functions_jobs ADD CONSTRAINT functions_c291 FOREIGN KEY(project_id,environment,id,lease_id) REFERENCES functions_job_leases(project_id,environment,job_id,id) ON DELETE RESTRICT DEFERRABLE INITIALLY DEFERRED;

ALTER TABLE functions_log_chunks ADD CONSTRAINT functions_c292 FOREIGN KEY(project_id,environment,lease_id) REFERENCES functions_job_leases(project_id,environment,id) ON DELETE RESTRICT;

ALTER TABLE functions_usage_records ADD CONSTRAINT functions_c293 FOREIGN KEY(project_id,environment,lease_id) REFERENCES functions_job_leases(project_id,environment,id) ON DELETE RESTRICT;

CREATE INDEX functions_c002 ON functions_runtimes (status,language);

CREATE INDEX functions_c005 ON functions_workers (pool,last_heartbeat_at);

CREATE INDEX functions_c013 ON functions_functions (project_id,environment,created_at,id);

CREATE INDEX functions_c024 ON functions_objects (state,unreferenced_at);

CREATE INDEX functions_c034 ON functions_sources (project_id,environment,function_id,created_at,id);

CREATE INDEX functions_c044 ON functions_builds (project_id,environment,function_id,state,created_at,id);

CREATE INDEX functions_c064 ON functions_configurations (project_id,environment,function_id,created_at,id);

CREATE INDEX functions_c079 ON functions_secret_versions (project_id,environment,secret_id,created_at);

CREATE INDEX functions_c094 ON functions_grants (project_id,environment,configuration_id);

CREATE INDEX functions_c105 ON functions_deployments (project_id,environment,function_id,created_at,id);

CREATE INDEX functions_c117 ON functions_executions (project_id,environment,function_id,created_at,id);

CREATE INDEX functions_c118 ON functions_executions (project_id,actor_key_id,subject_id,created_at);

CREATE INDEX functions_c128 ON functions_attempts (project_id,environment,execution_id);

CREATE INDEX functions_c146 ON functions_jobs (state,available_at,project_id);

CREATE INDEX functions_c147 ON functions_jobs (lease_expires_at) WHERE state IN ('leased','running');

CREATE INDEX functions_c160 ON functions_triggers (project_id,environment,event_type,enabled);

CREATE INDEX functions_c168 ON functions_schedules (next_due_at);

CREATE INDEX functions_c178 ON functions_deliveries (state,next_attempt_at);

CREATE INDEX functions_c189 ON functions_outbox (occurred_at) WHERE published_at IS NULL;

CREATE INDEX functions_c214 ON functions_reservations (expires_at) WHERE settled_at IS NULL;

CREATE INDEX functions_c224 ON functions_usage_records (project_id,environment,occurred_at);

CREATE INDEX functions_c231 ON functions_usage_daily (project_id,environment,day);

CREATE INDEX functions_c248 ON functions_audit (project_id,environment,created_at,id);

CREATE INDEX functions_c249 ON functions_audit (request_id);

CREATE INDEX functions_c255 ON functions_idempotency (expires_at);

CREATE INDEX functions_c266 ON functions_dead_letters (project_id,environment,created_at);

CREATE INDEX functions_c270 ON functions_operations (project_id,environment,state,created_at);

CREATE INDEX functions_c290 ON functions_job_leases (lease_expires_at);
