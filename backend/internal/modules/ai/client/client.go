// Package aiclient provides a pluggable interface for AI provider HTTP clients.
//
// Architecture:
//   - Provider is the common interface every AI provider implements.
//   - NewProvider returns the correct implementation for a given provider name.
//   - All implementations use net/http; no additional SDK dependencies.
//   - Credentials are passed in at construction time (already decrypted by the service).
//   - Provider keys are NEVER logged.
package aiclient

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"time"

	aierrors "superso.io/core/internal/modules/ai/errors"
)

// ── Common types ──────────────────────────────────────────────────────────────

// Message is a single conversation message.
type Message struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

// ChatRequest holds the normalised input sent to any provider.
type ChatRequest struct {
	Model       string    `json:"model"`
	Messages    []Message `json:"messages"`
	Temperature float64   `json:"temperature"`
	MaxTokens   int       `json:"max_tokens"`
}

// ChatResponse holds the normalised output from any provider.
type ChatResponse struct {
	Model       string
	Content     string
	Role        string
	TokensIn    int
	TokensOut   int
	TotalTokens int
}

// HealthResult is returned by TestConnection.
type HealthResult struct {
	Healthy         bool
	LatencyMs       int
	ProviderVersion string
	Message         string
}

// ── Provider interface ────────────────────────────────────────────────────────

// Provider is the abstraction that every AI provider must satisfy.
type Provider interface {
	Chat(ctx context.Context, req ChatRequest) (*ChatResponse, error)
	TestConnection(ctx context.Context) (*HealthResult, error)
}

// ── Factory ───────────────────────────────────────────────────────────────────

// Config holds provider credentials and settings passed from the service layer.
type Config struct {
	ProviderName   string
	APIKey         string // plaintext — decrypted before being passed here
	BaseURL        string // overrides provider default when non-empty
	OrgID          string
	ProjectField   string
	TimeoutSeconds int
}

// NewProvider returns the correct Provider implementation for the given config.
func NewProvider(cfg Config) (Provider, error) {
	to := time.Duration(cfg.TimeoutSeconds) * time.Second
	if to <= 0 {
		to = 30 * time.Second
	}
	hc := &http.Client{Timeout: to}

	switch cfg.ProviderName {
	case "openai":
		return newOpenAIClient(cfg, hc), nil
	case "anthropic":
		return newAnthropicClient(cfg, hc), nil
	case "gemini":
		return newGeminiClient(cfg, hc), nil
	case "xai":
		return newXAIClient(cfg, hc), nil
	case "deepseek":
		return newDeepSeekClient(cfg, hc), nil
	case "openrouter":
		return newOpenRouterClient(cfg, hc), nil
	case "ollama":
		return newOllamaClient(cfg, hc), nil
	case "custom":
		return newCustomClient(cfg, hc), nil
	default:
		return nil, fmt.Errorf("%w: %s", aierrors.ErrUnsupportedProvider, cfg.ProviderName)
	}
}

// ── Helpers ───────────────────────────────────────────────────────────────────

// providerErrBody parses the error envelope returned by OpenAI-compatible APIs
// and Anthropic/Gemini. All three use {"error": {"code": "...", "message": "...", "type": "..."}}.
type providerErrBody struct {
	Error struct {
		Code    string `json:"code"`
		Message string `json:"message"`
		Type    string `json:"type"`
	} `json:"error"`
}

// parseProviderError extracts the error code and human-readable message from a
// provider error response body. Falls back to the raw body if JSON parsing fails.
func parseProviderError(data []byte) (code, message string) {
	var body providerErrBody
	if err := json.Unmarshal(data, &body); err == nil && body.Error.Message != "" {
		c := body.Error.Code
		if c == "" {
			c = body.Error.Type
		}
		return c, body.Error.Message
	}
	return "", truncate(string(data), 300)
}

