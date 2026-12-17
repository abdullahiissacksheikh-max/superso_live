package service

import (
	"context"
	"encoding/json"
	"time"

	"github.com/google/uuid"
	"superso.io/core/internal/modules/media/engine"
	mediaerr "superso.io/core/internal/modules/media/errors"
	"superso.io/core/internal/modules/media/model"
	"superso.io/core/internal/modules/media/repository"
)

// Store the selector and the actual grant revision, never caller-supplied file IDs.
type individualSelector struct {
	CaptureID     uuid.UUID `json:"capture_id"`
	ParticipantID uuid.UUID `json:"participant_id"`
	GrantedAt     time.Time `json:"granted_at"`
}

// IndividualSource rebuilds the export from an authentic server capture at
// admission, execution and delivery. A changed consent requires a new request.
func IndividualSource(ctx context.Context, store *repository.Store, job *model.LiveProcessingJob, admission bool) (*RecordingTracksSource, error) {
	var ref individualSelector
	if json.Unmarshal(job.SourceRef, &ref) != nil || ref.CaptureID == uuid.Nil || ref.ParticipantID == uuid.Nil {
		return nil, mediaerr.New(mediaerr.CodeInvalidRequest, "record_individual requires capture_id and participant_id")
	}
	parent, err := store.GetJob(ctx, ref.CaptureID)
	var src RecordingTracksSource
	if err != nil || parent.DeletedAt != nil || removing(parent) || parent.ProjectID != job.ProjectID || parent.SessionID != job.SessionID || parent.JobType != model.JobTypeRecordComposite || parent.State != model.JobStateDone || json.Unmarshal(parent.SourceRef, &src) != nil || src.Type != "tracks" || src.CaptureID != parent.ID {
		return nil, mediaerr.New(mediaerr.CodeNotFound, "completed capture not found")
	}
	denied := mediaerr.New(mediaerr.CodeForbidden, "individual recording consent unavailable or changed")
	c, err := store.GetConsent(ctx, job.SessionID, &ref.ParticipantID)
	if err != nil || c.ProjectID != job.ProjectID || c.ConsentState != model.ConsentGranted || (!admission && !c.UpdatedAt.Equal(ref.GrantedAt)) {
		return nil, denied
	}
	scope, err := engine.ParseCaptureScope(c.Scope)
	if err != nil {
		return nil, denied
	}
	selected := src.Tracks[:0]
	for _, track := range src.Tracks {
		if track.ParticipantID == ref.ParticipantID && scope.Permits(engine.RecordedTrack{Kind: track.Kind, Source: track.Source}) {
			selected = append(selected, track)
		}
	}
	if len(selected) == 0 || len(selected) > 128 {
		return nil, denied
	}
	src.Tracks = selected
	if admission {
		ref.GrantedAt = c.UpdatedAt
		job.SourceRef, err = json.Marshal(ref)
		if err != nil {
			return nil, err
		}
	}
	return &src, nil
}

func removing(job *model.LiveProcessingJob) bool {
	var flags struct {
		Removing bool `json:"removing"`
	}
	return json.Unmarshal(job.OutputProfile, &flags) == nil && flags.Removing
}
