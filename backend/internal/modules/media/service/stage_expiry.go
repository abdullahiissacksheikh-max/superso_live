package service

// F05 — expiring stage grants.
//
// When a stage grant carries a positive StageGrantDurationSec, the participant
// is demoted automatically after that many seconds. The sweeper polls every 10 s
// and demotes any participant whose stage_expires_at has passed.

import (
	"context"
	"log/slog"
	"time"

	"superso.io/core/internal/modules/media/model"
	"superso.io/core/internal/modules/media/repository"
)

// StageGrantDuration is the default duration used when a temporary grant is
// created but no explicit duration is supplied. Zero means no expiry.
const StageGrantDuration = 0

// StartStageGrantSweeper starts a background goroutine that expires temporary
// stage grants. The goroutine runs for the lifetime of the process.
func (s *MediaServices) StartStageGrantSweeper() {
	go func() {
		t := time.NewTicker(10 * time.Second)
		defer t.Stop()
		for range t.C {
			s.sweepStageGrants(context.Background())
		}
	}()
}

// SweepStageGrantsOnce is a test helper that runs one sweep synchronously.
// The testing.TB parameter prevents accidental use in production code.
func (s *MediaServices) SweepStageGrantsOnce(tb interface{ Helper(); Logf(string, ...any) }) {
	tb.Helper()
	s.sweepStageGrants(context.Background())
}

func (s *MediaServices) sweepStageGrants(ctx context.Context) {
	expired, err := s.store.FindExpiredStageGrants(ctx)
	if err != nil {
		slog.Warn("media: stage grant sweeper: query failed", "error", err)
		return
	}
	for _, p := range expired {
		if err := s.demoteExpiredGrant(ctx, p); err != nil {
			slog.Warn("media: stage grant sweeper: demote failed",
				"participant_id", p.ID, "error", err)
		}
	}
}

func (s *MediaServices) demoteExpiredGrant(ctx context.Context, p model.LiveParticipant) error {
	viewer := model.ParticipantStateViewer
	f := false
	now := s.now()

	_, err := s.store.UpdateParticipant(ctx, p.SessionID, p.ID, repository.ParticipantUpdate{
		ParticipantState:    &viewer,
		PublishPermission:   &f,
		StageDemotedAt:      &now,
		ClearStageExpiresAt: true,
	})
	if err != nil {
		return err
	}

	// Emit demoted + state-changed events.
	s.emit(p.ProjectID, p.SessionID, EvDemoted, map[string]interface{}{
		"participant_id": p.ID,
		"reason":         "stage_grant_expired",
	})
	s.emit(p.ProjectID, p.SessionID, EvParticipantStateChanged, map[string]interface{}{
		"participant_id":    p.ID,
		"participant_state": viewer,
	})
	return nil
}
