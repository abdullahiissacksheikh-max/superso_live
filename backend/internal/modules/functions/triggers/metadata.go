package triggers

import (
	"context"
	"database/sql"
	"errors"
	"github.com/google/uuid"
	"time"
)

func (s *Store) CreateTrigger(ctx context.Context, p Principal, fid, key uuid.UUID, r Create) (Trigger, error) {
	candidate := Trigger{Name: r.Name, Type: r.Type, Enabled: r.Enabled, EventType: r.EventType, ResourceFilter: r.ResourceFilter, InputTemplate: r.InputTemplate, HTTPSecretVersionID: r.HTTPSecretVersionID}
	if e := validate(candidate); e != nil {
		return Trigger{}, e
	}
	b, e := s.mutate(ctx, p, fid, uuid.Nil, key, "M39", r, 201, func(ctx context.Context, tx *sql.Tx, env string) (any, error) {
		t := candidate
		t.ID = uuid.New()
		t.ProjectID = p.ProjectID
		t.FunctionID = fid
		t.Environment = env
		t.Revision = 1
		if e := secret(ctx, tx, t); e != nil {
			return nil, e
		}
		if e := s.qualified(ctx, tx, t, nil, nil); e != nil {
			return nil, e
		}
		if _, e := tx.ExecContext(ctx, `INSERT INTO functions_triggers(id,project_id,environment,function_id,name,type,enabled,revision,event_type,resource_filter,input_template,http_secret_version_id,created_at,updated_at) VALUES($1,$2,$3,$4,$5,$6,$7,1,$8,$9,$10,$11,clock_timestamp(),clock_timestamp())`, t.ID, p.ProjectID, env, fid, t.Name, t.Type, t.Enabled, t.EventType, t.ResourceFilter, raw(t.InputTemplate), t.HTTPSecretVersionID); e != nil {
			return nil, e
		}
		return trigger(ctx, tx, p, env, fid, t.ID)
	})
	return decode[Trigger](b, e)
}
func (s *Store) UpdateTrigger(ctx context.Context, p Principal, fid, tid, key uuid.UUID, r Update) (Trigger, error) {
	if r.ExpectedRevision < 1 || (r.Enabled == nil && r.ResourceFilter == nil && len(r.InputTemplate) == 0 && r.HTTPSecretVersionID == nil) {
		return Trigger{}, ErrInvalid
	}
	b, e := s.mutate(ctx, p, fid, tid, key, "M42", r, 200, func(ctx context.Context, tx *sql.Tx, env string) (any, error) {
		t, e := trigger(ctx, tx, p, env, fid, tid)
		if e != nil {
			return nil, e
		}
		if t.Revision != r.ExpectedRevision {
			return nil, ErrConflict
		}
		if r.Enabled != nil {
			t.Enabled = *r.Enabled
		}
		if r.ResourceFilter != nil {
			t.ResourceFilter = r.ResourceFilter
		}
		if len(r.InputTemplate) > 0 {
			t.InputTemplate = r.InputTemplate
		}
		if r.HTTPSecretVersionID != nil {
			t.HTTPSecretVersionID = r.HTTPSecretVersionID
		}
		t.Revision++
		if e = validate(t); e != nil {
			return nil, e
		}
		// A legacy overlapping or revoked version must not prevent disabling.
		if t.Enabled || r.HTTPSecretVersionID != nil {
			if e = secret(ctx, tx, t); e != nil {
				return nil, e
			}
		}
		if e = s.qualified(ctx, tx, t, nil, nil); e != nil {
			return nil, e
		}
		if _, e = tx.ExecContext(ctx, `UPDATE functions_triggers SET enabled=$2,revision=$3,resource_filter=$4,input_template=$5,http_secret_version_id=$6,updated_at=clock_timestamp() WHERE id=$1`, tid, t.Enabled, t.Revision, t.ResourceFilter, raw(t.InputTemplate), t.HTTPSecretVersionID); e != nil {
			return nil, e
		}
		if e = skipPending(ctx, tx, tid, "trigger_revision_changed"); e != nil {
			return nil, e
		}
		return trigger(ctx, tx, p, env, fid, tid)
	})
	return decode[Trigger](b, e)
}
func skipPending(ctx context.Context, tx *sql.Tx, tid uuid.UUID, reason string) error {
	_, e := tx.ExecContext(ctx, `UPDATE functions_deliveries SET state='skipped',reason=$2,next_attempt_at=NULL,updated_at=clock_timestamp() WHERE trigger_id=$1 AND state='pending'`, tid, reason)
	return e
}
func (s *Store) DeleteTrigger(ctx context.Context, p Principal, fid, tid, key uuid.UUID) (Ack, error) {
	b, e := s.mutate(ctx, p, fid, tid, key, "M43", struct{}{}, 200, func(ctx context.Context, tx *sql.Tx, env string) (any, error) {
		if _, e := trigger(ctx, tx, p, env, fid, tid); e != nil {
			return nil, e
		}
		if _, e := tx.ExecContext(ctx, `UPDATE functions_triggers SET enabled=false,revision=revision+1,deleted_at=clock_timestamp(),updated_at=clock_timestamp() WHERE id=$1`, tid); e != nil {
			return nil, e
		}
		if _, e := tx.ExecContext(ctx, `DELETE FROM functions_schedules WHERE trigger_id=$1`, tid); e != nil {
			return nil, e
		}
		if e := skipPending(ctx, tx, tid, "trigger_deleted"); e != nil {
			return nil, e
		}
		return Ack{true}, nil
	})
	return decode[Ack](b, e)
}
func (s *Store) GetTrigger(ctx context.Context, p Principal, fid, tid uuid.UUID) (Trigger, error) {
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	tx, e := s.begin(ctx)
	if e != nil {
		return Trigger{}, e
	}
	defer tx.Rollback()
	env, e := lock(ctx, tx, p, fid, false)
	if e != nil {
		return Trigger{}, e
	}
	t, e := trigger(ctx, tx, p, env, fid, tid)
	if e != nil {
		return t, e
	}
	return t, tx.Commit()
}

