// Owner (dashboard) API for project policies, enforcement modes, role-source
// review (ARCH-08 backend, ARCH-09 UI) and WaafiPay callback hosts.
// A factory over a minimal HTTP client so it can be unit-tested without
// axios (tests/security); security.service.ts binds it to the shared client.
// Free of imports (like apiKeyForm.ts) so tests compile it directly; the
// expression shape is components/security/policyExpression.ts (PolicyExpr).

/** A policy expression as JSON (see PolicyExpr in policyExpression.ts). */
export type ExpressionJson = unknown;

export interface Envelope<T> {
  success: boolean;
  message?: string;
  data?: T;
  error?: { code?: string; message?: string };
}

type WriteOptions = { headers: Record<string, string> };

export interface HttpLike {
  get<T>(url: string): Promise<{ data: T }>;
  put<T>(url: string, body?: unknown, config?: WriteOptions): Promise<{ data: T }>;
  delete<T>(url: string, config?: WriteOptions): Promise<{ data: T }>;
}

/** Policy names defined by Core (authz.PolicyNames). */
export const POLICY_NAMES = [
  'users.read',
  'users.create',
  'users.update',
  'users.disable',
  'users.delete',
  'notifications.send',
  'storage.write',
  'storage.manage',
  'ai.chat',
  'database.manage',
  'payments.merchant',
] as const;
export type PolicyName = (typeof POLICY_NAMES)[number];

export interface PolicyView {
  name: string;
  expression: ExpressionJson;
  is_default: boolean;
  version: number;
}

export const ENFORCED_SERVICES = ['notifications', 'storage', 'ai'] as const;
export type EnforcedService = (typeof ENFORCED_SERVICES)[number];
export type EnforcementMode = 'report_only' | 'enforced';
export type SecurityModes = Record<EnforcedService, EnforcementMode>;

export type VersionedModes = Record<EnforcedService, { mode: EnforcementMode; version: string }>;

function revisionHeader(version?: string | number): WriteOptions | undefined {
  if (version === undefined) return undefined;
  if ((typeof version === 'number' && !Number.isSafeInteger(version)) || !/^(0|[1-9][0-9]*)$/.test(String(version))) {
    throw new Error('Invalid security configuration revision');
  }
  return { headers: { 'If-Match': '"' + version + '"' } };
}

export interface RoleReviewItem {
  collection: string;
  doc_id: string;
  created_by?: string;
  updated_by?: string;
}

export interface WouldDenyCount {
  policy: string;
  count: number;
}

export interface SecurityCapabilities {
  trusted_proxies_configured: boolean;
}

function unwrap<T>(env: Envelope<T>, fallback: string): T {
  if (!env.success) throw new Error(env.error?.message ?? fallback);
  return env.data as T;
}

const enc = encodeURIComponent;

