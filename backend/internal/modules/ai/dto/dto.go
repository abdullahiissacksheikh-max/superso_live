// Package aidto defines all DTOs for the Enterprise AI Gateway module.
package aidto

// ── Provider DTOs ─────────────────────────────────────────────────────────────

// SaveProviderRequest is the request body for creating or updating an AI provider.
type SaveProviderRequest struct {
	ProviderName     string  `json:"provider_name"`
	Enabled          bool    `json:"enabled"`
	APIKey           string  `json:"api_key"`          // plaintext; encrypted server-side; omit to keep existing
	BaseURL          string  `json:"base_url"`         // optional; overrides provider default
	OrgID            string  `json:"org_id"`           // OpenAI org ID
	ProjectField     string  `json:"project_field"`    // OpenAI project ID
	DefaultModel     string  `json:"default_model"`
	Temperature      float64 `json:"temperature"`
	MaxTokens        int     `json:"max_tokens"`
	TimeoutSeconds   int     `json:"timeout_seconds"`
	RetryCount       int     `json:"retry_count"`
	StreamingEnabled bool    `json:"streaming_enabled"`
}

// UpdateProviderStatusRequest toggles a provider's enabled flag.
type UpdateProviderStatusRequest struct {
	Enabled bool `json:"enabled"`
}

// ── Usage Limits DTOs ─────────────────────────────────────────────────────────

// SaveLimitsRequest is the request body for setting usage limits.
type SaveLimitsRequest struct {
	DailyTokenLimit   int64 `json:"daily_token_limit"`
	WeeklyTokenLimit  int64 `json:"weekly_token_limit"`
	MonthlyTokenLimit int64 `json:"monthly_token_limit"`
	RequestLimit      int64 `json:"request_limit"`
	StreamingLimit    int64 `json:"streaming_limit"`
	ImageLimit        int64 `json:"image_limit"`
	AudioLimit        int64 `json:"audio_limit"`
	EmbeddingLimit    int64 `json:"embedding_limit"`
}

// ── Chat DTOs (SDK-facing) ────────────────────────────────────────────────────

// ChatMessage represents one message in a conversation turn.
type ChatMessage struct {
	Role    string `json:"role"`    // system | user | assistant
	Content string `json:"content"`
}

// ChatRequest is the payload for POST /v1/ai/chat.
type ChatRequest struct {
	Provider    string        `json:"provider"`     // optional; uses active provider when empty
	Model       string        `json:"model"`        // optional; uses provider default when empty
	Messages    []ChatMessage `json:"messages"`
	Temperature *float64      `json:"temperature"`  // optional override
	MaxTokens   *int          `json:"max_tokens"`   // optional override
	Stream      bool          `json:"stream"`       // reserved; currently non-streaming only
	UserID      string        `json:"user_id"`      // optional; for usage tracking
}

// ChatResponse is returned from POST /v1/ai/chat.
type ChatResponse struct {
	Provider    string      `json:"provider"`
	Model       string      `json:"model"`
	Message     ChatMessage `json:"message"`
	TokensIn    int         `json:"tokens_in"`
	TokensOut   int         `json:"tokens_out"`
	TotalTokens int         `json:"total_tokens"`
	LatencyMs   int         `json:"latency_ms"`
}

// ── Usage Log filter ──────────────────────────────────────────────────────────

// UsageLogFilter is the query parameter set for listing usage logs.
type UsageLogFilter struct {
	Provider string `query:"provider"`
	Model    string `query:"model"`
	Success  *bool  `query:"success"`
	Limit    int    `query:"limit"`
	Offset   int    `query:"offset"`
}
