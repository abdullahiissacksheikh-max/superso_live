package waiter

import (
	"context"
	"errors"
	"sync/atomic"
	"testing"
	"time"

	"github.com/google/uuid"
	"superso.io/core/internal/modules/functions/application"
	"superso.io/core/internal/modules/functions/execution"
)

type reader func(context.Context, execution.Principal, uuid.UUID) (execution.Execution, error)

func (f reader) InvocationStatus(c context.Context, p execution.Principal, id uuid.UUID) (execution.Execution, error) {
	return f(c, p, id)
}
func TestPollerRevalidatesActorAndRetainsDeadline(t *testing.T) {
	p := execution.Principal{ProjectID: uuid.New(), KeyID: uuid.New(), Environment: "development", SubjectID: uuid.NewString()}
	id := uuid.New()
	var calls atomic.Int32
	w := Polling{Interval: 100 * time.Millisecond, Service: reader(func(ctx context.Context, actual execution.Principal, got uuid.UUID) (execution.Execution, error) {
		calls.Add(1)
		if actual != p || got != id {
			t.Fatal("authority changed")
		}
		deadline, ok := ctx.Deadline()
		if !ok || time.Until(deadline) > 20*time.Second {
			t.Fatal("unbounded wait")
		}
		if calls.Load() > 1 {
			return execution.Execution{}, execution.ErrDenied
		}
		return execution.Execution{ID: id, ProjectID: p.ProjectID, Environment: p.Environment, State: "running", DeadlineAt: time.Now().Add(time.Second)}, nil
	})}
	if e := w.Wait(context.Background(), p, id); !errors.Is(e, execution.ErrDenied) || calls.Load() != 2 {
		t.Fatal("revocation was not rechecked", e)
	}
}
func TestPollerCannotFabricateCompletion(t *testing.T) {
	p := execution.Principal{ProjectID: uuid.New(), Environment: "development"}
	id := uuid.New()
	for _, tt := range []struct {
		name, state string
		foreign     bool
		deadline    time.Time
		want        error
	}{{"expired", "running", false, time.Now().Add(-time.Second), application.ErrPending}, {"terminal", "succeeded", false, time.Now().Add(time.Second), nil}, {"unknownstate", "invented", false, time.Now().Add(time.Second), application.ErrUnavailable}, {"foreignresult", "succeeded", true, time.Now().Add(time.Second), application.ErrUnavailable}} {
		t.Run(tt.name, func(t *testing.T) {
			w := Polling{Service: reader(func(context.Context, execution.Principal, uuid.UUID) (execution.Execution, error) {
				project := p.ProjectID
				if tt.foreign {
					project = uuid.New()
				}
				return execution.Execution{ID: id, ProjectID: project, Environment: p.Environment, State: tt.state, DeadlineAt: tt.deadline}, nil
			})}
			if e := w.Wait(context.Background(), p, id); !errors.Is(e, tt.want) {
				t.Fatal(e)
			}
		})
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	w := Polling{Service: reader(func(context.Context, execution.Principal, uuid.UUID) (execution.Execution, error) {
		t.Fatal("canceledwait read metadata")
		return execution.Execution{}, nil
	})}
	if e := w.Wait(ctx, p, id); !errors.Is(e, context.Canceled) {
		t.Fatal(e)
	}
	if e := (Polling{}).Wait(context.Background(), p, id); !errors.Is(e, application.ErrUnavailable) {
		t.Fatal("missing reader", e)
	}
}
