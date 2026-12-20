import { storageEnabled } from '../storageAvailability';
import api from './api';
import type { ApiResponse } from '../types/admin.types';

// ── Types ─────────────────────────────────────────────────────────────────────

export type StorageProvider = 'cloudinary' | 's3' | 'local';
export type BucketVisibility = 'public' | 'private';
export type UploadStatus = 'pending' | 'in_progress' | 'complete' | 'failed' | 'expired';

export interface StorageBucket {
  id: string;
  project_id: string;
  name: string;
  description?: string;
  visibility: BucketVisibility;
  max_file_size: number;
  allowed_types: string[];
  // null when the bucket is Unlimited — always check is_unlimited rather
  // than inferring it from quota_bytes being null/zero.
  quota_bytes: number | null;
  is_unlimited: boolean;
  used_bytes: number;
  used_percent: number; // meaningless when is_unlimited
  file_count: number;
  retention_days?: number;
  provider: StorageProvider;
  is_active: boolean;
  created_at: string;
  updated_at: string;
}

export interface StorageFile {
  id: string;
  project_id: string;
  bucket_id: string;
  name: string;
  path: string;
  mime_type: string;
  size_bytes: number;
  size_human: string;
  checksum: string;
  provider: StorageProvider;
  provider_id: string;
  provider_url: string;
  cdn_url?: string;
  thumbnail_url?: string;
  width?: number;
  height?: number;
  duration_secs?: number;
  format?: string;
  tags: string[];
  metadata: Record<string, unknown>;
  uploaded_by?: string;
  sdk_user_id?: string;
  is_public: boolean;
  created_at: string;
  updated_at: string;
}

export interface StorageUpload {
  id: string;
  project_id: string;
  bucket_id: string;
  file_name: string;
  mime_type: string;
  total_size: number;
  chunk_size: number;
  total_chunks: number;
  uploaded_chunks: number;
  received_bytes: number;
  progress: number;
  status: UploadStatus;
  file_id?: string;
  expires_at: string;
  created_at: string;
  updated_at: string;
}

export interface ProviderConfig {
  id: string;
  project_id: string;
  provider: StorageProvider;
  is_enabled: boolean;
  is_default: boolean;
  config: Record<string, unknown>;
  created_at: string;
  updated_at: string;
}

export interface AccessToken {
  id: string;
  file_id: string;
  token: string;
  signed_url: string;
  max_downloads?: number;
  download_count: number;
  ip_whitelist: string[];
  expires_at: string;
  is_revoked: boolean;
  last_used_at?: string;
  created_at: string;
}

export interface DailyUsage {
  date: string;
  uploads_count: number;
  deletes_count: number;
  bytes_uploaded: number;
  bytes_deleted: number;
  bandwidth_bytes: number;
  transformations: number;
}

export interface UsageSummary {
  total_files: number;
  total_bytes: number;
  total_bytes_human: string;
  total_buckets: number;
  total_bandwidth: number;
  uploads_today: number;
  bytes_uploaded_today: number;
  // Meaningless when has_unlimited_bucket is true — at least one bucket in
  // the project has no cap, so there's no real total capacity to divide by.
  quota_used_percent: number;
  has_unlimited_bucket: boolean;
  daily: DailyUsage[];
}

export interface ActivityLog {
  id: string;
  project_id: string;
  bucket_id?: string;
  file_id?: string;
  actor_type: 'admin' | 'sdk_user' | 'system';
  actor_id?: string;
  action: string;
  resource_type: string;
  resource_id?: string;
  ip_address?: string;
  status: 'success' | 'failure';
  error_message?: string;
  created_at: string;
}

export interface StorageWebhook {
  id: string;
  project_id: string;
  name: string;
  url: string;
  events: string[];
  is_active: boolean;
  failure_count: number;
  last_fired_at?: string;
  last_status?: string;
  created_at: string;
  updated_at: string;
}

export interface ProviderStatus {
  provider: StorageProvider;
  is_enabled: boolean;
  is_default: boolean;
  is_healthy: boolean;
}

export interface StorageOverview {
  total_files: number;
  total_bytes: number;
  total_bytes_human: string;
  total_buckets: number;
  active_buckets: number;
  total_bandwidth: number;
  recent_files: StorageFile[];
  top_buckets: StorageBucket[];
  provider_status: ProviderStatus[];
}

// ── Request types ─────────────────────────────────────────────────────────────

export interface CreateBucketRequest {
  name: string;
  description?: string;
  visibility: BucketVisibility;
  max_file_size: number;
  allowed_types: string[];
  // Omit or send null for Unlimited (the default). Send a positive byte
  // count to cap the bucket.
  quota_bytes: number | null;
  retention_days?: number;
  provider: StorageProvider;
}

export interface UpdateBucketRequest {
  description?: string;
  visibility?: BucketVisibility;
  max_file_size?: number;
  allowed_types?: string[];
  // Omit to leave unchanged. null (or 0/negative) makes the bucket Unlimited.
  quota_bytes?: number | null;
  retention_days?: number;
  is_active?: boolean;
}

export interface UpdateFileRequest {
  name?: string;
  path?: string;
  tags?: string[];
  metadata?: Record<string, unknown>;
  is_public?: boolean;
}

export interface UpsertProviderConfigRequest {
  provider: StorageProvider;
  is_enabled: boolean;
  is_default: boolean;
  config: Record<string, unknown>;
}

export interface CreateAccessTokenRequest {
  file_id: string;
  max_downloads?: number;
  ip_whitelist?: string[];
  expires_in: number; // seconds
}

export interface CreateWebhookRequest {
  name: string;
  url: string;
  events: string[];
}

