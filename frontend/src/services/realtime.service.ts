import api from './api';
import type { ApiResponse } from '../types/admin.types';

// ── Types ─────────────────────────────────────────────────────────────────────

export interface RealtimeSettings {
  id: string;
  project_id: string;
  enabled: boolean;
  max_connections: number;
  max_channels: number;
  max_subscribers_per_channel: number;
  heartbeat_interval_sec: number;
  connection_timeout_sec: number;
  presence_enabled: boolean;
  broadcast_enabled: boolean;
  offline_queue_enabled: boolean;
  offline_queue_ttl_sec: number;
  max_message_size_kb: number;
  rate_limit_per_sec: number;
  reconnect_enabled: boolean;
  reconnect_max_attempts: number;
  reconnect_interval_sec: number;
  audit_enabled: boolean;
  created_at: string;
  updated_at: string;
}

export interface RealtimeOverview {
  active_connections: number;
  active_channels: number;
  active_subscribers: number;
  today_messages: number;
  today_broadcasts: number;
  today_connections: number;
  today_bandwidth_bytes: number;
  realtime_enabled: boolean;
  updated_at: string;
}

export interface RealtimeConnection {
  id: string;
  user_id?: string;
  ip_address: string;
  user_agent: string;
  channels: string[];
  connected_at: string;
  duration_sec: number;
}

export interface RealtimeChannel {
  name: string;
  type: 'database' | 'presence' | 'broadcast' | 'custom';
  subscribers: number;
  publishers: number;
  messages_sent: number;
  messages_received: number;
  last_activity: string;  // ISO timestamp
  created_at: string;     // ISO timestamp
  status: 'active' | 'idle';
  project_id: string;
}

export interface RealtimePresence {
  channel: string;
  user_id: string;
  status: string;
  metadata?: Record<string, unknown>;
  updated_at: string;
}

export interface RealtimeUsageDay {
  id: string;
  project_id: string;
  date: string;
  total_connections: number;
  peak_connections: number;
  total_messages: number;
  total_broadcasts: number;
  total_subscriptions: number;
  total_bandwidth_bytes: number;
  total_reconnects: number;
  total_errors: number;
  updated_at: string;
}

export interface RealtimeAuditEntry {
  id: string;
  project_id: string;
  event_type: string;
  actor_id?: string;
  actor_type: string;
  channel?: string;
  ip_address?: string;
  user_agent?: string;
  result: string;
  message?: string;
  metadata: Record<string, unknown>;
  created_at: string;
}

export interface UpdateSettingsPayload {
  enabled?: boolean;
  max_connections?: number;
  max_channels?: number;
  max_subscribers_per_channel?: number;
  heartbeat_interval_sec?: number;
  connection_timeout_sec?: number;
  presence_enabled?: boolean;
  broadcast_enabled?: boolean;
  offline_queue_enabled?: boolean;
  offline_queue_ttl_sec?: number;
  max_message_size_kb?: number;
  rate_limit_per_sec?: number;
  reconnect_enabled?: boolean;
  reconnect_max_attempts?: number;
  reconnect_interval_sec?: number;
  audit_enabled?: boolean;
}

export interface CreateChannelRequest {
  name: string;
  description?: string;
  visibility: 'public' | 'private';
  persistence: 'temporary' | 'persistent';
}

// ── Service ───────────────────────────────────────────────────────────────────

const base = (projectId: string) => `/projects/${projectId}/realtime`;

