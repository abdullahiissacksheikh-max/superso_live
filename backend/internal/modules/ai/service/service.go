// Package aiservice implements all business logic for the Enterprise AI Gateway.
//
// Responsibilities of this layer (only):
//   - Decrypt provider API keys using pkg/crypto before passing them to the client layer.
//   - Encrypt API keys before persisting them via the repository.
//   - Enforce usage limits (daily/weekly/monthly tokens, daily requests).
//   - Route ChatRequests to the correct provider client.
//   - Log every request outcome to ai_usage_logs (success and failure).
//   - Provider health checks.
//
// Provider credentials are NEVER logged, returned to callers, or placed in error messages.
package aiservice

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"time"

	"github.com/google/uuid"
	aiclient "superso.io/core/internal/modules/ai/client"
	aidto "superso.io/core/internal/modules/ai/dto"
	aierrors "superso.io/core/internal/modules/ai/errors"
	aimodel "superso.io/core/internal/modules/ai/model"
	airepo "superso.io/core/internal/modules/ai/repository"
	"superso.io/core/pkg/crypto"
)

// AIService exposes all operations for the Enterprise AI Gateway module.
type AIService interface {
	// Provider management
	SaveProvider(ctx context.Context, projectID uuid.UUID, req aidto.SaveProviderRequest) (*aimodel.AIProvider, error)
	GetProvider(ctx context.Context, projectID uuid.UUID, providerName string) (*aimodel.AIProvider, error)
	ListProviders(ctx context.Context, projectID uuid.UUID) ([]*aimodel.AIProvider, error)
	UpdateProviderStatus(ctx context.Context, projectID uuid.UUID, providerName string, enabled bool) error
	DeleteProvider(ctx context.Context, projectID uuid.UUID, providerName string) error
	TestProviderConnection(ctx context.Context, projectID uuid.UUID, providerName string) (*aiclient.HealthResult, error)

	// Usage limits
	SaveLimits(ctx context.Context, projectID uuid.UUID, req aidto.SaveLimitsRequest) (*aimodel.AIUsageLimits, error)
	GetLimits(ctx context.Context, projectID uuid.UUID) (*aimodel.AIUsageLimits, error)
	GetUsageSummary(ctx context.Context, projectID uuid.UUID) (*aimodel.AIUsageSummary, error)

	// Usage logs
	ListUsageLogs(ctx context.Context, projectID uuid.UUID, f aidto.UsageLogFilter) ([]*aimodel.AIUsageLog, int, error)

	// Analytics
	GetAnalytics(ctx context.Context, projectID uuid.UUID, period string) (*aimodel.AIAnalytics, error)

	// Chat gateway — the public SDK endpoint
	Chat(ctx context.Context, projectID uuid.UUID, req aidto.ChatRequest, ipAddress, appVersion string) (*aidto.ChatResponse, error)

	// Available models
	GetAvailableModels(providerName string) []string
}

// ── Implementation ────────────────────────────────────────────────────────────

type aiService struct {
	repo   airepo.AIRepository
	encKey []byte
}

// New creates an AIService.
// jwtSecret is used to derive the AES-256 key for credentials at rest.
func New(repo airepo.AIRepository, jwtSecret string) AIService {
	return &aiService{
		repo:   repo,
		encKey: crypto.DeriveKey(jwtSecret),
	}
}

// ── Provider management ───────────────────────────────────────────────────────

func (s *aiService) SaveProvider(ctx context.Context, projectID uuid.UUID, req aidto.SaveProviderRequest) (*aimodel.AIProvider, error) {
	if req.ProviderName == "" {
		return nil, fmt.Errorf("provider_name is required")
	}
	if !isSupportedProvider(req.ProviderName) {
		return nil, aierrors.ErrUnsupportedProvider
	}

	p := &aimodel.AIProvider{
		ID:               uuid.New(),
		ProjectID:        projectID,
		ProviderName:     req.ProviderName,
		Enabled:          req.Enabled,
		BaseURL:          req.BaseURL,
		OrgID:            req.OrgID,
		ProjectField:     req.ProjectField,
		DefaultModel:     req.DefaultModel,
		Temperature:      req.Temperature,
		MaxTokens:        req.MaxTokens,
		TimeoutSeconds:   req.TimeoutSeconds,
		RetryCount:       req.RetryCount,
		StreamingEnabled: req.StreamingEnabled,
	}

	// Apply defaults
	if p.Temperature == 0 {
		p.Temperature = 0.7
	}
	if p.MaxTokens == 0 {
		p.MaxTokens = 1024
	}
	if p.TimeoutSeconds == 0 {
		p.TimeoutSeconds = 30
	}

	// Encrypt the API key only if one was provided. If empty, the ON CONFLICT
	// clause in the repo preserves the existing encrypted key.
	if req.APIKey != "" {
		enc, err := crypto.Encrypt(s.encKey, req.APIKey)
		if err != nil {
			return nil, fmt.Errorf("encrypt api key: %w", err)
		}
		p.APIKeyEncrypted = enc
	}

	if err := s.repo.UpsertProvider(ctx, p); err != nil {
		return nil, err
	}
	// Re-fetch to get server-set fields (created_at, updated_at, health_status…)
	out, _, err := s.repo.GetProvider(ctx, projectID, req.ProviderName)
	if err != nil {
		return nil, err
	}
	return out, nil
}

