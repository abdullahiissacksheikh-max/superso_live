package api

import (
	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"superso.io/core/internal/modules/media/dto"
	mediaerr "superso.io/core/internal/modules/media/errors"
	"superso.io/core/internal/modules/media/service"
)

// ── Waiting room ──────────────────────────────────────────────────────────────

func (h *Handlers) WaitingQueue(c *fiber.Ctx) error {
	q, err := h.svcs.WaitingQueue(c.Context(), session(c))
	if err != nil {
		return fail(c, err)
	}
	return ok(c, fiber.StatusOK, "waiting queue loaded", fiber.Map{"entries": q, "total": len(q)})
}

// WaitingEntry returns one entry: to a host, or to the waiting participant
// itself (participant token / user JWT).
func (h *Handlers) WaitingEntry(c *fiber.Ctx) error {
	eid, err := uuidParam(c, "entryId")
	if err != nil {
		return fail(c, err)
	}
	e, err := h.svcs.WaitingEntry(c.Context(), session(c).ID, eid)
	if err != nil {
		return fail(c, err)
	}
	if surface(c) == SurfaceSDK {
		me, err := resolveMember(c, h.svcs)
		if err != nil {
			return fail(c, err)
		}
		if me == nil || (me.ID != e.ParticipantID && !service.IsPrivileged(session(c), me)) {
			return fail(c, mediaerr.ErrWaitingNotFound)
		}
	}
	return ok(c, fiber.StatusOK, "waiting entry loaded", dto.ToWaitingEntry(e))
}

func (h *Handlers) DecideWaiting(decision string) fiber.Handler {
	return func(c *fiber.Ctx) error {
		eid, err := uuidParam(c, "entryId")
		if err != nil {
			return fail(c, err)
		}
		var req dto.ReasonRequest
		if err := body(c, &req); err != nil {
			return fail(c, err)
		}
		e, err := h.svcs.DecideWaiting(c.Context(), actor(c), session(c), eid, decision, req.Reason)
		if err != nil {
			return fail(c, err)
		}
		return ok(c, fiber.StatusOK, "participant "+decision, dto.ToWaitingEntry(e))
	}
}

func (h *Handlers) AdmitAll(c *fiber.Ctx) error {
	n, err := h.svcs.AdmitAll(c.Context(), actor(c), session(c))
	if err != nil {
		return fail(c, err)
	}
	return ok(c, fiber.StatusOK, "waiting participants admitted", fiber.Map{"admitted": n})
}

// ── Breakout rooms ────────────────────────────────────────────────────────────

func (h *Handlers) ListBreakoutRooms(c *fiber.Ctx) error {
	rs, err := h.svcs.BreakoutRooms(c.Context(), session(c).ID)
	if err != nil {
		return fail(c, err)
	}
	return ok(c, fiber.StatusOK, "breakout rooms loaded", fiber.Map{"rooms": rs, "total": len(rs)})
}

func (h *Handlers) GetBreakoutRoom(c *fiber.Ctx) error {
	rid, err := uuidParam(c, "roomId")
	if err != nil {
		return fail(c, err)
	}
	r, err := h.svcs.BreakoutRoom(c.Context(), session(c).ID, rid)
	if err != nil {
		return fail(c, err)
	}
	return ok(c, fiber.StatusOK, "breakout room loaded", r)
}

func (h *Handlers) CreateBreakoutRoom(c *fiber.Ctx) error {
	var req dto.BreakoutRoomRequest
	if err := body(c, &req); err != nil {
		return fail(c, err)
	}
	r, err := h.svcs.CreateBreakoutRoom(c.Context(), actor(c), session(c), req.Title)
	if err != nil {
		return fail(c, err)
	}
	return ok(c, fiber.StatusCreated, "breakout room created", r)
}

func (h *Handlers) RenameBreakoutRoom(c *fiber.Ctx) error {
	rid, err := uuidParam(c, "roomId")
	if err != nil {
		return fail(c, err)
	}
	var req dto.BreakoutRoomRequest
	if err := body(c, &req); err != nil {
		return fail(c, err)
	}
	r, err := h.svcs.RenameBreakoutRoom(c.Context(), actor(c), session(c), rid, req.Title)
	if err != nil {
		return fail(c, err)
	}
	return ok(c, fiber.StatusOK, "breakout room updated", r)
}

func (h *Handlers) CloseBreakoutRoom(c *fiber.Ctx) error {
	rid, err := uuidParam(c, "roomId")
	if err != nil {
		return fail(c, err)
	}
	if err := h.svcs.CloseBreakoutRoom(c.Context(), actor(c), session(c), rid); err != nil {
		return fail(c, err)
	}
	return ok(c, fiber.StatusOK, "breakout room closed", nil)
}

func (h *Handlers) CloseAllBreakoutRooms(c *fiber.Ctx) error {
	n, err := h.svcs.CloseAllBreakoutRooms(c.Context(), actor(c), session(c))
	if err != nil {
		return fail(c, err)
	}
	return ok(c, fiber.StatusOK, "breakout rooms closed", fiber.Map{"closed": n})
}

