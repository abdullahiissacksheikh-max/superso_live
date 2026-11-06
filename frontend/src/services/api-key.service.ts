import api from './api';
import type { ApiResponse } from '../types/admin.types';
import type {
  APIKey,
  CreateAPIKeyPayload,
  CreateAPIKeyResponse,
  UpdateAPIKeyPayload,
  RotateAPIKeyResponse,
  APIKeyFilters,
} from '../types/api-key.types';

const base = (projectId: string) => `/projects/${projectId}/api-keys`;

export const apiKeyService = {
  // Explicit owner request only. Callers must discard the returned value after
  // the clipboard operation; it is never added to the ordinary key metadata.
  async copySecret(projectId: string, keyId: string): Promise<string> {
    const { data } = await api.post<ApiResponse<{ plain_key: string }>>(`${base(projectId)}/${keyId}/copy`);
    if (!data.success || typeof data.data?.plain_key !== 'string') {
      throw new Error('The API key could not be retrieved for copying.');
    }
    return data.data.plain_key;
  },

  async create(projectId: string, payload: CreateAPIKeyPayload): Promise<CreateAPIKeyResponse> {
    const { data } = await api.post<ApiResponse<CreateAPIKeyResponse>>(base(projectId), payload);
    if (!data.success || !data.data) throw new Error(data.error?.message ?? 'Failed to create API key');
    return data.data;
  },

  async list(projectId: string, filters: Partial<APIKeyFilters> = {}): Promise<APIKey[]> {
    const params: Record<string, string> = {};
    if (filters.search) params.q = filters.search;
    if (filters.env) params.env = filters.env;
    if (filters.status) params.status = filters.status;
    if (filters.sort) params.sort = filters.sort;

    const { data } = await api.get<ApiResponse<APIKey[]>>(base(projectId), { params });
    if (!data.success) throw new Error(data.error?.message ?? 'Failed to load API keys');
    return data.data ?? [];
  },

  async getById(projectId: string, keyId: string): Promise<APIKey> {
    const { data } = await api.get<ApiResponse<APIKey>>(`${base(projectId)}/${keyId}`);
    if (!data.success || !data.data) throw new Error(data.error?.message ?? 'Failed to load API key');
    return data.data;
  },

  async update(projectId: string, keyId: string, payload: UpdateAPIKeyPayload): Promise<APIKey> {
    const { data } = await api.put<ApiResponse<APIKey>>(`${base(projectId)}/${keyId}`, payload);
    if (!data.success || !data.data) throw new Error(data.error?.message ?? 'Failed to update API key');
    return data.data;
  },

  async rotate(projectId: string, keyId: string): Promise<RotateAPIKeyResponse> {
    const { data } = await api.put<ApiResponse<RotateAPIKeyResponse>>(`${base(projectId)}/${keyId}/rotate`);
    if (!data.success || !data.data) throw new Error(data.error?.message ?? 'Failed to rotate API key');
    return data.data;
  },

  async setStatus(projectId: string, keyId: string, isActive: boolean): Promise<APIKey> {
    const { data } = await api.put<ApiResponse<APIKey>>(`${base(projectId)}/${keyId}/status`, { is_active: isActive });
    if (!data.success || !data.data) throw new Error(data.error?.message ?? 'Failed to update API key status');
    return data.data;
  },

  async delete(projectId: string, keyId: string): Promise<void> {
    const { data } = await api.delete<ApiResponse<null>>(`${base(projectId)}/${keyId}`);
    if (!data.success) throw new Error(data.error?.message ?? 'Failed to delete API key');
  },
};
