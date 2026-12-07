package service

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
	"superso.io/core/internal/modules/auth/credit"
	"superso.io/core/internal/modules/auth/dto"
)

var metricPeriods = map[string]time.Duration{"24h": 24 * time.Hour, "7d": 7 * 24 * time.Hour, "30d": 30 * 24 * time.Hour}

func (s *usageService) SMSAdmin(ctx context.Context, projectID, developerID uuid.UUID) (*credit.Manager, error) {
	if err := s.projectRepo.assertOwnership(ctx, projectID, developerID); err != nil {
		return nil, err
	}
	return credit.NewManager(s.db), nil
}

// GetMetrics returns aggregate counts only: no destinations, users or content.
// SMS counts come from the dispatch gate; email counts from delivery logs.
func (s *usageService) GetMetrics(ctx context.Context, projectID, developerID uuid.UUID, period string) (*dto.UsageMetricsResponse, error) {
	if err := s.projectRepo.assertOwnership(ctx, projectID, developerID); err != nil {
		return nil, err
	}
	if period == "" {
		period = "24h"
	}
	window, ok := metricPeriods[period]
	if !ok {
		return nil, fmt.Errorf("%w: period must be 24h, 7d or 30d", credit.ErrInvalid)
	}
	to := time.Now().UTC()
	from := to.Add(-window)
	out := &dto.UsageMetricsResponse{Period: period, From: from, To: to, Sends: []dto.SendMetric{}, OTP: []dto.OTPMetric{}}

	rows, err := s.db.QueryContext(ctx, `
		SELECT channel, provider,
			COUNT(*) FILTER (WHERE outcome='accepted'), COUNT(*) FILTER (WHERE outcome='blocked'),
			COUNT(*) FILTER (WHERE outcome='failed'), COUNT(*) FILTER (WHERE outcome='uncertain'),
			COUNT(*) FILTER (WHERE balance_failure)
		FROM (
			SELECT 'sms' AS channel, provider, CASE WHEN outcome='reserved' THEN 'uncertain' ELSE outcome END AS outcome,
				reason IN ('PROVIDER_ZERO_BALANCE','PROVIDER_INSUFFICIENT_BALANCE') AS balance_failure
			FROM auth_sms_dispatch_events WHERE project_id=$1 AND created_at >= $2
			UNION ALL
			SELECT 'email', provider, CASE WHEN status IN ('sent','delivered') THEN 'accepted' WHEN status='failed' THEN 'failed' ELSE 'uncertain' END, FALSE
			FROM message_logs WHERE project_id=$1 AND message_type='email' AND created_at >= $2
			UNION ALL
			SELECT 'email', COALESCE(NULLIF(provider,''),'unknown'), CASE WHEN status IN ('sent','delivered') THEN 'accepted'
				WHEN status IN ('failed','bounced') THEN 'failed' WHEN status IN ('skipped','unsubscribed') THEN 'blocked' ELSE 'uncertain' END, FALSE
			FROM notification_logs WHERE project_id=$1 AND channel='email' AND created_at >= $2
		) x GROUP BY channel, provider ORDER BY channel, provider`, projectID, from)
	if err != nil {
		return nil, fmt.Errorf("usageService.GetMetrics sends: %w", err)
	}
	defer rows.Close()
	for rows.Next() {
		var m dto.SendMetric
		if err := rows.Scan(&m.Channel, &m.Provider, &m.Accepted, &m.Blocked, &m.Failed, &m.Uncertain, &m.ProviderBalanceFailed); err != nil {
			return nil, fmt.Errorf("usageService.GetMetrics sends scan: %w", err)
		}
		out.Sends = append(out.Sends, m)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("usageService.GetMetrics sends: %w", err)
	}

	// A resend marks the older challenge used at the newer one's created_at;
	// that distinguishes superseded challenges from verified ones.
	otps, err := s.db.QueryContext(ctx, `
		SELECT channel, COUNT(*),
			COUNT(*) FILTER (WHERE used_at IS NOT NULL AND NOT superseded),
			COUNT(*) FILTER (WHERE superseded),
			COUNT(*) FILTER (WHERE used_at IS NULL AND expires_at <= $3),
			COUNT(*) FILTER (WHERE used_at IS NULL AND expires_at > $3),
			COALESCE(SUM(attempts),0)
		FROM (
			SELECT o.channel, o.used_at, o.expires_at, o.attempts,
				o.used_at IS NOT NULL AND EXISTS (SELECT 1 FROM auth_otps n WHERE n.project_id=o.project_id AND n.target=o.target
					AND n.channel=o.channel AND n.purpose=o.purpose AND n.id<>o.id AND n.created_at=o.used_at) AS superseded
			FROM auth_otps o WHERE o.project_id=$1 AND o.created_at >= $2
		) x GROUP BY channel ORDER BY channel`, projectID, from, to)
	if err != nil {
		return nil, fmt.Errorf("usageService.GetMetrics otp: %w", err)
	}
	defer otps.Close()
	for otps.Next() {
		var m dto.OTPMetric
		if err := otps.Scan(&m.Channel, &m.Issued, &m.Verified, &m.Superseded, &m.ExpiredUnverified, &m.Pending, &m.FailedAttempts); err != nil {
			return nil, fmt.Errorf("usageService.GetMetrics otp scan: %w", err)
		}
		out.OTP = append(out.OTP, m)
	}
	if err := otps.Err(); err != nil {
		return nil, fmt.Errorf("usageService.GetMetrics otp: %w", err)
	}
	return out, nil
}
