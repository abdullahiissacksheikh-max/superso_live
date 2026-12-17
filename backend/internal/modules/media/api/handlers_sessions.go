package api

import (
	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"superso.io/core/internal/modules/media/dto"
	mediaerr "superso.io/core/internal/modules/media/errors"
	"superso.io/core/internal/modules/media/model"
	"superso.io/core/internal/modules/media/repository"
	"superso.io/core/internal/modules/media/service"
)

// Handlers serves every Media endpoint on both routers.
type Handlers struct {
	svcs   *service.MediaServices
	secret string
}

// NewHandlers builds the handler set.
func NewHandlers(svcs *service.MediaServices, secret string) *Handlers {
	return &Handlers{svcs: svcs, secret: secret}
}

func (h *Handlers) sessionDTO(c *fiber.Ctx, s *model.LiveSession) dto.SessionResponse {
	// The join token is an invite secret: shown to the dashboard, to the
	// session owner and to privileged participants only.
	show := private(c)
	if !show {
		if uid := userID(c); uid != nil && s.CreatedBy == *uid {
			show = true
		} else if a := actor(c); a.Participant != nil && service.IsPrivileged(s, a.Participant) {
			show = true
		}
	}
	return dto.ToSession(s, show)
}

// ── Overview / usage / settings / audit ──────────────────────────────────────

func (h *Handlers) Overview(c *fiber.Ctx) error {
	o, err := h.svcs.Overview(c.UserContext(), projectID(c))
	if err != nil {
		return fail(c, err)
	}
	return ok(c, fiber.StatusOK, "media overview", o)
}

func (h *Handlers) Usage(c *fiber.Ctx) error {
	days := c.QueryInt("days", 30)
	u, err := h.svcs.Usage(c.UserContext(), projectID(c), days)
	if err != nil {
		return fail(c, err)
	}
	if u == nil {
		u = []model.LiveUsage{}
	}
	return ok(c, fiber.StatusOK, "usage loaded", fiber.Map{"usage": u, "days": days})
}

// Capabilities returns the SFU feature set and project-scoped limits (F04).
func (h *Handlers) Capabilities(c *fiber.Ctx) error {
	caps, err := h.svcs.Capabilities(c.UserContext(), projectID(c))
	if err != nil {
		return fail(c, err)
	}
	return ok(c, fiber.StatusOK, "capabilities loaded", caps)
}

func (h *Handlers) GetSettings(c *fiber.Ctx) error {
	st, err := h.svcs.Settings(c.UserContext(), projectID(c))
	if err != nil {
		return fail(c, err)
	}
	return ok(c, fiber.StatusOK, "settings loaded", dto.ToSettingsResponse(st))
}

func (h *Handlers) UpdateSettings(c *fiber.Ctx) error {
	var req dto.UpdateSettingsRequest
	if err := body(c, &req); err != nil {
		return fail(c, err)
	}
	st, err := h.svcs.UpdateSettings(c.UserContext(), actor(c), &req)
	if err != nil {
		return fail(c, err)
	}
	return ok(c, fiber.StatusOK, "settings updated", dto.ToSettingsResponse(st))
}

func (h *Handlers) AuditLogs(c *fiber.Ctx) error {
	limit, offset := page(c, 50)
	f := repository.LogFilter{EventType: c.Query("event_type")}
	if sid := c.Query("session_id"); sid != "" {
		id, err := uuid.Parse(sid)
		if err != nil {
			return fail(c, mediaerr.New(mediaerr.CodeInvalidRequest, "invalid session_id"))
		}
		f.SessionID = &id
	}
	logs, total, err := h.svcs.AuditLogs(c.UserContext(), projectID(c), f, limit, offset)
	if err != nil {
		return fail(c, err)
	}
	if logs == nil {
		logs = []model.LiveLog{}
	}
	return list(c, "audit log loaded", logs, total, limit, offset, len(logs))
}

// ── Sessions ──────────────────────────────────────────────────────────────────

func (h *Handlers) ListSessions(c *fiber.Ctx) error {
	var voice *bool
	if v := c.Query("voice_room"); v != "" {
		b := v == "true"
		voice = &b
	}
	return h.listSessions(c, voice)
}

func (h *Handlers) listSessions(c *fiber.Ctx, voice *bool) error {
	limit, offset := page(c, 50)
	f := repository.SessionFilter{Status: c.Query("status"), VoiceRoom: voice}
	ss, total, err := h.svcs.ListSessions(c.UserContext(), projectID(c), f, limit, offset)
	if err != nil {
		return fail(c, err)
	}
	out := make([]dto.SessionResponse, 0, len(ss))
	for i := range ss {
		out = append(out, dto.ToSession(&ss[i], private(c)))
	}
	return list(c, "sessions loaded", out, total, limit, offset, len(out))
}

// owner resolves the owning user of a new session: the end-user JWT subject,
// or (server-side creation) body.host_user_id.
func owner(c *fiber.Ctx, hostUserID *uuid.UUID) *uuid.UUID {
	if uid := userID(c); uid != nil {
		return uid
	}
	return hostUserID
}

func (h *Handlers) CreateSession(c *fiber.Ctx) error {
	var req dto.CreateSessionRequest
	if err := body(c, &req); err != nil {
		return fail(c, err)
	}
	s, err := h.svcs.CreateSession(c.UserContext(), actor(c), owner(c, req.HostUserID), &req)
	if err != nil {
		return fail(c, err)
	}
	return ok(c, fiber.StatusCreated, "session created", dto.ToSession(s, true))
}

