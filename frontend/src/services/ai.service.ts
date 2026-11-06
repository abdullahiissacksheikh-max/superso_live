import api from './api';
import type { ApiResponse } from './api';

const base = (projectId: string) => `/projects/${projectId}/ai`;

// ── Provider types ────────────────────────────────────────────────────────────

export type AIProviderName =
  | 'openai' | 'anthropic' | 'gemini' | 'xai'
  | 'deepseek' | 'openrouter' | 'ollama' | 'custom';

export type HealthStatus = 'healthy' | 'unhealthy' | 'unknown';

export interface AIProvider {
  id: string;
  project_id: string;
  provider_name: AIProviderName;
  enabled: boolean;
  base_url: string;
  org_id: string;
  project_field: string;
  default_model: string;
  temperature: number;
  max_tokens: number;
  timeout_seconds: number;
  retry_count: number;
  streaming_enabled: boolean;
  health_status: HealthStatus;
  last_success: string | null;
  last_failure: string | null;
  last_latency_ms: number;
  provider_version: string;
  has_api_key: boolean;
  created_at: string;
  updated_at: string;
}

export interface SaveProviderRequest {
  provider_name: AIProviderName;
  enabled: boolean;
  api_key?: string;
  base_url?: string;
  org_id?: string;
  project_field?: string;
  default_model: string;
  temperature: number;
  max_tokens: number;
  timeout_seconds: number;
  retry_count: number;
  streaming_enabled: boolean;
}

export interface UpdateProviderStatusRequest {
  enabled: boolean;
}

export interface ProviderHealthResult {
  healthy: boolean;
  latency_ms: number;
  provider_version: string;
  message: string;
}

// ── Usage Limits types ────────────────────────────────────────────────────────

export interface AIUsageLimits {
  id: string;
  project_id: string;
  daily_token_limit: number;
  weekly_token_limit: number;
  monthly_token_limit: number;
  request_limit: number;
  streaming_limit: number;
  image_limit: number;
  audio_limit: number;
  embedding_limit: number;
  created_at: string;
  updated_at: string;
}

export interface SaveLimitsRequest {
  daily_token_limit: number;
  weekly_token_limit: number;
  monthly_token_limit: number;
  request_limit: number;
  streaming_limit: number;
  image_limit: number;
  audio_limit: number;
  embedding_limit: number;
}

// ── Analytics types ───────────────────────────────────────────────────────────

export interface ProviderStats {
  provider: string;
  requests: number;
  total_tokens: number;
  cost_usd: number;
  avg_latency_ms: number;
}

export interface ModelStats {
  model: string;
  provider: string;
  requests: number;
  total_tokens: number;
  cost_usd: number;
}

export interface AIAnalytics {
  total_requests: number;
  success_requests: number;
  failed_requests: number;
  total_tokens_in: number;
  total_tokens_out: number;
  total_tokens: number;
  total_cost_usd: number;
  avg_latency_ms: number;
  success_rate: number;
  by_provider: ProviderStats[];
  by_model: ModelStats[];
}

// ── Usage Summary types ───────────────────────────────────────────────────────

export interface PeriodUsage {
  tokens: number;
  token_limit: number;
  requests: number;
  request_limit: number;
}

export interface AIUsageSummary {
  daily: PeriodUsage;
  weekly: PeriodUsage;
  monthly: PeriodUsage;
}

// ── Usage Log types ───────────────────────────────────────────────────────────

export interface AIUsageLog {
  id: string;
  project_id: string;
  provider: string;
  model: string;
  tokens_in: number;
  tokens_out: number;
  total_tokens: number;
  cost_usd: number;
  latency_ms: number;
  success: boolean;
  error_message: string;
  user_id: string;
  ip_address: string;
  app_version: string;
  created_at: string;
}

export interface LogListResponse {
  logs: AIUsageLog[];
  total: number;
  limit: number;
  offset: number;
}

export interface LogFilter {
  provider?: string;
  model?: string;
  success?: boolean;
  limit?: number;
  offset?: number;
}

// ── Provider catalog (for UI) ─────────────────────────────────────────────────

