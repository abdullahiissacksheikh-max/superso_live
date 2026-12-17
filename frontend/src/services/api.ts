import axios, {
  AxiosHeaders,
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
  requestId?: string;
  constructor(message: string, code?: string, status?: number, requestId?: string) {
    super(message);
    this.name = 'ApiError';
    this.code = code;
    this.status = status;
    this.requestId = validRequestId(requestId);
  }
}

// Optional diagnostic metadata only: preserve actual response bytes, never
// synthesize an ID or expose arbitrary error details. The Database producer may
// echo opaque IDs, so this is a display bound rather than a UUID wire rule.
function validRequestId(value: unknown): string | undefined {
  if (typeof value !== 'string' || value.length === 0 || value.length > 128) return undefined;
  for (let i = 0; i < value.length; i++) {
    const unit = value.charCodeAt(i);
    if (unit >= 0xd800 && unit <= 0xdbff) {
      const low = value.charCodeAt(++i);
      if (!(low >= 0xdc00 && low <= 0xdfff)) return undefined;
    } else if (unit >= 0xdc00 && unit <= 0xdfff) return undefined;
  }
  if (/[\p{Cc}\p{Cf}\p{Zl}\p{Zp}]/u.test(value) || /^\p{White_Space}+$/u.test(value)) return undefined;
  return new TextEncoder().encode(value).length <= 128 ? value : undefined;
}

// Raw errors remain untouched. Only this transport can associate an identity
// with an actually observed response header; UI callers never inspect headers.
const observedRequestIds = new WeakMap<object, string>();
export function requestIdForError(error: unknown): string | undefined {
  if (error instanceof ApiError) return validRequestId(error.requestId);
  return error !== null && typeof error === 'object' ? observedRequestIds.get(error) : undefined;
}

function responseRequestId(error: unknown, headers: AxiosResponse['headers'] | undefined): string | undefined {
  let bodyId: string | undefined;
  if (error !== null && typeof error === 'object' && !Array.isArray(error) && Object.hasOwn(error, 'details')) {
    const details = (error as ErrorDetail).details;
    if (details !== null && typeof details === 'object' && !Array.isArray(details) && Object.hasOwn(details, 'request_id')) {
      bodyId = validRequestId(details.request_id);
    }
  }
  let headerId: string | undefined;
  if (headers instanceof AxiosHeaders) {
    headerId = validRequestId(headers.get('X-Request-Id'));
  } else if (headers !== null && typeof headers === 'object' && !Array.isArray(headers)) {
    const values = Object.entries(headers).filter(([key]) => key.toLowerCase() === 'x-request-id');
    if (values.length === 1) headerId = validRequestId(values[0][1]);
  }
  return bodyId !== undefined && headerId !== undefined && bodyId !== headerId
    ? undefined : bodyId ?? headerId;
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
    // A reused rejection identity must never retain diagnostics from a prior
    // response, including when its next rejection has no response at all.
    if (error !== null && typeof error === 'object') observedRequestIds.delete(error);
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
        return Promise.reject(new ApiError(msg, code, status, responseRequestId(data.error, error.response?.headers)));
      }
      if (data?.errors) {
        const first = Array.isArray(data.errors) ? data.errors[0]?.message : Object.values(data.errors)[0];
        if (first) return Promise.reject(new ApiError(first, undefined, status, responseRequestId(undefined, error.response?.headers)));
      }
      // Otherwise-unwrapped Axios errors (including Blob responses) preserve
      // their identity/body/config. Optional header diagnostics cannot replace
      // the original rejection, even when malformed header access throws.
      try {
        const requestId = responseRequestId(undefined, error.response?.headers);
        if (requestId !== undefined) observedRequestIds.set(error, requestId);
      } catch { /* Diagnostic metadata is optional. */ }
    }
    return Promise.reject(error);
  },
);

export default api;
