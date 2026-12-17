package persistence

import (
	"sync/atomic"
	"time"

	"github.com/google/uuid"
)

// SweepCursor rotates bounded recovery scans past candidates awaiting
// operator evidence. It is never authority or a durable checkpoint. Every
// processing attempt locks and verifies the current database rows again.
// Restart or concurrent readers may revisit an item safely.
type SweepCursor struct{ position atomic.Pointer[sweepPosition] }
type sweepPosition struct {
	deadline time.Time
	id       uuid.UUID
}

func (c *SweepCursor) Position() (time.Time, uuid.UUID) {
	if c != nil {
		if p := c.position.Load(); p != nil {
			return p.deadline, p.id
		}
	}
	return time.Time{}, uuid.Nil
}
func (c *SweepCursor) Advance(deadline time.Time, id uuid.UUID) {
	if c != nil {
		c.position.Store(&sweepPosition{deadline, id})
	}
}