func (h *Handlers) SessionByJoinToken(c *fiber.Ctx) error {
	s, err := h.svcs.SessionByJoinToken(c.UserContext(), projectID(c), c.Query("join_token"))
	if err != nil {
		return fail(c, err)
	}
	return ok(c, fiber.StatusOK, "session resolved", fiber.Map{"session": dto.ToSession(s, false), "valid": s.Status.AcceptsConnections()})
}

func (h *Handlers) GetSession(c *fiber.Ctx) error {
	return ok(c, fiber.StatusOK, "session loaded", h.sessionDTO(c, session(c)))
}

func (h *Handlers) UpdateSession(c *fiber.Ctx) error {
	var req dto.UpdateSessionRequest
	if err := body(c, &req); err != nil {
		return fail(c, err)
	}
	s, err := h.svcs.UpdateSession(c.UserContext(), actor(c), session(c), &req)
	if err != nil {
		return fail(c, err)
	}
	return ok(c, fiber.StatusOK, "session updated", h.sessionDTO(c, s))
}

// StartSession: on the SDK, a session with an owner can only be started by
// that owner or a privileged participant; unowned (server-managed) sessions
// by any write-key holder.
func (h *Handlers) StartSession(c *fiber.Ctx) error {
	sess := session(c)
	if surface(c) == SurfaceSDK && sess.CreatedBy != uuid.Nil {
		uid := userID(c)
		allowed := uid != nil && *uid == sess.CreatedBy
		if !allowed && uid != nil {
			if me, err := h.svcs.ParticipantByUser(c.UserContext(), sess.ID, *uid); err == nil && me != nil {
				allowed = service.IsPrivileged(sess, me) && !me.Status.IsRemoved()
			}
		}
		if !allowed {
			return fail(c, mediaerr.New(mediaerr.CodeNotHost, "only the session owner or a host can start this session"))
		}
	}
	s, err := h.svcs.StartSession(c.UserContext(), actor(c), sess)
	if err != nil {
		return fail(c, err)
	}
	return ok(c, fiber.StatusOK, "session started", h.sessionDTO(c, s))
}

func (h *Handlers) EndSession(c *fiber.Ctx) error {
	reason := model.EndedReasonHostEnded
	if surface(c) == SurfaceAdmin {
		reason = model.EndedReasonAdminForceEnd
	}
	s, err := h.svcs.EndSession(c.UserContext(), actor(c), session(c), reason)
	if err != nil {
		return fail(c, err)
	}
	return ok(c, fiber.StatusOK, "session ended", h.sessionDTO(c, s))
}

func (h *Handlers) CancelSession(c *fiber.Ctx) error {
	s, err := h.svcs.CancelSession(c.UserContext(), actor(c), session(c))
	if err != nil {
		return fail(c, err)
	}
	return ok(c, fiber.StatusOK, "session cancelled", h.sessionDTO(c, s))
}

func (h *Handlers) ArchiveSession(c *fiber.Ctx) error {
	s, err := h.svcs.ArchiveSession(c.UserContext(), actor(c), session(c))
	if err != nil {
		return fail(c, err)
	}
	return ok(c, fiber.StatusOK, "session archived", h.sessionDTO(c, s))
}

func (h *Handlers) PurgeSession(c *fiber.Ctx) error {
	if err := h.svcs.PurgeSession(c.UserContext(), actor(c), session(c)); err != nil {
		return fail(c, err)
	}
	return ok(c, fiber.StatusOK, "session permanently deleted", nil)
}

// ── Voice rooms ───────────────────────────────────────────────────────────────

func (h *Handlers) ListVoiceRooms(c *fiber.Ctx) error {
	t := true
	return h.listSessions(c, &t)
}

func (h *Handlers) CreateVoiceRoom(c *fiber.Ctx) error {
	var req dto.CreateVoiceRoomRequest
	if err := body(c, &req); err != nil {
		return fail(c, err)
	}
	s, err := h.svcs.CreateVoiceRoom(c.UserContext(), actor(c), owner(c, req.HostUserID), &req)
	if err != nil {
		return fail(c, err)
	}
	return ok(c, fiber.StatusCreated, "voice room created", dto.ToSession(s, true))
}

func (h *Handlers) UpdateVoiceRoom(c *fiber.Ctx) error {
	var req dto.UpdateVoiceRoomRequest
	if err := body(c, &req); err != nil {
		return fail(c, err)
	}
	s, err := h.svcs.UpdateVoiceRoom(c.UserContext(), actor(c), session(c), &req)
	if err != nil {
		return fail(c, err)
	}
	return ok(c, fiber.StatusOK, "voice room updated", h.sessionDTO(c, s))
}

func (h *Handlers) TransferHost(c *fiber.Ctx) error {
	var req dto.TransferHostRequest
	if err := body(c, &req); err != nil {
		return fail(c, err)
	}
	if req.ParticipantID == uuid.Nil {
		return fail(c, mediaerr.New(mediaerr.CodeValidationFailed, "participant_id is required"))
	}
	target, err := h.svcs.ParticipantInSession(c.UserContext(), session(c).ID, req.ParticipantID)
	if err != nil {
		return fail(c, err)
	}
	p, err := h.svcs.TransferHost(c.UserContext(), actor(c), session(c), target)
	if err != nil {
		return fail(c, err)
	}
	return ok(c, fiber.StatusOK, "host transferred", dto.ToParticipant(p, &p.ID, private(c)))
}

func (h *Handlers) VoiceAction(action string) fiber.Handler {
	return func(c *fiber.Ctx) error {
		sess := session(c)
		p, err := h.svcs.VoiceAction(c.UserContext(), actor(c), sess, participant(c), action)
		if err != nil {
			return fail(c, err)
		}
		return ok(c, fiber.StatusOK, "voice "+action, dto.ToParticipant(p, sess.HostParticipantID, private(c)))
	}
}
