// Package repository runs the Analytics module's read-only queries against
// the existing per-service event tables. Every query is scoped by
// project_id and bounded by a created_at window; table/column names come
// only from model.Source constants, never from request input.
package repository

import (
	"context"
	"fmt"
	"sync"
	"time"

	"github.com/google/uuid"

	"superso.io/core/internal/database"
	"superso.io/core/internal/modules/analytics/model"
)

// Repository reads analytics data.
type Repository interface {
	// Series returns per-bucket event counts of one source.
	Series(ctx context.Context, src model.Source, projectID uuid.UUID, r model.Range) ([]model.SeriesPoint, error)
	// Activity returns up to limit newest rows of one source (optionally only
	// successes or failures), newest first.
	Activity(ctx context.Context, src model.Source, projectID uuid.UUID, r model.Range, outcome string, limit int) ([]model.ActivityRow, error)
	// EndUsers returns end-user counts for the range.
	EndUsers(ctx context.Context, projectID uuid.UUID, r model.Range) (model.EndUserStats, error)
	// TimezoneSupported reports whether PostgreSQL knows the zone name
	// (Go accepts some names, e.g. "Local", that PostgreSQL rejects).
	TimezoneSupported(ctx context.Context, name string) (bool, error)
}

type repo struct {
	db      *database.DB
	tzCache sync.Map // zone name → bool
}

// New constructs a PostgreSQL-backed Repository.
func New(db *database.DB) Repository { return &repo{db: db} }

func (r *repo) TimezoneSupported(ctx context.Context, name string) (bool, error) {
	if v, ok := r.tzCache.Load(name); ok {
		return v.(bool), nil
	}
	var ok bool
	if err := r.db.QueryRowContext(ctx,
		`SELECT EXISTS (SELECT 1 FROM pg_timezone_names WHERE name = $1)`, name).Scan(&ok); err != nil {
		return false, fmt.Errorf("analytics.TimezoneSupported: %w", err)
	}
	r.tzCache.Store(name, ok)
	return ok, nil
}

// bucketExpr returns the SQL bucket-start expression and its extra args
// (numbered from $4).
//
//   - day:  local midnight → absolute instant (DST-aware calendar days).
//   - hour: the instant minus its local minutes/seconds. Computed in absolute
//     time, so the two wall-clock 01:00 hours of a DST fall-back stay
//     separate buckets, and :30/:45 offset zones get local hour starts.
func bucketExpr(rg model.Range) (string, []interface{}) {
	if rg.Bucket == model.BucketHour {
		return `created_at - make_interval(
			mins => extract(minute FROM created_at AT TIME ZONE $4::text)::int,
			secs => extract(second FROM created_at AT TIME ZONE $4::text))`, []interface{}{rg.TimezoneName}
	}
	return `(date_trunc('day', created_at AT TIME ZONE $4::text) AT TIME ZONE $4::text)`, []interface{}{rg.TimezoneName}
}

func where(src model.Source) string {
	w := "project_id = $1 AND created_at >= $2 AND created_at < $3"
	if src.Filter != "" {
		w += " AND (" + src.Filter + ")"
	}
	return w
}

func outcomeCounts(src model.Source) string {
	if !src.OutcomeTracked() {
		return "0::bigint, 0::bigint"
	}
	return fmt.Sprintf("COUNT(*) FILTER (WHERE %s), COUNT(*) FILTER (WHERE %s)", src.SuccessExpr, src.FailureExpr)
}

