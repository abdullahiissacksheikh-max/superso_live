package api

// F08/F09/F10 handlers: node management, recording consent, processing jobs,
// viewer leases.

import (
	"encoding/json"
	"log/slog"
	"strings"
	extMiddleware "superso.io/core/internal/modules/extauth/middleware"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"superso.io/core/internal/modules/media/dto"
	mediaerr "superso.io/core/internal/modules/media/errors"
	"superso.io/core/internal/modules/media/model"
	"superso.io/core/internal/modules/media/service"
)

// ── F08 Node management (admin-only) ─────────────────────────────────────────

// ListNodes returns all media nodes, optionally filtered by state.
func (h *Handlers) ListNodes(c *fiber.Ctx) error {
	var state model.NodeState
	if s := c.Query("state"); s != "" {
		state = model.NodeState(s)
	}
	nodes, err := h.svcs.GetNodes(c.UserContext(), state)
	if err != nil {
		return fail(c, err)
	}
	return ok(c, fiber.StatusOK, "nodes loaded", nodes)
}

// NodeHeartbeat registers or refreshes a node. Workers call this periodically.
func (h *Handlers) NodeHeartbeat(c *fiber.Ctx) error {
	var req struct {
		ExternalID string `json:"external_id"`
		Region     string `json:"region"`
		Capacity   int    `json:"capacity"`
	}
	if err := body(c, &req); err != nil {
		return fail(c, err)
	}
	if req.ExternalID == "" {
		return fail(c, mediaerr.New(mediaerr.CodeInvalidRequest, "external_id required"))
	}
	node, err := h.svcs.NodeHeartbeat(c.UserContext(), req.ExternalID, req.Region, req.Capacity)
	if err != nil {
		return fail(c, err)
	}
	return ok(c, fiber.StatusOK, "heartbeat recorded", node)
}

// DrainNode transitions a node to draining, then offline after a grace period.
func (h *Handlers) DrainNode(c *fiber.Ctx) error {
	nodeID, err := uuidParam(c, "nodeId")
	if err != nil {
		return fail(c, err)
	}
	var req struct {
		GraceSec int `json:"grace_sec"`
	}
	_ = body(c, &req)
	if req.GraceSec <= 0 {
		req.GraceSec = 60
	}
	if err := h.svcs.DrainNode(c.UserContext(), nodeID, req.GraceSec); err != nil {
		return fail(c, err)
	}
	return ok(c, fiber.StatusOK, "node draining", nil)
}

// GetSessionPlacement returns the current placement for a session.
func (h *Handlers) GetSessionPlacement(c *fiber.Ctx) error {
	sess := session(c)
	res, err := h.svcs.EnsurePlacement(c.UserContext(), sess.ID)
	if err != nil {
		return fail(c, err)
	}
	return ok(c, fiber.StatusOK, "placement loaded", fiber.Map{
		"placement": res.Placement,
		"node":      res.Node,
		"epoch":     res.Epoch,
	})
}

// PlacementStats returns session counts per node.
func (h *Handlers) PlacementStats(c *fiber.Ctx) error {
	stats, err := h.svcs.GetPlacementStats(c.UserContext())
	if err != nil {
		return fail(c, err)
	}
	return ok(c, fiber.StatusOK, "placement stats loaded", stats)
}

// ── F09 Recording consent ─────────────────────────────────────────────────────

