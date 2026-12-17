export type AdminRole = 'super_admin' | 'developer' | 'admin';
export type AdminStatus = 'active' | 'inactive' | 'banned';

export interface Admin {
  id: string;
  username: string;
  email: string;
  full_name: string;
  phone: string;
  country: string;
  role: AdminRole;
  status: AdminStatus;
  avatar_url: string | null;
  email_verified: boolean;
  last_login_at: string | null;
  deactivated_at?: string | null;
  must_change_password?: boolean;
  created_at: string;
}

// ── Auth ──────────────────────────────────────────────────────
export interface RegisterPayload {
  full_name: string;
  username: string;
  email: string;
  phone: string;
  password: string;
  confirm_password: string;
}

export interface LoginPayload {
  email: string;
  password: string;
}

export interface LoginResponse {
  token: string;
  admin: Admin;
}

// ── Account Management ────────────────────────────────────────
export interface UpdateProfilePayload {
  full_name: string;
  username: string;
  phone: string;
  country: string;
  avatar_url: string | null;
}

export interface ChangePasswordPayload {
  current_password: string;
  new_password: string;
  confirm_password: string;
}

export interface ChangePasswordResponse {
  token: string;
  message: string;
}

// ── API envelope ──────────────────────────────────────────────

// Mirrors backend pkg/response.ErrorDetail
export interface ErrorDetail {
  code: string;
  message: string;
  retry_after?: number;
  details?: Record<string, unknown>;
}

export interface ApiResponse<T = unknown> {
  success: boolean;
  message?: string;
  // Always present in the envelope (may be null for action endpoints); failed
  // requests are rejected by the axios interceptor before reaching callers.
  data: T;
  // Backend returns a nested ErrorDetail object, not a plain string.
  error?: ErrorDetail;
}

export interface ValidationError {
  field: string;
  message: string;
}
