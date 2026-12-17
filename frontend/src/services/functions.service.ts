import api from './api';
import type { ApiResponse } from '../types/admin.types';

export interface FunctionDefinition {
  id: string; project_id: string; environment: 'development' | 'production';
  name: string; description?: string; runtime_id: string; enabled: boolean;
  state: 'draft' | 'enabled' | 'disabled' | 'deleting' | 'deleted'; generation: number;
  active_deployment_id: string | null; created_at: string; updated_at: string;
}
export interface FunctionRuntime {
  id: string; language: string; toolchain_version: string; image_digest: string;
  adapter_digest: string; os: 'linux'; arch: 'amd64' | 'arm64'; protocol: 'superso.functions/1';
  status: 'qualified' | 'disabled' | 'revoked'; capabilities: string[]; family: 'node' | 'go' | 'python' | 'dart';
}
export interface FunctionPage<T> { items: T[]; page: { next_cursor: string | null; has_more: boolean } }
export interface FunctionCreate { name: string; description?: string; runtime_id: string }
export interface FunctionFilters { limit?: number; cursor?: string; search?: string; sort?: 'created_at' | '-created_at'; status?: string; environment?: 'development' | 'production' }
export const functionsBase = (projectId: string) => `/projects/${encodeURIComponent(projectId)}/functions`;
function unwrap<T>(value: ApiResponse<T>): T {
  if (!value.success || value.data == null) throw new Error(value.error?.message ?? 'Functions request failed');
  return value.data;
}
export const functionsService = {
  async list(projectId: string, params: FunctionFilters = {}, signal?: AbortSignal): Promise<FunctionPage<FunctionDefinition>> {
    return unwrap((await api.get<ApiResponse<FunctionPage<FunctionDefinition>>>(functionsBase(projectId), { params, signal })).data);
  },
  async get(projectId: string, functionId: string, signal?: AbortSignal): Promise<FunctionDefinition> {
    return unwrap((await api.get<ApiResponse<FunctionDefinition>>(`${functionsBase(projectId)}/${encodeURIComponent(functionId)}`, { signal })).data);
  },
  async runtimes(projectId: string, params: FunctionFilters = {}, signal?: AbortSignal): Promise<FunctionPage<FunctionRuntime>> {
    return unwrap((await api.get<ApiResponse<FunctionPage<FunctionRuntime>>>(`${functionsBase(projectId)}/runtimes`, { params, signal })).data);
  },
  async create(projectId: string, body: FunctionCreate, idempotencyKey: string): Promise<FunctionDefinition> {
    return unwrap((await api.post<ApiResponse<FunctionDefinition>>(functionsBase(projectId), body, { headers: { 'Idempotency-Key': idempotencyKey } })).data);
  },
};

