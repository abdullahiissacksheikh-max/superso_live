// Package aimodel defines all data models for the Enterprise AI Gateway module.
package aimodel

import (
	"time"

	"github.com/google/uuid"
)

// ── Provider name constants ───────────────────────────────────────────────────

const (
	ProviderOpenAI      = "openai"
	ProviderAnthropic   = "anthropic"
	ProviderGemini      = "gemini"
	ProviderXAI         = "xai"
	ProviderDeepSeek    = "deepseek"
	ProviderOpenRouter  = "openrouter"
	ProviderOllama      = "ollama"
	ProviderCustom      = "custom"
)

// SupportedProviders is the ordered list of all provider names.
var SupportedProviders = []string{
	ProviderOpenAI, ProviderAnthropic, ProviderGemini,
	ProviderXAI, ProviderDeepSeek, ProviderOpenRouter,
	ProviderOllama, ProviderCustom,
}

// DefaultModels maps provider names to their available models.
var DefaultModels = map[string][]string{
	ProviderOpenAI:     {"gpt-4o", "gpt-4o-mini", "gpt-4-turbo", "gpt-4", "gpt-3.5-turbo", "o1", "o1-mini", "o3-mini"},
	ProviderAnthropic:  {"claude-sonnet-4-6", "claude-opus-4-8", "claude-haiku-4-5-20251001", "claude-3-5-sonnet-20241022", "claude-3-5-haiku-20241022"},
	ProviderGemini:     {"gemini-2.0-flash", "gemini-1.5-pro", "gemini-1.5-flash", "gemini-1.0-pro"},
	ProviderXAI:        {"grok-2", "grok-2-mini", "grok-beta"},
	ProviderDeepSeek:   {"deepseek-chat", "deepseek-reasoner"},
	ProviderOpenRouter: {"openrouter/auto", "meta-llama/llama-3.3-70b-instruct", "mistralai/mixtral-8x7b-instruct"},
	ProviderOllama:     {"llama3.3", "mistral", "qwen2.5", "phi3", "codellama"},
	ProviderCustom:     {},
}

// ── Health status constants ────────────────────────────────────────────────────

const (
	HealthHealthy   = "healthy"
	HealthUnhealthy = "unhealthy"
	HealthUnknown   = "unknown"
)

// ── AIProvider ────────────────────────────────────────────────────────────────

// AIProvider holds the configuration and encrypted credentials for one AI provider,
// scoped to a project. Only one row per (project_id, provider_name) exists
// (enforced by UNIQUE constraint).
type AIProvider struct {
	ID                uuid.UUID  `json:"id"`
	ProjectID         uuid.UUID  `json:"project_id"`
	ProviderName      string     `json:"provider_name"`
	Enabled           bool       `json:"enabled"`
	BaseURL           string     `json:"base_url"`
	OrgID             string     `json:"org_id"`
	ProjectField      string     `json:"project_field"`
	DefaultModel      string     `json:"default_model"`
	Temperature       float64    `json:"temperature"`
	MaxTokens         int        `json:"max_tokens"`
	TimeoutSeconds    int        `json:"timeout_seconds"`
	RetryCount        int        `json:"retry_count"`
	StreamingEnabled  bool       `json:"streaming_enabled"`
	HealthStatus      string     `json:"health_status"`
	LastSuccess       *time.Time `json:"last_success"`
	LastFailure       *time.Time `json:"last_failure"`
	LastLatencyMs     int        `json:"last_latency_ms"`
	ProviderVersion   string     `json:"provider_version"`
	HasAPIKey         bool       `json:"has_api_key"` // never expose raw key
	CreatedAt         time.Time  `json:"created_at"`
	UpdatedAt         time.Time  `json:"updated_at"`

	// Internal — never serialized or returned to clients.
	APIKeyEncrypted string `json:"-"`
}

// ── AIUsageLimits ─────────────────────────────────────────────────────────────