func (h *Handlers) DeleteBreakoutRoom(c *fiber.Ctx) error {
	rid, err := uuidParam(c, "roomId")
	if err != nil {
		return fail(c, err)
	}
	if err := h.svcs.DeleteBreakoutRoom(c.Context(), actor(c), session(c), rid); err != nil {
		return fail(c, err)
	}
	return ok(c, fiber.StatusOK, "breakout room deleted", nil)
}

func (h *Handlers) MoveToBreakout(c *fiber.Ctx) error {
	rid, err := uuidParam(c, "roomId")
	if err != nil {
		return fail(c, err)
	}
	a, err := h.svcs.MoveToBreakout(c.Context(), actor(c), session(c), rid, participant(c))
	if err != nil {
		return fail(c, err)
	}
	return ok(c, fiber.StatusOK, "participant moved", a)
}

func (h *Handlers) ReturnFromBreakout(c *fiber.Ctx) error {
	if err := h.svcs.ReturnFromBreakout(c.Context(), actor(c), session(c), participant(c)); err != nil {
		return fail(c, err)
	}
	return ok(c, fiber.StatusOK, "participant returned to the main session", nil)
}

// ── Speaker queue & attendance ────────────────────────────────────────────────

func (h *Handlers) SpeakerQueue(c *fiber.Ctx) error {
	q, err := h.svcs.SpeakerQueue(c.Context(), session(c).ID)
	if err != nil {
		return fail(c, err)
	}
	return ok(c, fiber.StatusOK, "speaker queue loaded", dto.SpeakerQueue{SessionID: session(c).ID, Entries: q, Total: len(q)})
}

// JoinSpeakerQueue: body participant_id must be the caller (SDK) — admins
// may enqueue anyone of the session.
func (h *Handlers) JoinSpeakerQueue(c *fiber.Ctx) error {
	var req dto.JoinSpeakerQueueRequest
	if err := body(c, &req); err != nil {
		return fail(c, err)
	}
	if req.ParticipantID == uuid.Nil {
		return fail(c, mediaerr.New(mediaerr.CodeValidationFailed, "participant_id is required"))
	}
	p, err := h.svcs.ParticipantInSession(c.Context(), session(c).ID, req.ParticipantID)
	if err != nil {
		return fail(c, err)
	}
	if surface(c) == SurfaceSDK {
		me, err := resolveMember(c, h.svcs)
		if err != nil {
			return fail(c, err)
		}
		if me == nil || me.ID != p.ID {
			return fail(c, mediaerr.New(mediaerr.CodeParticipantMismatch, "you can only join the queue as yourself"))
		}
	}
	e, err := h.svcs.JoinSpeakerQueue(c.Context(), session(c), p, req.Reason)
	if err != nil {
		return fail(c, err)
	}
	return ok(c, fiber.StatusCreated, "joined the speaker queue", e)
}

func (h *Handlers) LeaveSpeakerQueue(c *fiber.Ctx) error {
	if err := h.svcs.LeaveSpeakerQueue(c.Context(), actor(c), session(c), participant(c)); err != nil {
		return fail(c, err)
	}
	return ok(c, fiber.StatusOK, "left the speaker queue", nil)
}

func (h *Handlers) PromoteSpeaker(c *fiber.Ctx) error {
	var req dto.PromoteSpeakerRequest
	if err := body(c, &req); err != nil {
		return fail(c, err)
	}
	e, err := h.svcs.PromoteNextSpeaker(c.Context(), actor(c), session(c), req.EntryID)
	if err != nil {
		return fail(c, err)
	}
	return ok(c, fiber.StatusOK, "speaker promoted", e)
}

func (h *Handlers) EndSpeakerTurn(remove bool) fiber.Handler {
	return func(c *fiber.Ctx) error {
		eid, err := uuidParam(c, "entryId")
		if err != nil {
			return fail(c, err)
		}
		if err := h.svcs.EndSpeakerTurn(c.Context(), actor(c), session(c), eid, remove); err != nil {
			return fail(c, err)
		}
		msg := "speaker turn ended"
		if remove {
			msg = "speaker removed from the queue"
		}
		return ok(c, fiber.StatusOK, msg, nil)
	}
}

func (h *Handlers) SpeakerPriority(c *fiber.Ctx) error {
	eid, err := uuidParam(c, "entryId")
	if err != nil {
		return fail(c, err)
	}
	var req dto.SpeakerPriorityRequest
	if err := body(c, &req); err != nil {
		return fail(c, err)
	}
	if err := h.svcs.SetSpeakerPriority(c.Context(), actor(c), session(c), eid, req.Priority); err != nil {
		return fail(c, err)
	}
	return ok(c, fiber.StatusOK, "priority updated", nil)
}

func (h *Handlers) AttendanceSummary(c *fiber.Ctx) error {
	s, err := h.svcs.AttendanceSummary(c.Context(), session(c).ID)
	if err != nil {
		return fail(c, err)
	}
	return ok(c, fiber.StatusOK, "attendance summary", fiber.Map{"summary": s, "total": len(s)})
}

func (h *Handlers) AttendanceEvents(c *fiber.Ctx) error {
	limit, offset := page(c, 200)
	evs, total, err := h.svcs.AttendanceEvents(c.Context(), session(c).ID, limit, offset)
	if err != nil {
		return fail(c, err)
	}
	return list(c, "attendance events", evs, total, limit, offset, len(evs))
}
