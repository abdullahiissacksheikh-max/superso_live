import api from './api';
import type { Admin, ApiResponse, RegisterPayload } from '../types/admin.types';

export interface DeveloperPage { developers: Admin[]; total: number; page: number; page_size: number }
export interface DeveloperStats { total: number; enabled: number; disabled: number; recently_created: number }
export interface DeveloperAudit { id: string; actor_id: string; target_id: string; action: string; created_at: string }
export type DeveloperProfile = Pick<Admin, 'full_name' | 'username' | 'email' | 'phone'>;
function unwrap<T>(response: { data: ApiResponse<T> }): T {
  if (!response.data.success) throw new Error(response.data.error?.message ?? 'Request failed');
  return response.data.data;
}
const path = (id: string) => `/admin/developers/${encodeURIComponent(id)}`;

/** Platform identity API uses the established admin token client, not project end-user SDK auth. */
export const developerAccessService = {
  async stats() { return unwrap(await api.get<ApiResponse<DeveloperStats>>('/admin/developers/stats')); },
  async list(params: { q: string; status: string; page: number; page_size: number }) {
    return unwrap(await api.get<ApiResponse<DeveloperPage>>('/admin/developers', { params }));
  },
  async create(payload: RegisterPayload) { return unwrap(await api.post<ApiResponse<Admin>>('/admin/developers', payload)); },
  async get(id: string) { return unwrap(await api.get<ApiResponse<Admin>>(path(id))); },
  async update(id: string, payload: DeveloperProfile) { return unwrap(await api.put<ApiResponse<Admin>>(path(id), payload)); },
  async status(id: string, enabled: boolean) { return unwrap(await api.put<ApiResponse<Admin>>(`${path(id)}/status`, { enabled })); },
  async deactivate(id: string) { return unwrap(await api.delete<ApiResponse<Admin>>(path(id))); },
  async audit(id: string) { return unwrap(await api.get<ApiResponse<DeveloperAudit[]>>(`${path(id)}/audit`)); },
  async resetPassword(id: string, payload: { password: string; confirm_password: string }) { return unwrap(await api.post<ApiResponse<{message: string}>>(`${path(id)}/reset-password`, payload)); },
};
