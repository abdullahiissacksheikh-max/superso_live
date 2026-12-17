package triggers

import (
	"context"
	"time"
)

// TickSchedule selects/coalesces latest at the start of its transaction. The
// pinned occurrence remains valid across a minute boundary during bounded IO;
// do not retroactively replace it with a newer due instant on final validation.
func validateNativeOccurrence(ctx context.Context, s Schedule, due, now time.Time) error {
	c, loc, err := validateSchedule(SchedulePut{s.Cron, s.Timezone, s.Overlap, s.Misfire, s.Revision})
	if err != nil {
		return ErrUnavailable
	}
	if due.IsZero() || due.After(now) || due.Before(now.Add(-5*time.Minute)) || !due.Equal(due.UTC().Truncate(time.Minute)) || s.NextDueAt.After(due) {
		return ErrConflict
	}
	actual, err := c.latest(ctx, due, s.NextDueAt, loc)
	if err != nil || !actual.Equal(due) {
		return ErrConflict
	}
	return nil
}
