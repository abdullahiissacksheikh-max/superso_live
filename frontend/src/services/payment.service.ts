import api from './api';
import type { ApiResponse } from './api';

const base = (projectId: string) => `/projects/${projectId}/payment`;

// ── Types ─────────────────────────────────────────────────────────────────────

export type GatewayStatus = 'active' | 'inactive';
export type GatewayEnvironment = 'sandbox' | 'production';
export type GatewayHealthStatus = 'healthy' | 'unhealthy' | 'unknown';
export type TransactionStatus =
  | 'pending' | 'approved' | 'declined' | 'failed'
  | 'cancelled' | 'expired' | 'timeout' | 'unknown';
export type TransactionOperation =
  | 'purchase' | 'reversal' | 'refund' | 'preauthorize'
  | 'commit' | 'cancel' | 'hpp_purchase' | 'hpp_refund' | 'transaction_lookup';
export type LogStatus = 'success' | 'error';

// ── Gateway ───────────────────────────────────────────────────────────────────

export interface PaymentGateway {
  id: string;
  project_id: string;
  gateway: string; // 'waafipay'
  status: GatewayStatus;
  environment: GatewayEnvironment;
  merchant_uid: string;
  api_user_id: string;
  api_url: string;
  store_id: string;
  health_status: GatewayHealthStatus;
  last_health_check: string | null;
  health_message: string;
  created_at: string;
  updated_at: string;
}

export interface SaveGatewayRequest {
  merchant_uid: string;
  api_user_id: string;
  api_key: string;        // plaintext — encrypted server-side
  api_url?: string;       // optional override; defaults to sandbox/production URL
  // Optional Hosted Payment Page credentials. The dashboard no longer sends
  // them (Direct API only); omitted values keep what the server has stored.
  store_id?: string;
  hpp_key?: string;       // plaintext — encrypted server-side
  environment: GatewayEnvironment;
}

export interface UpdateGatewayStatusRequest {
  status: GatewayStatus;
}

// ── Transactions ──────────────────────────────────────────────────────────────

export interface PaymentTransaction {
  id: string;
  project_id: string;
  gateway_id: string | null;
  gateway: string;
  operation: TransactionOperation;
  reference_id: string;
  transaction_id: string;
  order_id: string;
  amount: number | null;
  currency: string;
  phone: string;
  description: string;
  status: TransactionStatus;
  error_code: string;
  error_message: string;
  raw_response: Record<string, unknown> | null;
  created_at: string;
}

export interface TransactionListResponse {
  transactions: PaymentTransaction[];
  total: number;
  limit: number;
  offset: number;
}

// ── Payment Result (SDK / admin operation responses) ──────────────────────────

export interface PaymentResult {
  status: TransactionStatus;
  transaction_id?: string;
  reference_id?: string;
  order_id?: string;
  amount?: number;
  currency?: string;
  phone?: string;
  hpp_url?: string;
  direct_payment_link?: string;
  description?: string;
  raw?: Record<string, unknown>;
}

// ── Audit logs ────────────────────────────────────────────────────────────────

export interface PaymentLog {
  id: string;
  project_id: string;
  gateway: string;
  operation: TransactionOperation;
  status: LogStatus;
  request_data: Record<string, unknown> | null;
  response_data: Record<string, unknown> | null;
  duration_ms: number;
  error: string;
  created_at: string;
}

export interface LogListResponse {
  logs: PaymentLog[];
  total: number;
  limit: number;
  offset: number;
}

// ── Analytics ─────────────────────────────────────────────────────────────────

export interface PaymentAnalytics {
  total_transactions: number;
  total_revenue: number;
  approved: number;
  declined: number;
  failed: number;
  pending: number;
  cancelled: number;
  expired: number;
  timeout: number;
  refunds: number;
  reversals: number;
}

// ── SDK request types (admin dashboard calls these directly) ──────────────────

export interface PurchaseRequest {
  phone: string;
  amount: number;
  currency: string;
  reference_id: string;
  invoice_id?: string;
  description?: string;
}

export interface ReversalRequest {
  transaction_id: string;
  description?: string;
}

export interface RefundRequest {
  transaction_id?: string;
  reference_id?: string;
  amount: number;
  description?: string;
}

export interface PreauthorizeRequest {
  phone: string;
  amount: number;
  currency: string;
  reference_id: string;
  description?: string;
}

export interface CommitRequest {
  transaction_id: string;
  description?: string;
}

export interface CancelRequest {
  transaction_id: string;
  description?: string;
}

export interface HPPPurchaseRequest {
  phone?: string;
  amount: number;
  currency: string;
  reference_id: string;
  description?: string;
  success_callback_url: string;
  failure_callback_url: string;
}

