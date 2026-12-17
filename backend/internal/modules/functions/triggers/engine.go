package triggers

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"github.com/google/uuid"
	"superso.io/core/internal/modules/functions/triggerauthority"
	"time"
)

// Internal methods are called only by the separately authenticated dedicated
// scheduler. They accept no application principal, service credential or source.
func (s *Store) internal(ctx context.Context, tx *sql.Tx, pid, fid uuid.UUID) (Principal, string, error) {
	var p Principal
	p.ProjectID = pid
	if e := tx.QueryRowContext(ctx, `SELECT developer_id FROM projects WHERE id=$1`, pid).Scan(&p.DeveloperID); e != nil {
		return p, "", e
	}
	env, e := lock(ctx, tx, p, fid, true)
	return p, env, e
}
func eventID(tid uuid.UUID, due time.Time) uuid.UUID {
	return uuid.NewSHA1(uuid.NameSpaceOID, []byte("superso.functions.schedule/1:"+tid.String()+":"+due.UTC().Format(time.RFC3339Nano)))
}
func delivery(ctx context.Context, tx *sql.Tx, t Trigger, event Event, due *time.Time, state, reason string) (uuid.UUID, bool, error) {
	snap, e := json.Marshal(t)
	if e != nil {
		return uuid.Nil, false, e
	}
	canonical, e := json.Marshal(struct {
		Event Event
		Due   *time.Time
	}{event, due})
	if e != nil {
		return uuid.Nil, false, e
	}
	var id uuid.UUID
	// A schedule occurrence has a stable delivery identity before the SQL
	// transaction. This UUID is an identifier only, never a bearer credential.
	deliveryID := uuid.New()
	if due != nil && t.Type == "schedule" {
		deliveryID = uuid.NewSHA1(uuid.NameSpaceOID, []byte("superso.functions.schedule.delivery/1:"+t.ID.String()+":"+event.EventID.String()))
	}
	e = tx.QueryRowContext(ctx, `INSERT INTO functions_deliveries(id,project_id,environment,trigger_id,event_id,payload_hash,scheduled_at,state,reason,trigger_revision,trigger_snapshot,created_at,updated_at) VALUES($11,$1,$2,$3,$4,$5,$6,$7,nullif($8,''),$9,$10,clock_timestamp(),clock_timestamp()) ON CONFLICT(trigger_id,event_id) DO NOTHING RETURNING id`, t.ProjectID, t.Environment, t.ID, event.EventID, hash(canonical), due, state, reason, t.Revision, snap, deliveryID).Scan(&id)
	if errors.Is(e, sql.ErrNoRows) {
		return uuid.Nil, false, nil
	}
	return id, true, e
}
func (s *Store) admit(ctx context.Context, tx *sql.Tx, t Trigger, id uuid.UUID, event Event, due *time.Time, schedule *Schedule) error {
	if s.Admission == nil || s.Qualifier == nil {
		return ErrUnavailable
	}
	if e := s.qualified(ctx, tx, t, schedule, &event); e != nil {
		return e
	}
	out, e := s.Admission.Admit(ctx, tx, AdmissionRequest{t, id, event, due})
	if e != nil {
		return e
	}
	if out.ID == uuid.Nil {
		return ErrUnavailable
	}
	// A qualified hook cannot return a disconnected demonstration execution.
	var durable bool
	e = tx.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM functions_executions e JOIN functions_jobs j ON j.execution_id=e.id JOIN functions_reservations r ON r.execution_id=e.id WHERE e.id=$1 AND e.project_id=$2 AND e.environment=$3 AND e.function_id=$4 AND e.actor_type='trigger' AND e.state='queued' AND j.kind='execution' AND j.state='queued' AND r.kind='execution' AND r.settled_at IS NULL)`, out.ID, t.ProjectID, t.Environment, t.FunctionID).Scan(&durable)
	if e != nil {
		return e
	}
	if !durable {
		return ErrUnavailable
	}
	if t.Type == "event" && s.documentAdapter() != nil {
		return s.verifyDocumentAdmission(ctx, tx, t, id, event, out.ID)
	}
	if _, native := s.Admission.(*NativeAdmission); native {
		proof, err := triggerauthority.Read(ctx, tx, triggerauthority.Scope{ProjectID: t.ProjectID, Environment: t.Environment, FunctionID: t.FunctionID, ExecutionID: out.ID})
		if err != nil || proof.DeliveryID != id {
			return ErrUnavailable
		}
		return nil
	}
	// Non-native Admission fixtures are unit simulations of the pre011 contract;
	// current native production admission always writes its immutable proof atomically.
	_, e = tx.ExecContext(ctx, `UPDATE functions_deliveries SET execution_id=$2,state='admitted',attempts=attempts+1,next_attempt_at=NULL,updated_at=clock_timestamp() WHERE id=$1 AND state='pending'`, id, out.ID)
	return e
}

// TickSchedule coalesces downtime to one latest physical occurrence within5min;
// old missed ranges get a bounded representative skipped record. Delivery,
// qualified execution admission and cursor advance share one SQL transaction.
func (s *Store) TickSchedule(ctx context.Context, pid, fid, tid uuid.UUID) (bool, error) {
	if s == nil || s.Admission == nil || s.Qualifier == nil {
		return false, ErrUnavailable
	}
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	tx, e := s.begin(ctx)
	if e != nil {
		return false, e
	}
	defer tx.Rollback()
	p, env, e := s.internal(ctx, tx, pid, fid)
	if e != nil {
		return false, e
	}
	t, e := trigger(ctx, tx, p, env, fid, tid)
	if e != nil {
		return false, e
	}
	if t.Type != "schedule" || !t.Enabled {
		return false, ErrConflict
	}
	schedule, e := scheduleRow(ctx, tx, pid, env, tid)
	if e != nil {
		return false, e
	}
	var now time.Time
	if e = tx.QueryRowContext(ctx, `SELECT clock_timestamp()`).Scan(&now); e != nil {
		return false, e
	}
	if schedule.NextDueAt.After(now) {
		return false, tx.Commit()
	}
	c, loc, e := validateSchedule(SchedulePut{schedule.Cron, schedule.Timezone, schedule.Overlap, schedule.Misfire, schedule.Revision})
	if e != nil {
		return false, ErrUnavailable
	}
	latest, e := c.latest(ctx, now, schedule.NextDueAt, loc)
	if e != nil {
		return false, e
	}
	next, e := c.next(ctx, now, loc)
	if e != nil {
		return false, e
	}
	event := Event{EventID: eventID(tid, latest), Type: "schedule.tick", SchemaVersion: 1, OccurredAt: latest}
	if e = s.qualified(ctx, tx, t, &schedule, &event); e != nil {
		return false, e
	}
	if latest.After(schedule.NextDueAt) {
		old := schedule.NextDueAt
		_, _, e = delivery(ctx, tx, t, Event{EventID: eventID(tid, old), Type: "schedule.tick", SchemaVersion: 1, OccurredAt: old}, &old, "skipped", "coalesced_to_latest")
		if e != nil {
			return false, e
		}
	}
	state, reason := "pending", ""
	if latest.Before(now.Add(-5 * time.Minute)) {
		state, reason = "skipped", "misfire_expired"
	}
	if schedule.Overlap == "skip" {
		var live bool
		if e = tx.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM functions_deliveries d JOIN functions_executions e ON e.id=d.execution_id WHERE d.trigger_id=$1 AND e.state IN ('queued','leased','running','retry_wait'))`, tid).Scan(&live); e != nil {
			return false, e
		}
		if live {
			state, reason = "skipped", "overlap"
		}
	}
	id, created, e := delivery(ctx, tx, t, event, &latest, state, reason)
	if e != nil {
		return false, e
	}
	if created && state == "pending" {
		if e = s.admit(ctx, tx, t, id, event, &latest, &schedule); e != nil {
			return false, e
		}
	}
	if _, e = tx.ExecContext(ctx, `UPDATE functions_schedules SET last_due_at=$2,next_due_at=$3,updated_at=clock_timestamp() WHERE id=$1`, schedule.ID, latest, next); e != nil {
		return false, e
	}
	if e = tx.Commit(); e != nil {
		return false, e
	}
	return created, nil
}