func (s *aiService) GetProvider(ctx context.Context, projectID uuid.UUID, providerName string) (*aimodel.AIProvider, error) {
	p, found, err := s.repo.GetProvider(ctx, projectID, providerName)
	if err != nil {
		return nil, err
	}
	if !found {
		return nil, aierrors.ErrProviderNotFound
	}
	return p, nil
}

func (s *aiService) ListProviders(ctx context.Context, projectID uuid.UUID) ([]*aimodel.AIProvider, error) {
	return s.repo.ListProviders(ctx, projectID)
}

func (s *aiService) UpdateProviderStatus(ctx context.Context, projectID uuid.UUID, providerName string, enabled bool) error {
	_, found, err := s.repo.GetProvider(ctx, projectID, providerName)
	if err != nil {
		return err
	}
	if !found {
		return aierrors.ErrProviderNotFound
	}
	return s.repo.UpdateProviderStatus(ctx, projectID, providerName, enabled)
}

func (s *aiService) DeleteProvider(ctx context.Context, projectID uuid.UUID, providerName string) error {
	_, found, err := s.repo.GetProvider(ctx, projectID, providerName)
	if err != nil {
		return err
	}
	if !found {
		return aierrors.ErrProviderNotFound
	}
	return s.repo.DeleteProvider(ctx, projectID, providerName)
}

func (s *aiService) TestProviderConnection(ctx context.Context, projectID uuid.UUID, providerName string) (*aiclient.HealthResult, error) {
	p, found, err := s.repo.GetProviderWithKey(ctx, projectID, providerName)
	if err != nil {
		return nil, err
	}
	if !found {
		return nil, aierrors.ErrProviderNotFound
	}
	client, err := s.buildClient(p)
	if err != nil {
		return nil, err
	}
	ctx2, cancel := context.WithTimeout(ctx, time.Duration(p.TimeoutSeconds)*time.Second)
	defer cancel()
	result, err := client.TestConnection(ctx2)
	if err != nil {
		_ = s.repo.UpdateProviderHealth(ctx, projectID, providerName, false, 0, "")
		return nil, err
	}
	_ = s.repo.UpdateProviderHealth(ctx, projectID, providerName, result.Healthy, result.LatencyMs, result.ProviderVersion)
	return result, nil
}

// ── Usage limits ──────────────────────────────────────────────────────────────

func (s *aiService) SaveLimits(ctx context.Context, projectID uuid.UUID, req aidto.SaveLimitsRequest) (*aimodel.AIUsageLimits, error) {
	lim := &aimodel.AIUsageLimits{
		ID:                 uuid.New(),
		DailyTokenLimit:    req.DailyTokenLimit,
		WeeklyTokenLimit:   req.WeeklyTokenLimit,
		MonthlyTokenLimit:  req.MonthlyTokenLimit,
		RequestLimit:       req.RequestLimit,
		StreamingLimit:     req.StreamingLimit,
		ImageLimit:         req.ImageLimit,
		AudioLimit:         req.AudioLimit,
		EmbeddingLimit:     req.EmbeddingLimit,
	}
	if err := s.repo.UpsertLimits(ctx, projectID, lim); err != nil {
		return nil, err
	}
	out, _, err := s.repo.GetLimits(ctx, projectID)
	return out, err
}

func (s *aiService) GetLimits(ctx context.Context, projectID uuid.UUID) (*aimodel.AIUsageLimits, error) {
	lim, found, err := s.repo.GetLimits(ctx, projectID)
	if err != nil {
		return nil, err
	}
	if !found {
		// Return zero-valued limits (all unlimited) when not configured yet
		return &aimodel.AIUsageLimits{ProjectID: projectID}, nil
	}
	return lim, nil
}