export const PROVIDER_LABELS: Record<AIProviderName, string> = {
  openai:      'OpenAI',
  anthropic:   'Anthropic Claude',
  gemini:      'Google Gemini',
  xai:         'xAI Grok',
  deepseek:    'DeepSeek',
  openrouter:  'OpenRouter',
  ollama:      'Ollama (Local)',
  custom:      'Custom Endpoint',
};

export const PROVIDER_COLORS: Record<AIProviderName, string> = {
  openai:      '#10a37f',
  anthropic:   '#d97757',
  gemini:      '#4285f4',
  xai:         '#1d1d1f',
  deepseek:    '#5d6aff',
  openrouter:  '#6467f2',
  ollama:      '#3e4356',
  custom:      '#6b7280',
};

export const DEFAULT_MODELS: Record<AIProviderName, string[]> = {
  openai:     ['gpt-4o', 'gpt-4o-mini', 'gpt-4-turbo', 'gpt-4', 'gpt-3.5-turbo', 'o1', 'o1-mini', 'o3-mini'],
  anthropic:  ['claude-sonnet-4-6', 'claude-opus-4-8', 'claude-haiku-4-5-20251001', 'claude-3-5-sonnet-20241022'],
  gemini:     ['gemini-2.0-flash', 'gemini-1.5-pro', 'gemini-1.5-flash', 'gemini-1.0-pro'],
  xai:        ['grok-2', 'grok-2-mini', 'grok-beta'],
  deepseek:   ['deepseek-chat', 'deepseek-reasoner'],
  openrouter: ['openrouter/auto', 'meta-llama/llama-3.3-70b-instruct', 'mistralai/mixtral-8x7b-instruct'],
  ollama:     ['llama3.3', 'mistral', 'qwen2.5', 'phi3', 'codellama'],
  custom:     [],
};

// ── API functions — Providers ─────────────────────────────────────────────────

export const saveProvider = (projectId: string, data: SaveProviderRequest) =>
  api.post<ApiResponse<AIProvider>>(`${base(projectId)}/providers`, data);

export const listProviders = (projectId: string) =>
  api.get<ApiResponse<AIProvider[]>>(`${base(projectId)}/providers`);

export const getProvider = (projectId: string, providerName: string) =>
  api.get<ApiResponse<AIProvider>>(`${base(projectId)}/providers/${providerName}`);

export const updateProviderStatus = (projectId: string, providerName: string, enabled: boolean) =>
  api.patch<ApiResponse<null>>(`${base(projectId)}/providers/${providerName}/status`, { enabled });

export const deleteProvider = (projectId: string, providerName: string) =>
  api.delete<ApiResponse<null>>(`${base(projectId)}/providers/${providerName}`);

export const testProvider = (projectId: string, providerName: string) =>
  api.post<ApiResponse<ProviderHealthResult>>(`${base(projectId)}/providers/${providerName}/test`, {});

export const getProviderModels = (projectId: string, providerName: string) =>
  api.get<ApiResponse<string[]>>(`${base(projectId)}/providers/${providerName}/models`);

// ── API functions — Usage Limits ──────────────────────────────────────────────

export const saveLimits = (projectId: string, data: SaveLimitsRequest) =>
  api.post<ApiResponse<AIUsageLimits>>(`${base(projectId)}/limits`, data);

export const getLimits = (projectId: string) =>
  api.get<ApiResponse<AIUsageLimits>>(`${base(projectId)}/limits`);

// ── API functions — Analytics & Logs ─────────────────────────────────────────

export const getAnalytics = (projectId: string, period: '24h' | '7d' | '30d' | '90d' = '30d') =>
  api.get<ApiResponse<AIAnalytics>>(`${base(projectId)}/analytics`, { params: { period } });

export const getUsageSummary = (projectId: string) =>
  api.get<ApiResponse<AIUsageSummary>>(`${base(projectId)}/usage`);

export const listLogs = (projectId: string, filter?: LogFilter) =>
  api.get<ApiResponse<LogListResponse>>(`${base(projectId)}/logs`, { params: filter });
