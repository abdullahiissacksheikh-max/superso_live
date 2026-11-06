import api from './api';
import type { ApiResponse } from '../types/admin.types';
import type {
  CreateProjectPayload,
  Project,
  UpdateProjectPayload,
} from '../types/project.types';

export const projectService = {
  async create(payload: CreateProjectPayload): Promise<Project> {
    const { data } = await api.post<ApiResponse<Project>>('/projects', payload);
    if (!data.success || !data.data) throw new Error(data.error?.message ?? 'Failed to create project');
    return data.data;
  },

  async list(search = ''): Promise<Project[]> {
    const params = search ? { q: search } : {};
    const { data } = await api.get<ApiResponse<Project[]>>('/projects', { params });
    if (!data.success) throw new Error(data.error?.message ?? 'Failed to load projects');
    return data.data ?? [];
  },

  async getById(id: string): Promise<Project> {
    const { data } = await api.get<ApiResponse<Project>>(`/projects/${id}`);
    if (!data.success || !data.data) throw new Error(data.error?.message ?? 'Failed to load project');
    return data.data;
  },

  async update(id: string, payload: UpdateProjectPayload): Promise<Project> {
    const { data } = await api.put<ApiResponse<Project>>(`/projects/${id}`, payload);
    if (!data.success || !data.data) throw new Error(data.error?.message ?? 'Failed to update project');
    return data.data;
  },

  /** Archive (idempotent). */
  async archive(id: string): Promise<Project> {
    const { data } = await api.post<ApiResponse<Project>>(`/projects/${id}/archive`);
    if (!data.success || !data.data) throw new Error(data.error?.message ?? 'Failed to archive project');
    return data.data;
  },

  /** Restore an archived project (idempotent). */
  async restore(id: string): Promise<Project> {
    const { data } = await api.post<ApiResponse<Project>>(`/projects/${id}/restore`);
    if (!data.success || !data.data) throw new Error(data.error?.message ?? 'Failed to restore project');
    return data.data;
  },

  /**
   * Permanently delete a project and all its data. Rejects with an ApiError
   * (code PROJECT_DELETE_INCOMPLETE, HTTP 409) when a cleanup step failed;
   * the project is then archived and nothing was deleted. forceExternal
   * continues past a failure to remove objects from the external storage
   * provider (those objects are left in that account).
   */
  async delete(id: string, opts: { forceExternal?: boolean } = {}): Promise<void> {
    const { data } = await api.delete<ApiResponse<unknown>>(`/projects/${id}`, {
      params: opts.forceExternal ? { force_external: true } : undefined,
      timeout: 120_000,
    });
    if (!data.success) throw new Error(data.error?.message ?? 'Failed to delete project');
  },
};