// SetConsent records or updates a participant's recording consent.
// Body: {"consent_state": "granted|denied|withdrawn", "scope": ["audio","video"]}
func (h *Handlers) SetConsent(c *fiber.Ctx) error {
	sess := session(c)
	var req struct {
		ConsentState  string          `json:"consent_state"`
		Scope         json.RawMessage `json:"scope"`
		ParticipantID *uuid.UUID      `json:"participant_id,omitempty"`
		UserID        *uuid.UUID      `json:"user_id,omitempty"`
	}
	if err := body(c, &req); err != nil {
		return fail(c, err)
	}
	if req.ConsentState == "" {
		return fail(c, mediaerr.New(mediaerr.CodeInvalidRequest, "consent_state required"))
	}
	if req.ConsentState == string(model.ConsentGranted) && (service.RequestsPush(req.Scope) || service.RequestsInbound(req.Scope)) &&
		(surface(c) == SurfaceAdmin || extMiddleware.IsTrustedServer(c) || userID(c) == nil || c.Get(ParticipantTokenHeader) == "") {
		return fail(c, mediaerr.New(mediaerr.CodeForbidden, "only the signed-in host with participant proof can authorize an external connection"))
	}
	if surface(c) != SurfaceAdmin && !extMiddleware.IsTrustedServer(c) {
		me, err := resolveMember(c, h.svcs)
		if err != nil {
			return fail(c, err)
		}
		if me == nil || me.Status.IsRemoved() ||
			(req.ParticipantID != nil && *req.ParticipantID != me.ID) ||
			(req.UserID != nil && (me.UserID == nil || *req.UserID != *me.UserID)) {
			return fail(c, mediaerr.New(mediaerr.CodeForbidden, "participants record only their own consent"))
		}
		req.ParticipantID, req.UserID = &me.ID, me.UserID
	}
	state := model.RecordingConsentState(req.ConsentState)
	if req.Scope == nil {
		req.Scope = json.RawMessage(`[]`)
	}
	consent, err := h.svcs.SetConsent(c.UserContext(), sess.ID, sess.ProjectID,
		req.ParticipantID, req.UserID, state, req.Scope)
	if err != nil {
		return fail(c, err)
	}
	return ok(c, fiber.StatusOK, "consent recorded", consent)
}

// GetConsent returns a consent record for a session/participant.
func (h *Handlers) GetConsent(c *fiber.Ctx) error {
	sess := session(c)
	var pid *uuid.UUID
	if s := c.Query("participant_id"); s != "" {
		id, err := uuid.Parse(s)
		if err != nil {
			return fail(c, mediaerr.New(mediaerr.CodeInvalidRequest, "invalid participant_id"))
		}
		pid = &id
	}
	if surface(c) != SurfaceAdmin && !extMiddleware.IsTrustedServer(c) {
		me, err := resolveMember(c, h.svcs)
		if err != nil {
			return fail(c, err)
		}
		switch {
		case me == nil || me.Status.IsRemoved():
			return fail(c, mediaerr.New(mediaerr.CodeForbidden, "you must be a participant to read consent"))
		case service.IsPrivileged(sess, me):
		case pid != nil && *pid != me.ID:
			return fail(c, mediaerr.New(mediaerr.CodeForbidden, "participants read only their own consent"))
		default:
			pid = &me.ID
		}
	}
	consent, err := h.svcs.GetConsent(c.UserContext(), sess.ID, pid)
	if err != nil {
		return fail(c, err)
	}
	return ok(c, fiber.StatusOK, "consent loaded", consent)
}

// ── Server-side recording ─────────────────────────────────────────────────────

func recordingRoom(c *fiber.Ctx) (uuid.UUID, error) {
	raw := c.Query("breakout_room_id")
	if raw == "" {
		return uuid.Nil, nil
	}
	id, err := uuid.Parse(raw)
	if err != nil || id == uuid.Nil {
		return uuid.Nil, mediaerr.New(mediaerr.CodeInvalidRequest, "invalid breakout_room_id")
	}
	return id, nil
}

// StartRecording begins capturing consenting participants.
func (h *Handlers) StartRecording(c *fiber.Ctx) error {
	room, err := recordingRoom(c)
	if err != nil {
		return fail(c, err)
	}
	if err := h.svcs.StartRoomRecording(c.UserContext(), session(c), room); err != nil {
		return fail(c, err)
	}
	return ok(c, fiber.StatusCreated, "recording started", fiber.Map{"recording": true})
}

