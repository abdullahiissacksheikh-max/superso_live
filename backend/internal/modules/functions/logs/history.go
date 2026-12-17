package logs

import (
	"context"
	"database/sql"
	"errors"
	"sort"
	"time"

	"github.com/google/uuid"
	"superso.io/core/internal/modules/functions/accounting"
)

func resourceColumn(kind string) string {
	switch kind {
	case "build":
		return "build_id"
	case "execution":
		return "execution_id"
	case "deployment":
		return "deployment_id"
	}
	return ""
}
func pool(kind string) string {
	if kind == "deployment" {
		return "readiness"
	}
	return kind
}
func terminalLease(state string) bool {
	switch state {
	case "succeeded", "failed", "timed_out", "canceled", "uncertain":
		return true
	}
	return false
}
func terminalParent(kind, state string) bool {
	switch kind {
	case "build":
		return state == "succeeded" || state == "failed" || state == "timed_out" || state == "canceled"
	case "execution":
		return state == "succeeded" || state == "failed" || state == "timed_out" || state == "canceled" || state == "dead_letter"
	case "deployment":
		return state == "ready" || state == "active" || state == "superseded" || state == "failed" || state == "canceled"
	}
	return false
}
func lockedResource(ctx context.Context, tx *sql.Tx, p Principal, fid, rid uuid.UUID, kind string) (string, string, bool, error) {
	if p.ProjectID == uuid.Nil || p.DeveloperID == uuid.Nil || fid == uuid.Nil || rid == uuid.Nil {
		return "", "", false, ErrNotFound
	}
	var env, state string
	err := tx.QueryRowContext(ctx, `SELECT environment::text FROM projects WHERE id=$1 AND developer_id=$2 FOR SHARE`, p.ProjectID, p.DeveloperID).Scan(&env)
	if errors.Is(err, sql.ErrNoRows) {
		return "", "", false, ErrNotFound
	}
	if err != nil {
		return "", "", false, err
	}
	if env != "development" && env != "production" {
		return "", "", false, ErrUnavailable
	}
	table := map[string]string{"build": "functions_builds", "execution": "functions_executions", "deployment": "functions_deployments"}[kind]
	if table == "" {
		return "", "", false, ErrInvalid
	}
	// Normalize absent/foreign ancestry without taking resource row locks. The
	// same ancestry is checked again under row locks after quota acquisition.
	var exists bool
	if err = tx.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM functions_functions f JOIN `+table+` r ON r.function_id=f.id AND r.project_id=f.project_id AND r.environment=f.environment WHERE f.project_id=$1 AND f.environment=$2 AND f.id=$3 AND f.state!='deleted' AND r.id=$4)`, p.ProjectID, env, fid, rid).Scan(&exists); err != nil {
		return "", "", false, err
	}
	if !exists {
		return "", "", false, ErrNotFound
	}
	// Native ledger writers may hold a shared project lock and quota before
	// updating a resource/lease. Take quota now, before any such row lock, so
	// a log GET cannot invert that order. Missing quota is unknown, never zero.
	if err = (accounting.Ledger{}).LockScope(ctx, tx, accounting.Scope{ProjectID: p.ProjectID, Environment: env}, false); err != nil {
		return "", "", false, ErrUnavailable
	}
	err = tx.QueryRowContext(ctx, `SELECT state FROM functions_functions WHERE project_id=$1 AND environment=$2 AND id=$3 FOR SHARE`, p.ProjectID, env, fid).Scan(&state)
	if errors.Is(err, sql.ErrNoRows) || err == nil && state == "deleted" {
		return "", "", false, ErrNotFound
	}
	if err != nil {
		return "", "", false, err
	}
	incomplete := "false"
	if kind != "deployment" {
		incomplete = "logs_incomplete"
	}
	var missing bool
	err = tx.QueryRowContext(ctx, `SELECT state,`+incomplete+` FROM `+table+` WHERE project_id=$1 AND environment=$2 AND function_id=$3 AND id=$4 FOR SHARE`, p.ProjectID, env, fid, rid).Scan(&state, &missing)
	if errors.Is(err, sql.ErrNoRows) {
		return "", "", false, ErrNotFound
	}
	return env, state, missing, err
}

func loadHistory(ctx context.Context, tx *sql.Tx, scope Scope, parentClosed, missing bool, clock time.Time) (history, error) {
	h := history{jobs: map[uuid.UUID]job{}, leases: map[uuid.UUID]lease{}, closed: parentClosed, incomplete: missing}
	var build, execution, deployment any
	switch scope.Kind {
	case "build":
		build = scope.ResourceID
	case "execution":
		execution = scope.ResourceID
	case "deployment":
		deployment = scope.ResourceID
	default:
		return h, ErrInvalid
	}
	col := resourceColumn(scope.Kind)
	// #nosec G202 -- only package constants, placeholders or quoted identifiers are concatenated; values are bound
	rows, err := tx.QueryContext(ctx, `SELECT j.id,j.created_at,j.state,j.generation,j.attempt_count,j.worker_id,j.lease_id,j.attempt_id,j.lease_expires_at,coalesce(j.project_id=$2 AND j.environment=$3 AND j.function_id=$4 AND j.kind=$5 AND j.build_id IS NOT DISTINCT FROM $6::uuid AND j.execution_id IS NOT DISTINCT FROM $7::uuid AND j.deployment_id IS NOT DISTINCT FROM $8::uuid,false) FROM functions_jobs j WHERE j.`+col+`=$1 ORDER BY j.created_at,j.id LIMIT 10001 FOR SHARE`, scope.ResourceID, scope.Principal.ProjectID, scope.Environment, scope.FunctionID, pool(scope.Kind), build, execution, deployment)
	if err != nil {
		return h, err
	}
	ordered := []job{}
	for rows.Next() {
		var j job
		var valid bool
		if err = rows.Scan(&j.id, &j.created, &j.state, &j.generation, &j.attempts, &j.worker, &j.currentLease, &j.attempt, &j.expiry, &valid); err != nil {
			rows.Close()
			return h, err
		}
		if !valid || j.created.IsZero() || j.created.After(clock) || j.generation < 0 || j.attempts < 0 || (scope.Kind != "execution" && j.attempt.Valid) || len(ordered) >= maxHistory {
			rows.Close()
			return h, ErrUnavailable
		}
		switch j.state {
		case "queued", "leased", "running", "retry_wait", "terminal":
		default:
			rows.Close()
			return h, ErrUnavailable
		}
		ordered = append(ordered, j)
		h.jobs[j.id] = j
		if j.state != "terminal" {
			h.closed = false
		}
	}
	err = rows.Err()
	rows.Close()
	if err != nil {
		return h, err
	}
	// A later job while an older job remains writable could append behind an
	// already-issued bookmark. That producer graph has no safe read ordering.
	for i, j := range ordered {
		if i < len(ordered)-1 && j.state != "terminal" {
			return h, ErrUnavailable
		}
	}
	// #nosec G202 -- only package constants, placeholders or quoted identifiers are concatenated; values are bound
	rows, err = tx.QueryContext(ctx, `SELECT l.id,l.job_id,l.worker_id,l.generation,l.state,l.leased_at,l.finished_at,l.logs_closed_at,l.logs_incomplete,l.execution_attempt_id,
 coalesce(j.lease_id=l.id AND j.worker_id=l.worker_id AND j.generation=l.generation,false),
 coalesce(l.project_id=$2 AND l.environment=$3 AND l.kind=$4 AND w.pool=l.kind AND l.execution_id IS NOT DISTINCT FROM $5::uuid AND (($4='execution' AND a.id IS NOT NULL AND a.project_id=$2 AND a.environment=$3 AND a.execution_id=$5 AND a.worker_id=l.worker_id AND a.lease_generation=l.generation) OR ($4!='execution' AND l.execution_attempt_id IS NULL)),false)
 FROM functions_job_leases l JOIN functions_jobs j ON j.id=l.job_id LEFT JOIN functions_workers w ON w.id=l.worker_id LEFT JOIN functions_attempts a ON a.id=l.execution_attempt_id WHERE j.`+col+`=$1 ORDER BY j.created_at,j.id,l.generation,l.id LIMIT 10001 FOR SHARE OF l`, scope.ResourceID, scope.Principal.ProjectID, scope.Environment, pool(scope.Kind), execution)
	if err != nil {
		return h, err
	}
	byJob := map[uuid.UUID][]lease{}
	for rows.Next() {
		var l lease
		var valid, current bool
		if err = rows.Scan(&l.id, &l.job, &l.worker, &l.generation, &l.state, &l.leased, &l.finished, &l.closed, &l.incomplete, &l.attempt, &current, &valid); err != nil {
			rows.Close()
			return h, err
		}
		j, ok := h.jobs[l.job]
		if !valid || !ok || len(h.leases) >= maxHistory || l.generation < 1 || l.leased.IsZero() || l.leased.After(clock) || l.closed.Valid != l.incomplete.Valid {
			rows.Close()
			return h, ErrUnavailable
		}
		if terminalLease(l.state) {
			if !l.closed.Valid || !l.finished.Valid || l.closed.Time.Before(l.leased) || l.closed.Time.After(clock) || l.finished.Time.Before(l.leased) || l.finished.Time.After(clock) {
				rows.Close()
				return h, ErrUnavailable
			}
		} else if l.state == "leased" || l.state == "running" {
			if !current || l.closed.Valid || l.finished.Valid || j.state == "terminal" {
				rows.Close()
				return h, ErrUnavailable
			}
			h.closed = false
		} else {
			rows.Close()
			return h, ErrUnavailable
		}
		if l.incomplete.Valid && l.incomplete.Bool {
			h.incomplete = true
		}
		h.leases[l.id] = l
		byJob[l.job] = append(byJob[l.job], l)
	}
	err = rows.Err()
	rows.Close()
	if err != nil {
		return h, err
	}
	for _, ls := range byJob {
		for i, l := range ls {
			if i < len(ls)-1 && (!terminalLease(l.state) || ls[i+1].leased.Before(l.closed.Time)) {
				return h, ErrUnavailable
			}
		}
	}
	if scope.Kind == "execution" {
		var attempts int
		if err := tx.QueryRowContext(ctx, `SELECT attempt_count FROM functions_executions WHERE project_id=$1 AND environment=$2 AND function_id=$3 AND id=$4`, scope.Principal.ProjectID, scope.Environment, scope.FunctionID, scope.ResourceID).Scan(&attempts); err != nil || attempts != len(h.leases) {
			return h, ErrUnavailable
		}
	}
	var previousClose time.Time
	for _, j := range ordered {
		ls := byJob[j.id]
		if len(ls) == 0 {
			// Absence is only a pristine stream with no evidence of assignment.
			// A consumed counter/pointer is missing physical history, not closure.
			if j.generation != 0 || j.attempts != 0 || j.worker.Valid || j.currentLease.Valid || j.attempt.Valid || j.expiry.Valid || j.state == "leased" || j.state == "running" {
				return h, ErrUnavailable
			}
			continue
		}
		last := ls[len(ls)-1]
		// Generation can advance beyond the final lease during terminal fencing.
		// Attempt consumption cannot disappear, and counters cannot regress below
		// immutable physical history. No fabricated zero usage/closed lease.
		if j.generation < last.generation || j.attempts != len(ls) {
			return h, ErrUnavailable
		}
		if j.currentLease.Valid {
			pointed, ok := h.leases[j.currentLease.UUID]
			if !ok || pointed.job != j.id || (j.worker.Valid && j.worker.UUID != pointed.worker) {
				return h, ErrUnavailable
			}
		}
		if j.attempt.Valid {
			found := false
			for _, l := range ls {
				if l.attempt.Valid && l.attempt.UUID == j.attempt.UUID {
					found = true
				}
			}
			if !found {
				return h, ErrUnavailable
			}
		}
		if !previousClose.IsZero() && ls[0].leased.Before(previousClose) {
			return h, ErrUnavailable
		}
		if last.closed.Valid {
			previousClose = last.closed.Time
		}
	}
	return h, nil
}
func less(a, b position) bool {
	if !a.JobTime.Equal(b.JobTime) {
		return a.JobTime.Before(b.JobTime)
	}
	if a.JobID != b.JobID {
		return a.JobID.String() < b.JobID.String()
	}
	if a.Generation != b.Generation {
		return a.Generation < b.Generation
	}
	if a.LeaseID != b.LeaseID {
		return a.LeaseID.String() < b.LeaseID.String()
	}
	if a.Sequence != b.Sequence {
		return a.Sequence < b.Sequence
	}
	return a.ChunkID.String() < b.ChunkID.String()
}
func loadChunks(ctx context.Context, tx *sql.Tx, scope Scope, h history, snapshot time.Time) ([]chunk, bool, error) {
	condition := "c." + resourceColumn(scope.Kind) + "=$1"
	if scope.Kind == "execution" {
		condition = "c.attempt_id IN (SELECT id FROM functions_attempts WHERE execution_id=$1)"
	}
	// Parent and lease references are independent FKs. Include either claiming
	// this stream, then validate both, so a mislabelled row cannot disappear
	// behind a parent-only filter and manufacture an empty complete response.
	condition = "(" + condition + " OR c.lease_id IN (SELECT l.id FROM functions_job_leases l JOIN functions_jobs j ON j.id=l.job_id WHERE j." + resourceColumn(scope.Kind) + "=$1))"
	// #nosec G202 -- only package constants, placeholders or quoted identifiers are concatenated; values are bound
	rows, err := tx.QueryContext(ctx, `SELECT c.id,c.project_id,c.environment,c.build_id,c.deployment_id,c.attempt_id,c.object_id,c.sequence,c.sha256,c.truncated,c.lease_id,c.created_at,o.size_bytes,
 coalesce(o.project_id=c.project_id AND o.environment=c.environment AND o.kind='log' AND o.state='verified' AND o.sha256=c.sha256 AND o.sha256 ~ '^[a-f0-9]{64}$' AND o.size_bytes BETWEEN 0 AND 65536 AND o.storage_key!='' AND length(o.storage_key)<=512 AND o.storage_charge_state='charged' AND o.storage_charged_bytes=o.size_bytes AND o.storage_charged_at<=clock_timestamp() AND o.storage_released_at IS NULL AND (o.manifest_sha256 IS NULL OR o.manifest_sha256 ~ '^[a-f0-9]{64}$'),false)
 FROM functions_log_chunks c LEFT JOIN functions_objects o ON o.id=c.object_id WHERE `+condition+` AND c.created_at<=$2 LIMIT 10001 FOR SHARE OF c`, scope.ResourceID, snapshot)
	if err != nil {
		return nil, false, err
	}
	chunks := []chunk{}
	truncated := h.incomplete
	streamBytes := map[uuid.UUID]int64{}
	for rows.Next() {
		var c chunk
		var pid uuid.UUID
		var env string
		var build, dep, attempt uuid.NullUUID
		var size sql.NullInt64
		var objectValid bool
		if err = rows.Scan(&c.id, &pid, &env, &build, &dep, &attempt, &c.object, &c.sequence, &c.sha, &c.truncated, &c.lease, &c.created, &size, &objectValid); err != nil {
			rows.Close()
			return nil, false, err
		}
		l, ok := h.leases[c.lease]
		j := h.jobs[l.job]
		valid := objectValid && size.Valid && ok && pid == scope.Principal.ProjectID && env == scope.Environment && c.sequence >= 0 && c.sequence <= maxSafeSequence && !c.created.IsZero() && !c.created.Before(l.leased)
		switch scope.Kind {
		case "build":
			valid = valid && build.Valid && build.UUID == scope.ResourceID && !dep.Valid && !attempt.Valid
		case "deployment":
			valid = valid && dep.Valid && dep.UUID == scope.ResourceID && !build.Valid && !attempt.Valid
		case "execution":
			valid = valid && !build.Valid && !dep.Valid && attempt.Valid && l.attempt.Valid && attempt.UUID == l.attempt.UUID
		}
		if !valid || len(chunks) >= maxHistory || l.closed.Valid && c.created.After(l.closed.Time) {
			rows.Close()
			return nil, false, ErrUnavailable
		}
		streamBytes[c.lease] += size.Int64
		if streamBytes[c.lease] > maxStream {
			rows.Close()
			return nil, false, ErrUnavailable
		}
		c.pos = position{true, j.created, j.id, l.generation, l.id, c.sequence, c.id}
		chunks = append(chunks, c)
		truncated = truncated || c.truncated
	}
	err = rows.Err()
	rows.Close()
	if err != nil {
		return nil, false, err
	}
	sort.Slice(chunks, func(i, j int) bool { return less(chunks[i].pos, chunks[j].pos) })
	// Monotonic ingestion within a physical stream is required for poll bookmarks;
	// retention may remove rows, but cannot reverse the time of remaining rows.
	previous := map[uuid.UUID]chunk{}
	for _, c := range chunks {
		if old, ok := previous[c.lease]; ok && (c.sequence <= old.sequence || c.created.Before(old.created)) {
			return nil, false, ErrUnavailable
		}
		previous[c.lease] = c
	}
	return chunks, truncated, nil
}