export function createSecurityApi(http: HttpLike) {
  const base = (projectId: string) => `/projects/${enc(projectId)}/security`;
  return {
    async listPolicies(projectId: string): Promise<PolicyView[]> {
      const { data } = await http.get<Envelope<PolicyView[]>>(`${base(projectId)}/policies`);
      return unwrap(data, 'Failed to load policies') ?? [];
    },
    async setPolicy(projectId: string, name: string, expression: ExpressionJson, version?: number): Promise<{ name: string; expression: ExpressionJson }> {
      const { data } = await http.put<Envelope<{ name: string; expression: ExpressionJson }>>(
        `${base(projectId)}/policies/${enc(name)}`,
        { expression }, revisionHeader(version),
      );
      return unwrap(data, 'Failed to save policy');
    },
    async resetPolicy(projectId: string, name: string, version?: number): Promise<void> {
      const { data } = await http.delete<Envelope<null>>(`${base(projectId)}/policies/${enc(name)}`, revisionHeader(version));
      unwrap(data, 'Failed to reset policy');
    },
    async getModes(projectId: string): Promise<SecurityModes> {
      const { data } = await http.get<Envelope<SecurityModes>>(`${base(projectId)}/modes`);
      return unwrap(data, 'Failed to load enforcement modes');
    },
    async getVersionedModes(projectId: string): Promise<VersionedModes> {
      const { data } = await http.get<Envelope<VersionedModes>>(`${base(projectId)}/modes?versioned=1`);
      const modes = unwrap(data, 'Failed to load enforcement modes');
      for (const service of ENFORCED_SERVICES) {
        const view = modes?.[service];
        if (!view || !['enforced', 'report_only'].includes(view.mode) || typeof view.version !== 'string' ||
            !/^(0|[1-9][0-9]*)$/.test(view.version)) throw new Error('Missing versioned enforcement modes');
      }
      return modes;
    },
    async setMode(projectId: string, service: EnforcedService, mode: EnforcementMode, version?: string): Promise<void> {
      const { data } = await http.put<Envelope<unknown>>(`${base(projectId)}/modes/${enc(service)}`, { mode }, revisionHeader(version));
      unwrap(data, 'Failed to change enforcement mode');
    },
    async roleSourceReview(projectId: string): Promise<RoleReviewItem[]> {
      const { data } = await http.get<Envelope<RoleReviewItem[]>>(`${base(projectId)}/role-sources/review`);
      return unwrap(data, 'Failed to load role documents to review') ?? [];
    },
    /** Report-only denials per policy over the last `days` days. */
    async wouldDeny(projectId: string, days = 7): Promise<WouldDenyCount[]> {
      const { data } = await http.get<Envelope<{ days: number; policies: WouldDenyCount[] | null }>>(
        `${base(projectId)}/would-deny?days=${days}`,
      );
      return unwrap(data, 'Failed to load would-deny counts')?.policies ?? [];
    },
    /** Server capabilities relevant to security options (booleans only). */
    async capabilities(projectId: string): Promise<SecurityCapabilities> {
      const { data } = await http.get<Envelope<SecurityCapabilities>>(`${base(projectId)}/capabilities`);
      return unwrap(data, 'Failed to load capabilities');
    },
    /** WaafiPay HPP callback host allowlist; empty = transition mode. */
    async getCallbackHosts(projectId: string): Promise<string[]> {
      const { data } = await http.get<Envelope<{ hosts: string[] | null }>>(
        `/projects/${enc(projectId)}/payment/gateway/callback-hosts`,
      );
      return unwrap(data, 'Failed to load callback hosts')?.hosts ?? [];
    },
    async setCallbackHosts(projectId: string, hosts: string[]): Promise<string[]> {
      const { data } = await http.put<Envelope<{ hosts: string[] | null }>>(
        `/projects/${enc(projectId)}/payment/gateway/callback-hosts`,
        { hosts },
      );
      return unwrap(data, 'Failed to save callback hosts')?.hosts ?? [];
    },
  };
}

export type SecurityApi = ReturnType<typeof createSecurityApi>;

/** Current expression of a policy from a list (undefined when absent). */
export function policyExpression(list: PolicyView[], name: string): ExpressionJson | undefined {
  return list.find((p) => p.name === name)?.expression;
}

/** Inline message for policy/rule errors with a machine code. */
export function policyErrorMessage(err: unknown, fallback: string): string {
  const e = err as { code?: unknown; message?: unknown } | null;
  const msg = e && typeof e.message === 'string' && e.message ? e.message : fallback;
  switch (e?.code) {
    case 'ROLE_SOURCE_NOT_PROTECTED':
      return `Role source not protected: ${msg} Set the role collection's create, update and delete rules to Deny All or role-only conditions first.`;
    case 'INVALID_POLICY':
    case 'INVALID_RULES':
      return `Invalid expression: ${msg}`;
    case 'VERSION_CONFLICT':
      return 'This setting has changed. Reload the current value before making another change.';
    case 'UNKNOWN_POLICY':
      return 'This policy is not known to the server (the backend may need updating).';
    default:
      return msg;
  }
}

/** Mirror of the backend's callback-host check, for early feedback (server is authoritative). */
export function normalizeCallbackHost(raw: string): { value: string } | { error: string } {
  const h = raw.trim().toLowerCase().replace(/\.$/, '');
  if (!h) return { error: 'Enter a host name' };
  if (/^[a-z][a-z0-9+.-]*:\/\//.test(h) || /[/?#@:\s]/.test(h)) {
    return { error: 'Host name only: no scheme, port or path (e.g. shop.example.com)' };
  }
  const host = h.startsWith('*.') ? h.slice(2) : h;
  const labels = host.split('.');
  if (host.includes('*') || labels.length < 2 || !labels.every((l) => /^[a-z0-9]([a-z0-9-]{0,61}[a-z0-9])?$/.test(l))) {
    return { error: 'Invalid host name' };
  }
  if (h.startsWith('*.') && /^\d+$/.test(labels[labels.length - 1])) return { error: 'Wildcards are not allowed for IP addresses' };
  return { value: h };
}

export const MAX_CALLBACK_HOSTS = 20;