// StopRecording stores the capture and returns the composite job.
func (h *Handlers) StopRecording(c *fiber.Ctx) error {
	room, err := recordingRoom(c)
	if err != nil {
		return fail(c, err)
	}
	job, err := h.svcs.StopRoomRecording(c.UserContext(), session(c), room)
	if err != nil {
		return fail(c, err)
	}
	return ok(c, fiber.StatusOK, "recording stopped", job)
}

// RecordingStatus tells anyone in the project whether the session is recorded.
func (h *Handlers) RecordingStatus(c *fiber.Ctx) error {
	room, err := recordingRoom(c)
	if err != nil {
		return fail(c, err)
	}
	active, paused, partial := h.svcs.RoomRecordingStatus(session(c).ID, room)
	return ok(c, fiber.StatusOK, "recording status", fiber.Map{"recording": active, "paused": paused, "partial": partial})
}
func (h *Handlers) PauseRecording(c *fiber.Ctx) error {
	room, err := recordingRoom(c)
	if err != nil {
		return fail(c, err)
	}
	if err := h.svcs.PauseRoomRecording(session(c).ID, room, true); err != nil {
		return fail(c, err)
	}
	return h.RecordingStatus(c)
}
func (h *Handlers) ResumeRecording(c *fiber.Ctx) error {
	room, err := recordingRoom(c)
	if err != nil {
		return fail(c, err)
	}
	if err := h.svcs.PauseRoomRecording(session(c).ID, room, false); err != nil {
		return fail(c, err)
	}
	return h.RecordingStatus(c)
}

// ── F09 Processing jobs ───────────────────────────────────────────────────────

// CreateJob creates a new processing job for a session.
func (h *Handlers) CreateJob(c *fiber.Ctx) error {
	sess := session(c)
	var req struct {
		JobType    string          `json:"job_type"`
		SourceRef  json.RawMessage `json:"source_ref,omitempty"`
		MaxRetries int16           `json:"max_retries"`
	}
	if err := body(c, &req); err != nil {
		return fail(c, err)
	}
	if req.JobType == "" {
		return fail(c, mediaerr.New(mediaerr.CodeInvalidRequest, "job_type required"))
	}
	if req.MaxRetries <= 0 {
		req.MaxRetries = 3
	}
	// A source names files the job will turn into playable output, so only the
	// project owner or a trusted server may choose it, not a session host.
	if len(req.SourceRef) > 0 && surface(c) != SurfaceAdmin && !extMiddleware.IsTrustedServer(c) {
		return fail(c, mediaerr.New(mediaerr.CodeForbidden, "source_ref needs a trusted server key"))
	}
	job, err := h.svcs.CreateJob(c.UserContext(), &model.LiveProcessingJob{
		SessionID:  sess.ID,
		ProjectID:  sess.ProjectID,
		JobType:    model.JobType(req.JobType),
		SourceRef:  req.SourceRef,
		MaxRetries: req.MaxRetries,
	})
	if err != nil {
		return fail(c, err)
	}
	return ok(c, fiber.StatusCreated, "job created", job)
}

// ListJobs returns processing jobs for a session.
func (h *Handlers) ListJobs(c *fiber.Ctx) error {
	sess := session(c)
	var state model.JobState
	if s := c.Query("state"); s != "" {
		state = model.JobState(s)
	}
	jobs, err := h.svcs.ListJobs(c.UserContext(), sess.ID, state)
	if err != nil {
		return fail(c, err)
	}
	if !canManage(c, h.svcs) {
		for i := range jobs {
			jobs[i].SourceRef = nil
		}
	}
	return ok(c, fiber.StatusOK, "jobs loaded", jobs)
}

// GetJob returns a single processing job.
func (h *Handlers) GetJob(c *fiber.Ctx) error {
	sess := session(c)
	jobID, err := uuidParam(c, "jobId")
	if err != nil {
		return fail(c, err)
	}
	job, err := h.svcs.SessionJob(c.UserContext(), jobID, sess.ID, sess.ProjectID)
	if err != nil {
		return fail(c, err)
	}
	if !canManage(c, h.svcs) {
		job.SourceRef = nil // names stored files and operator paths
	}
	return ok(c, fiber.StatusOK, "job loaded", job)
}

