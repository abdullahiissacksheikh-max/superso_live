package nativeassembly

import (
	"context"
	"database/sql"
	"errors"
	"github.com/google/uuid"
	"net"
	"superso.io/core/internal/modules/functions/custody"
	"superso.io/core/internal/modules/functions/execution"
	"superso.io/core/internal/modules/functions/migrations"
	"superso.io/core/internal/modules/functions/orchestration"
	"superso.io/core/internal/modules/functions/triggers"
	"superso.io/core/internal/modules/functions/workerapi"
	"superso.io/core/internal/modules/functions/workerengine"
	"time"
)

// Jobs runs bounded, single-flight reconciliation. No transaction is kept
// open across selection and admission. The store locks and rechecks each row.
type Jobs struct {
	Preparations    workerengine.PreparationAuthority
	DocumentIngress *custody.DocumentIngress
	DocumentEvents  bool
	Runtime         *Runtime
	Physical        workerengine.RecoveryAuthority
	Queued          execution.RecoveryAuthority
	Schedules       *triggers.Store
}
type Batch struct {
	Preparations workerengine.RecoveryResult
	Consumed     int
	Documents    orchestration.DeliveryBatch
	Physical     workerengine.RecoveryResult
	Queued       execution.RecoveryResult
	Schedules    int
}

func (j Jobs) Sweep(ctx context.Context, limit int) (Batch, error) {
	var b Batch
	if j.Runtime == nil || j.Runtime.graph == nil || missing(j.Physical) || missing(j.Queued) || limit < 1 || limit > 100 {
		return b, workerengine.ErrUnavailable
	}
	g := j.Runtime.graph
	var physical, queued, schedules, documents error
	b.Physical, physical = g.Engine.RecoverExpired(ctx, j.Physical, limit)
	b.Queued, queued = g.Executions.TimeoutUnstarted(ctx, j.Queued, limit)
	if !missing(j.Preparations) {
		var err error
		b.Preparations, err = g.Engine.TimeoutPreparations(ctx, j.Preparations, limit)
		if b.Preparations.Blocked > 0 {
			err = errors.Join(err, workerengine.ErrUnavailable)
		}
		queued = errors.Join(queued, err)
	}
	if j.DocumentIngress != nil {
		v, ok := g.Engine.TriggerVerifier.(*custody.TriggerJobs)
		if !j.DocumentEvents || j.Schedules == nil || !ok || v == nil || v.Documents != j.DocumentIngress || v.DB != g.Engine.DB || j.DocumentIngress.DocumentDatabase() != g.Engine.DB || migrations.CheckDocumentStage(ctx, g.Engine.DB) != nil {
			return b, errors.Join(physical, queued, workerengine.ErrUnavailable)
		}
		n, ok := j.Schedules.Admission.(*triggers.NativeAdmission)
		if !ok || n == nil || n.Documents != j.DocumentIngress {
			return b, errors.Join(physical, queued, workerengine.ErrUnavailable)
		}
	}
	if j.Schedules != nil {
		if err := migrations.CheckTriggerStage(ctx, g.Engine.DB); err != nil {
			return b, errors.Join(physical, queued, err)
		}
		store := j.Schedules
		native, ok := store.Admission.(*triggers.NativeAdmission)
		if !ok || native == nil || native.DB != g.Engine.DB || store.DB != g.Engine.DB || missing(store.Qualifier) || native.Executions == nil || native.Executions.DB != g.Engine.DB {
			return b, errors.Join(physical, queued, workerengine.ErrUnavailable)
		}
		b.Schedules, schedules = tick(ctx, g.Engine.DB, store, limit)
	}
	// Durable metadata fan-out is separate from execution authority.
	if j.DocumentEvents {
		scheduler := orchestration.Scheduler{DB: g.Engine.DB}
		b.Documents, documents = scheduler.DispatchDocumentCreated(ctx, limit)
	}
	if j.DocumentIngress != nil {
		ids, err := j.Schedules.PendingDocuments(ctx, limit)
		documents = errors.Join(documents, err)
		for _, id := range ids {
			processed, e := j.Schedules.ConsumeDelivery(ctx, id)
			if processed {
				b.Consumed++
			}
			documents = errors.Join(documents, e)
		}
	}
	return b, errors.Join(physical, queued, schedules, documents)
}
func tick(ctx context.Context, db *sql.DB, store *triggers.Store, limit int) (int, error) {
	rows, err := db.QueryContext(ctx, `SELECT t.project_id,t.function_id,t.id FROM functions_schedules s JOIN functions_triggers t ON (s.trigger_id,s.project_id,s.environment)=(t.id,t.project_id,t.environment) WHERE t.enabled AND t.deleted_at IS NULL AND t.type='schedule' AND s.next_due_at<=clock_timestamp() ORDER BY s.next_due_at,t.id LIMIT $1`, limit)
	if err != nil {
		return 0, err
	}
	var due [][3]uuid.UUID
	for rows.Next() {
		var d [3]uuid.UUID
		if err := rows.Scan(&d[0], &d[1], &d[2]); err != nil {
			rows.Close()
			return 0, err
		}
		due = append(due, d)
	}
	rows.Close()
	if err = rows.Err(); err != nil {
		return 0, err
	}
	n := 0
	for _, d := range due {
		if ctx.Err() != nil {
			return n, ctx.Err()
		}
		processed, e := store.TickSchedule(ctx, d[0], d[1], d[2])
		if e != nil {
			err = errors.Join(err, e)
			continue
		}
		if processed {
			n++
		}
	}
	return n, err
}
func (j Jobs) Run(ctx context.Context, interval time.Duration, observe func(Batch, error)) error {
	return j.run(ctx, interval, observe, nil)
}
func (j Jobs) run(ctx context.Context, interval time.Duration, observe func(Batch, error), authority ControlAuthority) error {
	if ctx == nil || ctx.Err() != nil || interval < time.Second || interval > time.Minute || observe == nil {
		return workerengine.ErrInvalid
	}
	timer := time.NewTimer(0)
	defer timer.Stop()
	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-timer.C:
			bounded, cancel := context.WithTimeout(ctx, time.Minute)
			if authority != nil && authority.CheckWorkerControl(bounded, j.Runtime.graph.Engine.DB) != nil {
				cancel()
				return workerapi.ErrUnavailable
			}
			b, e := j.Sweep(bounded, 20)
			cancel()
			observe(b, e)
			timer.Reset(interval)
		}
	}
}

