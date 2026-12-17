import api from './api';
import type { ApiResponse } from '../types/admin.types';
import type {
  AuditLogFilters,
  AuditLogsResponse,
  Collection,
  CreateCollectionPayload,
  CreateDocumentPayload,
  CreateIndexPayload,
  CreateSavedQueryPayload,
  DatabaseSettings,
  Document,
  DocumentHistory,
  DocumentListResponse,
  Index,
  OverviewStats,
  PatchDocumentPayload,
  QueryHistoryEntry,
  QueryRequest,
  QueryResponse,
  Rules,
  SavedQuery,
  UpdateDocumentPayload,
  UpdateSettingsPayload,
  UpsertRulesPayload,
  UsageDaily,
} from '../types/database.types';

const base = (projectId: string) => `/projects/${projectId}/database`;

export const databaseService = {
  // ── Overview ────────────────────────────────────────────────────────────────

  async getOverview(projectId: string, signal?: AbortSignal): Promise<OverviewStats> {
    type OverviewResponse = Omit<OverviewStats, 'top_collections' | 'daily_trend'> & {
      top_collections: OverviewStats['top_collections'] | null;
      daily_trend: OverviewStats['daily_trend'] | null;
    };
    const { data } = await api.get<ApiResponse<OverviewResponse>>(
      `${base(projectId)}/overview`, { signal },
    );
    if (!data?.success || !data.data) throw new Error(data?.error?.message ?? 'Failed to load overview');

    const stats = data.data;
    // Older API versions encoded empty Go slices as null.
    const topCollections = stats.top_collections === null ? [] : stats.top_collections;
    const dailyTrend = stats.daily_trend === null ? [] : stats.daily_trend;
    const totals = [
      stats.collection_count, stats.document_count, stats.index_count, stats.active_index_count,
      stats.storage_bytes, stats.reads_today, stats.writes_today, stats.deletes_today,
      stats.requests_today, stats.bandwidth_today, stats.errors_today, stats.avg_query_ms,
    ];
    if (!totals.every(Number.isFinite) ||
        !Array.isArray(topCollections) || !topCollections.every(collection =>
          typeof collection?.path === 'string' && typeof collection.name === 'string' &&
          [collection.document_count, collection.size_bytes].every(Number.isFinite)) ||
        !Array.isArray(dailyTrend) || !dailyTrend.every(point =>
          typeof point?.date === 'string' &&
          [point.reads, point.writes, point.deletes, point.errors].every(Number.isFinite))) {
      throw new Error('The database overview returned invalid data.');
    }
    return { ...stats, top_collections: topCollections, daily_trend: dailyTrend };
  },

  // ── Collections ─────────────────────────────────────────────────────────────

  async listCollections(projectId: string): Promise<Collection[]> {
    const { data } = await api.get<ApiResponse<Collection[]>>(
      `${base(projectId)}/collections`
    );
    if (!data.success) throw new Error(data.error?.message ??'Failed to load collections');
    return data.data ?? [];
  },

  async createCollection(projectId: string, payload: CreateCollectionPayload): Promise<Collection> {
    const { data } = await api.post<ApiResponse<Collection>>(
      `${base(projectId)}/collections`,
      payload
    );
    if (!data.success || !data.data) throw new Error(data.error?.message ??'Failed to create collection');
    return data.data;
  },

  async getCollection(projectId: string, path: string): Promise<Collection> {
    const { data } = await api.get<ApiResponse<Collection>>(
      `${base(projectId)}/collections/${path}`
    );
    if (!data.success || !data.data) throw new Error(data.error?.message ??'Failed to load collection');
    return data.data;
  },

  async deleteCollection(projectId: string, path: string, confirmationName: string): Promise<void> {
    const { data } = await api.delete<ApiResponse<null>>(
      `${base(projectId)}/collections/${path.split('/').map(encodeURIComponent).join('/')}`,
      { data: { confirmation_name: confirmationName } }
    );
    if (!data.success) throw new Error(data.error?.message ??'Failed to delete collection');
  },

  // ── Documents ───────────────────────────────────────────────────────────────

  async listDocuments(
    projectId: string,
    collection: string,
    limit = 50,
    offset = 0
  ): Promise<DocumentListResponse> {
    const { data } = await api.get<ApiResponse<DocumentListResponse>>(
      `${base(projectId)}/collections/${collection}/documents`,
      { params: { limit, offset } }
    );
    if (!data.success || !data.data) throw new Error(data.error?.message ??'Failed to load documents');
    return data.data;
  },

  async createDocument(
    projectId: string,
    collection: string,
    payload: CreateDocumentPayload
  ): Promise<Document> {
    const { data } = await api.post<ApiResponse<Document>>(
      `${base(projectId)}/collections/${collection}/documents`,
      payload
    );
    if (!data.success || !data.data) throw new Error(data.error?.message ??'Failed to create document');
    return data.data;
  },

  async getDocument(
    projectId: string,
    collection: string,
    docId: string
  ): Promise<Document> {
    const { data } = await api.get<ApiResponse<Document>>(
      `${base(projectId)}/collections/${collection}/documents/${docId}`
    );
    if (!data.success || !data.data) throw new Error(data.error?.message ??'Failed to load document');
    return data.data;
  },

  async updateDocument(
    projectId: string,
    collection: string,
    docId: string,
    payload: UpdateDocumentPayload
  ): Promise<Document> {
    const { data } = await api.put<ApiResponse<Document>>(
      `${base(projectId)}/collections/${collection}/documents/${docId}`,
      payload
    );
    if (!data.success || !data.data) throw new Error(data.error?.message ??'Failed to update document');
    return data.data;
  },

  async patchDocument(
    projectId: string,
    collection: string,
    docId: string,
    payload: PatchDocumentPayload
  ): Promise<Document> {
    const { data } = await api.patch<ApiResponse<Document>>(
      `${base(projectId)}/collections/${collection}/documents/${docId}`,
      payload
    );
    if (!data.success || !data.data) throw new Error(data.error?.message ??'Failed to patch document');
    return data.data;
  },

  async deleteDocument(
    projectId: string,
    collection: string,
    docId: string
  ): Promise<void> {
    const { data } = await api.delete<ApiResponse<null>>(
      `${base(projectId)}/collections/${collection}/documents/${docId}`
    );
    if (!data.success) throw new Error(data.error?.message ??'Failed to delete document');
  },

  async restoreDocument(
    projectId: string,
    collection: string,
    docId: string
  ): Promise<Document> {
    const { data } = await api.post<ApiResponse<Document>>(
      `${base(projectId)}/collections/${collection}/documents/${docId}/restore`
    );
    if (!data.success || !data.data) throw new Error(data.error?.message ??'Failed to restore document');
    return data.data;
  },

  async getDocumentHistory(
    projectId: string,
    collection: string,
    docId: string,
    limit = 50
  ): Promise<DocumentHistory[]> {
    const { data } = await api.get<ApiResponse<DocumentHistory[]>>(
      `${base(projectId)}/collections/${collection}/documents/${docId}/history`,
      { params: { limit } }
    );
    if (!data.success) throw new Error(data.error?.message ??'Failed to load history');
    return data.data ?? [];
  },

  async restoreDocumentVersion(
    projectId: string,
    collection: string,
    docId: string,
    version: number
  ): Promise<Document> {
    const { data } = await api.post<ApiResponse<Document>>(
      `${base(projectId)}/collections/${collection}/documents/${docId}/history/${version}/restore`
    );
    if (!data.success || !data.data) throw new Error(data.error?.message ??'Failed to restore version');
    return data.data;
  },

  // ── Query ────────────────────────────────────────────────────────────────────

  async query(projectId: string, request: QueryRequest): Promise<QueryResponse> {
    const { data } = await api.post<ApiResponse<QueryResponse>>(
      `${base(projectId)}/query`,
      request
    );
    if (!data.success || !data.data) throw new Error(data.error?.message ??'Query failed');
    return data.data;
  },

  // ── Indexes ──────────────────────────────────────────────────────────────────

  async listIndexes(projectId: string): Promise<Index[]> {
    const { data } = await api.get<ApiResponse<Index[]>>(
      `${base(projectId)}/indexes`
    );
    if (!data.success) throw new Error(data.error?.message ??'Failed to load indexes');
    return data.data ?? [];
  },

  async createIndex(projectId: string, payload: CreateIndexPayload): Promise<Index> {
    const { data } = await api.post<ApiResponse<Index>>(
      `${base(projectId)}/indexes`,
      payload
    );
    if (!data.success || !data.data) throw new Error(data.error?.message ??'Failed to create index');
    return data.data;
  },

  async enableIndex(projectId: string, indexId: string): Promise<Index> {
    const { data } = await api.post<ApiResponse<Index>>(
      `${base(projectId)}/indexes/${indexId}/enable`
    );
    if (!data.success || !data.data) throw new Error(data.error?.message ??'Failed to enable index');
    return data.data;
  },

  async disableIndex(projectId: string, indexId: string): Promise<Index> {
    const { data } = await api.post<ApiResponse<Index>>(
      `${base(projectId)}/indexes/${indexId}/disable`
    );
    if (!data.success || !data.data) throw new Error(data.error?.message ??'Failed to disable index');
    return data.data;
  },

  async deleteIndex(projectId: string, indexId: string): Promise<void> {
    const { data } = await api.delete<ApiResponse<null>>(
      `${base(projectId)}/indexes/${indexId}`
    );
    if (!data.success) throw new Error(data.error?.message ??'Failed to delete index');
  },

  // ── Query History (admin-dashboard-only, read-only) ──────────────────────────

  async listQueryHistory(projectId: string, limit = 50): Promise<QueryHistoryEntry[]> {
    const { data } = await api.get<ApiResponse<QueryHistoryEntry[]>>(
      `${base(projectId)}/query-history`,
      { params: { limit } }
    );
    if (!data.success) throw new Error(data.error?.message ?? 'Failed to load query history');
    return data.data ?? [];
  },

  // ── Saved Queries (admin-dashboard-only) ─────────────────────────────────────

  async listSavedQueries(projectId: string): Promise<SavedQuery[]> {
    const { data } = await api.get<ApiResponse<SavedQuery[]>>(
      `${base(projectId)}/saved-queries`
    );
    if (!data.success) throw new Error(data.error?.message ?? 'Failed to load saved queries');
    return data.data ?? [];
  },

  async createSavedQuery(projectId: string, payload: CreateSavedQueryPayload): Promise<SavedQuery> {
    const { data } = await api.post<ApiResponse<SavedQuery>>(
      `${base(projectId)}/saved-queries`,
      payload
    );
    if (!data.success || !data.data) throw new Error(data.error?.message ?? 'Failed to save query');
    return data.data;
  },

  async renameSavedQuery(projectId: string, id: string, name: string): Promise<SavedQuery> {
    const { data } = await api.patch<ApiResponse<SavedQuery>>(
      `${base(projectId)}/saved-queries/${id}`,
      { name }
    );
    if (!data.success || !data.data) throw new Error(data.error?.message ?? 'Failed to rename saved query');
    return data.data;
  },

  async setSavedQueryFavorite(projectId: string, id: string, isFavorite: boolean): Promise<SavedQuery> {
    const { data } = await api.patch<ApiResponse<SavedQuery>>(
      `${base(projectId)}/saved-queries/${id}/favorite`,
      { is_favorite: isFavorite }
    );
    if (!data.success || !data.data) throw new Error(data.error?.message ?? 'Failed to update saved query');
    return data.data;
  },

  async duplicateSavedQuery(projectId: string, id: string, name: string): Promise<SavedQuery> {
    const { data } = await api.post<ApiResponse<SavedQuery>>(
      `${base(projectId)}/saved-queries/${id}/duplicate`,
      { name }
    );
    if (!data.success || !data.data) throw new Error(data.error?.message ?? 'Failed to duplicate saved query');
    return data.data;
  },

  async deleteSavedQuery(projectId: string, id: string): Promise<void> {
    const { data } = await api.delete<ApiResponse<null>>(
      `${base(projectId)}/saved-queries/${id}`
    );
    if (!data.success) throw new Error(data.error?.message ?? 'Failed to delete saved query');
  },

  // ── Rules ────────────────────────────────────────────────────────────────────

  async listRules(projectId: string): Promise<Rules[]> {
    const { data } = await api.get<ApiResponse<Rules[]>>(
      `${base(projectId)}/rules`
    );
    if (!data.success) throw new Error(data.error?.message ??'Failed to load rules');
    return data.data ?? [];
  },

  async getRules(projectId: string, collection?: string): Promise<Rules> {
    const url = collection
      ? `${base(projectId)}/rules/collection/${collection}`
      : `${base(projectId)}/rules/default`;
    const { data } = await api.get<ApiResponse<Rules>>(url);
    if (!data.success || !data.data) throw new Error(data.error?.message ??'Failed to load rules');
    return data.data;
  },

  async upsertRules(projectId: string, payload: UpsertRulesPayload, expectedRevision?: string): Promise<Rules> {
    const { data } = await api.put<ApiResponse<Rules>>(
      `${base(projectId)}/rules`,
      payload,
      expectedRevision === undefined ? undefined : { headers: { 'If-Match': `"${expectedRevision}"` } }
    );
    if (!data.success || !data.data) throw new Error(data.error?.message ??'Failed to save rules');
    return data.data;
  },

  async deployRules(projectId: string, collection?: string, expectedRevision?: string): Promise<void> {
    const { data } = await api.post<ApiResponse<null>>(
      `${base(projectId)}/rules/deploy`,
      { collection },
      expectedRevision === undefined ? undefined : { headers: { 'If-Match': `"${expectedRevision}"` } }
    );
    if (!data.success) throw new Error(data.error?.message ?? 'Failed to deploy rules');
  },

  async deleteRules(projectId: string, collection: string, expectedRevision?: string): Promise<void> {
    const { data } = await api.delete<ApiResponse<null>>(
      `${base(projectId)}/rules/collection/${collection}`,
      expectedRevision === undefined ? undefined : { headers: { 'If-Match': `"${expectedRevision}"` } }
    );
    if (!data.success) throw new Error(data.error?.message ?? 'Failed to delete rules');
  },

  // ── Usage ────────────────────────────────────────────────────────────────────

  async getUsage(
    projectId: string,
    from?: string,
    to?: string
  ): Promise<UsageDaily[]> {
    const params: Record<string, string> = {};
    if (from) params.from = from;
    if (to) params.to = to;
    const { data } = await api.get<ApiResponse<UsageDaily[]>>(
      `${base(projectId)}/usage`,
      { params }
    );
    if (!data.success) throw new Error(data.error?.message ??'Failed to load usage');
    return data.data ?? [];
  },

  // ── Settings ─────────────────────────────────────────────────────────────────

  async getSettings(projectId: string): Promise<DatabaseSettings> {
    const { data } = await api.get<ApiResponse<DatabaseSettings>>(
      `${base(projectId)}/settings`
    );
    if (!data.success || !data.data) throw new Error(data.error?.message ??'Failed to load settings');
    return data.data;
  },

  async updateSettings(
    projectId: string,
    payload: UpdateSettingsPayload
  ): Promise<DatabaseSettings> {
    const { data } = await api.put<ApiResponse<DatabaseSettings>>(
      `${base(projectId)}/settings`,
      payload
    );
    if (!data.success || !data.data) throw new Error(data.error?.message ??'Failed to update settings');
    return data.data;
  },

  // ── Audit Logs ───────────────────────────────────────────────────────────────

  async listAuditLogs(
    projectId: string,
    options: AuditLogFilters = {}
  ): Promise<AuditLogsResponse> {
    const params: Record<string, string | number> = {};
    if (options.collection) params.collection = options.collection;
    if (options.operation) params.operation = options.operation;
    if (options.document_id) params.document_id = options.document_id;
    if (options.actor_id) params.actor_id = options.actor_id;
    if (options.from) params.from = options.from;
    if (options.to) params.to = options.to;
    if (options.limit !== undefined) params.limit = options.limit;
    if (options.offset !== undefined) params.offset = options.offset;

    const { data } = await api.get<ApiResponse<AuditLogsResponse>>(
      `${base(projectId)}/logs`,
      { params }
    );
    if (!data.success || !data.data) throw new Error(data.error?.message ??'Failed to load logs');
    return data.data;
  },
};

export type DatabaseService = typeof databaseService;