// ConsumeDelivery consumes immutable deliveries created by the existing
// orchestration.DispatchOutbox. That dispatcher is durable metadata ingestion;
// no execution occurs until this current qualified producer/admission boundary.
func (s *Store) ConsumeDelivery(ctx context.Context, id uuid.UUID) (bool, error) {
	if s == nil || s.Qualifier == nil || s.Admission == nil {
		return false, ErrUnavailable
	}
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	tx, e := s.begin(ctx)
	if e != nil {
		return false, e
	}
	defer tx.Rollback()
	var pid, fid, tid uuid.UUID
	e = tx.QueryRowContext(ctx, `SELECT d.project_id,t.function_id,t.id FROM functions_deliveries d JOIN functions_triggers t ON t.id=d.trigger_id WHERE d.id=$1`, id).Scan(&pid, &fid, &tid)
	if errors.Is(e, sql.ErrNoRows) {
		return false, ErrNotFound
	}
	if e != nil {
		return false, e
	}
	p, env, e := s.internal(ctx, tx, pid, fid)
	if e != nil {
		return false, e
	}
	t, e := trigger(ctx, tx, p, env, fid, tid)
	if e != nil {
		return false, e
	}
	var state string
	var revision int64
	var snapshot []byte
	var eventID uuid.UUID
	var payloadHash string
	var attempts int
	var created time.Time
	var retryAt sql.NullTime
	e = tx.QueryRowContext(ctx, `SELECT state,trigger_revision,trigger_snapshot,event_id,payload_hash,attempts,created_at,next_attempt_at FROM functions_deliveries WHERE id=$1 AND project_id=$2 AND environment=$3 AND trigger_id=$4 FOR UPDATE`, id, pid, env, tid).Scan(&state, &revision, &snapshot, &eventID, &payloadHash, &attempts, &created, &retryAt)
	if e != nil {
		return false, e
	}
	if state != "pending" {
		return false, tx.Commit()
	}
	skip := func(reason string) (bool, error) {
		if _, e := tx.ExecContext(ctx, `UPDATE functions_deliveries SET state='skipped',reason=$2,next_attempt_at=NULL,updated_at=clock_timestamp() WHERE id=$1`, id, reason); e != nil {
			return false, e
		}
		return false, tx.Commit()
	}
	if !t.Enabled || revision != t.Revision {
		return skip("trigger_revision_changed")
	}
	if t.Type != "event" {
		return false, ErrUnavailable
	}
	var pinned Trigger
	if json.Unmarshal(snapshot, &pinned) != nil || pinned.ID != tid || pinned.ProjectID != pid || pinned.FunctionID != fid || pinned.Environment != env || pinned.Revision != revision {
		return false, ErrUnavailable
	}
	var event Event
	e = tx.QueryRowContext(ctx, `SELECT event_id,event_type,resource_id,payload_object_id,origin_execution_id,schema_version,depth,occurred_at FROM functions_outbox WHERE event_id=$1 AND project_id=$2 AND environment=$3 FOR SHARE`, eventID, pid, env).Scan(&event.EventID, &event.Type, &event.ResourceID, &event.PayloadObjectID, &event.OriginExecutionID, &event.SchemaVersion, &event.Depth, &event.OccurredAt)
	if e != nil {
		return false, ErrUnavailable
	}
	if s.documentAdapter() != nil {
		event.OccurredAt = event.OccurredAt.UTC()
	}
	var payloadDigest string
	if event.PayloadObjectID != nil {
		if e = tx.QueryRowContext(ctx, `SELECT sha256 FROM functions_objects WHERE id=$1 AND project_id=$2 AND environment=$3 AND state='verified' FOR SHARE`, event.PayloadObjectID, pid, env).Scan(&payloadDigest); e != nil {
			return false, ErrUnavailable
		}
	}
	canonical, _ := json.Marshal(struct {
		EventID       uuid.UUID
		Type          string
		Resource      *uuid.UUID
		Occurred      time.Time
		Schema, Depth int
		Payload       string
	}{event.EventID, event.Type, event.ResourceID, event.OccurredAt, event.SchemaVersion, event.Depth, payloadDigest})
	if hash(canonical) != payloadHash {
		return false, ErrUnavailable
	}
	if t.EventType == nil || *t.EventType != event.Type || event.Depth < 0 || event.Depth > 3 {
		return false, ErrUnavailable
	}
	if event.OriginExecutionID != nil {
		var own bool
		if e = tx.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM functions_executions WHERE id=$1 AND project_id=$2 AND environment=$3 AND function_id=$4)`, event.OriginExecutionID, pid, env, fid).Scan(&own); e != nil {
			return false, e
		}
		if own {
			return skip("recursive_origin")
		}
	}
	var now time.Time
	if e = tx.QueryRowContext(ctx, `SELECT clock_timestamp()`).Scan(&now); e != nil {
		return false, e
	}
	if retryAt.Valid && retryAt.Time.After(now) {
		return false, tx.Commit()
	}
	if attempts >= 5 || created.Before(now.Add(-24*time.Hour)) {
		if e = markDeadLetter(ctx, tx, id, "delivery_expired"); e != nil {
			return false, e
		}
		return false, tx.Commit()
	}
	// Resource filters and template resolution require the qualified native adapter;
	// this service never interprets template strings as code or evaluates host I/O.
	if _, e = tx.ExecContext(ctx, `SAVEPOINT delivery_admission`); e != nil {
		return false, e
	}
	if e = s.admit(ctx, tx, t, id, event, nil, nil); e != nil {
		if failure := failedAdmission(ctx, tx, id, attempts, e); failure != nil {
			return false, failure
		}
		if failure := tx.Commit(); failure != nil {
			return false, failure
		}
		return false, e
	}
	if e = tx.Commit(); e != nil {
		return false, e
	}
	return true, nil
}
