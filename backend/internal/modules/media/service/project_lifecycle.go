package service

import (
	"context"
	"fmt"

	"github.com/google/uuid"

	"superso.io/core/internal/modules/media/model"
)

// EndAllForProject ends every live or waiting session of one project and
// closes its SFU rooms (via EndSession). Used only by project deletion
// (project lifecycle) so no media connection outlives a deleted project.
// Idempotent: terminal sessions are skipped, so a retry is safe.
func (s *MediaServices) EndAllForProject(ctx context.Context, projectID uuid.UUID) error {
	ids, err := s.store.ListActiveSessionIDs(ctx)
	if err != nil {
		return fmt.Errorf("media: list active sessions: %w", err)
	}
	for id, pid := range ids {
		if pid != projectID {
			continue
		}
		sess, err := s.store.GetSession(ctx, id)
		if err != nil {
			return fmt.Errorf("media: load session %s: %w", id, err)
		}
		if sess.Status.IsTerminal() {
			continue
		}
		if _, err := s.EndSession(ctx, SystemActor(projectID), sess, model.EndedReasonAdminForceEnd); err != nil {
			return fmt.Errorf("media: end session %s: %w", id, err)
		}
	}
	return nil
}