// CancelJob cancels a pending or claimed job.
func (h *Handlers) CancelJob(c *fiber.Ctx) error {
	sess := session(c)
	jobID, err := uuidParam(c, "jobId")
	if err != nil {
		return fail(c, err)
	}
	job, err := h.svcs.CancelJob(c.UserContext(), jobID, sess.ID, sess.ProjectID)
	if err != nil {
		return fail(c, err)
	}
	return ok(c, fiber.StatusOK, "job cancelled", job)
}

// DeleteJob tombstones a terminal job.
func (h *Handlers) DeleteJob(c *fiber.Ctx) error {
	sess := session(c)
	jobID, err := uuidParam(c, "jobId")
	if err != nil {
		return fail(c, err)
	}
	if err := h.svcs.DeleteJob(c.UserContext(), jobID, sess.ID, sess.ProjectID); err != nil {
		return fail(c, err)
	}
	return ok(c, fiber.StatusOK, "job deleted", nil)
}

// ── F09 Worker endpoints (server-key only) ───────────────────────────────────

// WorkerClaim atomically claims the next pending job of a given type.
func (h *Handlers) WorkerClaim(c *fiber.Ctx) error {
	var req struct {
		JobType  string `json:"job_type"`
		WorkerID string `json:"worker_id"`
	}
	if err := body(c, &req); err != nil {
		return fail(c, err)
	}
	if req.JobType == "" || req.WorkerID == "" {
		return fail(c, mediaerr.New(mediaerr.CodeInvalidRequest, "job_type and worker_id required"))
	}
	job, err := h.svcs.WorkerClaim(c.UserContext(), projectID(c), model.JobType(req.JobType), req.WorkerID)
	if err != nil {
		return fail(c, err)
	}
	return ok(c, fiber.StatusOK, "job claimed", job)
}

// WorkerStart marks a claimed job as running.
func (h *Handlers) WorkerStart(c *fiber.Ctx) error {
	jobID, err := uuidParam(c, "jobId")
	if err != nil {
		return fail(c, err)
	}
	var req struct {
		WorkerID string `json:"worker_id"`
	}
	if err := body(c, &req); err != nil {
		return fail(c, err)
	}
	job, err := h.svcs.WorkerStart(c.UserContext(), projectID(c), jobID, req.WorkerID)
	if err != nil {
		return fail(c, err)
	}
	return ok(c, fiber.StatusOK, "job started", job)
}

// WorkerFinish marks a running job as done.
func (h *Handlers) WorkerFinish(c *fiber.Ctx) error {
	jobID, err := uuidParam(c, "jobId")
	if err != nil {
		return fail(c, err)
	}
	var req struct {
		WorkerID  string          `json:"worker_id"`
		ResultRef json.RawMessage `json:"result_ref,omitempty"`
	}
	if err := body(c, &req); err != nil {
		return fail(c, err)
	}
	job, err := h.svcs.WorkerFinish(c.UserContext(), projectID(c), jobID, req.WorkerID, req.ResultRef)
	if err != nil {
		return fail(c, err)
	}
	return ok(c, fiber.StatusOK, "job finished", job)
}

// WorkerFail marks a running job as failed and auto-resets to pending if retries remain.
func (h *Handlers) WorkerFail(c *fiber.Ctx) error {
	jobID, err := uuidParam(c, "jobId")
	if err != nil {
		return fail(c, err)
	}
	var req struct {
		WorkerID string `json:"worker_id"`
		Error    string `json:"error"`
	}
	if err := body(c, &req); err != nil {
		return fail(c, err)
	}
	job, err := h.svcs.WorkerFail(c.UserContext(), projectID(c), jobID, req.WorkerID, req.Error)
	if err != nil {
		return fail(c, err)
	}
	return ok(c, fiber.StatusOK, "job failed", job)
}