// RunControl owns the listener and periodic maintenance together. Approval is
// checked before starting either. An unavailable authority stops both loops.
func (j Jobs) RunControl(ctx context.Context, l net.Listener, authority ControlAuthority, interval time.Duration, observe func(Batch, error)) error {
	if missing(l) {
		return workerapi.ErrUnavailable
	}
	r := j.Runtime
	if ctx == nil || ctx.Err() != nil || r == nil || r.graph == nil || missing(authority) || missing(j.Physical) || missing(j.Queued) || observe == nil || interval < time.Second || interval > time.Minute || authority.CheckWorkerControl(ctx, r.graph.Engine.DB) != nil {
		l.Close()
		return workerapi.ErrUnavailable
	}
	if j.Schedules != nil && migrations.CheckTriggerStage(ctx, r.graph.Engine.DB) != nil || j.DocumentIngress != nil && migrations.CheckDocumentStage(ctx, r.graph.Engine.DB) != nil {
		l.Close()
		return migrations.ErrTriggerHeld
	}
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	done := make(chan error, 1)
	go func() { defer cancel(); done <- j.run(ctx, interval, observe, authority) }()
	e := workerapi.RunControl(ctx, l, r.graph.Private, 10*time.Second)
	cancel()
	other := <-done
	if errors.Is(other, context.Canceled) {
		other = nil
	}
	return errors.Join(e, other)
}
