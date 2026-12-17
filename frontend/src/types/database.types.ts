import type { PolicyExpr } from '../components/security/policyExpression';

// ── Collection ────────────────────────────────────────────────────────────────

export interface Collection {
  id: string;
  path: string;
  name: string;
  parent_path?: string;
  document_count: number;
  size_bytes: number;
  created_at: string;
  updated_at: string;
}

export interface CreateCollectionPayload {
  name: string;
  path?: string;
  parent_path?: string;
}

// ── Document ──────────────────────────────────────────────────────────────────

export type DocumentData = Record<string, unknown>;

export interface Document {
  id: string;
  doc_id: string;
  collection: string;
  path: string;
  data: DocumentData;
  version: number;
  size_bytes: number;
  created_by?: string;
  updated_by?: string;
  created_at: string;
  updated_at: string;
}

export interface DocumentHistory {
  id: string;
  document_id: string;
  document_path: string;
  version: number;
  operation: 'create' | 'update' | 'delete' | 'restore';
  data: DocumentData;
  changed_by?: string;
  changed_by_type: 'sdk' | 'rest' | 'dashboard' | 'system';
  created_at: string;
}

export interface DocumentListResponse {
  documents: Document[];
  total: number;
  has_more: boolean;
  next_cursor?: string;
}

export interface CreateDocumentPayload {
  doc_id?: string;
  data: DocumentData;
}

export interface UpdateDocumentPayload {
  data: DocumentData;
}

export interface PatchDocumentPayload {
  data: DocumentData;
}

// ── Query ─────────────────────────────────────────────────────────────────────

export type QueryOperator =
  | '=='
  | '!='
  | '>'
  | '>='
  | '<'
  | '<='
  | 'in'
  | 'not_in'
  | 'array_contains'
  | 'array_contains_any'
  | 'starts_with'
  | 'ends_with'
  | 'contains'
  | 'between'
  | 'exists'
  | 'not_exists'
  | 'is_null'
  | 'is_not_null'
  | 'matches_regex'
  | 'text_search'
  | 'has_key'
  | 'has_value'
  | 'json_path';

export interface WhereClause {
  field: string;
  op: QueryOperator;
  value: unknown;
  value2?: unknown;
}

export interface OrderClause {
  field: string;
  direction: 'asc' | 'desc';
}

export interface QueryRequest {
  collection: string;
  where?: WhereClause[];
  order_by?: OrderClause[];
  limit?: number;
  offset?: number;
  select?: string[];
  count?: boolean;
  distinct?: string;
  start_after?: string;
  start_at?: string;
  /** Runs a real Postgres EXPLAIN (ANALYZE, FORMAT JSON) alongside this query and returns it as `explain`. */
  explain?: boolean;
}

export interface QueryResponse {
  documents: Document[];
  total: number;
  count?: number;
  has_more: boolean;
  next_cursor?: string;
  execution_ms: number;
  index_used?: string;
  explain?: QueryExplain;
}

/**
 * Real Postgres query-plan diagnostics, present only when the request set
 * `explain: true`. Every field except `recommended_index`/`warnings` comes
 * directly off Postgres's own `EXPLAIN (ANALYZE, FORMAT JSON)` output.
 */
export interface QueryExplain {
  scan_type: string;
  index_used?: string;
  estimated_cost: number;
  documents_scanned: number;
  documents_returned: number;
  planning_ms: number;
  execution_ms: number;
  raw_plan: string;
  recommended_index?: string;
  warnings?: string[];
}

// ── Saved Queries (admin-dashboard-only; no SDK/external-app surface) ───────

export interface SavedQuery {
  id: string;
  name: string;
  collection: string;
  where?: WhereClause[];
  order_by?: OrderClause[];
  limit?: number;
  select?: string[];
  distinct?: string;
  is_favorite: boolean;
  created_by?: string;
  created_at: string;
  updated_at: string;
}

export interface CreateSavedQueryPayload {
  name: string;
  collection: string;
  where?: WhereClause[];
  order_by?: OrderClause[];
  limit?: number;
  select?: string[];
  distinct?: string;
}

// ── Query History (admin-dashboard-only, read-only) ─────────────────────────

export interface QueryHistoryEntry {
  id: string;
  collection: string;
  where?: WhereClause[];
  order_by?: OrderClause[];
  limit?: number;
  select?: string[];
  distinct?: string;
  result_count: number;
  execution_ms: number;
  executed_by?: string;
  created_at: string;
}

// ── Index ─────────────────────────────────────────────────────────────────────

export type IndexType = 'single_field' | 'composite' | 'unique' | 'text' | 'ttl';

export interface IndexField {
  field: string;
  order: 'asc' | 'desc';
  type: 'string' | 'number' | 'boolean' | 'timestamp';
}

