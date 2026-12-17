package workerengine

import (
	"context"
	"database/sql"
	"reflect"
	"sync/atomic"
)

type triggerScopeKey struct{}
type triggerScope struct {
	tx     *sql.Tx
	job    Job
	active atomic.Bool
}

// TriggerAuthorized attests only the current engine-owned callback, transaction
// and original job. An actor tag alone never grants access to a guest or broker.
func TriggerAuthorized(ctx context.Context, tx *sql.Tx, j Job) bool {
	if ctx == nil || ctx.Err() != nil || tx == nil || j.Kind != "execution" || j.ActorType != "trigger" || j.ActorKeyID != nil || j.SubjectID != nil {
		return false
	}
	b, ok := ctx.Value(triggerScopeKey{}).(*triggerScope)
	return ok && b != nil && b.active.Load() && b.tx == tx && reflect.DeepEqual(j, b.job)
}

func (s *Store) withTrigger(ctx context.Context, tx *sql.Tx, j Job, fn func(context.Context) error) error {
	if j.ActorType != "trigger" {
		return fn(ctx)
	}
	if s.verifyTrigger(ctx, tx, j) != nil {
		return ErrDenied
	}
	b := &triggerScope{tx: tx, job: cloneJob(j)}
	b.active.Store(true)
	defer b.active.Store(false)
	err := fn(context.WithValue(ctx, triggerScopeKey{}, b))
	b.active.Store(false)
	if err != nil {
		return err
	}
	return s.verifyTrigger(ctx, tx, j)
}
