package analytics

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"github.com/google/uuid"
)

func (s *Store) read(ctx context.Context, p Principal, o Options, metrics bool, fn func(context.Context, *sql.Tx, string, interval, []any) error) error {
	if p.ProjectID == uuid.Nil || p.DeveloperID == uuid.Nil {
		return ErrNotFound
	}
	if s == nil || s.DB == nil {
		return ErrUnavailable
	}
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	tx, e := s.DB.BeginTx(ctx, &sql.TxOptions{Isolation: sql.LevelRepeatableRead})
	if e != nil {
		return ErrUnavailable
	}
	defer tx.Rollback()
	if _, e = tx.ExecContext(ctx, `SET LOCAL statement_timeout='3s'; SET LOCAL work_mem='1MB'`); e != nil {
		return ErrUnavailable
	}
	var env string
	var now time.Time
	e = tx.QueryRowContext(ctx, `SELECT p.environment::text,clock_timestamp() FROM projects p WHERE p.id=$1 AND p.developer_id=$2 AND p.status='active' AND NOT p.is_archived AND NOT EXISTS(SELECT 1 FROM functions_operations op WHERE op.project_id=p.id AND op.kind='internal_project_delete') FOR SHARE OF p`, p.ProjectID, p.DeveloperID).Scan(&env, &now)
	if errors.Is(e, sql.ErrNoRows) {
		return ErrNotFound
	}
	if e != nil {
		return ErrUnavailable
	}
	b, e := bounds(o, now)
	if e != nil {
		return e
	}
	if o.FunctionID != nil {
		var exists bool
		e = tx.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM functions_functions WHERE id=$1 AND project_id=$2 AND environment=$3)`, o.FunctionID, p.ProjectID, env).Scan(&exists)
		if e != nil {
			return ErrUnavailable
		}
		if !exists {
			return ErrNotFound
		}
	}
	var start, floor time.Time
	e = tx.QueryRowContext(ctx, `SELECT covered_from,retention_floor FROM functions_analytics_coverage WHERE singleton AND version=1 AND EXISTS(SELECT 1 FROM schema_migrations WHERE name='functions_008_analytics_events')`).Scan(&start, &floor)
	// Coverage is checked on the same exact event grid as the query. A bound
	// one nanosecond before aµs coverage boundary cannot include an older event.
	if e != nil || b.sqlFrom.Before(start) || b.sqlFrom.Before(floor) || b.sqlFrom.Before(ceilMicro(now.Add(-32*24*time.Hour))) {
		return ErrUnavailable
	}
	args := []any{p.ProjectID, env, b.sqlFrom, b.sqlTo}
	filter := ""
	if o.FunctionID != nil {
		args = append(args, *o.FunctionID)
		filter = " AND function_id=$5"
	}
	unknown := `kind='physical_unknown'`
	if metrics {
		unknown += ` AND pool='execution'`
	}
	if !metrics && o.FunctionID != nil {
		unknown = "(" + unknown + `) OR (kind='storage_charge' AND function_id IS NULL)`
	}
	// Unattributed storage affects every function-filtered usage response; do not
	// hide it behind that response's function predicate.
	unknownFilter := filter
	if !metrics && o.FunctionID != nil {
		unknownFilter = " AND (function_id=$5 OR (kind='storage_charge' AND function_id IS NULL))"
	}
	var indeterminate bool
	e = tx.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM functions_analytics_events WHERE project_id=$1 AND environment=$2 AND occurred_at>=$3 AND occurred_at<$4`+unknownFilter+` AND (`+unknown+`))`, args...).Scan(&indeterminate)
	if e != nil || indeterminate {
		return ErrUnavailable
	}
	if e = fn(ctx, tx, filter, b, args); e != nil {
		return e
	}
	if e = tx.Commit(); e != nil {
		return ErrUnavailable
	}
	return nil
}
func (s *Store) Usage(ctx context.Context, p Principal, o Options) (Usage, error) {
	var out Usage
	e := s.read(ctx, p, o, false, func(ctx context.Context, tx *sql.Tx, filter string, b interval, args []any) error {
		out.From = b.from
		out.To = b.to
		e := tx.QueryRowContext(ctx, `SELECT coalesce(sum(quantity) FILTER(WHERE kind='execution_admitted'),0),coalesce(sum(quantity) FILTER(WHERE kind='cpu_ms'),0),coalesce(sum(quantity) FILTER(WHERE kind='memory_mib_ms'),0),coalesce(sum(quantity) FILTER(WHERE kind='storage_charge'),0),coalesce(sum(quantity) FILTER(WHERE kind='broker_call'),0) FROM functions_analytics_events WHERE project_id=$1 AND environment=$2 AND occurred_at>=$3 AND occurred_at<$4`+filter, args...).Scan(&out.ExecutionCount, &out.CPUMS, &out.MemoryMiBMS, &out.StorageBytes, &out.BrokerCalls)
		if e != nil || out.ExecutionCount < 0 || out.CPUMS < 0 || out.MemoryMiBMS < 0 || out.StorageBytes < 0 || out.BrokerCalls < 0 {
			return ErrUnavailable
		}
		return nil
	})
	if e != nil {
		return Usage{}, e
	}
	return out, nil
}
func (s *Store) Metrics(ctx context.Context, p Principal, o Options) (Metrics, error) {
	var out Metrics
	e := s.read(ctx, p, o, true, func(ctx context.Context, tx *sql.Tx, filter string, b interval, args []any) error {
		out.From = b.from
		out.To = b.to
		out.Buckets = []Bucket{}
		index := map[time.Time]int{}
		for at := b.from.Truncate(time.Hour); at.Before(b.to); at = at.Add(time.Hour) {
			if len(out.Buckets) >= 745 {
				return ErrInvalid
			}
			index[at] = len(out.Buckets)
			out.Buckets = append(out.Buckets, Bucket{At: at})
		}
		// #nosec G202 -- only package constants, placeholders or quoted identifiers are concatenated; values are bound
		rows, e := tx.QueryContext(ctx, `SELECT date_trunc('hour',occurred_at AT TIME ZONE 'UTC') AT TIME ZONE 'UTC',coalesce(sum(quantity) FILTER(WHERE kind='execution_terminal' AND outcome='succeeded'),0),coalesce(sum(quantity) FILTER(WHERE kind='execution_terminal' AND outcome='failed'),0),coalesce(sum(quantity) FILTER(WHERE kind='execution_terminal' AND outcome='timed_out'),0),percentile_disc(0.95) WITHIN GROUP(ORDER BY quantity) FILTER(WHERE kind='queue_wait_ms'),percentile_disc(0.95) WITHIN GROUP(ORDER BY quantity) FILTER(WHERE kind='duration_ms' AND pool='execution') FROM functions_analytics_events WHERE project_id=$1 AND environment=$2 AND occurred_at>=$3 AND occurred_at<$4`+filter+` AND kind IN ('execution_terminal','queue_wait_ms','duration_ms') GROUP BY 1 ORDER BY 1`, args...)
		if e != nil {
			return ErrUnavailable
		}
		defer rows.Close()
		for rows.Next() {
			var bucket Bucket
			var queue, duration sql.NullInt64
			if e = rows.Scan(&bucket.At, &bucket.Success, &bucket.Failed, &bucket.TimedOut, &queue, &duration); e != nil {
				return ErrUnavailable
			}
			bucket.At = bucket.At.UTC()
			n, exists := index[bucket.At]
			if !exists || bucket.Success < 0 || bucket.Failed < 0 || bucket.TimedOut < 0 || (queue.Valid && queue.Int64 < 0) || (duration.Valid && duration.Int64 < 0) {
				return ErrUnavailable
			}
			if queue.Valid {
				v := queue.Int64
				bucket.QueueP95MS = &v
			}
			if duration.Valid {
				v := duration.Int64
				bucket.DurationP95MS = &v
			}
			out.Buckets[n] = bucket
		}
		if rows.Err() != nil {
			return ErrUnavailable
		}
		return nil
	})
	if e != nil {
		return Metrics{}, e
	}
	return out, nil
}