// postJSON sends a JSON POST request and decodes the response body into out.
// On error it logs the provider HTTP status and response body (never the API key)
// and returns a wrapped sentinel error with the provider's original message.
func postJSON(ctx context.Context, hc *http.Client, url, bearerToken string, extraHeaders map[string]string, body interface{}, out interface{}) (int, error) {
	b, err := json.Marshal(body)
	if err != nil {
		return 0, err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(b))
	if err != nil {
		return 0, err
	}
	req.Header.Set("Content-Type", "application/json")
	if bearerToken != "" {
		req.Header.Set("Authorization", "Bearer "+bearerToken)
	}
	for k, v := range extraHeaders {
		req.Header.Set(k, v)
	}
	resp, err := hc.Do(req)
	if err != nil {
		return 0, fmt.Errorf("%w: %s", aierrors.ErrProviderTimeout, err.Error())
	}
	defer resp.Body.Close()
	data, err := io.ReadAll(resp.Body)
	if err != nil {
		return resp.StatusCode, err
	}

	if resp.StatusCode >= 400 {
		// Log the exact provider response so operators can diagnose account/quota issues
		// without needing to reproduce the request.
		slog.Warn("ai provider error",
			"http_status", resp.StatusCode,
			"body", truncate(string(data), 500),
		)

		errCode, errMsg := parseProviderError(data)
		if errMsg == "" {
			errMsg = fmt.Sprintf("status %d", resp.StatusCode)
		}

		switch {
		case resp.StatusCode == http.StatusUnauthorized || resp.StatusCode == http.StatusForbidden:
			// 401/403: bad API key or account deactivated.
			return resp.StatusCode, fmt.Errorf("%w [%s]: %s", aierrors.ErrProviderAuthFailed, errCode, errMsg)

		case resp.StatusCode == 429:
			// OpenAI (and compatible providers) return 429 for both real rate limiting
			// AND for exhausted billing quota (code: "insufficient_quota").
			// These are operationally very different — distinguish them explicitly.
			switch errCode {
			case "insufficient_quota", "billing_not_active", "account_deactivated":
				return resp.StatusCode, fmt.Errorf("%w: insufficient quota or billing issue — %s", aierrors.ErrProviderAPIError, errMsg)
			default:
				return resp.StatusCode, fmt.Errorf("%w [%s]: %s", aierrors.ErrProviderRateLimited, errCode, errMsg)
			}

		case resp.StatusCode == http.StatusNotFound:
			return resp.StatusCode, fmt.Errorf("%w: model not found — %s", aierrors.ErrProviderAPIError, errMsg)

		default:
			return resp.StatusCode, fmt.Errorf("%w: status %d [%s]: %s", aierrors.ErrProviderAPIError, resp.StatusCode, errCode, errMsg)
		}
	}

	if err := json.Unmarshal(data, out); err != nil {
		return resp.StatusCode, fmt.Errorf("decode response: %w", err)
	}
	return resp.StatusCode, nil
}

func truncate(s string, n int) string {
	if len(s) <= n {
		return s
	}
	return s[:n] + "…"
}

// ── OpenAI ────────────────────────────────────────────────────────────────────

type openAIClient struct {
	cfg Config
	hc  *http.Client
}

func newOpenAIClient(cfg Config, hc *http.Client) *openAIClient {
	if cfg.BaseURL == "" {
		cfg.BaseURL = "https://api.openai.com"
	}
	return &openAIClient{cfg: cfg, hc: hc}
}

type openAIRequest struct {
	Model       string    `json:"model"`
	Messages    []Message `json:"messages"`
	Temperature float64   `json:"temperature"`
	MaxTokens   int       `json:"max_tokens"`
}

type openAIResponse struct {
	Model   string `json:"model"`
	Choices []struct {
		Message Message `json:"message"`
	} `json:"choices"`
	Usage struct {
		PromptTokens     int `json:"prompt_tokens"`
		CompletionTokens int `json:"completion_tokens"`
		TotalTokens      int `json:"total_tokens"`
	} `json:"usage"`
}