func (r *repo) Series(ctx context.Context, src model.Source, projectID uuid.UUID, rg model.Range) ([]model.SeriesPoint, error) {
	if !src.Available() {
		return nil, fmt.Errorf("analytics: source %s has no table", src.Service)
	}
	bucket, extra := bucketExpr(rg)
	q := fmt.Sprintf(`
		SELECT %s AS bucket, COUNT(*), %s
		FROM %s
		WHERE %s
		GROUP BY 1
		ORDER BY 1`, bucket, outcomeCounts(src), src.Table, where(src))
	args := append([]interface{}{projectID, rg.From, rg.To}, extra...)
	rows, err := r.db.QueryContext(ctx, q, args...)
	if err != nil {
		return nil, fmt.Errorf("analytics.Series %s: %w", src.Service, err)
	}
	defer rows.Close()
	var out []model.SeriesPoint
	for rows.Next() {
		var p model.SeriesPoint
		if err := rows.Scan(&p.Bucket, &p.Events, &p.Successes, &p.Failures); err != nil {
			return nil, fmt.Errorf("analytics.Series %s scan: %w", src.Service, err)
		}
		p.Bucket = p.Bucket.UTC()
		out = append(out, p)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("analytics.Series %s rows: %w", src.Service, err)
	}
	return out, nil
}

func (r *repo) Activity(ctx context.Context, src model.Source, projectID uuid.UUID, rg model.Range, outcome string, limit int) ([]model.ActivityRow, error) {
	if !src.Available() {
		return nil, fmt.Errorf("analytics: source %s has no table", src.Service)
	}
	outcomeExpr := "'" + model.OutcomeNotTracked + "'"
	if src.OutcomeTracked() {
		outcomeExpr = fmt.Sprintf("CASE WHEN %s THEN '%s' WHEN %s THEN '%s' ELSE '%s' END",
			src.SuccessExpr, model.OutcomeSuccess, src.FailureExpr, model.OutcomeFailure, model.OutcomeOther)
	}
	detail := "''"
	if src.DetailExpr != "" {
		detail = "COALESCE(" + src.DetailExpr + ", '')"
	}
	w := where(src)
	switch outcome {
	case model.OutcomeSuccess:
		w += " AND (" + src.SuccessExpr + ")"
	case model.OutcomeFailure:
		w += " AND (" + src.FailureExpr + ")"
	}
	q := fmt.Sprintf(`
		SELECT id::text, created_at, COALESCE(%s, ''), %s, %s
		FROM %s
		WHERE %s
		ORDER BY created_at DESC, id DESC
		LIMIT $4`, src.ActionExpr, detail, outcomeExpr, src.Table, w)
	rows, err := r.db.QueryContext(ctx, q, projectID, rg.From, rg.To, limit)
	if err != nil {
		return nil, fmt.Errorf("analytics.Activity %s: %w", src.Service, err)
	}
	defer rows.Close()
	var out []model.ActivityRow
	for rows.Next() {
		a := model.ActivityRow{Service: src.Service}
		if err := rows.Scan(&a.ID, &a.OccurredAt, &a.Action, &a.Detail, &a.Outcome); err != nil {
			return nil, fmt.Errorf("analytics.Activity %s scan: %w", src.Service, err)
		}
		a.OccurredAt = a.OccurredAt.UTC()
		out = append(out, a)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("analytics.Activity %s rows: %w", src.Service, err)
	}
	return out, nil
}

func (r *repo) EndUsers(ctx context.Context, projectID uuid.UUID, rg model.Range) (model.EndUserStats, error) {
	var s model.EndUserStats
	if err := r.db.QueryRowContext(ctx,
		`SELECT COUNT(DISTINCT user_id) FROM auth_activity
		 WHERE project_id = $1 AND created_at >= $2 AND created_at < $3`,
		projectID, rg.From, rg.To).Scan(&s.Active); err != nil {
		return s, fmt.Errorf("analytics.EndUsers active: %w", err)
	}
	if err := r.db.QueryRowContext(ctx,
		`SELECT COUNT(*) FROM auth_users
		 WHERE project_id = $1 AND created_at >= $2 AND created_at < $3`,
		projectID, rg.From, rg.To).Scan(&s.New); err != nil {
		return s, fmt.Errorf("analytics.EndUsers new: %w", err)
	}
	return s, nil
}

// QueryTimeout bounds one analytics request.
const QueryTimeout = 15 * time.Second