export interface UpdateWebhookRequest {
  name?: string;
  url?: string;
  events?: string[];
  is_active?: boolean;
}

// ── Paginated response ────────────────────────────────────────────────────────

export interface PaginatedFiles {
  files: StorageFile[];
  total: number;
  limit: number;
  offset: number;
}

export interface PaginatedUploads {
  uploads: StorageUpload[];
  total: number;
}

export interface PaginatedLogs {
  logs: ActivityLog[];
  total: number;
}

// ── Service functions ─────────────────────────────────────────────────────────

const base = (projectId: string) => {
  if (!storageEnabled) throw new Error('Storage is unavailable in this deployment.');
  return `/projects/${projectId}/storage`;
};

// Overview
export const getStorageOverview = (projectId: string) =>
  api.get<ApiResponse<StorageOverview>>(`${base(projectId)}/overview`);

// Buckets
export const listBuckets = (projectId: string) =>
  api.get<ApiResponse<StorageBucket[]>>(`${base(projectId)}/buckets`);

export const createBucket = (projectId: string, data: CreateBucketRequest) =>
  api.post<ApiResponse<StorageBucket>>(`${base(projectId)}/buckets`, data);

export const getBucket = (projectId: string, bucketId: string) =>
  api.get<ApiResponse<StorageBucket>>(`${base(projectId)}/buckets/${bucketId}`);

export const updateBucket = (projectId: string, bucketId: string, data: UpdateBucketRequest) =>
  api.patch<ApiResponse<StorageBucket>>(`${base(projectId)}/buckets/${bucketId}`, data);

export const deleteBucket = (projectId: string, bucketId: string) =>
  api.delete<ApiResponse<{ deleted: boolean }>>(`${base(projectId)}/buckets/${bucketId}`);

// Files
export const listFiles = (projectId: string, bucketId: string, params?: { limit?: number; offset?: number }) =>
  api.get<ApiResponse<PaginatedFiles>>(`${base(projectId)}/buckets/${bucketId}/files`, { params });

export const uploadFile = (projectId: string, formData: FormData) =>
  api.post<ApiResponse<StorageFile>>(`${base(projectId)}/files/upload`, formData, {
    headers: { 'Content-Type': 'multipart/form-data' },
  });

export const getFile = (projectId: string, fileId: string) =>
  api.get<ApiResponse<StorageFile>>(`${base(projectId)}/files/${fileId}`);

export const updateFile = (projectId: string, fileId: string, data: UpdateFileRequest) =>
  api.patch<ApiResponse<StorageFile>>(`${base(projectId)}/files/${fileId}`, data);

export const deleteFile = (projectId: string, fileId: string) =>
  api.delete<ApiResponse<{ deleted: boolean }>>(`${base(projectId)}/files/${fileId}`);

// Access tokens
export const listAccessTokens = (projectId: string, fileId: string) =>
  api.get<ApiResponse<AccessToken[]>>(`${base(projectId)}/files/${fileId}/tokens`);

export const createAccessToken = (projectId: string, data: CreateAccessTokenRequest) =>
  api.post<ApiResponse<AccessToken>>(`${base(projectId)}/files/${data.file_id}/tokens`, data);

export const revokeAccessToken = (projectId: string, fileId: string, tokenId: string) =>
  api.delete<ApiResponse<{ revoked: boolean }>>(`${base(projectId)}/files/${fileId}/tokens/${tokenId}`);

// Uploads
export const initiateUpload = (projectId: string, data: Record<string, unknown>) =>
  api.post<ApiResponse<StorageUpload>>(`${base(projectId)}/uploads/initiate`, data);

export const listUploads = (projectId: string, params?: { status?: string; limit?: number; offset?: number }) =>
  api.get<ApiResponse<PaginatedUploads>>(`${base(projectId)}/uploads`, { params });

export const getUpload = (projectId: string, uploadId: string) =>
  api.get<ApiResponse<StorageUpload>>(`${base(projectId)}/uploads/${uploadId}`);

// Provider configs
export const listProviderConfigs = (projectId: string) =>
  api.get<ApiResponse<ProviderConfig[]>>(`${base(projectId)}/providers`);

export const upsertProviderConfig = (projectId: string, data: UpsertProviderConfigRequest) =>
  api.put<ApiResponse<ProviderConfig>>(`${base(projectId)}/providers`, data);

// Usage
export const getStorageUsage = (projectId: string, days = 30) =>
  api.get<ApiResponse<UsageSummary>>(`${base(projectId)}/usage`, { params: { days } });

// Activity logs
export const listActivityLogs = (projectId: string, params?: { limit?: number; offset?: number; action?: string }) =>
  api.get<ApiResponse<PaginatedLogs>>(`${base(projectId)}/logs`, { params });

// Webhooks
export const listWebhooks = (projectId: string) =>
  api.get<ApiResponse<StorageWebhook[]>>(`${base(projectId)}/webhooks`);

export const createWebhook = (projectId: string, data: CreateWebhookRequest) =>
  api.post<ApiResponse<StorageWebhook>>(`${base(projectId)}/webhooks`, data);

export const getWebhook = (projectId: string, webhookId: string) =>
  api.get<ApiResponse<StorageWebhook>>(`${base(projectId)}/webhooks/${webhookId}`);

export const updateWebhook = (projectId: string, webhookId: string, data: UpdateWebhookRequest) =>
  api.patch<ApiResponse<StorageWebhook>>(`${base(projectId)}/webhooks/${webhookId}`, data);

export const deleteWebhook = (projectId: string, webhookId: string) =>
  api.delete<ApiResponse<{ deleted: boolean }>>(`${base(projectId)}/webhooks/${webhookId}`);