func (c *openAIClient) Chat(ctx context.Context, req ChatRequest) (*ChatResponse, error) {
	headers := map[string]string{}
	if c.cfg.OrgID != "" {
		headers["OpenAI-Organization"] = c.cfg.OrgID
	}
	if c.cfg.ProjectField != "" {
		headers["OpenAI-Project"] = c.cfg.ProjectField
	}
	var out openAIResponse
	if _, err := postJSON(ctx, c.hc, c.cfg.BaseURL+"/v1/chat/completions", c.cfg.APIKey, headers, openAIRequest{
		Model: req.Model, Messages: req.Messages,
		Temperature: req.Temperature, MaxTokens: req.MaxTokens,
	}, &out); err != nil {
		return nil, err
	}
	if len(out.Choices) == 0 {
		return nil, fmt.Errorf("%w: no choices returned", aierrors.ErrProviderAPIError)
	}
	return &ChatResponse{
		Model:       out.Model,
		Content:     out.Choices[0].Message.Content,
		Role:        out.Choices[0].Message.Role,
		TokensIn:    out.Usage.PromptTokens,
		TokensOut:   out.Usage.CompletionTokens,
		TotalTokens: out.Usage.TotalTokens,
	}, nil
}

func (c *openAIClient) TestConnection(ctx context.Context) (*HealthResult, error) {
	start := time.Now()
	req := ChatRequest{
		Model:       "gpt-4o-mini",
		Messages:    []Message{{Role: "user", Content: "ping"}},
		Temperature: 0.1,
		MaxTokens:   5,
	}
	_, err := c.Chat(ctx, req)
	ms := int(time.Since(start).Milliseconds())
	if err != nil {
		return &HealthResult{Healthy: false, LatencyMs: ms, Message: err.Error()}, nil
	}
	return &HealthResult{Healthy: true, LatencyMs: ms, ProviderVersion: "openai-v1", Message: "ok"}, nil
}

// ── Anthropic ─────────────────────────────────────────────────────────────────

type anthropicClient struct {
	cfg Config
	hc  *http.Client
}

func newAnthropicClient(cfg Config, hc *http.Client) *anthropicClient {
	if cfg.BaseURL == "" {
		cfg.BaseURL = "https://api.anthropic.com"
	}
	return &anthropicClient{cfg: cfg, hc: hc}
}

type anthropicRequest struct {
	Model     string    `json:"model"`
	MaxTokens int       `json:"max_tokens"`
	System    string    `json:"system,omitempty"`
	Messages  []Message `json:"messages"`
}

type anthropicResponse struct {
	Model   string `json:"model"`
	Content []struct {
		Type string `json:"type"`
		Text string `json:"text"`
	} `json:"content"`
	Usage struct {
		InputTokens  int `json:"input_tokens"`
		OutputTokens int `json:"output_tokens"`
	} `json:"usage"`
}

func (c *anthropicClient) Chat(ctx context.Context, req ChatRequest) (*ChatResponse, error) {
	// Anthropic separates system messages from the messages array
	var systemPrompt string
	var msgs []Message
	for _, m := range req.Messages {
		if m.Role == "system" {
			systemPrompt = m.Content
		} else {
			msgs = append(msgs, m)
		}
	}
	if len(msgs) == 0 {
		msgs = req.Messages // fallback: send all as-is
		systemPrompt = ""
	}
	body := anthropicRequest{
		Model:     req.Model,
		MaxTokens: req.MaxTokens,
		Messages:  msgs,
		System:    systemPrompt,
	}
	headers := map[string]string{
		"anthropic-version": "2023-06-01",
		"x-api-key":         c.cfg.APIKey,
	}
	// Clear bearer so postJSON doesn't double-set Authorization
	var out anthropicResponse
	if _, err := postJSON(ctx, c.hc, c.cfg.BaseURL+"/v1/messages", "", headers, body, &out); err != nil {
		return nil, err
	}
	content := ""
	if len(out.Content) > 0 {
		content = out.Content[0].Text
	}
	total := out.Usage.InputTokens + out.Usage.OutputTokens
	return &ChatResponse{
		Model:       out.Model,
		Content:     content,
		Role:        "assistant",
		TokensIn:    out.Usage.InputTokens,
		TokensOut:   out.Usage.OutputTokens,
		TotalTokens: total,
	}, nil
}

func (c *anthropicClient) TestConnection(ctx context.Context) (*HealthResult, error) {
	start := time.Now()
	_, err := c.Chat(ctx, ChatRequest{
		Model:     "claude-haiku-4-5-20251001",
		Messages:  []Message{{Role: "user", Content: "ping"}},
		MaxTokens: 5,
	})
	ms := int(time.Since(start).Milliseconds())
	if err != nil {
		return &HealthResult{Healthy: false, LatencyMs: ms, Message: err.Error()}, nil
	}
	return &HealthResult{Healthy: true, LatencyMs: ms, ProviderVersion: "anthropic-2023-06-01", Message: "ok"}, nil
}

