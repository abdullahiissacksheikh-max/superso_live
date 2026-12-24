// ── Core types ────────────────────────────────────────────────────────────────

export type APIKeyStatus = 'active' | 'disabled' | 'expired';
export type APIKeyEnvironment = 'development' | 'production';

/** Permissions offered in the dashboard Create/Edit API Key forms. */
export const PERMISSIONS = [
  'read',
  'write',
  'delete',
  'functions:invoke',
  'functions:read-execution',
] as const;

/**
 * Server-only user administration scope (guards /v1/users/*). No longer
 * offered in the dashboard; an existing key that holds it keeps it on edit.
 */
export const PRIVILEGED_USER_PERMISSION = 'users:admin';

export type Permission = typeof PERMISSIONS[number];

/**
 * Permissions shown as choices. Functions scopes follow the dashboard
 * Functions flag; a scope an existing key already holds stays visible so the
 * owner can still remove it. Hidden scopes are never stripped from a key.
 */
export function offeredPermissions(
  held: readonly string[] = [],
  functionsEnabled = import.meta.env?.VITE_FUNCTIONS_ENABLED === 'true',
): Permission[] {
  return PERMISSIONS.filter((p) => functionsEnabled || !p.startsWith('functions:') || held.includes(p));
}

export interface APIKey {
  id: string;
  project_id: string;
  name: string;
  description: string;
  created_by: string;
  created_by_name: string;
  key_prefix: string;       // "superso_live_" | "superso_dev_"; earlier keys: "sp_live_" | "sp_test_"
  permissions: string[];
  allowed_domains: string[];
  allowed_ips: string[];
  /** Trusted server key (ARCH-08): acts without a user token in its project. */
  trusted_server?: boolean;
  last_used_at: string | null;
  expires_at: string | null;
  is_active: boolean;
  is_expired: boolean;
  status: APIKeyStatus;
  created_at: string;
  updated_at: string;
}

// ── Request payloads ──────────────────────────────────────────────────────────

export type ExpiresInOption = 'never' | '30d' | '90d' | 'custom';

export interface CreateAPIKeyPayload {
  name: string;
  description: string;
  permissions: string[];
  allowed_domains: string[];
  allowed_ips: string[];
  expires_in: ExpiresInOption;
  expires_at: string | null; // ISO 8601, only when expires_in === 'custom'
  trusted_server: boolean;
}

/** 'keep' (update only) leaves the current expiry unchanged — also the
 *  server's meaning of an omitted expires_in, so metadata edits never change
 *  or revive a key's expiry. */
export type UpdateExpiresInOption = ExpiresInOption | 'keep';

export interface UpdateAPIKeyPayload {
  name: string;
  description: string;
  permissions: string[];
  allowed_domains: string[];
  allowed_ips: string[];
  expires_in: UpdateExpiresInOption;
  expires_at: string | null;
  /** Omitted keeps the current value. */
  trusted_server?: boolean;
}

// ── Response wrappers ─────────────────────────────────────────────────────────

export interface CreateAPIKeyResponse {
  api_key: APIKey;
  plain_key: string; // initial reveal only; later copies use the explicit owner endpoint
}

export interface RotateAPIKeyResponse {
  api_key: APIKey;
  plain_key: string; // initial reveal only; later copies use the explicit owner endpoint
}

// ── Filter params ─────────────────────────────────────────────────────────────

export interface APIKeyFilters {
  search: string;
  env: '' | APIKeyEnvironment;
  status: '' | APIKeyStatus;
  sort: 'newest' | 'oldest' | 'recently_used';
}

// ── Display helpers ───────────────────────────────────────────────────────────

export function keyEnvironment(keyPrefix: string): APIKeyEnvironment {
  return keyPrefix === 'superso_live_' || keyPrefix === 'sp_live_' ? 'production' : 'development';
}

export function maskedKey(keyPrefix: string): string {
  // Only known public prefixes belong in the display; never echo a credential
  // if a caller accidentally passes one instead of its prefix.
  const known = ['superso_dev_', 'superso_live_', 'sp_test_', 'sp_live_']; // sp_* are earlier keys
  const prefix = known.includes(keyPrefix) ? keyPrefix : '';
  return prefix + '••••••••••••';
}
