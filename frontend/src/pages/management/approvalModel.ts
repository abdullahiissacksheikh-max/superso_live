export interface AuthorizationView {
  authorization_id: string; project_id: string; client_label: string;
  requested_scopes: string[]; state: string; expires_at: string;
}
export interface PlanView {
  id: string; project_id: string; actor_id: string; grant_id: string;
  digest: string; base_revision: string; expires_at: string; status: string;
  commands: { id: string; method: string; route: string; spec: unknown; required_scopes: string[]; risk: string }[];
  impact: Record<string, unknown>;
}
export const validID = (value: string) => /^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$/i.test(value);
export const unexpired = (value: string, now = Date.now()) => Number.isFinite(Date.parse(value)) && Date.parse(value) > now;
export function confirmationNames(plan: PlanView): string[] | null {
  const names = plan.impact.confirmation_names;
  if (names === undefined) return [];
  return Array.isArray(names) && names.every(n => typeof n === 'string') ? names : null;
}
export function planConfirmation(plan: PlanView, entered: string[], acknowledged: boolean) {
  const names = confirmationNames(plan);
  // Core creates immutable plans with status prepared (management/store.go).
  return acknowledged && plan.status === 'prepared' && unexpired(plan.expires_at) && names !== null && names.length === entered.length && names.every((n,i) => n === entered[i]);
}

const record = (value: unknown): value is Record<string, unknown> => !!value && typeof value === 'object' && !Array.isArray(value);
const strings = (value: unknown): value is string[] => Array.isArray(value) && value.every(s => typeof s === 'string');
export function isAuthorization(value: unknown): value is AuthorizationView {
  return record(value) && ['authorization_id','project_id','client_label','state','expires_at'].every(k => typeof value[k] === 'string') && strings(value.requested_scopes);
}
export function isPlan(value: unknown): value is PlanView {
  return record(value) && ['id','project_id','actor_id','grant_id','digest','base_revision','expires_at','status'].every(k => typeof value[k] === 'string') && record(value.impact) && Array.isArray(value.commands) && value.commands.every(c => record(c) && ['id','method','route','risk'].every(k => typeof c[k] === 'string') && strings(c.required_scopes));
}