// ── Google Gemini ─────────────────────────────────────────────────────────────

type geminiClient struct {
	cfg Config
	hc  *http.Client
}

func newGeminiClient(cfg Config, hc *http.Client) *geminiClient {
	if cfg.BaseURL == "" {
		cfg.BaseURL = "https://generativelanguage.googleapis.com"
	}
	return &geminiClient{cfg: cfg, hc: hc}
}

type geminiContent struct {
	Role  string `json:"role"`
	Parts []struct {
		Text string `json:"text"`
	} `json:"parts"`
}

type geminiRequest struct {
	Contents         []geminiContent `json:"contents"`
	GenerationConfig struct {
		Temperature     float64 `json:"temperature"`
		MaxOutputTokens int     `json:"maxOutputTokens"`
	} `json:"generationConfig"`
	SystemInstruction *geminiContent `json:"systemInstruction,omitempty"`
}

type geminiResponse struct {
	Candidates []struct {
		Content geminiContent `json:"content"`
	} `json:"candidates"`
	UsageMetadata struct {
		PromptTokenCount     int `json:"promptTokenCount"`
		CandidatesTokenCount int `json:"candidatesTokenCount"`
		TotalTokenCount      int `json:"totalTokenCount"`
	} `json:"usageMetadata"`
}

func (c *geminiClient) Chat(ctx context.Context, req ChatRequest) (*ChatResponse, error) {
	body := geminiRequest{}
	body.GenerationConfig.Temperature = req.Temperature
	body.GenerationConfig.MaxOutputTokens = req.MaxTokens

	for _, m := range req.Messages {
		if m.Role == "system" {
			si := &geminiContent{Role: "user"}
			si.Parts = []struct{ Text string `json:"text"` }{{Text: m.Content}}
			body.SystemInstruction = si
			continue
		}
		role := "user"
		if m.Role == "assistant" {
			role = "model"
		}
		gc := geminiContent{Role: role}
		gc.Parts = []struct{ Text string `json:"text"` }{{Text: m.Content}}
		body.Contents = append(body.Contents, gc)
	}

	url := fmt.Sprintf("%s/v1beta/models/%s:generateContent?key=%s", c.cfg.BaseURL, req.Model, c.cfg.APIKey)
	var out geminiResponse
	if _, err := postJSON(ctx, c.hc, url, "", nil, body, &out); err != nil {
		return nil, err
	}
	content := ""
	if len(out.Candidates) > 0 && len(out.Candidates[0].Content.Parts) > 0 {
		content = out.Candidates[0].Content.Parts[0].Text
	}
	return &ChatResponse{
		Model:       req.Model,
		Content:     content,
		Role:        "assistant",
		TokensIn:    out.UsageMetadata.PromptTokenCount,
		TokensOut:   out.UsageMetadata.CandidatesTokenCount,
		TotalTokens: out.UsageMetadata.TotalTokenCount,
	}, nil
}

func (c *geminiClient) TestConnection(ctx context.Context) (*HealthResult, error) {
	start := time.Now()
	_, err := c.Chat(ctx, ChatRequest{
		Model:     "gemini-1.5-flash",
		Messages:  []Message{{Role: "user", Content: "ping"}},
		MaxTokens: 5,
	})
	ms := int(time.Since(start).Milliseconds())
	if err != nil {
		return &HealthResult{Healthy: false, LatencyMs: ms, Message: err.Error()}, nil
	}
	return &HealthResult{Healthy: true, LatencyMs: ms, ProviderVersion: "gemini-v1beta", Message: "ok"}, nil
}

// ── xAI Grok ─────────────────────────────────────────────────────────────────

type xAIClient struct {
	cfg Config
	hc  *http.Client
}

func newXAIClient(cfg Config, hc *http.Client) *xAIClient {
	if cfg.BaseURL == "" {
		cfg.BaseURL = "https://api.x.ai"
	}
	return &xAIClient{cfg: cfg, hc: hc}
}

