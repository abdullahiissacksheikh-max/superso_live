package airepository

import (
	"context"
	"database/sql"
	"errors"
	aierrors "superso.io/core/internal/modules/ai/errors"
	aimodel "superso.io/core/internal/modules/ai/model"
	"time"
)

// ReserveUsage commits the request before dispatch. Lock only admission,
// never an external round trip. A project with token caps cannot spend the
// same remaining capacity while another provider outcome is unknown.
func (r *aiRepo) ReserveUsage(ctx context.Context, l *aimodel.AIUsageLog) error {
	tx, err := r.db.BeginTx(ctx, &sql.TxOptions{Isolation: sql.LevelReadCommitted})
	if err != nil {
		return err
	}
	defer tx.Rollback()
	var day, week, month, requests int64
	err = tx.QueryRowContext(ctx, `SELECT daily_token_limit,weekly_token_limit,monthly_token_limit,request_limit FROM ai_usage_limits WHERE project_id=$1 FOR UPDATE`, l.ProjectID).Scan(&day, &week, &month, &requests)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return err
	}
	var now time.Time
	if err = tx.QueryRowContext(ctx, "SELECT clock_timestamp()").Scan(&now); err != nil {
		return err
	}
	now = now.UTC()
	today := now.Truncate(24 * time.Hour)
	if requests > 0 {
		var used int64
		if err = tx.QueryRowContext(ctx, "SELECT (SELECT count(*) FROM ai_usage_logs WHERE project_id=$1 AND created_at >= $2)+(SELECT count(*) FROM ai_chat_admissions WHERE project_id=$1 AND created_at >= $2)", l.ProjectID, today).Scan(&used); err != nil {
			return err
		}
		if used >= requests {
			return aierrors.ErrDailyRequestLimitExceeded
		}
	}
	for _, cap := range []struct {
		max    int64
		start  time.Time
		denied error
	}{
		{day, today, aierrors.ErrDailyTokenLimitExceeded},
		{week, today.AddDate(0, 0, -int(today.Weekday())), aierrors.ErrWeeklyTokenLimitExceeded},
		{month, today.AddDate(0, 0, 1-today.Day()), aierrors.ErrMonthlyTokenLimitExceeded},
	} {
		if cap.max <= 0 {
			continue
		}
		var used int64
		var held bool
		if err = tx.QueryRowContext(ctx, `SELECT COALESCE(sum(GREATEST(total_tokens,0)),0),
 EXISTS(SELECT 1 FROM ai_chat_admissions WHERE project_id=$1 AND created_at >= $2)
 OR COALESCE(bool_or(error_message='gateway token usage unconfirmed'),false)
 FROM ai_usage_logs WHERE project_id=$1 AND created_at >= $2`, l.ProjectID, cap.start).Scan(&used, &held); err != nil {
			return err
		}
		if held || used >= cap.max {
			return cap.denied
		}
	}
	_, err = tx.ExecContext(ctx, `INSERT INTO ai_chat_admissions(id,project_id,provider,model,user_id,ip_address,app_version,created_at) VALUES($1,$2,$3,$4,$5,$6,$7,$8)`, l.ID, l.ProjectID, l.Provider, l.Model, l.UserID, l.IPAddress, l.AppVersion, now)
	if err != nil {
		return err
	}
	return tx.Commit()
}

func (r *aiRepo) FinishUsage(ctx context.Context, l *aimodel.AIUsageLog) error {
	if l.TokensIn < 0 || l.TokensOut < 0 || l.TotalTokens < 0 || l.TotalTokens < l.TokensIn || l.TotalTokens-l.TokensIn < l.TokensOut {
		return errors.New("invalid token counts")
	}
	message := l.ErrorMessage
	if l.TotalTokens == 0 && l.Success {
		message = "gateway token usage unconfirmed"
	}
	result, err := r.db.ExecContext(ctx, `WITH admitted AS (
 DELETE FROM ai_chat_admissions WHERE id=$1 AND project_id=$2 RETURNING *
 )
 INSERT INTO ai_usage_logs(id,project_id,provider,model,user_id,ip_address,app_version,created_at,
 tokens_in,tokens_out,total_tokens,cost_usd,latency_ms,success,error_message)
 SELECT id,project_id,provider,model,user_id,ip_address,app_version,created_at,$3,$4,$5,$6,$7,$8,$9 FROM admitted`,
		l.ID, l.ProjectID, l.TokensIn, l.TokensOut, l.TotalTokens, l.CostUSD, l.LatencyMs, l.Success, message)
	if err != nil {
		return err
	}
	if n, err := result.RowsAffected(); err != nil || n != 1 {
		return errors.New("AI admission unavailable")
	}
	return nil
}