const scheduleColumns = `id,project_id,environment,created_at,trigger_id,cron,timezone,overlap,misfire,next_due_at,revision`

func scheduleRow(ctx context.Context, tx *sql.Tx, pid uuid.UUID, env string, tid uuid.UUID) (Schedule, error) {
	var s Schedule
	e := tx.QueryRowContext(ctx, `SELECT `+scheduleColumns+` FROM functions_schedules WHERE project_id=$1 AND environment=$2 AND trigger_id=$3 FOR UPDATE`, pid, env, tid).Scan(&s.ID, &s.ProjectID, &s.Environment, &s.CreatedAt, &s.TriggerID, &s.Cron, &s.Timezone, &s.Overlap, &s.Misfire, &s.NextDueAt, &s.Revision)
	if errors.Is(e, sql.ErrNoRows) {
		return s, ErrNotFound
	}
	return s, e
}
func (s *Store) PutSchedule(ctx context.Context, p Principal, fid, tid, key uuid.UUID, r SchedulePut) (Schedule, error) {
	cron, loc, e := validateSchedule(r)
	if e != nil {
		return Schedule{}, e
	}
	b, e := s.mutate(ctx, p, fid, tid, key, "M44", r, 200, func(ctx context.Context, tx *sql.Tx, env string) (any, error) {
		t, e := trigger(ctx, tx, p, env, fid, tid)
		if e != nil {
			return nil, e
		}
		if t.Type != "schedule" {
			return nil, ErrConflict
		}
		old, e := scheduleRow(ctx, tx, p.ProjectID, env, tid)
		if e != nil && !errors.Is(e, ErrNotFound) {
			return nil, e
		}
		if errors.Is(e, ErrNotFound) {
			if r.ExpectedRevision != 0 {
				return nil, ErrConflict
			}
		} else if old.Revision != r.ExpectedRevision {
			return nil, ErrConflict
		}
		var now time.Time
		if e = tx.QueryRowContext(ctx, `SELECT clock_timestamp()`).Scan(&now); e != nil {
			return nil, e
		}
		next, e := cron.next(ctx, now, loc)
		if e != nil {
			return nil, e
		}
		n := Schedule{ID: old.ID, ProjectID: p.ProjectID, Environment: env, TriggerID: tid, Cron: r.Cron, Timezone: r.Timezone, Overlap: r.Overlap, Misfire: r.Misfire, NextDueAt: next, Revision: r.ExpectedRevision + 1}
		if e = s.qualified(ctx, tx, t, &n, nil); e != nil {
			return nil, e
		}
		if old.ID == uuid.Nil {
			_, e = tx.ExecContext(ctx, `INSERT INTO functions_schedules(project_id,environment,trigger_id,cron,timezone,overlap,misfire,next_due_at,revision,created_at,updated_at) VALUES($1,$2,$3,$4,$5,$6,$7,$8,1,clock_timestamp(),clock_timestamp())`, p.ProjectID, env, tid, r.Cron, r.Timezone, r.Overlap, r.Misfire, next)
		} else {
			_, e = tx.ExecContext(ctx, `UPDATE functions_schedules SET cron=$2,timezone=$3,overlap=$4,misfire=$5,next_due_at=$6,revision=revision+1,updated_at=clock_timestamp() WHERE id=$1`, old.ID, r.Cron, r.Timezone, r.Overlap, r.Misfire, next)
		}
		if e != nil {
			return nil, e
		}
		if e = skipPending(ctx, tx, tid, "schedule_revision_changed"); e != nil {
			return nil, e
		}
		return scheduleRow(ctx, tx, p.ProjectID, env, tid)
	})
	return decode[Schedule](b, e)
}
func (s *Store) GetSchedule(ctx context.Context, p Principal, fid, tid uuid.UUID) (Schedule, error) {
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	tx, e := s.begin(ctx)
	if e != nil {
		return Schedule{}, e
	}
	defer tx.Rollback()
	env, e := lock(ctx, tx, p, fid, false)
	if e != nil {
		return Schedule{}, e
	}
	if _, e = trigger(ctx, tx, p, env, fid, tid); e != nil {
		return Schedule{}, e
	}
	v, e := scheduleRow(ctx, tx, p.ProjectID, env, tid)
	if e != nil {
		return v, e
	}
	return v, tx.Commit()
}
func (s *Store) RemoveSchedule(ctx context.Context, p Principal, fid, tid, key uuid.UUID) (Ack, error) {
	b, e := s.mutate(ctx, p, fid, tid, key, "M46", struct{}{}, 200, func(ctx context.Context, tx *sql.Tx, env string) (any, error) {
		t, e := trigger(ctx, tx, p, env, fid, tid)
		if e != nil {
			return nil, e
		}
		if t.Type != "schedule" {
			return nil, ErrConflict
		}
		if _, e = tx.ExecContext(ctx, `DELETE FROM functions_schedules WHERE trigger_id=$1`, tid); e != nil {
			return nil, e
		}
		if _, e = tx.ExecContext(ctx, `UPDATE functions_triggers SET enabled=false,revision=revision+1,updated_at=clock_timestamp() WHERE id=$1`, tid); e != nil {
			return nil, e
		}
		if e = skipPending(ctx, tx, tid, "schedule_removed"); e != nil {
			return nil, e
		}
		return Ack{true}, nil
	})
	return decode[Ack](b, e)
}