// xAI uses the OpenAI-compatible API.
func (c *xAIClient) Chat(ctx context.Context, req ChatRequest) (*ChatResponse, error) {
	oa := newOpenAIClient(Config{APIKey: c.cfg.APIKey, BaseURL: c.cfg.BaseURL}, c.hc)
	return oa.Chat(ctx, req)
}

func (c *xAIClient) TestConnection(ctx context.Context) (*HealthResult, error) {
	start := time.Now()
	_, err := c.Chat(ctx, ChatRequest{
		Model:     "grok-2",
		Messages:  []Message{{Role: "user", Content: "ping"}},
		MaxTokens: 5,
	})
	ms := int(time.Since(start).Milliseconds())
	if err != nil {
		return &HealthResult{Healthy: false, LatencyMs: ms, Message: err.Error()}, nil
	}
	return &HealthResult{Healthy: true, LatencyMs: ms, ProviderVersion: "xai-v1", Message: "ok"}, nil
}

// ── DeepSeek ──────────────────────────────────────────────────────────────────

type deepSeekClient struct {
	cfg Config
	hc  *http.Client
}

func newDeepSeekClient(cfg Config, hc *http.Client) *deepSeekClient {
	if cfg.BaseURL == "" {
		cfg.BaseURL = "https://api.deepseek.com"
	}
	return &deepSeekClient{cfg: cfg, hc: hc}
}

// DeepSeek uses the OpenAI-compatible API.
func (c *deepSeekClient) Chat(ctx context.Context, req ChatRequest) (*ChatResponse, error) {
	oa := newOpenAIClient(Config{APIKey: c.cfg.APIKey, BaseURL: c.cfg.BaseURL}, c.hc)
	return oa.Chat(ctx, req)
}

func (c *deepSeekClient) TestConnection(ctx context.Context) (*HealthResult, error) {
	start := time.Now()
	_, err := c.Chat(ctx, ChatRequest{
		Model:     "deepseek-chat",
		Messages:  []Message{{Role: "user", Content: "ping"}},
		MaxTokens: 5,
	})
	ms := int(time.Since(start).Milliseconds())
	if err != nil {
		return &HealthResult{Healthy: false, LatencyMs: ms, Message: err.Error()}, nil
	}
	return &HealthResult{Healthy: true, LatencyMs: ms, ProviderVersion: "deepseek-v1", Message: "ok"}, nil
}

// ── OpenRouter ────────────────────────────────────────────────────────────────

type openRouterClient struct {
	cfg Config
	hc  *http.Client
}

func newOpenRouterClient(cfg Config, hc *http.Client) *openRouterClient {
	if cfg.BaseURL == "" {
		cfg.BaseURL = "https://openrouter.ai"
	}
	return &openRouterClient{cfg: cfg, hc: hc}
}

// OpenRouter uses the OpenAI-compatible API with extra headers.
func (c *openRouterClient) Chat(ctx context.Context, req ChatRequest) (*ChatResponse, error) {
	headers := map[string]string{
		"HTTP-Referer": "https://superso.io",
		"X-Title":      "Superso AI Gateway",
	}
	var out openAIResponse
	if _, err := postJSON(ctx, c.hc, c.cfg.BaseURL+"/api/v1/chat/completions", c.cfg.APIKey, headers, openAIRequest{
		Model: req.Model, Messages: req.Messages,
		Temperature: req.Temperature, MaxTokens: req.MaxTokens,
	}, &out); err != nil {
		return nil, err
	}
	if len(out.Choices) == 0 {
		return nil, fmt.Errorf("%w: no choices returned", aierrors.ErrProviderAPIError)
	}
	return &ChatResponse{
		Model:       out.Model,
		Content:     out.Choices[0].Message.Content,
		Role:        out.Choices[0].Message.Role,
		TokensIn:    out.Usage.PromptTokens,
		TokensOut:   out.Usage.CompletionTokens,
		TotalTokens: out.Usage.TotalTokens,
	}, nil
}

