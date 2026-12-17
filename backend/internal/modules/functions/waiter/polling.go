// Package waiter waits on persisted execution state; it never runs a function.
package waiter

import (
	"context"
	"time"

	"github.com/google/uuid"
	"superso.io/core/internal/modules/functions/application"
	"superso.io/core/internal/modules/functions/execution"
)

type InvocationReader interface {
	InvocationStatus(context.Context, execution.Principal, uuid.UUID) (execution.Execution, error)
}
type Polling struct {
	Service  InvocationReader
	Interval time.Duration
}

func (w Polling) Wait(ctx context.Context, p execution.Principal, id uuid.UUID) error {
	if w.Service == nil {
		return application.ErrUnavailable
	}
	if id == uuid.Nil || p.ProjectID == uuid.Nil {
		return execution.ErrInvalid
	}
	interval := w.Interval
	if interval == 0 {
		interval = 250 * time.Millisecond
	}
	if interval < 100*time.Millisecond || interval > time.Second {
		return execution.ErrInvalid
	}
	ctx, cancel := context.WithTimeout(ctx, 20*time.Second)
	defer cancel()
	for {
		if e := ctx.Err(); e != nil {
			return e
		}
		// This is A01 invocation authority, not the distinct A02/A03 read scope.
		value, e := w.Service.InvocationStatus(ctx, p, id)
		if e != nil {
			return e
		}
		if err := ctx.Err(); err != nil {
			return err
		}
		if value.ID != id || value.ProjectID != p.ProjectID || value.Environment != p.Environment || value.DeadlineAt.IsZero() {
			return application.ErrUnavailable
		}
		switch value.State {
		case "succeeded", "failed", "timed_out", "canceled", "dead_letter":
			return nil
		case "queued", "leased", "running", "retry_wait":
		default:
			return application.ErrUnavailable
		}
		remaining := time.Until(value.DeadlineAt)
		if remaining <= 0 {
			return application.ErrPending
		}
		delay := interval
		if remaining < delay {
			delay = remaining
		}
		timer := time.NewTimer(delay)
		select {
		case <-ctx.Done():
			timer.Stop()
			return ctx.Err()
		case <-timer.C:
		}
	}
}