// ── F10 Viewer leases ─────────────────────────────────────────────────────────

// IssueViewerLease creates a short-lived token authorizing CDN stream access.
func (h *Handlers) IssueViewerLease(c *fiber.Ctx) error {
	sess := session(c)
	var req struct {
		DeliveryType  string     `json:"delivery_type"`
		ParticipantID *uuid.UUID `json:"participant_id,omitempty"`
		JobID         *uuid.UUID `json:"job_id,omitempty"`
	}
	if err := body(c, &req); err != nil {
		return fail(c, err)
	}
	dt := model.DeliveryType(req.DeliveryType)
	if dt == "" {
		dt = model.DeliveryHLS
	}
	if dt != model.DeliveryHLS {
		return fail(c, mediaerr.New(mediaerr.CodeInvalidRequest, "only HLS delivery is available"))
	}
	if req.JobID != nil {
		me, err := h.authorizeRecordingLease(c, sess, *req.JobID, req.ParticipantID)
		if err != nil {
			return fail(c, err)
		}
		// Tie a participant's lease to them so removal ends their playback.
		if me != nil {
			req.ParticipantID = &me.ID
		}
	} else {
		me, err := resolveMember(c, h.svcs)
		if err != nil {
			return fail(c, err)
		}
		req.ParticipantID = nil
		if me != nil && admitted(me) {
			req.ParticipantID = &me.ID
		}
	}
	lease, err := h.svcs.IssueViewerLease(c.UserContext(), sess.ID, sess.ProjectID,
		req.ParticipantID, req.JobID, dt)
	if err != nil {
		return fail(c, err)
	}
	return ok(c, fiber.StatusCreated, "lease issued", lease)
}

// RenewViewerLease extends a lease's expiry.
func (h *Handlers) RenewViewerLease(c *fiber.Ctx) error {
	leaseToken := c.Params("leaseToken")
	if leaseToken == "" {
		return fail(c, mediaerr.New(mediaerr.CodeInvalidRequest, "lease token required"))
	}
	lease, err := h.svcs.RenewViewerLease(c.UserContext(), leaseToken)
	if err != nil {
		return fail(c, err)
	}
	return ok(c, fiber.StatusOK, "lease renewed", lease)
}

// admitted reports whether a participant is currently let into the session.
func admitted(p *model.LiveParticipant) bool {
	return p.Status == model.ParticipantStatusReady || p.Status == model.ParticipantStatusJoined
}

// authorizeRecordingLease restricts playback of a session's recording to the
// project owner, a trusted server key, or a participant currently admitted to
// the session: someone waiting or gone does not qualify. An ordinary write key
// may be embedded in a client, so it is not enough on its own. The participant
// is returned when access rests on their membership.
func (h *Handlers) authorizeRecordingLease(c *fiber.Ctx, sess *model.LiveSession, jobID uuid.UUID, binding *uuid.UUID) (*model.LiveParticipant, error) {
	job, err := h.svcs.GetJob(c.UserContext(), jobID)
	if err != nil || job.ProjectID != sess.ProjectID || job.SessionID != sess.ID {
		return nil, mediaerr.New(mediaerr.CodeNotFound, "job not found in this session")
	}
	trusted := surface(c) == SurfaceAdmin || extMiddleware.IsTrustedServer(c)
	if job.JobType == model.JobTypeRecordIndividual {
		if binding != nil {
			return nil, mediaerr.New(mediaerr.CodeInvalidRequest, "individual export leases cannot bind a participant")
		}
		if !trusted || job.State != model.JobStateDone {
			return nil, mediaerr.New(mediaerr.CodeForbidden, "individual export requires project authority and a completed job")
		}
		if _, err := service.IndividualSource(c.UserContext(), h.svcs.ActiveRepository(), job, false); err != nil {
			return nil, err
		}
	}
	if trusted {
		return nil, nil
	}
	me, err := resolveMember(c, h.svcs)
	if err != nil {
		return nil, err
	}
	if me == nil || !admitted(me) {
		return nil, mediaerr.New(mediaerr.CodeUnauthorized, "only participants of this session may play its recording")
	}
	var ref struct {
		BreakoutID *uuid.UUID `json:"breakout_id"`
	}
	if len(job.SourceRef) > 0 {
		if err := json.Unmarshal(job.SourceRef, &ref); err != nil {
			return nil, mediaerr.New(mediaerr.CodeInvalidState, "invalid recording source")
		}
		if ref.BreakoutID != nil && !service.IsPrivileged(sess, me) {
			return nil, mediaerr.New(mediaerr.CodeForbidden, "breakout playback requires the host")
		}
	}
	return me, nil
}