// AIUsageLimits defines the resource ceiling for a project's AI usage.
// All limits are daily unless stated otherwise. A value of 0 means unlimited.
type AIUsageLimits struct {
	ID                 uuid.UUID `json:"id"`
	ProjectID          uuid.UUID `json:"project_id"`
	DailyTokenLimit    int64     `json:"daily_token_limit"`
	WeeklyTokenLimit   int64     `json:"weekly_token_limit"`
	MonthlyTokenLimit  int64     `json:"monthly_token_limit"`
	RequestLimit       int64     `json:"request_limit"`
	StreamingLimit     int64     `json:"streaming_limit"`
	ImageLimit         int64     `json:"image_limit"`
	AudioLimit         int64     `json:"audio_limit"`
	EmbeddingLimit     int64     `json:"embedding_limit"`
	CreatedAt          time.Time `json:"created_at"`
	UpdatedAt          time.Time `json:"updated_at"`
}

// ── AIUsageLog ────────────────────────────────────────────────────────────────

// AIUsageLog is an immutable audit record of every AI gateway request.
type AIUsageLog struct {
	ID           uuid.UUID `json:"id"`
	ProjectID    uuid.UUID `json:"project_id"`
	Provider     string    `json:"provider"`
	Model        string    `json:"model"`
	TokensIn     int       `json:"tokens_in"`
	TokensOut    int       `json:"tokens_out"`
	TotalTokens  int       `json:"total_tokens"`
	CostUSD      float64   `json:"cost_usd"`
	LatencyMs    int       `json:"latency_ms"`
	Success      bool      `json:"success"`
	ErrorMessage string    `json:"error_message"`
	UserID       string    `json:"user_id"`
	IPAddress    string    `json:"ip_address"`
	AppVersion   string    `json:"app_version"`
	CreatedAt    time.Time `json:"created_at"`
}

// ── AIAnalytics ───────────────────────────────────────────────────────────────

// AIAnalytics summarises AI usage for a project over a time period.
type AIAnalytics struct {
	TotalRequests   int64   `json:"total_requests"`
	SuccessRequests int64   `json:"success_requests"`
	FailedRequests  int64   `json:"failed_requests"`
	TotalTokensIn   int64   `json:"total_tokens_in"`
	TotalTokensOut  int64   `json:"total_tokens_out"`
	TotalTokens     int64   `json:"total_tokens"`
	TotalCostUSD    float64 `json:"total_cost_usd"`
	AvgLatencyMs    float64 `json:"avg_latency_ms"`
	SuccessRate     float64 `json:"success_rate"`

	// Breakdown by provider
	ByProvider []ProviderStats `json:"by_provider"`
	// Breakdown by model
	ByModel []ModelStats `json:"by_model"`
}

// ProviderStats aggregates usage for a single provider.
type ProviderStats struct {
	Provider    string  `json:"provider"`
	Requests    int64   `json:"requests"`
	TotalTokens int64   `json:"total_tokens"`
	CostUSD     float64 `json:"cost_usd"`
	AvgLatencyMs float64 `json:"avg_latency_ms"`
}

// ModelStats aggregates usage for a single model.
type ModelStats struct {
	Model       string  `json:"model"`
	Provider    string  `json:"provider"`
	Requests    int64   `json:"requests"`
	TotalTokens int64   `json:"total_tokens"`
	CostUSD     float64 `json:"cost_usd"`
}

// ── AIUsageSummary ────────────────────────────────────────────────────────────

// AIUsageSummary shows today's/this-week's/this-month's consumption vs. limits.
type AIUsageSummary struct {
	Daily   PeriodUsage `json:"daily"`
	Weekly  PeriodUsage `json:"weekly"`
	Monthly PeriodUsage `json:"monthly"`
}

// PeriodUsage captures actual vs. allowed consumption for a time window.
type PeriodUsage struct {
	Tokens     int64 `json:"tokens"`
	TokenLimit int64 `json:"token_limit"` // 0 = unlimited
	Requests   int64 `json:"requests"`
	RequestLimit int64 `json:"request_limit"` // 0 = unlimited
}