// Prune is an internal explicit maintenance operation, never a GET side effect.
// The durable floor advances BEFORE bounded deletion in the same transaction;
// readers cannot claim known coverage over any samples that have been removed.
func (s *Store) Prune(ctx context.Context, limit int) (int64, error) {
	if s == nil || s.DB == nil {
		return 0, ErrUnavailable
	}
	if limit < 1 || limit > 10000 {
		return 0, ErrInvalid
	}
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	tx, e := s.DB.BeginTx(ctx, nil)
	if e != nil {
		return 0, ErrUnavailable
	}
	defer tx.Rollback()
	var cutoff time.Time
	e = tx.QueryRowContext(ctx, `UPDATE functions_analytics_coverage SET retention_floor=greatest(retention_floor,covered_from,clock_timestamp()-interval '32 days') WHERE singleton AND version=1 RETURNING retention_floor`).Scan(&cutoff)
	if e != nil {
		return 0, ErrUnavailable
	}
	result, e := tx.ExecContext(ctx, `WITH doomed AS(SELECT kind,source_id FROM functions_analytics_events WHERE occurred_at<$1 ORDER BY occurred_at,kind,source_id LIMIT $2 FOR UPDATE SKIP LOCKED) DELETE FROM functions_analytics_events e USING doomed d WHERE e.kind=d.kind AND e.source_id=d.source_id`, cutoff, limit)
	if e != nil {
		return 0, ErrUnavailable
	}
	n, e := result.RowsAffected()
	if e != nil || tx.Commit() != nil {
		return 0, ErrUnavailable
	}
	return n, nil
}
