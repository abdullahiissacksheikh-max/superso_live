package service

import (
	"context"
	"log/slog"
	"time"

	"github.com/google/uuid"
	"superso.io/core/internal/modules/database/model"
	"superso.io/core/internal/modules/database/repository"
)

// UsageService tracks database usage metrics.
type UsageService interface {
	Track(ctx context.Context, projectID uuid.UUID, reads, writes, deletes, queries, bytes, errs, ms int64, actorType model.ActorType) error
	GetToday(ctx context.Context, projectID uuid.UUID) (*model.UsageDaily, error)
	GetRange(ctx context.Context, projectID uuid.UUID, from, to time.Time) ([]*model.UsageDaily, error)
}

// SettingsService manages per-project database configuration.
type SettingsService interface {
	Get(ctx context.Context, projectID uuid.UUID) (*model.Settings, error)
	Update(ctx context.Context, projectID uuid.UUID, updates map[string]interface{}) (*model.Settings, error)
}

// ── UsageService ──────────────────────────────────────────────────────────────

type usageService struct {
	usageRepo    repository.UsageRepository
	settingsRepo repository.SettingsRepository
}

func NewUsageService(usageRepo repository.UsageRepository, settingsRepo repository.SettingsRepository) UsageService {
	return &usageService{usageRepo: usageRepo, settingsRepo: settingsRepo}
}

func (s *usageService) Track(ctx context.Context, projectID uuid.UUID, reads, writes, deletes, queries, bytes, errs, ms int64, actorType model.ActorType) error {
	err := s.usageRepo.Increment(ctx, projectID, reads, writes, deletes, queries, bytes, errs, ms, actorType)
	if err != nil {
		slog.Warn("usage increment failed", "error", err)
	}
	return err
}

func (s *usageService) GetToday(ctx context.Context, projectID uuid.UUID) (*model.UsageDaily, error) {
	return s.usageRepo.GetToday(ctx, projectID)
}

func (s *usageService) GetRange(ctx context.Context, projectID uuid.UUID, from, to time.Time) ([]*model.UsageDaily, error) {
	return s.usageRepo.GetRange(ctx, projectID, from, to)
}

// ── SettingsService ───────────────────────────────────────────────────────────

type settingsServiceImpl struct {
	repo repository.SettingsRepository
}

func NewSettingsServiceImpl(repo repository.SettingsRepository) SettingsService {
	return &settingsServiceImpl{repo: repo}
}

func (s *settingsServiceImpl) Get(ctx context.Context, projectID uuid.UUID) (*model.Settings, error) {
	return s.repo.Get(ctx, projectID)
}

func (s *settingsServiceImpl) Update(ctx context.Context, projectID uuid.UUID, updates map[string]interface{}) (*model.Settings, error) {
	current, err := s.repo.Get(ctx, projectID)
	if err != nil {
		return nil, err
	}
	current.ProjectID = projectID

	if v, ok := updates["default_id_type"].(string); ok {
		current.DefaultIDType = model.IDType(v)
	}
	if v, ok := updates["max_document_size_kb"].(float64); ok {
		current.MaxDocumentSizeKB = int(v)
	}
	if v, ok := updates["max_collection_size"].(float64); ok {
		current.MaxCollectionSize = int(v)
	}
	if v, ok := updates["audit_enabled"].(bool); ok {
		current.AuditEnabled = v
	}
	if v, ok := updates["history_enabled"].(bool); ok {
		current.HistoryEnabled = v
	}
	if v, ok := updates["history_max_versions"].(float64); ok {
		current.HistoryMaxVersions = int(v)
	}
	if v, ok := updates["realtime_enabled"].(bool); ok {
		current.RealtimeEnabled = v
	}
	if v, ok := updates["offline_enabled"].(bool); ok {
		current.OfflineEnabled = v
	}

	return s.repo.Upsert(ctx, current)
}
