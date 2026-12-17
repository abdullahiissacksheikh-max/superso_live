import type { IndexField, IndexType } from './database.types';
export type IndexIntentKind = 'index.create' | 'index.rebuild' | 'index.delete' | 'index.ttl' | 'index.recover';
export interface TTLIntentSpec {
  state: 'paused' | 'active';
  grace_seconds: number;
  catch_up_through?: string;
}
export interface PhysicalIndexSpec {
  collection_id: string;
  name: string;
  index_type: IndexType;
  fields: IndexField[];
  expire_after_seconds?: number;
  ttl?: TTLIntentSpec;
}
export type IndexIntentRequest = {
  base_revision: string;
} & ({
  kind: 'index.create';
  index: PhysicalIndexSpec;
} | {
  kind: 'index.rebuild';
  resource_id: string;
  expected_revision: string;
  expected_generation: string;
} | {
  kind: 'index.delete';
  resource_id: string;
  expected_revision: string;
} | {
  kind: 'index.ttl';
  resource_id: string;
  expected_revision: string;
  ttl: TTLIntentSpec;
} | {
  kind: 'index.recover';
  prior_operation_id: string;
});
export interface IntentPlan {
  id: string;
  project_id: string;
  digest: string;
  base_revision: string;
  expires_at: string;
  status: string;
  commands: unknown[];
  impact: Record<string, unknown>;
  recovery_operation_id?: string;
}
export interface IntentApproval {
  id: string;
  plan_id: string;
  digest: string;
  expires_at: string;
}
export interface IntentOperation {
  id: string;
  plan_id: string;
  project_id: string;
  state: string;
  phase?: string;
  steps: unknown[];
  residual_resources: string[];
  project_revision: string;
}
export interface IndexIntentView {
  id: string;
  kind: IndexIntentKind;
  state: string;
  expires_at: string;
  plan?: IntentPlan;
  operation?: IntentOperation;
  approval?: IntentApproval | null;
}
export const canonicalUUID = (value: string) => /^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$/.test(value) && value !== '00000000-0000-0000-0000-000000000000';
export const canonicalRevision = (value: unknown, positive = false): value is string => typeof value === 'string' && /^(0|[1-9][0-9]*)$/.test(value) && BigInt(value) <= 9223372036854775807n && (!positive || value !== '0');
const record = (v: unknown): v is Record<string, unknown> => !!v && typeof v === 'object' && !Array.isArray(v);
const future = (v: string) => Number.isFinite(Date.parse(v)) && Date.parse(v) > Date.now();
export function isIntentView(value: unknown, project: string, id?: string): value is IndexIntentView {
  if (!record(value) || typeof value.id !== 'string' || !canonicalUUID(value.id) || (id !== undefined && value.id !== id) || !['index.create', 'index.rebuild', 'index.delete', 'index.ttl', 'index.recover'].includes(String(value.kind)) || typeof value.state !== 'string' || typeof value.expires_at !== 'string' || !Number.isFinite(Date.parse(value.expires_at)))
    return false;
  const p = value.plan;
  if (p !== undefined && p !== null && (!record(p) || typeof p.id !== 'string' || !canonicalUUID(p.id) || p.project_id !== project || typeof p.digest !== 'string' || !/^[0-9a-f]{64}$/.test(p.digest) || !canonicalRevision(p.base_revision) || typeof p.expires_at !== 'string' || !Number.isFinite(Date.parse(p.expires_at)) || typeof p.status !== 'string' || !Array.isArray(p.commands) || !record(p.impact)))
    return false;
  const op = value.operation;
  if (op !== undefined && op !== null && (!record(op) || !record(p) || typeof op.id !== 'string' || !canonicalUUID(op.id) || op.project_id !== project || op.plan_id !== p.id || typeof op.state !== 'string' || (op.phase !== undefined && typeof op.phase !== 'string') || !Array.isArray(op.steps) || !Array.isArray(op.residual_resources) || !op.residual_resources.every(x => typeof x === 'string') || !canonicalRevision(op.project_revision)))
    return false;
  const a = value.approval;
  if (a !== undefined && a !== null && (!record(a) || !record(p) || typeof a.id !== 'string' || !canonicalUUID(a.id) || a.plan_id !== p.id || a.digest !== p.digest || typeof a.expires_at !== 'string' || !Number.isFinite(Date.parse(a.expires_at))))
    return false;
  return true;
}
export function canApplyIntent(v: IndexIntentView) {
  return v.state === 'planned' && !v.operation && !!v.plan && v.plan.status === 'prepared' && !!v.approval && v.approval.plan_id === v.plan.id && v.approval.digest === v.plan.digest && future(v.expires_at) && future(v.plan.expires_at) && future(v.approval.expires_at);
}
export function pendingIntent(v: IndexIntentView) {
  return !!v.operation && ['queued', 'running'].includes(v.operation.state);
}
