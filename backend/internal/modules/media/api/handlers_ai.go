package api

// F12-AI: AI pipeline job handlers.

import (
	"github.com/gofiber/fiber/v2"
	mediaerr "superso.io/core/internal/modules/media/errors"
	"superso.io/core/internal/modules/media/model"
)

// RequestAIJob creates an AI pipeline job for a session.
// Body: {"purpose": "summary", "provider": "internal"}
func (h *Handlers) RequestAIJob(c *fiber.Ctx) error {
	sess := session(c)
	var req struct {
		Purpose  string `json:"purpose"`
		Provider string `json:"provider,omitempty"`
	}
	if err := body(c, &req); err != nil {
		return fail(c, err)
	}
	if req.Purpose == "" {
		return fail(c, mediaerr.New(mediaerr.CodeInvalidRequest, "purpose required"))
	}
	job, err := h.svcs.RequestAIJob(c.UserContext(), sess.ID, sess.ProjectID, model.AIPurpose(req.Purpose), req.Provider)
	if err != nil {
		return fail(c, err)
	}
	return ok(c, fiber.StatusCreated, "AI job requested", job)
}

// ListAIJobs returns AI jobs for a session.
func (h *Handlers) ListAIJobs(c *fiber.Ctx) error {
	sess := session(c)
	var statePtr *model.AIJobState
	if s := c.Query("state"); s != "" {
		state := model.AIJobState(s)
		statePtr = &state
	}
	jobs, err := h.svcs.ListAIJobs(c.UserContext(), sess.ID, statePtr)
	if err != nil {
		return fail(c, err)
	}
	return ok(c, fiber.StatusOK, "AI jobs loaded", jobs)
}

// GetAIJob returns a single AI job.
func (h *Handlers) GetAIJob(c *fiber.Ctx) error {
	sess := session(c)
	jobID, err := uuidParam(c, "jobId")
	if err != nil {
		return fail(c, err)
	}
	job, err := h.svcs.SessionAIJob(c.UserContext(), jobID, sess.ID, sess.ProjectID)
	if err != nil {
		return fail(c, err)
	}
	return ok(c, fiber.StatusOK, "AI job loaded", job)
}

// ProcessAIJob runs a pending AI job through the project's AI Gateway.
// Body: {"transcript": "..."}
func (h *Handlers) ProcessAIJob(c *fiber.Ctx) error {
	sess := session(c)
	jobID, err := uuidParam(c, "jobId")
	if err != nil {
		return fail(c, err)
	}
	var req struct {
		Transcript string `json:"transcript"`
	}
	if err := body(c, &req); err != nil {
		return fail(c, err)
	}
	job, err := h.svcs.ProcessAIJob(c.UserContext(), jobID, sess.ID, sess.ProjectID, req.Transcript)
	if err != nil {
		return fail(c, err)
	}
	return ok(c, fiber.StatusOK, "AI job processed", job)
}

// CancelAIJob cancels a pending AI job.
func (h *Handlers) CancelAIJob(c *fiber.Ctx) error {
	sess := session(c)
	jobID, err := uuidParam(c, "jobId")
	if err != nil {
		return fail(c, err)
	}
	if err := h.svcs.CancelAIJob(c.UserContext(), jobID, sess.ID, sess.ProjectID); err != nil {
		return fail(c, err)
	}
	return c.SendStatus(fiber.StatusNoContent)
}
