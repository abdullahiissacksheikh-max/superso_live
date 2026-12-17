package management

import (
	"context"
	"database/sql"
	"errors"
)

// CommitFence revalidates and locks the persisted delegation/identity rows in
// the SAME transaction as resource changes. Revokers must update those rows,
// so their return cannot race a later authorized resource commit.
type CommitFence func(context.Context, *sql.Tx, Actor) error

func (s *Service) SetCommitFence(f CommitFence) error {
	if f == nil {
		return errors.New("management commit fence is required")
	}
	s.commitFence = f
	return nil
}

// SetPreparedAdapter completes dependency injection before routes or workers
// are published. Like SetCommitFence, it must not be called on a running server.
func (s *Service) SetPreparedAdapter(adapter PreparedAdapter) error {
	if adapter == nil {
		return errors.New("prepared Core adapter is required")
	}
	s.adapter = adapter
	return nil
}

// After a fence is held, never open a second connection for identity checks:
// a pending global-login write can queue that reader behind our own held locks.
func (s *Service) checkWithinTx(ctx context.Context, tx *sql.Tx, a Actor) error {
	if s.commitFence == nil {
		return s.access(ctx, a, a.ProjectID, "configuration.apply")
	}
	if e := a.check(a.ProjectID, "configuration.apply"); e != nil {
		return e
	}
	return s.commitFence(ctx, tx, a)
}