func (c *openRouterClient) TestConnection(ctx context.Context) (*HealthResult, error) {
	start := time.Now()
	_, err := c.Chat(ctx, ChatRequest{
		Model:     "openrouter/auto",
		Messages:  []Message{{Role: "user", Content: "ping"}},
		MaxTokens: 5,
	})
	ms := int(time.Since(start).Milliseconds())
	if err != nil {
		return &HealthResult{Healthy: false, LatencyMs: ms, Message: err.Error()}, nil
	}
	return &HealthResult{Healthy: true, LatencyMs: ms, ProviderVersion: "openrouter-v1", Message: "ok"}, nil
}

// ── Ollama (local) ────────────────────────────────────────────────────────────

type ollamaClient struct {
	cfg Config
	hc  *http.Client
}

func newOllamaClient(cfg Config, hc *http.Client) *ollamaClient {
	if cfg.BaseURL == "" {
		cfg.BaseURL = "http://localhost:11434"
	}
	return &ollamaClient{cfg: cfg, hc: hc}
}

type ollamaRequest struct {
	Model    string    `json:"model"`
	Messages []Message `json:"messages"`
	Stream   bool      `json:"stream"`
	Options  struct {
		Temperature float64 `json:"temperature"`
		NumPredict  int     `json:"num_predict"`
	} `json:"options"`
}

type ollamaResponse struct {
	Model   string  `json:"model"`
	Message Message `json:"message"`
	// Ollama does not return standard usage; approximate from response
	PromptEvalCount int `json:"prompt_eval_count"`
	EvalCount       int `json:"eval_count"`
}

func (c *ollamaClient) Chat(ctx context.Context, req ChatRequest) (*ChatResponse, error) {
	body := ollamaRequest{
		Model:    req.Model,
		Messages: req.Messages,
		Stream:   false,
	}
	body.Options.Temperature = req.Temperature
	body.Options.NumPredict = req.MaxTokens
	// Ollama doesn't use API keys; skip Authorization header
	var out ollamaResponse
	if _, err := postJSON(ctx, c.hc, c.cfg.BaseURL+"/api/chat", "", nil, body, &out); err != nil {
		return nil, err
	}
	total := out.PromptEvalCount + out.EvalCount
	return &ChatResponse{
		Model:       out.Model,
		Content:     out.Message.Content,
		Role:        "assistant",
		TokensIn:    out.PromptEvalCount,
		TokensOut:   out.EvalCount,
		TotalTokens: total,
	}, nil
}

func (c *ollamaClient) TestConnection(ctx context.Context) (*HealthResult, error) {
	start := time.Now()
	_, err := c.Chat(ctx, ChatRequest{
		Model:     "llama3.3",
		Messages:  []Message{{Role: "user", Content: "ping"}},
		MaxTokens: 5,
	})
	ms := int(time.Since(start).Milliseconds())
	if err != nil {
		return &HealthResult{Healthy: false, LatencyMs: ms, Message: err.Error()}, nil
	}
	return &HealthResult{Healthy: true, LatencyMs: ms, ProviderVersion: "ollama-local", Message: "ok"}, nil
}

// ── Custom (OpenAI-compatible endpoint) ──────────────────────────────────────

type customClient struct {
	cfg Config
	hc  *http.Client
}

func newCustomClient(cfg Config, hc *http.Client) *customClient {
	return &customClient{cfg: cfg, hc: hc}
}

// Custom delegates to the OpenAI client using the supplied base URL.
func (c *customClient) Chat(ctx context.Context, req ChatRequest) (*ChatResponse, error) {
	if c.cfg.BaseURL == "" {
		return nil, fmt.Errorf("%w: custom provider requires base_url", aierrors.ErrProviderAPIKeyNotSet)
	}
	oa := newOpenAIClient(Config{APIKey: c.cfg.APIKey, BaseURL: c.cfg.BaseURL}, c.hc)
	return oa.Chat(ctx, req)
}

func (c *customClient) TestConnection(ctx context.Context) (*HealthResult, error) {
	start := time.Now()
	_, err := c.Chat(ctx, ChatRequest{
		Messages:  []Message{{Role: "user", Content: "ping"}},
		MaxTokens: 5,
	})
	ms := int(time.Since(start).Milliseconds())
	if err != nil {
		return &HealthResult{Healthy: false, LatencyMs: ms, Message: err.Error()}, nil
	}
	return &HealthResult{Healthy: true, LatencyMs: ms, ProviderVersion: "custom-v1", Message: "ok"}, nil
}
