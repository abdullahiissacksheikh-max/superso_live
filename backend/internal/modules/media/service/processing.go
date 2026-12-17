package service

import (
	"context"
	"encoding/json"
	"errors"
	"strings"

	"github.com/google/uuid"
	"superso.io/core/internal/modules/media/engine"
	mediaerr "superso.io/core/internal/modules/media/errors"
	"superso.io/core/internal/modules/media/model"
	"superso.io/core/internal/modules/media/repository"
)

// ── F09 Recording consent and processing jobs ─────────────────────────────────

// SetConsent records a participant's recording consent decision.
// scope is a JSON array of strings, e.g. `["audio","video"]`.
func (s *MediaServices) SetConsent(ctx context.Context, sessionID, projectID uuid.UUID,
	participantID *uuid.UUID, userID *uuid.UUID,
	state model.RecordingConsentState, scope json.RawMessage,
) (*model.LiveRecordingConsent, error) {
	lock := &s.recordingLocks[sessionID[0]%64]
	lock.Lock()
	defer lock.Unlock()
	if _, err := s.localEpoch(ctx, sessionID); err != nil {
		return nil, err
	}
	if scope == nil {
		scope = json.RawMessage("[]")
	}
	mask, parseErr := engine.ParseCaptureScope(scope)
	if parseErr != nil {
		return nil, mediaerr.New(mediaerr.CodeInvalidRequest, parseErr.Error())
	}
	switch state {
	case model.ConsentGranted:
	case model.ConsentPending, model.ConsentDenied, model.ConsentWithdrawn:
		mask = 0
	default:
		return nil, mediaerr.New(mediaerr.CodeInvalidRequest, "invalid consent state")
	}
	incoming := state == model.ConsentGranted && RequestsInbound(scope)
	if incoming && (s.inbound == nil || s.inbound.project != projectID || s.inbound.session != sessionID || participantID == nil || userID == nil || !s.store.PushHostAllowed(ctx, projectID, sessionID, *participantID, *userID)) {
		return nil, mediaerr.New(mediaerr.CodeForbidden, "inbound SIP requires the configured host")
	}
	push := state == model.ConsentGranted && RequestsPush(scope)
	var target pushTarget
	if push {
		var configured bool
		target, configured = pushDestination(projectID, sessionID)
		if !configured || participantID == nil || userID == nil || !pushConsent(scope) || !s.store.PushHostAllowed(ctx, projectID, sessionID, *participantID, *userID) {
			return nil, mediaerr.New(mediaerr.CodeForbidden, "RTMP output requires the configured host and explicit camera and microphone distribution consent")
		}
	}
	c := &model.LiveRecordingConsent{
		SessionID:     sessionID,
		ProjectID:     projectID,
		ParticipantID: participantID,
		UserID:        userID,
		ConsentState:  state,
		Scope:         scope,
	}
	out, err := s.store.UpsertConsent(ctx, c)
	if err != nil {
		return nil, err
	}
	pidStr := ""
	if out.ParticipantID != nil {
		pidStr = out.ParticipantID.String()
	}
	if out.ParticipantID != nil {
		if s.inbound != nil && s.inbound.project == projectID && s.inbound.session == sessionID {
			s.inbound.consent(*out.ParticipantID, userID, incoming, out.UpdatedAt)
		}
		s.sfu.StopPush(sessionID, *out.ParticipantID)
		s.setBridgeConsent(sessionID, *out.ParticipantID, state, scope)
		for _, rec := range s.sfu.SessionRecorders(sessionID) {
			rec.SetConsent(*out.ParticipantID, mask)
		}
	}
	s.emit(projectID, sessionID, EvRecordingConsentUpdated, map[string]interface{}{
		"participant_id": pidStr,
		"consent_state":  string(out.ConsentState),
		"scope":          out.Scope,
	})
	if push {
		if err := s.startPush(ctx, out, *userID, target); err != nil {
			return nil, mediaerr.New(mediaerr.CodeConflict, "consent saved but RTMP output unavailable, retry with active host camera and microphone")
		}
	}
	return out, nil
}

// GetConsent returns a participant's consent for a session.
func (s *MediaServices) GetConsent(ctx context.Context, sessionID uuid.UUID, participantID *uuid.UUID) (*model.LiveRecordingConsent, error) {
	row, err := s.store.GetConsent(ctx, sessionID, participantID)
	if errors.Is(err, repository.ErrNotFound) {
		return nil, mediaerr.New(mediaerr.CodeNotFound, "consent not found")
	}
	return row, err
}