// RevokeViewerLease immediately invalidates a lease.
func (h *Handlers) RevokeViewerLease(c *fiber.Ctx) error {
	leaseToken := c.Params("leaseToken")
	if leaseToken == "" {
		return fail(c, mediaerr.New(mediaerr.CodeInvalidRequest, "lease token required"))
	}
	if err := h.svcs.RevokeViewerLease(c.UserContext(), leaseToken); err != nil {
		return fail(c, err)
	}
	return ok(c, fiber.StatusOK, "lease revoked", nil)
}

// DeliverStream validates a viewer lease and serves the content behind it.
// Recordings held by the Storage Engine are served as a manifest whose segment
// URIs come back through DeliverSegment, so every request rechecks the lease and
// revocation takes effect immediately. Legacy CDN outputs are redirected to.
func (h *Handlers) DeliverStream(c *fiber.Ctx) error {
	lease, output, err := h.leaseOutput(c)
	if err != nil {
		return fail(c, err)
	}
	c.Set("Cache-Control", "private, no-store")
	if c.Query("thumbnail") != "" {
		recordings := h.svcs.Recordings()
		if output == nil || output.ThumbnailFileID == uuid.Nil || recordings == nil || lease.JobID == nil {
			return c.SendStatus(fiber.StatusNotFound)
		}
		data, err := recordings.PlaybackThumbnail(c.UserContext(), lease.ProjectID, *lease.JobID, output.StorageFileID, output.ThumbnailFileID)
		if err != nil {
			return c.SendStatus(fiber.StatusNotFound)
		}
		c.Set("Content-Type", "image/jpeg")
		c.Set("X-Content-Type-Options", "nosniff")
		return c.Send(data)
	}
	if output == nil && c.Query("live") != "" {
		return h.deliverLive(c, lease)
	}
	// No job attached — lease is for a live session stream.
	// Return the lease metadata so the client can build the WebRTC signalling URL.
	if output == nil {
		return ok(c, fiber.StatusOK, "lease valid", lease)
	}
	if output.StorageFileID != uuid.Nil {
		recordings := h.svcs.Recordings()
		if recordings == nil {
			return fail(c, mediaerr.New(mediaerr.CodeNotFound, "recording storage is not available"))
		}
		manifest, err := recordings.PlaybackManifest(c.UserContext(), lease.ProjectID, output.StorageFileID)
		if err != nil {
			slog.Error("media: playback manifest unavailable", "lease_job", *lease.JobID, "error", err)
			return fail(c, mediaerr.New(mediaerr.CodeNotFound, "recording is not available"))
		}
		c.Set("Content-Type", "application/vnd.apple.mpegurl")
		return c.Send(manifest)
	}
	for _, url := range []string{output.HLSManifest, output.CDNURL, output.OutputRef} {
		if strings.HasPrefix(url, "https://") {
			return c.Redirect(url, fiber.StatusFound)
		}
	}
	return fail(c, mediaerr.New(mediaerr.CodeNotFound, "job has no output yet"))
}