// Wire types generated from the canonical Functions OpenAPI schema; no worker DTOs exported here.
export type FunctionsJSONValue = null | boolean | number | string | FunctionsJSONValue[] | { [key:string]: FunctionsJSONValue };
export type FunctionsRuntimeKey = string;
export type FunctionsSourceManifest = { "runtime_id": FunctionsRuntimeKey; "entry_point": string; "dependency_manifest": string; "lockfile": string; "protocol": "superso.functions/1" };
export type FunctionsSource = { "id": string; "project_id": string; "environment": "development" | "production"; "created_at": string; "function_id": string; "sha256": string; "manifest": FunctionsSourceManifest; "size_bytes": number; "state": "quarantined" | "validated" | "rejected" };
export type FunctionsValidation = { "valid": boolean; "diagnostics": ({ "code": string; "path": string; "message": string })[] };
export type FunctionsBuild = { "id": string; "project_id": string; "environment": "development" | "production"; "created_at": string; "function_id": string; "source_id": string; "state": "queued" | "leased" | "running" | "succeeded" | "failed" | "canceled" | "timed_out" | "retry_wait"; "version_id"?: string; "error_code"?: string; "logs_incomplete"?: boolean; "cancel_requested": boolean };
export type FunctionsVersion = { "id": string; "project_id": string; "environment": "development" | "production"; "created_at": string; "function_id": string; "build_id": string; "number": number; "artifact_id": string; "runtime_id": FunctionsRuntimeKey; "sha256": string };
export type FunctionsConfigurationCreate = { "environment_variables": { [key: string]: string }; "secrets": (FunctionsSecretBinding)[]; "grants": (FunctionsGrant)[]; "limits": FunctionsResourceLimits; "invocation_policy": FunctionsInvocationPolicy; "retry_policy": FunctionsRetryPolicy };
export type FunctionsConfiguration = { "id": string; "project_id": string; "environment": "development" | "production"; "created_at": string; "function_id": string; "revision": number; "environment_variables": { [key: string]: string }; "secrets": (FunctionsSecretBinding)[]; "grants": (FunctionsGrant)[]; "limits": FunctionsResourceLimits; "invocation_policy": FunctionsInvocationPolicy; "retry_policy": FunctionsRetryPolicy };
export type FunctionsResourceLimits = { "memory_mib": number; "cpu_millis": number; "deadline_seconds": number; "tmp_mib": number };
export type FunctionsGrant = { "service": "database" | "storage" | "realtime" | "auth" | "media" | "notification" | "payment" | "ai"; "actions": (string)[]; "resources": (string)[]; "mode": "service" | "caller"; "max_calls": number; "limits": { "max_bytes": number } };
export type FunctionsInvocationPolicy = { "mode": "authenticated" | "server" | "anonymous"; "allowed_key_ids": (string)[]; "max_per_minute": number };
export type FunctionsSecretBinding = { "name": string; "secret_id": string; "version_id": string };
export type FunctionsRetryPolicy = { mode:'none'; max_attempts:1; side_effects:'none'|'broker_idempotent' } | {mode:'idempotent';max_attempts:1|2|3;side_effects:'none'|'broker_idempotent'};
export type FunctionsDeployment = { "id": string; "project_id": string; "environment": "development" | "production"; "created_at": string; "function_id": string; "version_id": string; "configuration_id": string; "state": "preparing" | "ready" | "failed" | "canceled" | "active" | "superseded"; "generation"?: number; "cancel_requested": boolean };
export type FunctionsExecution = { "id": string; "project_id": string; "environment": "development" | "production"; "created_at": string; "function_id": string; "deployment_id": string; "state": "queued" | "leased" | "running" | "retry_wait" | "succeeded" | "failed" | "timed_out" | "canceled" | "dead_letter"; "attempt_count": number; "deadline_at": string; "cancel_requested": boolean; "error_code"?: string; "logs_incomplete"?: boolean };
export type FunctionsExecutionResult = ({ "execution_id": string; "expires_at": string; "state": "succeeded"; "output": FunctionsJSONValue }) | ({ "execution_id": string; "expires_at": string; "state": "failed" | "timed_out" | "canceled" | "dead_letter"; "error": { "code": string; "message": string } });
export type FunctionsInvocationOutcome = ({ "kind": "completed"; "execution": (FunctionsExecution) & ({ "state"?: "succeeded" | "failed" | "timed_out" | "canceled" | "dead_letter" }); "result": FunctionsExecutionResult }) | ({ "kind": "accepted"; "execution": FunctionsExecution });
export type FunctionsTrigger = { "id": string; "project_id": string; "environment": "development" | "production"; "created_at": string; "function_id": string; "revision": number; "name": string; "type": "event" | "schedule" | "signed_http"; "enabled": boolean; "event_type"?: string; "resource_filter"?: string; "input_template"?: FunctionsJSONValue; "http_secret_version_id"?: string };
export type FunctionsTriggerCreate = { "name": string; "type": "event" | "schedule" | "signed_http"; "enabled": boolean; "event_type"?: string; "resource_filter"?: string; "input_template"?: FunctionsJSONValue; "http_secret_version_id"?: string };
export type FunctionsTriggerUpdate = { "enabled"?: boolean; "resource_filter"?: string; "input_template"?: FunctionsJSONValue; "expected_revision": number; "http_secret_version_id"?: string };
export type FunctionsSchedulePut = { "cron": string; "timezone": string; "overlap": "skip" | "queue"; "misfire": "coalesce_latest"; "expected_revision": number };
export type FunctionsSchedule = { "id": string; "project_id": string; "environment": "development" | "production"; "created_at": string; "trigger_id": string; "cron": string; "timezone": string; "overlap": "skip" | "queue"; "misfire": "coalesce_latest"; "next_due_at": string; "revision": number };
export type FunctionsDelivery = { "id": string; "project_id": string; "environment": "development" | "production"; "created_at": string; "trigger_id": string; "event_id": string; "execution_id"?: string; "state": "pending" | "admitted" | "skipped" | "dead_letter"; "attempts": number; "reason"?: string };
export type FunctionsSecret = { "id": string; "project_id": string; "environment": "development" | "production"; "created_at": string; "name": string; "active_version_id"?: string; "revoked": boolean };
export type FunctionsSecretVersion = { "id": string; "project_id": string; "environment": "development" | "production"; "created_at": string; "secret_id": string; "number": number; "revoked": boolean; "purged_at": string | null };
export type FunctionsQuotas = { "max_concurrency": number; "max_queue": number; "max_storage_bytes": number; "revision": number; "running": number; "queued": number; "storage_bytes": number };
export type FunctionsUsage = { "from": string; "to": string; "execution_count": number; "cpu_ms": number; "memory_mib_ms": number; "storage_bytes": number; "broker_calls": number };
export type FunctionsMetrics = { "from": string; "to": string; "buckets": ({ "at": string; "success": number; "failed": number; "timed_out": number; "queue_p95_ms": number | null; "duration_p95_ms": number | null })[] };
export type FunctionsAudit = { "id": string; "project_id": string; "environment": "development" | "production"; "created_at": string; "actor_id": string; "actor_type": string; "action": string; "resource_id": string; "request_id": string; "outcome": string };
export type FunctionsOperation = { "id": string; "project_id": string; "environment": "development" | "production"; "created_at": string; "kind": "function_delete" | "secret_delete" | "retention_cleanup"; "resource_id": string; "state": "pending" | "draining" | "purging" | "succeeded" | "failed"; "error_code"?: string };
export type FunctionsLogPage = { "items": ({ "sequence": number; "timestamp": string; "source": string; "severity": string; "message": string })[]; "next_cursor": string | null; "complete": boolean; "truncated": boolean };
export type FunctionsRetention = FunctionsRetentionPut;
export type FunctionsRetentionPut = { "unreferenced_days": number; "successful_versions": number };
export type FunctionsQuotaPut = { "max_concurrency": number; "max_queue": number; "max_storage_bytes": number; "expected_revision": number };
export type FunctionsPageInfo = { "next_cursor": string | null; "has_more": boolean };
export type FunctionsFunctionUpdate = { "description"?: string; "enabled"?: boolean; "expected_generation": number; "runtime_id"?: FunctionsRuntimeKey };
export type FunctionsRuntimeValidate = { "runtime_id": FunctionsRuntimeKey; "manifest": FunctionsSourceManifest };