// SessionHasConsent checks if at least one participant has granted consent.
func (s *MediaServices) SessionHasConsent(ctx context.Context, sessionID uuid.UUID) (bool, error) {
	return s.store.SessionHasConsent(ctx, sessionID)
}

// CreateJob creates a new processing job in pending state.
// Returns MEDIA_FORBIDDEN if no consent has been granted for recording jobs.
// Returns MEDIA_NOT_FOUND if the session does not belong to the given project.
func (s *MediaServices) CreateJob(ctx context.Context, job *model.LiveProcessingJob) (*model.LiveProcessingJob, error) {
	// Only jobs a worker can carry out are accepted; others would stay pending
	// or be reported done without their result.
	switch job.JobType {
	case model.JobTypeRecordIndividual:
		if _, err := IndividualSource(ctx, s.store, job, true); err != nil {
			return nil, err
		}
	case model.JobTypeRecordComposite, model.JobTypeTranscode, model.JobTypePackageHLS:
	default:
		return nil, mediaerr.New(mediaerr.CodeInvalidRequest, "unsupported job_type: use record_composite, record_individual, transcode or package_hls")
	}
	// Verify the session belongs to the project (tenant isolation).
	if _, err := s.store.GetSessionInProject(ctx, job.SessionID, job.ProjectID); err != nil {
		return nil, mediaerr.New(mediaerr.CodeNotFound, "session not found in project")
	}
	if job.JobType == model.JobTypeRecordComposite || job.JobType == model.JobTypeRecordIndividual {
		hasConsent, err := s.store.SessionHasConsent(ctx, job.SessionID)
		if err != nil {
			return nil, internal(err, "check consent")
		}
		if !hasConsent {
			return nil, mediaerr.New(mediaerr.CodeForbidden,
				"recording requires at least one participant with granted consent")
		}
	}
	var out *model.LiveProcessingJob
	err := s.store.Tx(ctx, func(tx *repository.Store) error {
		if job.JobType == model.JobTypeRecordIndividual {
			var ref individualSelector
			if err := json.Unmarshal(job.SourceRef, &ref); err != nil {
				return err
			}
			if err := tx.LockExportParent(ctx, ref.CaptureID, job.SessionID, job.ProjectID); err != nil {
				return mediaerr.New(mediaerr.CodeNotFound, "capture unavailable")
			}
		}
		var err error
		out, err = tx.CreateJob(ctx, job)
		return err
	})
	if err != nil {
		return nil, err
	}
	s.emit(out.ProjectID, out.SessionID, EvJobCreated, map[string]interface{}{
		"job_id": out.ID, "job_type": string(out.JobType),
	})
	return out, nil
}

// GetJob returns a processing job by ID. Callers handling a request must use
// SessionJob or check the job's project.
func (s *MediaServices) GetJob(ctx context.Context, jobID uuid.UUID) (*model.LiveProcessingJob, error) {
	job, err := s.store.GetJob(ctx, jobID)
	if err == nil && (job.DeletedAt != nil || removing(job)) {
		return nil, repository.ErrNotFound
	}
	return job, err
}

// SessionJob returns a job only if it belongs to the project's session.
func (s *MediaServices) SessionJob(ctx context.Context, jobID, sessionID, projectID uuid.UUID) (*model.LiveProcessingJob, error) {
	job, err := s.projectJob(ctx, jobID, projectID)
	if err == nil && job.SessionID != sessionID {
		return nil, mediaerr.New(mediaerr.CodeNotFound, "job not found")
	}
	return job, err
}

func (s *MediaServices) projectJob(ctx context.Context, jobID, projectID uuid.UUID) (*model.LiveProcessingJob, error) {
	job, err := s.store.GetJob(ctx, jobID)
	if errors.Is(err, repository.ErrNotFound) || (err == nil && (job.ProjectID != projectID || job.DeletedAt != nil)) {
		return nil, mediaerr.New(mediaerr.CodeNotFound, "job not found")
	}
	return job, err
}

// ListJobs returns all jobs for a session, optionally filtered by state.
func (s *MediaServices) ListJobs(ctx context.Context, sessionID uuid.UUID, state model.JobState) ([]model.LiveProcessingJob, error) {
	return s.store.ListJobs(ctx, sessionID, state)
}