func (s *aiService) GetUsageSummary(ctx context.Context, projectID uuid.UUID) (*aimodel.AIUsageSummary, error) {
	summary, err := s.repo.GetUsageSummary(ctx, projectID)
	if err != nil {
		return nil, err
	}
	// Populate limit caps from usage limits
	lim, _, err := s.repo.GetLimits(ctx, projectID)
	if err != nil {
		return summary, nil // limits not configured — return raw usage
	}
	if lim != nil {
		summary.Daily.TokenLimit = lim.DailyTokenLimit
		summary.Daily.RequestLimit = lim.RequestLimit
		summary.Weekly.TokenLimit = lim.WeeklyTokenLimit
		summary.Monthly.TokenLimit = lim.MonthlyTokenLimit
	}
	return summary, nil
}

// ── Usage logs ────────────────────────────────────────────────────────────────

func (s *aiService) ListUsageLogs(ctx context.Context, projectID uuid.UUID, f aidto.UsageLogFilter) ([]*aimodel.AIUsageLog, int, error) {
	return s.repo.ListUsageLogs(ctx, projectID, f)
}

// ── Analytics ─────────────────────────────────────────────────────────────────

func (s *aiService) GetAnalytics(ctx context.Context, projectID uuid.UUID, period string) (*aimodel.AIAnalytics, error) {
	since := analyticsStart(period)
	return s.repo.GetAnalytics(ctx, projectID, since)
}

// ── Chat gateway ──────────────────────────────────────────────────────────────

// Chat is the core SDK operation. It:
//  1. Validates the request.
//  2. Selects and loads the correct provider (decrypts its API key).
//  3. Enforces usage limits.
//  4. Calls the provider.
//  5. Logs the result to ai_usage_logs.
//  6. Returns the normalised response.
func (s *aiService) Chat(ctx context.Context, projectID uuid.UUID, req aidto.ChatRequest, ipAddress, appVersion string) (*aidto.ChatResponse, error) {
	// 1. Validate
	if len(req.Messages) == 0 {
		return nil, aierrors.ErrMissingMessages
	}
	for _, m := range req.Messages {
		role := strings.ToLower(m.Role)
		if role != "system" && role != "user" && role != "assistant" {
			return nil, aierrors.ErrInvalidRole
		}
		if strings.TrimSpace(m.Content) == "" {
			return nil, aierrors.ErrMissingContent
		}
	}

	// 2. Select provider
	providerName := strings.ToLower(strings.TrimSpace(req.Provider))
	if providerName == "" {
		// Pick the first enabled provider for this project
		providers, err := s.repo.ListProviders(ctx, projectID)
		if err != nil || len(providers) == 0 {
			return nil, aierrors.ErrProviderNotFound
		}
		for _, p := range providers {
			if p.Enabled {
				providerName = p.ProviderName
				break
			}
		}
		if providerName == "" {
			return nil, aierrors.ErrProviderDisabled
		}
	}

	p, found, err := s.repo.GetProviderWithKey(ctx, projectID, providerName)
	if err != nil {
		return nil, err
	}
	if !found {
		return nil, aierrors.ErrProviderNotFound
	}
	if !p.Enabled {
		return nil, aierrors.ErrProviderDisabled
	}
	if p.APIKeyEncrypted == "" && providerName != "ollama" {
		return nil, aierrors.ErrProviderAPIKeyNotSet
	}

	// 3. Enforce limits
	if err := s.enforceLimits(ctx, projectID); err != nil {
		return nil, err
	}

	// 4. Build client and make request
	client, err := s.buildClient(p)
	if err != nil {
		return nil, err
	}

	model := strings.TrimSpace(req.Model)
	if model == "" {
		model = p.DefaultModel
	}

	temp := p.Temperature
	if req.Temperature != nil {
		temp = *req.Temperature
	}
	maxTok := p.MaxTokens
	if req.MaxTokens != nil {
		maxTok = *req.MaxTokens
	}

	msgs := make([]aiclient.Message, len(req.Messages))
	for i, m := range req.Messages {
		msgs[i] = aiclient.Message{Role: m.Role, Content: m.Content}
	}

	clientReq := aiclient.ChatRequest{
		Model:       model,
		Messages:    msgs,
		Temperature: temp,
		MaxTokens:   maxTok,
	}

	start := time.Now()
	chatResp, chatErr := client.Chat(ctx, clientReq)
	latencyMs := int(time.Since(start).Milliseconds())

	// 5. Log outcome regardless of success/failure
	logEntry := &aimodel.AIUsageLog{
		ID:         uuid.New(),
		ProjectID:  projectID,
		Provider:   providerName,
		Model:      model,
		LatencyMs:  latencyMs,
		UserID:     req.UserID,
		IPAddress:  ipAddress,
		AppVersion: appVersion,
	}
	if chatErr != nil {
		logEntry.Success = false
		logEntry.ErrorMessage = chatErr.Error()
		slog.Warn("ai: provider request failed",
			"project_id", projectID,
			"provider", providerName,
			"model", model,
			"latency_ms", latencyMs,
			"error", chatErr.Error(),
		)
	} else {
		logEntry.Success = true
		logEntry.TokensIn = chatResp.TokensIn
		logEntry.TokensOut = chatResp.TokensOut
		logEntry.TotalTokens = chatResp.TotalTokens
		slog.Info("ai: provider request success",
			"project_id", projectID,
			"provider", providerName,
			"model", chatResp.Model,
			"tokens_in", chatResp.TokensIn,
			"tokens_out", chatResp.TokensOut,
			"latency_ms", latencyMs,
		)
	}
	if logErr := s.repo.InsertUsageLog(ctx, logEntry); logErr != nil {
		slog.Error("ai: failed to insert usage log", "error", logErr)
	}

	if chatErr != nil {
		return nil, chatErr
	}

	// 6. Build response (never expose provider credentials)
	return &aidto.ChatResponse{
		Provider:    providerName,
		Model:       chatResp.Model,
		Message:     aidto.ChatMessage{Role: chatResp.Role, Content: chatResp.Content},
		TokensIn:    chatResp.TokensIn,
		TokensOut:   chatResp.TokensOut,
		TotalTokens: chatResp.TotalTokens,
		LatencyMs:   latencyMs,
	}, nil
}