export type FunctionsRecordPage<T> = FunctionPage<T>;
export type FunctionsExecutionFilters = FunctionFilters & { deployment_id?: string; from?: string; to?: string };
export type FunctionsQuery = FunctionFilters & { after_sequence?: number; from?: string; to?: string; function_id?: string; state?: string };
const resource = (projectId: string, functionId: string, suffix = '') => `${functionsBase(projectId)}/${encodeURIComponent(functionId)}${suffix}`;
const keyHeaders = (key: string) => ({ 'Idempotency-Key': key });
async function read<T>(path: string, params: FunctionsQuery = {}, signal?: AbortSignal): Promise<T> {
  return unwrap((await api.get<ApiResponse<T>>(path, {params, signal})).data);
}
async function write<T>(method: 'post' | 'patch' | 'put', path: string, body: unknown, key: string): Promise<T> {
  return unwrap((await api[method]<ApiResponse<T>>(path, body, {headers:keyHeaders(key)})).data);
}
const segment = (id: string) => encodeURIComponent(id);
export const functionsWorkspaceService = {
  runtime: (p:string,id:string,signal?:AbortSignal) => read<FunctionRuntime>(`${functionsBase(p)}/runtimes/${segment(id)}`,{},signal),
  validateRuntime: (p:string,body:FunctionsRuntimeValidate,key:string) => write<FunctionsValidation>('post',`${functionsBase(p)}/runtimes/validate`,body,key),
  source: (p:string,f:string,id:string,signal?:AbortSignal) => read<FunctionsSource>(resource(p,f,`/sources/${segment(id)}`),{},signal),
  sources: (p:string,f:string,q:FunctionsQuery={},signal?:AbortSignal) => read<FunctionPage<FunctionsSource>>(resource(p,f,'/sources'),q,signal),
  async uploadSource(p:string,f:string,archive:File,manifest:FunctionsSourceManifest,sha256:string,key:string):Promise<FunctionsSource> {
    const body = new FormData(); body.append('archive',archive); body.append('manifest',JSON.stringify(manifest)); body.append('sha256',sha256);
    return unwrap((await api.post<ApiResponse<FunctionsSource>>(resource(p,f,'/sources'),body,{headers:{...keyHeaders(key),'Content-Type':undefined}})).data);
  },
  validateSource: (p:string,f:string,id:string,key:string) => write<FunctionsValidation>('post',resource(p,f,`/sources/${segment(id)}/validate`),undefined,key),
  async downloadSource(p:string,f:string,id:string,signal?:AbortSignal):Promise<Blob> {return (await api.get<Blob>(resource(p,f,`/sources/${segment(id)}/content`),{responseType:'blob',signal})).data;},
  builds: (p:string,f:string,q:FunctionsQuery={},signal?:AbortSignal) => read<FunctionPage<FunctionsBuild>>(resource(p,f,'/builds'),q,signal),
  createBuild: (p:string,f:string,sourceId:string,key:string) => write<FunctionsBuild>('post',resource(p,f,'/builds'),{source_id:sourceId},key),
  build: (p:string,f:string,id:string,signal?:AbortSignal) => read<FunctionsBuild>(resource(p,f,`/builds/${segment(id)}`),{},signal),
  buildLogs: (p:string,f:string,id:string,q:FunctionsQuery={},signal?:AbortSignal) => read<FunctionsLogPage>(resource(p,f,`/builds/${segment(id)}/logs`),q,signal),
  cancelBuild: (p:string,f:string,id:string,reason:string,key:string) => write<FunctionsBuild>('post',resource(p,f,`/builds/${segment(id)}/cancel`),{reason},key),
  retryBuild: (p:string,f:string,id:string,key:string) => write<FunctionsBuild>('post',resource(p,f,`/builds/${segment(id)}/retry`),{acknowledge_duplicate_risk:true},key),
  versions: (p:string,f:string,q:FunctionsQuery={},signal?:AbortSignal) => read<FunctionPage<FunctionsVersion>>(resource(p,f,'/versions'),q,signal),
  version: (p:string,f:string,id:string,signal?:AbortSignal) => read<FunctionsVersion>(resource(p,f,`/versions/${segment(id)}`),{},signal),
  configuration: (p:string,f:string,id:string,signal?:AbortSignal) => read<FunctionsConfiguration>(resource(p,f,`/configurations/${segment(id)}`),{},signal),
  configurations: (p:string,f:string,q:FunctionsQuery={},signal?:AbortSignal) => read<FunctionPage<FunctionsConfiguration>>(resource(p,f,'/configurations'),q,signal),
  createConfiguration: (p:string,f:string,body:FunctionsConfigurationCreate,key:string) => write<FunctionsConfiguration>('post',resource(p,f,'/configurations'),body,key),
  deployments: (p:string,f:string,q:FunctionsQuery={},signal?:AbortSignal) => read<FunctionPage<FunctionsDeployment>>(resource(p,f,'/deployments'),q,signal),
  deployment: (p:string,f:string,id:string,signal?:AbortSignal) => read<FunctionsDeployment>(resource(p,f,`/deployments/${segment(id)}`),{},signal),
  prepareDeployment: (p:string,f:string,versionId:string,configurationId:string,key:string) => write<FunctionsDeployment>('post',resource(p,f,'/deployments'),{version_id:versionId,configuration_id:configurationId},key),
  activateDeployment: (p:string,f:string,id:string,generation:number,key:string) => write<FunctionsDeployment>('post',resource(p,f,`/deployments/${segment(id)}/activate`),{expected_generation:generation},key),
  rollback: (p:string,f:string,id:string,generation:number,key:string) => write<FunctionsDeployment>('post',resource(p,f,'/deployments/rollback'),{target_deployment_id:id,expected_generation:generation},key),
  cancelDeployment: (p:string,f:string,id:string,reason:string,key:string) => write<FunctionsDeployment>('post',resource(p,f,`/deployments/${segment(id)}/cancel`),{reason},key),
  deploymentLogs: (p:string,f:string,id:string,q:FunctionsQuery={},signal?:AbortSignal) => read<FunctionsLogPage>(resource(p,f,`/deployments/${segment(id)}/logs`),q,signal),
  invoke: (p:string,f:string,input:FunctionsJSONValue,mode:'sync'|'async',key:string) => write<FunctionsInvocationOutcome>('post',resource(p,f,'/invoke'),{input,mode},key),
  executions: (p:string,f:string,q:FunctionsExecutionFilters={},signal?:AbortSignal) => read<FunctionPage<FunctionsExecution>>(resource(p,f,'/executions'),q,signal),
  execution: (p:string,f:string,id:string,signal?:AbortSignal) => read<FunctionsExecution>(resource(p,f,`/executions/${segment(id)}`),{},signal),
  result: (p:string,f:string,id:string,signal?:AbortSignal) => read<FunctionsExecutionResult>(resource(p,f,`/executions/${segment(id)}/result`),{},signal),
  executionLogs: (p:string,f:string,id:string,q:FunctionsQuery={},signal?:AbortSignal) => read<FunctionsLogPage>(resource(p,f,`/executions/${segment(id)}/logs`),q,signal),
  cancelExecution: (p:string,f:string,id:string,reason:string,key:string) => write<FunctionsExecution>('post',resource(p,f,`/executions/${segment(id)}/cancel`),{reason},key),
  retryExecution: (p:string,f:string,id:string,key:string) => write<FunctionsExecution>('post',resource(p,f,`/executions/${segment(id)}/retry`),{acknowledge_duplicate_risk:true},key),
  trigger: (p:string,f:string,id:string,signal?:AbortSignal) => read<FunctionsTrigger>(resource(p,f,`/triggers/${segment(id)}`),{},signal),
  triggers: (p:string,f:string,q:FunctionsQuery={},signal?:AbortSignal) => read<FunctionPage<FunctionsTrigger>>(resource(p,f,'/triggers'),q,signal),
  createTrigger: (p:string,f:string,body:FunctionsTriggerCreate,key:string) => write<FunctionsTrigger>('post',resource(p,f,'/triggers'),body,key),
  updateTrigger: (p:string,f:string,id:string,body:FunctionsTriggerUpdate,key:string) => write<FunctionsTrigger>('patch',resource(p,f,`/triggers/${segment(id)}`),body,key),
  async deleteTrigger(p:string,f:string,id:string,key:string) {return unwrap((await api.delete<ApiResponse<{accepted:boolean}>>(resource(p,f,`/triggers/${segment(id)}`),{headers:keyHeaders(key)})).data);},
  schedule: (p:string,f:string,id:string,signal?:AbortSignal) => read<FunctionsSchedule>(resource(p,f,`/triggers/${segment(id)}/schedule`),{},signal),
  setSchedule: (p:string,f:string,id:string,body:FunctionsSchedulePut,key:string) => write<FunctionsSchedule>('put',resource(p,f,`/triggers/${segment(id)}/schedule`),body,key),
  async deleteSchedule(p:string,f:string,id:string,key:string) {return unwrap((await api.delete<ApiResponse<{accepted:boolean}>>(resource(p,f,`/triggers/${segment(id)}/schedule`),{headers:keyHeaders(key)})).data);},
  deliveries: (p:string,f:string,id:string,q:FunctionsQuery={},signal?:AbortSignal) => read<FunctionPage<FunctionsDelivery>>(resource(p,f,`/triggers/${segment(id)}/deliveries`),q,signal),
  secret: (p:string,id:string,signal?:AbortSignal) => read<FunctionsSecret>(`${functionsBase(p)}/secrets/${segment(id)}`,{},signal),
  secrets: (p:string,q:FunctionsQuery={},signal?:AbortSignal) => read<FunctionPage<FunctionsSecret>>(`${functionsBase(p)}/secrets`,q,signal),
  createSecret: (p:string,name:string,value:string,key:string) => write<FunctionsSecret>('post',`${functionsBase(p)}/secrets`,{name,value},key),
  async deleteSecret(p:string,id:string,key:string):Promise<FunctionsOperation> {return unwrap((await api.delete<ApiResponse<FunctionsOperation>>(`${functionsBase(p)}/secrets/${segment(id)}`,{headers:keyHeaders(key)})).data);},
  secretVersions: (p:string,id:string,q:FunctionsQuery={},signal?:AbortSignal) => read<FunctionPage<FunctionsSecretVersion>>(`${functionsBase(p)}/secrets/${segment(id)}/versions`,q,signal),
  rotateSecret: (p:string,id:string,value:string,key:string) => write<FunctionsSecretVersion>('post',`${functionsBase(p)}/secrets/${segment(id)}/versions`,{value},key),
  revokeSecret: (p:string,id:string,versionId:string,reason:string,key:string) => write<{accepted:boolean}>('post',`${functionsBase(p)}/secrets/${segment(id)}/revoke`,{version_id:versionId,reason},key),
  quotas: (p:string,signal?:AbortSignal) => read<FunctionsQuotas>(`${functionsBase(p)}/quotas`,{},signal),
  setQuotas: (p:string,body:FunctionsQuotaPut,key:string) => write<FunctionsQuotas>('put',`${functionsBase(p)}/quotas`,body,key),
  retention: (p:string,f:string,signal?:AbortSignal) => read<FunctionsRetention>(resource(p,f,'/retention'),{},signal),
  setRetention: (p:string,f:string,body:FunctionsRetentionPut,key:string) => write<FunctionsRetention>('put',resource(p,f,'/retention'),body,key),
  usage: (p:string,q:FunctionsQuery={},signal?:AbortSignal) => read<FunctionsUsage>(`${functionsBase(p)}/usage`,q,signal),
  metrics: (p:string,q:FunctionsQuery={},signal?:AbortSignal) => read<FunctionsMetrics>(`${functionsBase(p)}/metrics`,q,signal),
  audit: (p:string,q:FunctionsQuery={},signal?:AbortSignal) => read<FunctionPage<FunctionsAudit>>(`${functionsBase(p)}/audit`,q,signal),
  update: (p:string,f:string,body:FunctionsFunctionUpdate,key:string) => write<FunctionDefinition>('patch',resource(p,f),body,key),
  async deleteFunction(p:string,f:string,generation:number,key:string):Promise<FunctionsOperation> {return unwrap((await api.delete<ApiResponse<FunctionsOperation>>(resource(p,f),{params:{expected_generation:generation},headers:keyHeaders(key)})).data);},
  operation: (p:string,id:string,signal?:AbortSignal) => read<FunctionsOperation>(`${functionsBase(p)}/operations/${segment(id)}`,{},signal),
};
