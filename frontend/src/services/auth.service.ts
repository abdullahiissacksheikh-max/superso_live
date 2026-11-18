import api from './api';
import type {
  Admin,
  ApiResponse,
  LoginPayload,
  LoginResponse,
} from '../types/admin.types';

export const authService = {
  async session(): Promise<Admin | null> {
    const { data } = await api.get<ApiResponse<Admin>>('/session');
    if (!data.success) throw new Error('Session restoration failed');
    return data.data ?? null;
  },
  async login(payload: LoginPayload): Promise<LoginResponse> {
    const { data } = await api.post<ApiResponse<LoginResponse>>('/admin/login', payload);
    if (!data.success || !data.data) throw new Error(data.error?.message ?? 'Login failed');
    return data.data;
  },

  async logout(): Promise<void> {
    await api.post('/admin/logout');
  },

  async me(): Promise<Admin> {
    const { data } = await api.get<ApiResponse<Admin>>('/admin/me');
    if (!data.success || !data.data) throw new Error(data.error?.message ?? 'Failed to fetch profile');
    return data.data;
  },
};
