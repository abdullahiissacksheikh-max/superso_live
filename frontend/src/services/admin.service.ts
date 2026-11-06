import api from './api';
import type {
  Admin,
  ApiResponse,
  ChangePasswordPayload,
  ChangePasswordResponse,
  UpdateProfilePayload,
} from '../types/admin.types';

/**
 * adminService handles all authenticated admin account management API calls.
 * Auth (login/register/me) lives in auth.service.ts.
 */
export const adminService = {
  async getProfile(): Promise<Admin> {
    const { data } = await api.get<ApiResponse<Admin>>('/admin/me');
    if (!data.success || !data.data) throw new Error(data.error?.message ?? 'Failed to load profile');
    return data.data;
  },

  async updateProfile(payload: UpdateProfilePayload): Promise<Admin> {
    const { data } = await api.put<ApiResponse<Admin>>('/admin/profile', payload);
    if (!data.success || !data.data) throw new Error(data.error?.message ?? 'Failed to update profile');
    return data.data;
  },

  async changePassword(payload: ChangePasswordPayload): Promise<ChangePasswordResponse> {
    const { data } = await api.put<ApiResponse<ChangePasswordResponse>>('/admin/password', payload);
    if (!data.success || !data.data) throw new Error(data.error?.message ?? 'Failed to change password');
    return data.data;
  },

  async deleteAccount(): Promise<void> {
    const { data } = await api.delete<ApiResponse<null>>('/admin/account');
    if (!data.success) throw new Error(data.error?.message ?? 'Failed to delete account');
  },
};
