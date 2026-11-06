// Access-token expiry form logic for Authentication → Settings → General.
// Kept free of React so it can be unit-tested (tests/auth).
// Same union as AccessTokenExpiryMode in types/auth-module.types.ts (kept
// local so this module has no imports and compiles under the Node test config).
type AccessTokenExpiryMode = 'finite' | 'unlimited';

/** Backend bounds (auth validator MinAccessTokenMinutes / MaxAccessTokenMinutes). */
export const ACCESS_TOKEN_MIN_MINUTES = 5;
export const ACCESS_TOKEN_MAX_MINUTES = 43200; // 30 days

/** Mirrors the backend rule: whole minutes, 0 or 5..43200. Returns null when valid. */
export function validateAccessTokenMinutes(text: string): string | null {
  const t = text.trim();
  if (t === '') return 'Enter the access token expiry in minutes.';
  if (!/^\d+$/.test(t)) return 'Access token expiry must be a whole number of minutes.';
  const n = Number(t);
  if (n === 0) return null;
  if (n < ACCESS_TOKEN_MIN_MINUTES) return `Access token expiry must be at least ${ACCESS_TOKEN_MIN_MINUTES} minutes.`;
  if (n > ACCESS_TOKEN_MAX_MINUTES) return `Access token expiry must be ${ACCESS_TOKEN_MAX_MINUTES} minutes or fewer (30 days).`;
  return null;
}

export interface AccessTokenExpiryPayload {
  access_token_expiry_mode: AccessTokenExpiryMode;
  jwt_expiration_minutes: number;
}

/** Numeric zero is canonical unlimited; the legacy mode control also sends zero. */
export function buildAccessTokenExpiryPayload(
  mode: AccessTokenExpiryMode,
  minutesText: string,
): { payload: AccessTokenExpiryPayload } | { error: string } {
  if (mode === 'unlimited') return { payload: { access_token_expiry_mode: 'unlimited', jwt_expiration_minutes: 0 } };
  const err = validateAccessTokenMinutes(minutesText);
  if (err !== null) return { error: err };
  const minutes = Number(minutesText.trim());
  return { payload: { access_token_expiry_mode: minutes === 0 ? 'unlimited' : 'finite', jwt_expiration_minutes: minutes } };
}

/** Duration fields preserve the raw input; no empty/invalid value defaults to zero. */
export function validateDuration(text: string, label: string, min: number, max: number): string | null {
  if (!/^\d+$/.test(text.trim())) return `${label} must be a whole number.`;
  const n = Number(text.trim());
  return n === 0 || (Number.isSafeInteger(n) && n >= min && n <= max)
    ? null : `${label} must be 0 for unlimited, or between ${min} and ${max}.`;
}

/** Normalises a mode read from the server (older backends omit it → finite). */
export function modeFromServer(mode: unknown): AccessTokenExpiryMode {
  return mode === 'unlimited' ? 'unlimited' : 'finite';
}

export type SaveStatus =
  | { status: 'saving' }
  | { status: 'saved' }
  | { status: 'error'; message: string };

/**
 * Runs one settings save: reports `saving`, then `saved` only after the server
 * accepted the update (and the server's persisted value was applied to the
 * form), or `error` with the server's message. The form is never updated from
 * the local draft on failure.
 */
export async function runSettingsSave<T>(
  save: () => Promise<T>,
  apply: (persisted: T) => void,
  report: (s: SaveStatus) => void,
): Promise<boolean> {
  report({ status: 'saving' });
  try {
    const persisted = await save();
    apply(persisted);
    report({ status: 'saved' });
    return true;
  } catch (e: unknown) {
    report({ status: 'error', message: e instanceof Error && e.message ? e.message : 'Failed to save settings' });
    return false;
  }
}