export const realtimeService = {
  // ── Overview ──────────────────────────────────────────────────────────────

  async getOverview(projectId: string): Promise<RealtimeOverview> {
    const { data } = await api.get<ApiResponse<RealtimeOverview>>(
      `${base(projectId)}/overview`
    );
    if (!data.success || !data.data) throw new Error(data.error?.message ?? 'Failed to load overview');
    return data.data;
  },

  // ── Connections ───────────────────────────────────────────────────────────

  async listConnections(projectId: string): Promise<{ connections: RealtimeConnection[]; total: number }> {
    const { data } = await api.get<ApiResponse<{ connections: RealtimeConnection[]; total: number }>>(
      `${base(projectId)}/connections`
    );
    if (!data.success || !data.data) throw new Error(data.error?.message ?? 'Failed to load connections');
    return data.data;
  },

  async disconnectClient(projectId: string, connId: string): Promise<void> {
    const { data } = await api.delete<ApiResponse<null>>(
      `${base(projectId)}/connections/${connId}`
    );
    if (!data.success) throw new Error(data.error?.message ?? 'Failed to disconnect client');
  },

  // ── Channels ──────────────────────────────────────────────────────────────

  async listChannels(projectId: string): Promise<{ channels: RealtimeChannel[]; total: number }> {
    const { data } = await api.get<ApiResponse<{ channels: RealtimeChannel[]; total: number }>>(
      `${base(projectId)}/channels`
    );
    if (!data.success || !data.data) throw new Error(data.error?.message ?? 'Failed to load channels');
    return data.data;
  },

  async createChannel(projectId: string, payload: CreateChannelRequest): Promise<RealtimeChannel> {
    const { data } = await api.post<ApiResponse<RealtimeChannel>>(
      `${base(projectId)}/channels`,
      payload
    );
    if (!data.success || !data.data) throw new Error(data.error?.message ?? 'Failed to create channel');
    return data.data;
  },

  // ── Presence ──────────────────────────────────────────────────────────────

  async getPresence(projectId: string, channel = 'presence/default'): Promise<{ channel: string; presence: RealtimePresence[]; total: number }> {
    const { data } = await api.get<ApiResponse<{ channel: string; presence: RealtimePresence[]; total: number }>>(
      `${base(projectId)}/presence`,
      { params: { channel } }
    );
    if (!data.success || !data.data) throw new Error(data.error?.message ?? 'Failed to load presence');
    return data.data;
  },

  // ── Broadcast ─────────────────────────────────────────────────────────────

  async broadcast(projectId: string, channel: string, event: string, broadcastData?: unknown): Promise<void> {
    const { data } = await api.post<ApiResponse<null>>(
      `${base(projectId)}/broadcast`,
      { channel, event, data: broadcastData }
    );
    if (!data.success) throw new Error(data.error?.message ?? 'Failed to broadcast');
  },

  // ── Usage ─────────────────────────────────────────────────────────────────

  async getUsage(projectId: string, days = 30): Promise<{ usage: RealtimeUsageDay[]; days: number }> {
    const { data } = await api.get<ApiResponse<{ usage: RealtimeUsageDay[]; days: number }>>(
      `${base(projectId)}/usage`,
      { params: { days } }
    );
    if (!data.success || !data.data) throw new Error(data.error?.message ?? 'Failed to load usage');
    return data.data;
  },

  // ── Audit ─────────────────────────────────────────────────────────────────

  async getAudit(projectId: string, limit = 50, offset = 0): Promise<{ entries: RealtimeAuditEntry[]; total: number; has_more: boolean }> {
    const { data } = await api.get<ApiResponse<{ entries: RealtimeAuditEntry[]; total: number; has_more: boolean }>>(
      `${base(projectId)}/audit`,
      { params: { limit, offset } }
    );
    if (!data.success || !data.data) throw new Error(data.error?.message ?? 'Failed to load audit logs');
    return data.data;
  },

  // ── Settings ──────────────────────────────────────────────────────────────

  async getSettings(projectId: string): Promise<RealtimeSettings> {
    const { data } = await api.get<ApiResponse<RealtimeSettings>>(
      `${base(projectId)}/settings`
    );
    if (!data.success || !data.data) throw new Error(data.error?.message ?? 'Failed to load settings');
    return data.data;
  },

  async updateSettings(projectId: string, payload: UpdateSettingsPayload): Promise<RealtimeSettings> {
    const { data } = await api.put<ApiResponse<RealtimeSettings>>(
      `${base(projectId)}/settings`,
      payload
    );
    if (!data.success || !data.data) throw new Error(data.error?.message ?? 'Failed to update settings');
    return data.data;
  },
};