// ── Filter params ─────────────────────────────────────────────────────────────

export interface TransactionFilter {
  operation?: TransactionOperation | '';
  status?: TransactionStatus | '';
  limit?: number;
  offset?: number;
}

export interface LogFilter {
  operation?: string;
  status?: LogStatus | '';
  limit?: number;
  offset?: number;
}

// ── API functions — Gateway ───────────────────────────────────────────────────

export const saveGateway = (projectId: string, data: SaveGatewayRequest) =>
  api.post<ApiResponse<PaymentGateway>>(`${base(projectId)}/gateway`, data);

export const getGateway = (projectId: string) =>
  api.get<ApiResponse<PaymentGateway>>(`${base(projectId)}/gateway`);

export const listGateways = (projectId: string) =>
  api.get<ApiResponse<PaymentGateway[]>>(`${base(projectId)}/gateways`);

export const updateGatewayStatus = (projectId: string, data: UpdateGatewayStatusRequest) =>
  api.patch<ApiResponse<null>>(`${base(projectId)}/gateway/status`, data);

export const checkGatewayHealth = (projectId: string) =>
  api.get<ApiResponse<PaymentGateway>>(`${base(projectId)}/gateway/health`);

export const deleteGateway = (projectId: string) =>
  api.delete<ApiResponse<null>>(`${base(projectId)}/gateway`);

// ── API functions — Transactions ──────────────────────────────────────────────

export const listTransactions = (projectId: string, params?: TransactionFilter) =>
  api.get<ApiResponse<TransactionListResponse>>(`${base(projectId)}/transactions`, { params });

export const getTransaction = (projectId: string, transactionId: string) =>
  api.get<ApiResponse<PaymentTransaction>>(`${base(projectId)}/transactions/${transactionId}`);

// ── API functions — Logs & Analytics ─────────────────────────────────────────

export const listLogs = (projectId: string, params?: LogFilter) =>
  api.get<ApiResponse<LogListResponse>>(`${base(projectId)}/logs`, { params });

export const getAnalytics = (projectId: string) =>
  api.get<ApiResponse<PaymentAnalytics>>(`${base(projectId)}/analytics`);

// ── Stripe types ──────────────────────────────────────────────────────────────

export interface StripeGateway {
  id: string;
  status: GatewayStatus;
  environment: GatewayEnvironment;
  publishable_key: string;
  api_version: string;
  has_restricted_key: boolean;
  has_webhook_secret: boolean;
  created_at: string;
  updated_at: string;
}

export interface SaveStripeGatewayRequest {
  restricted_key: string;       // rk_live_ or rk_test_
  publishable_key: string;      // pk_live_ or pk_test_
  webhook_secret?: string;      // whsec_... (optional)
  environment: GatewayEnvironment;
}

export interface StripePaymentIntent {
  id: string;
  stripe_pi_id: string;
  client_secret?: string;
  status: string;
  amount_minor: number;
  currency: string;
  order_id: string;
  customer_id?: string;
  capture_method: string;
  description?: string;
  metadata?: Record<string, string>;
  created_at: string;
  updated_at: string;
}

export interface StripeRefund {
  id: string;
  stripe_refund_id: string;
  stripe_pi_id: string;
  amount_minor: number;
  currency: string;
  status: string;
  reason?: string;
  created_at: string;
}

export interface StripePagination {
  limit?: number;
  offset?: number;
}

export interface StripeGatewayHealth {
  status: 'healthy' | 'error';
  environment: string;
  message: string;
}

// ── API functions — Stripe ────────────────────────────────────────────────────

const stripeBase = (projectId: string) => `/projects/${projectId}/stripe`;

export const getStripeGateway = (projectId: string) =>
  api.get<ApiResponse<StripeGateway>>(`${stripeBase(projectId)}/gateway`);

export const saveStripeGateway = (projectId: string, data: SaveStripeGatewayRequest) =>
  api.post<ApiResponse<StripeGateway>>(`${stripeBase(projectId)}/gateway`, data);

export const updateStripeGatewayStatus = (projectId: string, status: GatewayStatus) =>
  api.patch<ApiResponse<null>>(`${stripeBase(projectId)}/gateway/status`, { status });

export const checkStripeGatewayHealth = (projectId: string) =>
  api.get<ApiResponse<StripeGatewayHealth>>(`${stripeBase(projectId)}/gateway/health`);

export const listStripePaymentIntents = (projectId: string, params?: StripePagination) =>
  api.get<ApiResponse<StripePaymentIntent[]>>(`${stripeBase(projectId)}/payment-intents`, { params });

export const listStripeRefunds = (projectId: string, params?: StripePagination) =>
  api.get<ApiResponse<StripeRefund[]>>(`${stripeBase(projectId)}/refunds`, { params });
