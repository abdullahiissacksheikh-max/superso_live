package service

import (
	"context"
	"time"

	"github.com/google/uuid"
	"superso.io/core/internal/modules/database/model"
	"superso.io/core/internal/modules/database/repository"
)

// OverviewService aggregates statistics for the Database Overview page.
type OverviewService interface {
	Get(ctx context.Context, projectID uuid.UUID) (*model.OverviewStats, error)
}

type overviewService struct {
	collRepo  repository.CollectionRepository
	docRepo   repository.DocumentRepository
	indexRepo repository.IndexRepository
	usageRepo repository.UsageRepository
}

func NewOverviewService(
	collRepo repository.CollectionRepository,
	docRepo repository.DocumentRepository,
	indexRepo repository.IndexRepository,
	usageRepo repository.UsageRepository,
) OverviewService {
	return &overviewService{
		collRepo:  collRepo,
		docRepo:   docRepo,
		indexRepo: indexRepo,
		usageRepo: usageRepo,
	}
}

func (s *overviewService) Get(ctx context.Context, projectID uuid.UUID) (*model.OverviewStats, error) {
	stats := &model.OverviewStats{}

	// Collection count
	collCount, err := s.collRepo.CountAll(ctx, projectID)
	if err == nil {
		stats.CollectionCount = collCount
	}

	// Document count + storage
	docCount, err := s.docRepo.CountAll(ctx, projectID)
	if err == nil {
		stats.DocumentCount = docCount
	}
	sizeBytes, err := s.docRepo.SumSizeBytes(ctx, projectID)
	if err == nil {
		stats.StorageBytes = sizeBytes
	}

	// Index counts
	idxTotal, _ := s.indexRepo.CountAll(ctx, projectID)
	idxActive, _ := s.indexRepo.CountActive(ctx, projectID)
	stats.IndexCount = idxTotal
	stats.ActiveIndexCount = idxActive

	// Today's usage
	today, err := s.usageRepo.GetToday(ctx, projectID)
	if err == nil && today != nil {
		stats.ReadsToday = today.Reads
		stats.WritesToday = today.Writes
		stats.DeletesToday = today.Deletes
		stats.RequestsToday = today.Requests
		stats.BandwidthToday = today.BandwidthBytes
		stats.ErrorsToday = today.Errors
		if today.Requests > 0 {
			stats.AvgQueryMs = today.TotalMs / today.Requests
		}
	}

	// Top collections (by document count)
	cols, err := s.collRepo.List(ctx, projectID, nil)
	if err == nil {
		for i, c := range cols {
			if i >= 10 {
				break
			}
			stats.TopCollections = append(stats.TopCollections, model.CollectionStat{
				Path:          c.Path,
				Name:          c.Name,
				DocumentCount: c.DocumentCount,
				SizeBytes:     c.SizeBytes,
			})
		}
	}

	// 30-day trend
	from := time.Now().UTC().AddDate(0, 0, -29).Truncate(24 * time.Hour)
	to := time.Now().UTC()
	rows, err := s.usageRepo.GetRange(ctx, projectID, from, to)
	if err == nil {
		for _, r := range rows {
			stats.DailyTrend = append(stats.DailyTrend, model.DailyPoint{
				Date:    r.Date.Format("2006-01-02"),
				Reads:   r.Reads,
				Writes:  r.Writes,
				Deletes: r.Deletes,
				Errors:  r.Errors,
			})
		}
	}

	return stats, nil
}
