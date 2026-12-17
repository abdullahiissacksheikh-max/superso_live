package waiter

import (
	"context"
	"errors"
	"github.com/google/uuid"
	"superso.io/core/internal/modules/functions/application"
	"superso.io/core/internal/modules/functions/execution"
	"testing"
	"time"
)

func TestReviewWaiterCannotAcceptLateTerminalReadAfterContextExpiry(t *testing.T) {
	p := execution.Principal{ProjectID: uuid.New(), KeyID: uuid.New(), Environment: "development", SubjectID: uuid.NewString()}
	id := uuid.New()
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Millisecond)
	defer cancel()
	w := Polling{Service: reader(func(c context.Context, _ execution.Principal, _ uuid.UUID) (execution.Execution, error) {
		<-c.Done()
		return execution.Execution{ID: id, ProjectID: p.ProjectID, Environment: p.Environment, State: "succeeded", DeadlineAt: time.Now().Add(time.Minute)}, nil
	})}
	if e := w.Wait(ctx, p, id); !errors.Is(e, context.DeadlineExceeded) {
		t.Fatal("late terminal response escaped wait deadline", e)
	}
}
func TestReviewWaiterRejectsWrongIDEnvironmentAndZeroDeadline(t *testing.T) {
	p := execution.Principal{ProjectID: uuid.New(), KeyID: uuid.New(), Environment: "development", SubjectID: uuid.NewString()}
	id := uuid.New()
	for _, name := range []string{"id", "environment", "deadline"} {
		t.Run(name, func(t *testing.T) {
			w := Polling{Service: reader(func(context.Context, execution.Principal, uuid.UUID) (execution.Execution, error) {
				v := execution.Execution{ID: id, ProjectID: p.ProjectID, Environment: p.Environment, State: "succeeded", DeadlineAt: time.Now().Add(time.Minute)}
				switch name {
				case "id":
					v.ID = uuid.New()
				case "environment":
					v.Environment = "production"
				case "deadline":
					v.DeadlineAt = time.Time{}
				}
				return v, nil
			})}
			if e := w.Wait(context.Background(), p, id); !errors.Is(e, application.ErrUnavailable) {
				t.Fatal("invalid terminal projection accepted", name, e)
			}
		})
	}
}
func TestReviewWaiterIntervalBoundsBeforeReading(t *testing.T) {
	p := execution.Principal{ProjectID: uuid.New(), Environment: "development"}
	for _, interval := range []time.Duration{100*time.Millisecond - time.Nanosecond, time.Second + time.Nanosecond} {
		w := Polling{Interval: interval, Service: reader(func(context.Context, execution.Principal, uuid.UUID) (execution.Execution, error) {
			t.Fatal("invalid interval read state")
			return execution.Execution{}, nil
		})}
		if e := w.Wait(context.Background(), p, uuid.New()); !errors.Is(e, execution.ErrInvalid) {
			t.Fatal("unbounded polling interval accepted", e)
		}
	}
}
