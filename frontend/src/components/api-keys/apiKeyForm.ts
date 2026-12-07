// API key form helpers shared by the Create and Edit modals. Free of React
// and imports so they can be unit-tested (tests/api-keys). The server
// (apikey/policy) is the authority; these mirror its rules for early feedback.

/** Permission model shown to users (docs/auth.md, hierarchical). */
export const PERMISSION_HINT =
  'Write also allows reads. Delete also allows writes and reads. Users:admin is separate and requires an action permission. Keep that key on a trusted server only.';

export const DOMAIN_HINT =
  'Leave empty to allow all. When set, only browser requests whose Origin matches are accepted (e.g. app.example.com, *.example.com); server or mobile apps without an Origin header are rejected.';

export const IP_HINT =
  'Leave empty to allow all. Single IPs or CIDR ranges, IPv4 or IPv6 (e.g. 203.0.113.7, 192.168.1.0/24).';

/** ISO instant → value for <input type="datetime-local"> in the user's local time. */
export function toDatetimeLocal(iso: string | null, tzOffsetMinutes?: number): string {
  if (!iso) return '';
  const d = new Date(iso);
  if (Number.isNaN(d.getTime())) return '';
  const offset = tzOffsetMinutes ?? d.getTimezoneOffset();
  return new Date(d.getTime() - offset * 60_000).toISOString().slice(0, 16);
}

/** Local "now" for the datetime-local min attribute. */
export function localNowMin(now: Date = new Date()): string {
  return toDatetimeLocal(now.toISOString(), now.getTimezoneOffset());
}

/** datetime-local value (local wall time) → RFC 3339 UTC instant, or null. */
export function localToIso(local: string): string | null {
  if (!local) return null;
  const d = new Date(local); // datetime-local strings parse as local time
  return Number.isNaN(d.getTime()) ? null : d.toISOString();
}

const LABEL = /^[a-z0-9]([a-z0-9-]{0,61}[a-z0-9])?$/;

/** Normalises one allowed-domain entry like the server; returns {error} when invalid. */
export function normalizeDomain(raw: string): { value: string } | { error: string } {
  let e = raw.trim().toLowerCase();
  if (!e) return { error: 'Enter a domain' };
  e = e.replace(/^https?:\/\//, '').replace(/\/$/, '').replace(/\.$/, '');
  if (/[/?#@: ]/.test(e)) return { error: 'Use a host name only (no port or path), e.g. app.example.com' };
  const host = e.startsWith('*.') ? e.slice(2) : e;
  if (host === 'localhost') return e === host ? { value: e } : { error: 'Wildcard is not allowed for localhost' };
  const labels = host.split('.');
  if (host.includes('*') || labels.length < 2 || !labels.every((l) => LABEL.test(l))) {
    return { error: 'Invalid domain' };
  }
  return { value: e };
}

function ipv4ToInt(s: string): number | null {
  const parts = s.split('.');
  if (parts.length !== 4) return null;
  let n = 0;
  for (const p of parts) {
    if (!/^\d{1,3}$/.test(p)) return null;
    const v = Number(p);
    if (v > 255) return null;
    n = n * 256 + v;
  }
  return n;
}

/** Validates one IP / CIDR entry (IPv6 is checked loosely; the server is authoritative). */
export function normalizeIp(raw: string): { value: string } | { error: string } {
  const e = raw.trim();
  if (!e) return { error: 'Enter an IP address or CIDR range' };
  const [addr, bits, extra] = e.split('/');
  if (extra !== undefined) return { error: 'Invalid IP range' };
  if (addr.includes(':')) {
    if (!/^[0-9a-fA-F:.]+$/.test(addr) || (bits !== undefined && !(/^\d{1,3}$/.test(bits) && Number(bits) <= 128))) {
      return { error: 'Invalid IPv6 address or range' };
    }
    return { value: e.toLowerCase() };
  }
  if (ipv4ToInt(addr) === null) return { error: 'Invalid IPv4 address (e.g. 203.0.113.7)' };
  if (bits !== undefined && !(/^\d{1,2}$/.test(bits) && Number(bits) <= 32)) {
    return { error: 'Invalid CIDR prefix (0–32), e.g. 192.168.1.0/24' };
  }
  return { value: e };
}

/** Extracts a user-facing message from a failed request. */
export function errorMessage(err: unknown, fallback: string): string {
  return err instanceof Error && err.message ? err.message : fallback;
}
