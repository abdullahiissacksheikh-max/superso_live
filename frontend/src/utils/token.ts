// Platform JWTs stay in memory only. Reload authenticates using the backend's
// HttpOnly session cookie; remove tokens persisted by older dashboard versions.
let token: string | null = null;
try { localStorage.removeItem('superso_token'); } catch { /* storage can be unavailable */ }
export const tokenStore = {
  get(): string | null { return token; },
  set(value: string): void { token = value; },
  clear(): void { token = null; },
};
