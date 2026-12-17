package service

import (
	"context"
	"encoding/json"
	"log/slog"
	"strings"

	"github.com/google/uuid"
	mediaerr "superso.io/core/internal/modules/media/errors"
	"superso.io/core/internal/modules/media/model"
	"superso.io/core/internal/modules/media/repository"
)

var validAIPurposes = map[model.AIPurpose]bool{

	model.AIPurposeModeration: true,
	model.AIPurposeSentiment:  true,
	model.AIPurposeSummary:    true,
}

// RequestAIJob creates a pending AI job; ProcessAIJob runs it.
func (s *MediaServices) RequestAIJob(ctx context.Context, sessionID, projectID uuid.UUID, purpose model.AIPurpose, provider string) (*model.LiveAIJob, error) {
	if !validAIPurposes[purpose] {
		return nil, mediaerr.New(mediaerr.CodeInvalidRequest, "unsupported AI purpose, use moderation, sentiment or summary")
	}
	if provider == "" {
		provider = "internal"
	}
	job, err := s.store.CreateAIJob(ctx, &model.LiveAIJob{
		SessionID: sessionID,
		ProjectID: projectID,
		Purpose:   purpose,
		Provider:  provider,
	})
	if err != nil {
		return nil, internal(err, "request ai job")
	}
	s.emit(projectID, sessionID, EvAIJobRequested, map[string]interface{}{
		"ai_job_id": job.ID,
		"purpose":   string(job.Purpose),
		"provider":  job.Provider,
	})
	return job, nil
}

// GetAIJob returns a single AI job scoped to the project.
func (s *MediaServices) GetAIJob(ctx context.Context, jobID, projectID uuid.UUID) (*model.LiveAIJob, error) {
	job, err := s.store.GetAIJob(ctx, jobID)
	if err != nil {
		if err == repository.ErrNotFound {
			return nil, mediaerr.New(mediaerr.CodeNotFound, "AI job not found")
		}
		return nil, internal(err, "get ai job")
	}
	if job.ProjectID != projectID {
		return nil, mediaerr.New(mediaerr.CodeNotFound, "AI job not found")
	}
	return job, nil
}

// SessionAIJob returns one AI job of a session.
func (s *MediaServices) SessionAIJob(ctx context.Context, jobID, sessionID, projectID uuid.UUID) (*model.LiveAIJob, error) {
	return s.sessionAIJob(ctx, jobID, sessionID, projectID)
}

// ListAIJobs returns AI jobs for a session.
func (s *MediaServices) ListAIJobs(ctx context.Context, sessionID uuid.UUID, state *model.AIJobState) ([]*model.LiveAIJob, error) {
	jobs, err := s.store.ListAIJobs(ctx, sessionID, state)
	if err != nil {
		return nil, internal(err, "list ai jobs")
	}
	return jobs, nil
}

// CancelAIJob cancels a pending AI job of one session.
func (s *MediaServices) CancelAIJob(ctx context.Context, jobID, sessionID, projectID uuid.UUID) error {
	job, err := s.sessionAIJob(ctx, jobID, sessionID, projectID)
	if err != nil {
		return err
	}
	if err := s.store.CancelAIJob(ctx, jobID); err != nil {
		if err == repository.ErrNotFound {
			return mediaerr.New(mediaerr.CodeConflict, "AI job cannot be cancelled (not in pending state)")
		}
		return internal(err, "cancel ai job")
	}
	s.emit(job.ProjectID, job.SessionID, EvAIJobCancelled, map[string]interface{}{
		"purpose": string(job.Purpose), "ai_job_id": jobID,
	})
	return nil
}

// ProcessAIJob claims a pending AI job of one session, runs it through the
// project's AI Gateway and stores the result. transcript is the input text; it
// is not persisted. Credentials, limits and usage accounting are the Gateway's.
func (s *MediaServices) ProcessAIJob(ctx context.Context, jobID, sessionID, projectID uuid.UUID, transcript string) (*model.LiveAIJob, error) {
	job, err := s.sessionAIJob(ctx, jobID, sessionID, projectID)
	if err != nil {
		return nil, err
	}
	if strings.TrimSpace(transcript) == "" {
		return nil, mediaerr.New(mediaerr.CodeInvalidRequest, "transcript is required")
	}
	// The AI Gateway has no speech-to-text, so a transcription cannot be produced.
	if job.Purpose == model.AIPurposeTranscription {
		return nil, mediaerr.New(mediaerr.CodeInvalidRequest, "transcription needs a speech-to-text provider, which is not available")
	}
	if s.aiSvc == nil {
		return nil, mediaerr.New(mediaerr.CodeConflict, "AI Gateway is not available")
	}
	if _, err := s.store.ClaimAIJob(ctx, jobID); err != nil {
		if err == repository.ErrNotFound {
			return nil, mediaerr.New(mediaerr.CodeConflict, "AI job cannot be claimed (not in pending state)")
		}
		return nil, internal(err, "claim ai job")
	}

	// The claim is recorded even if the caller goes away, so the outcome must be too.
	ctx = context.WithoutCancel(ctx)
	result, procErr := newMediaAIAdapter(s.aiSvc, projectID).process(ctx, job.Purpose, transcript)
	var resultRef json.RawMessage
	if procErr == nil {
		resultRef, procErr = json.Marshal(result)
	}
	if procErr != nil {
		if err := s.store.FailAIJob(ctx, jobID, procErr.Error()); err != nil {
			slog.Error("media: cannot record AI job failure", "ai_job_id", jobID, "error", err)
		}
		s.emit(projectID, job.SessionID, EvAIJobFailed, map[string]interface{}{"purpose": string(job.Purpose), "ai_job_id": jobID})
		slog.Info("media: AI job failed", "ai_job_id", jobID, "error", procErr)
		return nil, mediaerr.New(mediaerr.CodeConflict, "AI processing failed; check the project's AI provider and limits")
	}
	if err := s.store.CompleteAIJob(ctx, jobID, resultRef); err != nil {
		return nil, internal(err, "complete ai job")
	}
	s.emit(projectID, job.SessionID, EvAIJobCompleted, map[string]interface{}{"purpose": string(job.Purpose), "ai_job_id": jobID})
	return s.GetAIJob(ctx, jobID, projectID)
}

// sessionAIJob returns a job only if it belongs to the given session.
func (s *MediaServices) sessionAIJob(ctx context.Context, jobID, sessionID, projectID uuid.UUID) (*model.LiveAIJob, error) {
	job, err := s.GetAIJob(ctx, jobID, projectID)
	if err != nil {
		return nil, err
	}
	if job.SessionID != sessionID {
		return nil, mediaerr.New(mediaerr.CodeNotFound, "AI job not found")
	}
	return job, nil
}