// ── Available models ──────────────────────────────────────────────────────────

func (s *aiService) GetAvailableModels(providerName string) []string {
	return aimodel.DefaultModels[providerName]
}

// ── Internal helpers ──────────────────────────────────────────────────────────

// buildClient decrypts the provider API key and returns the appropriate Provider client.
func (s *aiService) buildClient(p *aimodel.AIProvider) (aiclient.Provider, error) {
	var apiKey string
	if p.APIKeyEncrypted != "" {
		var err error
		apiKey, err = crypto.Decrypt(s.encKey, p.APIKeyEncrypted)
		if err != nil {
			return nil, fmt.Errorf("decrypt provider api key: %w", err)
		}
	}
	return aiclient.NewProvider(aiclient.Config{
		ProviderName:   p.ProviderName,
		APIKey:         apiKey,
		BaseURL:        p.BaseURL,
		OrgID:          p.OrgID,
		ProjectField:   p.ProjectField,
		TimeoutSeconds: p.TimeoutSeconds,
	})
}

// enforceLimits checks daily/weekly/monthly token and request caps.
func (s *aiService) enforceLimits(ctx context.Context, projectID uuid.UUID) error {
	lim, found, err := s.repo.GetLimits(ctx, projectID)
	if err != nil || !found {
		return nil // no limits configured → allow all
	}

	now := time.Now().UTC()
	dayStart := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.UTC)
	weekStart := dayStart.AddDate(0, 0, -int(now.Weekday()))
	monthStart := time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, time.UTC)

	if lim.DailyTokenLimit > 0 {
		used, err := s.repo.CountTokensSince(ctx, projectID, dayStart)
		if err == nil && used >= lim.DailyTokenLimit {
			return aierrors.ErrDailyTokenLimitExceeded
		}
	}
	if lim.WeeklyTokenLimit > 0 {
		used, err := s.repo.CountTokensSince(ctx, projectID, weekStart)
		if err == nil && used >= lim.WeeklyTokenLimit {
			return aierrors.ErrWeeklyTokenLimitExceeded
		}
	}
	if lim.MonthlyTokenLimit > 0 {
		used, err := s.repo.CountTokensSince(ctx, projectID, monthStart)
		if err == nil && used >= lim.MonthlyTokenLimit {
			return aierrors.ErrMonthlyTokenLimitExceeded
		}
	}
	if lim.RequestLimit > 0 {
		reqs, err := s.repo.CountRequestsSince(ctx, projectID, dayStart)
		if err == nil && reqs >= lim.RequestLimit {
			return aierrors.ErrDailyRequestLimitExceeded
		}
	}
	return nil
}

func analyticsStart(period string) time.Time {
	now := time.Now().UTC()
	switch period {
	case "7d":
		return now.AddDate(0, 0, -7)
	case "30d":
		return now.AddDate(0, 0, -30)
	case "90d":
		return now.AddDate(0, 0, -90)
	default: // "24h"
		return now.Add(-24 * time.Hour)
	}
}

func isSupportedProvider(name string) bool {
	for _, p := range aimodel.SupportedProviders {
		if p == name {
			return true
		}
	}
	return false
}

// Ensure errors package is referenced (for future use)
var _ = errors.New