export interface Index {
  revision?: string;
  state?: string;
  implementation_state?: 'legacy_definition' | 'managed_pending' | 'managed';
  generation?: string;
  physical_verified?: boolean;
  constraint_enforced?: boolean;
  id: string;
  collection: string;
  name: string;
  index_type: IndexType;
  fields: IndexField[];
  status: 'building' | 'ready' | 'disabled' | 'error';
  query_count: number;
  last_used_at?: string;
  error_message?: string;
  created_at: string;
  updated_at: string;
}

export interface CreateIndexPayload {
  name: string;
  collection: string;
  index_type: IndexType;
  fields: IndexField[];
}

// ── Rules ─────────────────────────────────────────────────────────────────────

/**
 * Rule expression (ARCH-08): true/false/"public"/"auth"/"owner",
 * {"owner_field": f}, {"role": {collection, field, in}}, {"any": [...]}, {"all": [...]}.
 */
export type RuleExpr = PolicyExpr;

export interface RuleSet {
  read: RuleExpr;
  write: RuleExpr;
  create?: RuleExpr;
  update?: RuleExpr;
  delete?: RuleExpr;
  list?: RuleExpr;
}

export interface Rules {
  id: string;
  head_revision?: string;
  draft_revision?: string;
  live_revision?: string | null;
  live_rules?: RuleSet | null;
  collection?: string;
  rules: RuleSet;
  version: number;
  is_deployed: boolean;
  deployed_at?: string;
  updated_at: string;
}

export interface UpsertRulesPayload {
  collection?: string;
  rules: RuleSet;
}

// ── Settings ──────────────────────────────────────────────────────────────────

export type IDType = 'uuid' | 'nanoid' | 'slug' | 'sequential' | 'custom';

export interface DatabaseSettings {
  default_id_type: IDType;
  max_document_size_kb: number;
  max_collection_size: number;
  audit_enabled: boolean;
  history_enabled: boolean;
  history_max_versions: number;
  realtime_enabled: boolean;
  offline_enabled: boolean;
  updated_at: string;
}

export interface UpdateSettingsPayload {
  default_id_type?: IDType;
  max_document_size_kb?: number;
  max_collection_size?: number;
  audit_enabled?: boolean;
  history_enabled?: boolean;
  history_max_versions?: number;
  realtime_enabled?: boolean;
  offline_enabled?: boolean;
}

// ── Audit Logs ────────────────────────────────────────────────────────────────

export type AuditOperation = 'create' | 'read' | 'update' | 'delete' | 'list' | 'query' | 'restore';
export type AuditResult = 'success' | 'error' | 'denied';
export type ActorType = 'sdk' | 'rest' | 'dashboard' | 'system';

export interface AuditLog {
  id: string;
  collection: string;
  document_id?: string;
  operation: AuditOperation;
  actor_id?: string;
  actor_type: ActorType;
  sdk_name?: string;
  ip_address?: string;
  duration_ms: number;
  docs_affected: number;
  read_bytes: number;
  write_bytes: number;
  result: AuditResult;
  error_code?: string;
  metadata: Record<string, unknown>;
  created_at: string;
}

export interface AuditLogsResponse {
  logs: AuditLog[];
  total: number;
  has_more: boolean;
}

export interface AuditLogFilters {
  collection?: string;
  operation?: string;
  document_id?: string;
  actor_id?: string;
  /** RFC3339 timestamp or bare "YYYY-MM-DD" date. */
  from?: string;
  /** RFC3339 timestamp or bare "YYYY-MM-DD" date. */
  to?: string;
  limit?: number;
  offset?: number;
}

// ── Usage ─────────────────────────────────────────────────────────────────────

export interface UsageDaily {
  id: string;
  project_id: string;
  date: string;
  reads: number;
  writes: number;
  deletes: number;
  queries: number;
  bandwidth_bytes: number;
  storage_bytes: number;
  requests: number;
  errors: number;
  total_ms: number;
  sdk_requests: number;
  rest_requests: number;
}

// ── Overview ──────────────────────────────────────────────────────────────────

export interface CollectionStat {
  path: string;
  name: string;
  document_count: number;
  size_bytes: number;
}

export interface DailyPoint {
  date: string;
  reads: number;
  writes: number;
  deletes: number;
  errors: number;
}

export interface OverviewStats {
  collection_count: number;
  document_count: number;
  index_count: number;
  active_index_count: number;
  storage_bytes: number;
  reads_today: number;
  writes_today: number;
  deletes_today: number;
  requests_today: number;
  bandwidth_today: number;
  errors_today: number;
  avg_query_ms: number;
  top_collections: CollectionStat[];
  daily_trend: DailyPoint[];
}