// DeliverSegment serves one recording segment under a valid viewer lease.
func (h *Handlers) DeliverSegment(c *fiber.Ctx) error {
	lease, output, err := h.leaseOutput(c)
	if err != nil {
		return fail(c, err)
	}
	segmentID, parseErr := uuid.Parse(c.Params("fileId"))
	recordings := h.svcs.Recordings()
	if parseErr != nil || output == nil || output.StorageFileID == uuid.Nil || recordings == nil {
		return fail(c, mediaerr.New(mediaerr.CodeNotFound, "segment not found"))
	}
	d, err := recordings.PlaybackSegment(c.UserContext(), lease.ProjectID, output.StorageFileID, segmentID, time.Until(lease.ExpiresAt))
	if err != nil {
		return fail(c, mediaerr.New(mediaerr.CodeNotFound, "segment not found"))
	}
	c.Set("Cache-Control", "private, no-store")
	if d.Body == nil {
		return c.Redirect(d.RedirectURL, fiber.StatusFound)
	}
	c.Set("X-Content-Type-Options", "nosniff")
	c.Set("Content-Type", "video/mp2t")
	return c.SendStream(d.Body, int(d.File.SizeBytes))
}

type jobOutput struct {
	ThumbnailFileID uuid.UUID `json:"thumbnail_file_id"`
	StorageFileID   uuid.UUID `json:"storage_file_id"`
	HLSManifest     string    `json:"hls_manifest"`
	CDNURL          string    `json:"cdn_url"`
	OutputRef       string    `json:"output_ref"`
}

// leaseOutput validates the lease in the URL and, when it names a job, returns
// that job's output. A job from another project or session is never exposed.
func (h *Handlers) leaseOutput(c *fiber.Ctx) (*model.LiveViewerLease, *jobOutput, error) {
	leaseToken := c.Params("leaseToken")
	if leaseToken == "" {
		return nil, nil, mediaerr.New(mediaerr.CodeUnauthorized, "lease token required")
	}
	lease, err := h.svcs.GetViewerLeaseByToken(c.UserContext(), leaseToken)
	if err != nil || lease.JobID == nil {
		return lease, nil, err
	}
	job, err := h.svcs.GetJob(c.UserContext(), *lease.JobID)
	if err != nil || job.ProjectID != lease.ProjectID || job.SessionID != lease.SessionID {
		return nil, nil, mediaerr.New(mediaerr.CodeNotFound, "job not found for lease")
	}
	if job.JobType == model.JobTypeRecordIndividual {
		if lease.ParticipantID != nil || job.State != model.JobStateDone {
			return nil, nil, mediaerr.New(mediaerr.CodeForbidden, "individual export unavailable")
		}
		if _, err := service.IndividualSource(c.UserContext(), h.svcs.ActiveRepository(), job, false); err != nil {
			return nil, nil, err
		}
	}
	if lease.ParticipantID != nil {
		p, err := h.svcs.ParticipantInSession(c.UserContext(), lease.SessionID, *lease.ParticipantID)
		if err != nil || !admitted(p) {
			return nil, nil, mediaerr.New(mediaerr.CodeUnauthorized, "participant may no longer play this recording")
		}
		var ref struct {
			BreakoutID *uuid.UUID `json:"breakout_id"`
		}
		if len(job.SourceRef) > 0 && json.Unmarshal(job.SourceRef, &ref) != nil {
			return nil, nil, mediaerr.New(mediaerr.CodeInvalidState, "invalid recording source")
		}
		if ref.BreakoutID != nil {
			sess, err := h.svcs.SessionInProject(c.UserContext(), lease.ProjectID, lease.SessionID)
			if err != nil || !service.IsPrivileged(sess, p) {
				return nil, nil, mediaerr.New(mediaerr.CodeForbidden, "breakout playback requires the host")
			}
		}
	}
	output := &jobOutput{}
	if len(job.ResultRef) > 0 {
		if err := json.Unmarshal(job.ResultRef, output); err != nil {
			return nil, nil, mediaerr.New(mediaerr.CodeNotFound, "job has no output yet")
		}
	}
	return lease, output, nil
}

// ── F11: Regional scaling ─────────────────────────────────────────────────────