// CancelJob cancels a pending or claimed job of the project's session.
func (s *MediaServices) CancelJob(ctx context.Context, jobID, sessionID, projectID uuid.UUID) (*model.LiveProcessingJob, error) {
	if _, err := s.SessionJob(ctx, jobID, sessionID, projectID); err != nil {
		return nil, err
	}
	return s.store.CancelJob(ctx, jobID)
}

// DeleteJob tombstones a job. Terminal jobs only.
func (s *MediaServices) DeleteJob(ctx context.Context, jobID, sessionID, projectID uuid.UUID) error {
	j, err := s.SessionJob(ctx, jobID, sessionID, projectID)
	if err != nil {
		return err
	}
	if !j.State.IsTerminal() {
		return mediaerr.New(mediaerr.CodeInvalidState, "only terminal jobs (done/failed/cancelled) can be deleted")
	}
	if j.JobType == model.JobTypeRecordComposite {
		ids, busy, err := s.store.BeginCaptureRemoval(ctx, j)
		if err != nil {
			return internal(err, "prepare capture deletion")
		}
		if busy {
			return mediaerr.New(mediaerr.CodeConflict, "wait for individual processing before deletion")
		}
		for _, id := range ids {
			if s.recordings != nil {
				if err := s.recordings.removeOutputs(ctx, projectID, id, true); err != nil {
					return internal(err, "delete individual export")
				}
			}
			if err := s.store.SoftDeleteJob(ctx, id); err != nil {
				return err
			}
		}
	}
	if s.recordings != nil {
		if err := s.recordings.removeOutputs(ctx, projectID, jobID, true); err != nil {
			return internal(err, "delete media artifacts")
		}
	}
	return s.store.SoftDeleteJob(ctx, jobID)
}

// WorkerClaim is called by a worker process to claim the next available job
// of the given type in one project. Returns ErrNotFound when none is pending.
func (s *MediaServices) WorkerClaim(ctx context.Context, projectID uuid.UUID, jobType model.JobType, workerID string) (*model.LiveProcessingJob, error) {
	if strings.HasPrefix(workerID, "binary:") {
		return nil, mediaerr.New(mediaerr.CodeInvalidRequest, "reserved worker ID")
	}
	job, err := s.store.ClaimNextPendingJob(ctx, jobType, workerID, &projectID)
	if errors.Is(err, repository.ErrNotFound) {
		return nil, mediaerr.New(mediaerr.CodeNotFound, "no pending job")
	}
	return job, err
}

// WorkerStart is called by a worker after it has begun processing.
func (s *MediaServices) WorkerStart(ctx context.Context, projectID, jobID uuid.UUID, workerID string) (*model.LiveProcessingJob, error) {
	if _, err := s.projectJob(ctx, jobID, projectID); err != nil {
		return nil, err
	}
	return s.store.StartJob(ctx, jobID, workerID)
}

// WorkerFinish is called by a worker on successful completion.
func (s *MediaServices) WorkerFinish(ctx context.Context, projectID, jobID uuid.UUID, workerID string, resultRef json.RawMessage) (*model.LiveProcessingJob, error) {
	if _, err := s.projectJob(ctx, jobID, projectID); err != nil {
		return nil, err
	}
	out, err := s.store.FinishJob(ctx, jobID, workerID, resultRef)
	if err != nil {
		return nil, err
	}
	s.emit(out.ProjectID, out.SessionID, EvJobDone, map[string]interface{}{
		"job_id": out.ID, "job_type": string(out.JobType), "result_ref": out.ResultRef,
	})
	return out, nil
}

// WorkerFail is called by a worker when processing fails. The job will be
// automatically retried if retry_count < max_retries.
func (s *MediaServices) WorkerFail(ctx context.Context, projectID, jobID uuid.UUID, workerID, errMsg string) (*model.LiveProcessingJob, error) {
	if _, err := s.projectJob(ctx, jobID, projectID); err != nil {
		return nil, err
	}
	out, err := s.store.FailJob(ctx, jobID, workerID, errMsg)
	if err != nil {
		return nil, err
	}
	if out.State == model.JobStateFailed {
		s.emit(out.ProjectID, out.SessionID, EvJobFailed, map[string]interface{}{
			"job_id": out.ID, "job_type": string(out.JobType),
			"error_message": out.ErrorMessage, "retry_count": out.RetryCount,
		})
	} else {
		s.emit(out.ProjectID, out.SessionID, EvJobStateChanged, map[string]interface{}{
			"job_id": out.ID, "job_type": string(out.JobType),
			"state": string(out.State), "progress_pct": nil,
		})
	}
	return out, nil
}
