package engine

import (
	"github.com/google/uuid"
	"time"
)

type forwardingLease struct {
	epoch int64
	until time.Time
}

// Set before accepting traffic. The process clock deadline is conservative,
// independent of the database server's wall clock.
func (s *SFU) RequireLeases() { s.leased = true }
func (s *SFU) RenewForwarding(id uuid.UUID, epoch int64, until time.Time) {
	s.deadlines.Store(id, forwardingLease{epoch, until})
}
func (s *SFU) Fence(id uuid.UUID) { s.deadlines.Delete(id) }
func (s *SFU) ForwardingAllowed(id uuid.UUID) bool {
	if !s.leased {
		return true
	}
	d, ok := s.deadlines.Load(id)
	return ok && time.Now().Before(d.(forwardingLease).until)
}

// An expired owner may be re-elected on the same process. Its old peers and
// pumps must never resume merely because the new session deadline is valid.
func (s *SFU) forwardingEpoch(id uuid.UUID, epoch int64) bool {
	if !s.leased {
		return true
	}
	v, ok := s.deadlines.Load(id)
	if !ok {
		return false
	}
	lease := v.(forwardingLease)
	return epoch > 0 && epoch == lease.epoch && time.Now().Before(lease.until)
}