// ListRegions returns all configured regions for a project.
func (h *Handlers) ListRegions(c *fiber.Ctx) error {
	pid := projectID(c)
	regions, err := h.svcs.ListRegions(c.UserContext(), pid)
	if err != nil {
		return fail(c, err)
	}
	return ok(c, fiber.StatusOK, "regions", regions)
}

// UpsertRegion creates or updates a region for a project.
func (h *Handlers) UpsertRegion(c *fiber.Ctx) error {
	pid := projectID(c)
	var body struct {
		Name          string  `json:"name"`
		DisplayName   *string `json:"display_name"`
		AdmissionMode string  `json:"admission_mode"`
		RelayEnabled  bool    `json:"relay_enabled"`
		MaxRelayHops  int     `json:"max_relay_hops"`
	}
	if err := c.BodyParser(&body); err != nil {
		return fail(c, mediaerr.New(mediaerr.CodeInvalidRequest, "invalid body"))
	}
	if body.Name == "" {
		return fail(c, mediaerr.New(mediaerr.CodeInvalidRequest, "name required"))
	}
	r, err := h.svcs.UpsertRegion(c.UserContext(), pid, body.Name, body.AdmissionMode, body.RelayEnabled, body.MaxRelayHops, body.DisplayName)
	if err != nil {
		return fail(c, err)
	}
	return ok(c, fiber.StatusOK, "region", r)
}

// DeleteRegion removes a region by ID.
func (h *Handlers) DeleteRegion(c *fiber.Ctx) error {
	pid := projectID(c)
	regionID, err := uuidParam(c, "regionId")
	if err != nil {
		return err
	}
	if err := h.svcs.DeleteRegion(c.UserContext(), pid, regionID); err != nil {
		return fail(c, err)
	}
	return ok(c, fiber.StatusOK, "region deleted", nil)
}

// ── F12: E2EE key announcement ────────────────────────────────────────────────

// AnnounceE2EEKey stores a participant's public key for E2EE key agreement.
// Requires a valid participant token to identify and authenticate the participant.
func (h *Handlers) AnnounceE2EEKey(c *fiber.Ctx) error {
	sess := session(c)
	// Resolve caller from participant token or user JWT (must be a live participant).
	me, err := resolveMember(c, h.svcs)
	if err != nil {
		return fail(c, mediaerr.New(mediaerr.CodeUnauthorized, "valid participant token required"))
	}
	if me == nil || me.Status.IsRemoved() {
		return fail(c, mediaerr.New(mediaerr.CodeForbidden, "you must be a participant to announce E2EE keys"))
	}
	var req struct {
		Epoch     int    `json:"epoch"`
		PublicKey string `json:"public_key"`
		Algorithm string `json:"algorithm"`
	}
	if err := body(c, &req); err != nil {
		return fail(c, err)
	}
	key, err := h.svcs.AnnounceE2EEKey(c.UserContext(), sess.ProjectID, sess.ID, me.ID, req.Epoch, req.PublicKey, req.Algorithm)
	if err != nil {
		return fail(c, err)
	}
	return ok(c, fiber.StatusCreated, "key announced", dto.ToE2EEKeyResponse(key))
}

// ListE2EEKeys returns all announced public keys for a session.
func (h *Handlers) ListE2EEKeys(c *fiber.Ctx) error {
	sess := session(c)
	keys, err := h.svcs.ListE2EEKeys(c.UserContext(), sess.ID)
	if err != nil {
		return fail(c, err)
	}
	proofs, e := h.svcs.MemberProofs(c.UserContext(), sess.ProjectID, sess.ID, keys)
	if e != nil {
		return fail(c, e)
	}
	c.Set("Cache-Control", "private, no-store")
	out := make([]dto.E2EEKeyResponse, len(keys))
	for i, k := range keys {
		out[i] = dto.ToE2EEKeyResponse(k)
		out[i].Membership = proofs[k.ID]
	}
	return ok(c, fiber.StatusOK, "keys", out)
}
