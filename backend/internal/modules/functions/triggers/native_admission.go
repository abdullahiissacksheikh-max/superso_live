package triggers

import (
	"context"
	"database/sql"
	"encoding/json"
	"reflect"
	"time"

	"superso.io/core/internal/modules/functions/execution"
	"superso.io/core/internal/modules/functions/triggerauthority"
)

// NativeAdmission is the private scheduler's same-transaction bridge. It supplies
// no owner/key/user identity and has no event renderer or HTTP activation fallback.
type NativeAdmission struct {
	DB         *sql.DB
	Executions *execution.TriggerStore
	Documents  DocumentAdmission
}

var _ Admission = (*NativeAdmission)(nil)

func (n *NativeAdmission) Admit(ctx context.Context, tx *sql.Tx, r AdmissionRequest) (execution.Execution, error) {
	var out execution.Execution
	if n == nil || n.DB == nil || tx == nil || n.Executions == nil || n.Executions.DB != n.DB {
		return out, ErrUnavailable
	}
	if r.Trigger.Type == "event" {
		if n.Documents == nil || n.Documents.DocumentDatabase() != n.DB || r.ScheduledAt != nil || !ValidDocumentTrigger(r.Trigger, &r.Event) {
			return out, ErrUnavailable
		}
		return n.Documents.Admit(ctx, tx, r)
	}
	if r.Trigger.Type != "schedule" || r.ScheduledAt == nil || r.Trigger.ResourceFilter != nil && *r.Trigger.ResourceFilter != "" {
		return out, ErrUnavailable
	}
	// Prove actual current cron/timezone occurrence using the existing scheduler
	// semantics, rather than trusting a producer's supplied due timestamp.
	snap, err := json.Marshal(r.Trigger)
	if err != nil {
		return out, ErrInvalid
	}
	e, err := json.Marshal(r.Event)
	if err != nil {
		return out, ErrInvalid
	}
	check := func() error {
		// Read the existing native metadata directly; do not manufacture an owner
		// principal merely to reuse a management authorization helper.
		var actual Trigger
		var template []byte
		err := tx.QueryRowContext(ctx, `SELECT `+triggerColumns+` FROM functions_triggers WHERE project_id=$1 AND environment=$2 AND function_id=$3 AND id=$4 AND deleted_at IS NULL FOR UPDATE`, r.Trigger.ProjectID, r.Trigger.Environment, r.Trigger.FunctionID, r.Trigger.ID).Scan(&actual.ID, &actual.ProjectID, &actual.Environment, &actual.CreatedAt, &actual.FunctionID, &actual.Revision, &actual.Name, &actual.Type, &actual.Enabled, &actual.EventType, &actual.ResourceFilter, &template, &actual.HTTPSecretVersionID)
		if err != nil {
			return ErrUnavailable
		}
		actual.InputTemplate = template
		if err = validate(actual); err != nil {
			return ErrUnavailable
		}
		a, _ := json.Marshal(actual)
		if string(a) != string(snap) {
			return ErrConflict
		}
		schedule, err := scheduleRow(ctx, tx, r.Trigger.ProjectID, r.Trigger.Environment, r.Trigger.ID)
		if err != nil {
			return err
		}
		var now time.Time
		if tx.QueryRowContext(ctx, `SELECT clock_timestamp()`).Scan(&now) != nil {
			return ErrUnavailable
		}
		if err = validateNativeOccurrence(ctx, schedule, *r.ScheduledAt, now); err != nil {
			return err
		}
		want := Event{EventID: eventID(actual.ID, *r.ScheduledAt), Type: "schedule.tick", SchemaVersion: 1, OccurredAt: *r.ScheduledAt}
		if !reflect.DeepEqual(want, r.Event) {
			return ErrConflict
		}
		if schedule.Overlap == "skip" {
			var live bool
			if tx.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM functions_deliveries d JOIN functions_executions e ON e.id=d.execution_id AND e.project_id=d.project_id AND e.environment=d.environment WHERE d.trigger_id=$1 AND e.state IN ('queued','leased','running','retry_wait') AND e.id!=$2)`, actual.ID, out.ID).Scan(&live) != nil || live {
				return ErrConflict
			}
		}
		return nil
	}
	if err = check(); err != nil {
		return out, err
	}
	request := execution.TriggerRequest{ProjectID: r.Trigger.ProjectID, FunctionID: r.Trigger.FunctionID, TriggerID: r.Trigger.ID, DeliveryID: r.DeliveryID, EventID: r.Event.EventID, Environment: r.Trigger.Environment, Snapshot: string(snap), Event: string(e), Revision: r.Trigger.Revision, ScheduledAt: r.ScheduledAt.UTC()}
	out, err = n.Executions.AdmitTrigger(ctx, tx, request)
	if err != nil {
		return execution.Execution{}, err
	}
	if err = check(); err != nil {
		return execution.Execution{}, err
	}
	if _, err = triggerauthority.Read(ctx, tx, triggerauthority.Scope{ProjectID: r.Trigger.ProjectID, Environment: r.Trigger.Environment, FunctionID: r.Trigger.FunctionID, ExecutionID: out.ID}); err != nil {
		return execution.Execution{}, ErrUnavailable
	}
	return out, nil
}
