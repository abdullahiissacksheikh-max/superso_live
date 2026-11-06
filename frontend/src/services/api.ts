import axios, {
  type AxiosInstance,
  type AxiosResponse,
  type InternalAxiosRequestConfig,
} from 'axios';
import { tokenStore } from '../utils/token';
import type { ErrorDetail } from '../types/admin.types';

// Envelope type re-exported for services that import it from './api'.
export type { ApiResponse } from '../types/admin.types';

export const BASE_URL: string = import.meta.env.VITE_API_URL?.trim() ||
  (import.meta.env?.PROD ? 'https://api.superso.live/api/v1' : 'http://localhost:8080/api/v1');

// External SDK routes are siblings of the dashboard's /api/v1 routes.
export function sdkEndpoint(path: string): URL {
  const dashboardApi = new URL(BASE_URL, window.location.origin);
  const prefix = dashboardApi.pathname.replace(/\/api\/v1\/?$/, '').replace(/\/$/, '');
  const endpoint = new URL(dashboardApi.origin);
  endpoint.pathname = `${prefix}/v1/${path}`;
  return endpoint;
}

/**
 * Error thrown by the response interceptor for API failures. `message` is the
 * backend's human-readable message; `code` is the machine code from the error
 * envelope (e.g. MEDIA_INSUFFICIENT_RANK) and `status` the HTTP status.
 * Existing callers that only read `e.message` keep working unchanged.
 */
export class ApiError extends Error {
  code?: string;
  status?: number;
  constructor(message: string, code?: string, status?: number) {
    super(message);
    this.name = 'ApiError';
    this.code = code;
    this.status = status;
  }
}

const api: AxiosInstance = axios.create({
  baseURL: BASE_URL,
  headers: {
    'Content-Type': 'application/json',
  },
  timeout: 15_000,
  withCredentials: true,
});

// Attach the JWT to every request when present.
api.interceptors.request.use((config: InternalAxiosRequestConfig) => {
  const token = tokenStore.get();
  if (token && config.headers) {
    config.headers.Authorization = `Bearer ${token}`;
  }
  return config;
});

// An expired or revoked session immediately clears authenticated UI state.
api.interceptors.response.use(
  (response: AxiosResponse) => response,
  (error) => {
    if (axios.isAxiosError(error)) {
      if (error.response?.status === 401) {
        tokenStore.clear();
        const path = error.config?.url ?? '';
        if (!path.endsWith('/admin/login')) window.dispatchEvent(new CustomEvent('superso:auth-expired'));
      }
      // The API returns { success: false, error: { code, message } } for single
      // errors and { success: false, errors: { field: "..." } } for validation
      // failures. The error field is an ErrorDetail object, not a plain string.
      const data = error.response?.data as
        | { error?: ErrorDetail | string; errors?: Record<string, string> | { field: string; message: string }[] }
        | undefined;
      const status = error.response?.status;
      if (data?.error) {
        const msg =
          typeof data.error === 'string'
            ? data.error
            : (data.error as ErrorDetail).message ?? 'Request failed';
        const code = typeof data.error === 'string' ? undefined : (data.error as ErrorDetail).code;
        if (status === 403 && (code === 'ACCOUNT_DISABLED' || code === 'DEVELOPER_LOGIN_DISABLED')) {
          tokenStore.clear();
          window.dispatchEvent(new CustomEvent('superso:auth-expired'));
        }
        if (status === 403 && code === 'PASSWORD_CHANGE_REQUIRED') {
          window.dispatchEvent(new CustomEvent('superso:password-change-required'));
        }
        return Promise.reject(new ApiError(msg, code, status));
      }
      if (data?.errors) {
        const first = Array.isArray(data.errors) ? data.errors[0]?.message : Object.values(data.errors)[0];
        if (first) return Promise.reject(new ApiError(first, undefined, status));
      }
    }
    return Promise.reject(error);
  },
);

export default api;
