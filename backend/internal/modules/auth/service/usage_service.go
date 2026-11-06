package service

import (
	"context"
	"fmt"

	"github.com/google/uuid"
	"superso.io/core/internal/database"
	"superso.io/core/internal/modules/auth/dto"
)

// UsageService provides authentication usage metrics for a project.
type UsageService interface {
	GetUsage(ctx context.Context, projectID, developerID uuid.UUID) (*dto.UsageResponse, error)
}

type usageService struct {
	db          *database.DB
	projectRepo projectOwnershipChecker
}

// NewUsageService constructs a UsageService.
func NewUsageService(db *database.DB, projChecker projectOwnershipChecker) UsageService {
	return &usageService{db: db, projectRepo: projChecker}
}

func (s *usageService) GetUsage(ctx context.Context, projectID, developerID uuid.UUID) (*dto.UsageResponse, error) {
	if err := s.projectRepo.assertOwnership(ctx, projectID, developerID); err != nil {
		return nil, err
	}

	resp := &dto.UsageResponse{
		ProviderBreakdown: make(map[string]int),
	}

	// Total users (non-deleted)
	if err := s.db.QueryRowContext(ctx,
		`SELECT COUNT(*) FROM auth_users WHERE project_id = $1 AND deleted_at IS NULL`,
		projectID,
	).Scan(&resp.TotalUsers); err != nil {
		return nil, fmt.Errorf("usageService.GetUsage total: %w", err)
	}

	// Active users (not disabled, not deleted)
	if err := s.db.QueryRowContext(ctx,
		`SELECT COUNT(*) FROM auth_users WHERE project_id = $1 AND deleted_at IS NULL AND disabled = FALSE`,
		projectID,
	).Scan(&resp.ActiveUsers); err != nil {
		return nil, fmt.Errorf("usageService.GetUsage active: %w", err)
	}

	// Verified users
	if err := s.db.QueryRowContext(ctx,
		`SELECT COUNT(*) FROM auth_users WHERE project_id = $1 AND deleted_at IS NULL AND verified = TRUE`,
		projectID,
	).Scan(&resp.VerifiedUsers); err != nil {
		return nil, fmt.Errorf("usageService.GetUsage verified: %w", err)
	}

	// Disabled users
	if err := s.db.QueryRowContext(ctx,
		`SELECT COUNT(*) FROM auth_users WHERE project_id = $1 AND deleted_at IS NULL AND disabled = TRUE`,
		projectID,
	).Scan(&resp.DisabledUsers); err != nil {
		return nil, fmt.Errorf("usageService.GetUsage disabled: %w", err)
	}

	// Recent signups (last 30 days)
	if err := s.db.QueryRowContext(ctx,
		`SELECT COUNT(*) FROM auth_users WHERE project_id = $1 AND deleted_at IS NULL AND created_at >= NOW() - INTERVAL '30 days'`,
		projectID,
	).Scan(&resp.RecentSignups); err != nil {
		return nil, fmt.Errorf("usageService.GetUsage recent_signups: %w", err)
	}

	// Active sessions (non-expired)
	if err := s.db.QueryRowContext(ctx,
		`SELECT COUNT(*) FROM auth_sessions
		 WHERE project_id = $1 AND revoked_at IS NULL AND (expires_at IS NULL OR expires_at > NOW())
           AND (idle_timeout_minutes=0 OR last_seen_at + idle_timeout_minutes * INTERVAL '1 minute' > NOW())`,
		projectID,
	).Scan(&resp.TotalSessions); err != nil {
		return nil, fmt.Errorf("usageService.GetUsage sessions: %w", err)
	}

	// Provider breakdown
	rows, err := s.db.QueryContext(ctx,
		`SELECT provider, COUNT(*) FROM auth_users WHERE project_id = $1 AND deleted_at IS NULL GROUP BY provider`,
		projectID,
	)
	if err != nil {
		return nil, fmt.Errorf("usageService.GetUsage breakdown: %w", err)
	}
	defer rows.Close()
	for rows.Next() {
		var provider string
		var count int
		if err := rows.Scan(&provider, &count); err != nil {
			return nil, fmt.Errorf("usageService.GetUsage breakdown scan: %w", err)
		}
		resp.ProviderBreakdown[provider] = count
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("usageService.GetUsage breakdown rows: %w", err)
	}

	return resp, nil
}
