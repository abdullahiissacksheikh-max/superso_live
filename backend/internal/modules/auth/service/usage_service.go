package service

import (
	"context"
	"database/sql"
	"fmt"

	"github.com/google/uuid"
	"superso.io/core/internal/database"
	"superso.io/core/internal/modules/auth/credit"
	"superso.io/core/internal/modules/auth/dto"
	"superso.io/core/internal/modules/auth/model"
)

// UsageService provides authentication usage metrics for a project.
type UsageService interface {
	GetUsage(ctx context.Context, projectID, developerID uuid.UUID) (*dto.UsageResponse, error)
	GetCreditUsage(ctx context.Context, projectID, developerID uuid.UUID) (*dto.CreditUsageResponse, error)
	GetMetrics(ctx context.Context, projectID, developerID uuid.UUID, period string) (*dto.UsageMetricsResponse, error)
	// SMSAdmin returns the limit and ledger manager only to the project owner.
	SMSAdmin(ctx context.Context, projectID, developerID uuid.UUID) (*credit.Manager, error)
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
		`SELECT COUNT(*) FROM auth_users WHERE project_id = $1 AND deleted_at IS NULL AND `+model.IdentityVerifiedSQL,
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

// GetCreditUsage exposes only this project's ledger counters to its owner.
// Package and account-wide remaining balance are withheld for accounts shared
// with other projects, which may belong to a different developer.
func (s *usageService) GetCreditUsage(ctx context.Context, projectID, developerID uuid.UUID) (*dto.CreditUsageResponse, error) {
	if err := s.projectRepo.assertOwnership(ctx, projectID, developerID); err != nil {
		return nil, err
	}
	out := &dto.CreditUsageResponse{Provider: "hormuud", SendReady: false, Accounts: []dto.ProjectCreditUsage{}}
	rows, err := s.db.QueryContext(ctx, `SELECT a.id,a.currency,(a.enabled AND l.enabled),l.day_cap,
		(SELECT COUNT(*)>1 FROM auth_sms_credit_project_limits x WHERE x.account_id=a.id AND x.enabled),
		COALESCE((SELECT SUM(r.credits) FILTER(WHERE r.state='confirmed') FROM auth_sms_credit_reservations r WHERE r.account_id=a.id AND r.project_id=l.project_id),0),
		COALESCE((SELECT SUM(r.credits) FILTER(WHERE r.state='reserved') FROM auth_sms_credit_reservations r WHERE r.account_id=a.id AND r.project_id=l.project_id),0),
		COALESCE((SELECT SUM(r.credits) FILTER(WHERE r.state='uncertain') FROM auth_sms_credit_reservations r WHERE r.account_id=a.id AND r.project_id=l.project_id),0),
		COALESCE((SELECT SUM(r.credits) FILTER(WHERE r.state='released') FROM auth_sms_credit_reservations r WHERE r.account_id=a.id AND r.project_id=l.project_id),0),
		COALESCE((SELECT SUM(r.credits) FROM auth_sms_credit_reservations r WHERE r.account_id=a.id AND r.project_id=l.project_id AND r.state<>'released' AND r.created_at>=NOW()-INTERVAL '24 hours'),0),
		(SELECT MIN(p.expires_at) FROM auth_sms_credit_packages p WHERE p.account_id=a.id AND p.purchased_at<=NOW() AND p.expires_at>NOW())
		FROM auth_sms_credit_project_limits l JOIN auth_sms_credit_accounts a ON a.id=l.account_id
		WHERE l.project_id=$1 AND a.provider='hormuud' ORDER BY a.created_at,a.id`, projectID)
	if err != nil {
		return nil, fmt.Errorf("usageService.GetCreditUsage: %w", err)
	}
	defer rows.Close()
	for rows.Next() {
		var row dto.ProjectCreditUsage
		var cap sql.NullInt64
		var expiry sql.NullTime
		if err = rows.Scan(&row.AccountID, &row.Currency, &row.Enabled, &cap, &row.SharedAccount, &row.ProjectConfirmedCredits, &row.ProjectReservedCredits, &row.ProjectUncertainCredits, &row.ProjectReleasedCredits, &row.ProjectDailyUsedCredits, &expiry); err != nil {
			return nil, fmt.Errorf("usageService.GetCreditUsage scan: %w", err)
		}
		if cap.Valid {
			v := cap.Int64
			row.ProjectDailyCap = &v
		}
		if expiry.Valid {
			v := expiry.Time
			row.NextExpiry = &v
		}
		out.Accounts = append(out.Accounts, row)
	}
	if err = rows.Err(); err != nil {
		return nil, err
	}
	out.Configured = len(out.Accounts) > 0
	return out, nil
}
