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

func (h *Handlers) participants(c *fiber.Ctx, ps []model.LiveParticipant, hostID *uuid.UUID) []dto.ParticipantResponse {
	out := make([]dto.ParticipantResponse, 0, len(ps))
	for i := range ps {
		out = append(out, dto.ToParticipant(&ps[i], hostID, private(c)))
	}
	return out
}

func clientOf(c *fiber.Ctx, platform, sdkVersion, appVersion, network string) service.Client {
	return service.Client{IP: c.IP(), UserAgent: c.Get("User-Agent"), Platform: platform,
		SDKVersion: sdkVersion, AppVersion: appVersion, Network: network}
}

// Join is the admission gate (POST /sessions/:sessionId/join).
func (h *Handlers) Join(c *fiber.Ctx) error {
	var req dto.JoinRequest
	if err := body(c, &req); err != nil {
		return fail(c, err)
	}
	if surface(c) == SurfaceAdmin {
		return fail(c, mediaerr.New(mediaerr.CodeForbidden, "dashboard admins do not join sessions"))
	}
	res, err := h.svcs.Join(c.UserContext(), projectID(c), session(c), service.JoinInput{
		UserID: userID(c), DisplayName: req.DisplayName, Password: req.Password, JoinToken: req.JoinToken,
		ParticipantToken: req.ParticipantToken,
		Client:           clientOf(c, req.Platform, req.SDKVersion, req.AppVersion, req.NetworkType),
	})
	if err != nil {
		return fail(c, err)
	}
	out := dto.JoinResponse{
		Participant:      dto.ToParticipant(res.Participant, res.Session.HostParticipantID, false),
		ParticipantToken: res.Token, ExpiresAt: res.TokenExpiry, Admission: "admitted",
		BreakoutRoomID: res.BreakoutID,
		ICEServers:     service.ExpiringICEServersFor(res.Settings, res.Participant.ID), MediaConstraints: service.ConstraintsFor(res.Settings),
		SignalURL: "/v1/media/signal",
	}
	if res.Waiting {
		out.Admission = "waiting"
		if res.WaitingEntry != nil {
			e := dto.ToWaitingEntry(res.WaitingEntry)
			out.WaitingEntry = &e
		}
	}
	return ok(c, fiber.StatusOK, "joined", out)
}

// Leave records an immediate, explicit leave.
func (h *Handlers) Leave(c *fiber.Ctx) error {
	if err := h.svcs.Leave(c.UserContext(), session(c), participant(c)); err != nil {
		return fail(c, err)
	}
	return ok(c, fiber.StatusOK, "left the session", nil)
}

func (h *Handlers) ListSessionParticipants(c *fiber.Ctx) error {
	limit, offset := page(c, 50)
	f := participantFilter(c)
	ps, total, err := h.svcs.ListParticipants(c.UserContext(), session(c).ID, f, limit, offset)
	if err != nil {
		return fail(c, err)
	}
	return list(c, "participants loaded", h.participants(c, ps, session(c).HostParticipantID), total, limit, offset, len(ps))
}

func (h *Handlers) GetSessionParticipant(c *fiber.Ctx) error {
	p := participant(c)
	return ok(c, fiber.StatusOK, "participant loaded", dto.ToParticipant(p, session(c).HostParticipantID, private(c)))
}

func participantFilter(c *fiber.Ctx) repository.ParticipantFilter {
	f := repository.ParticipantFilter{Status: c.Query("status"), PublishersOnly: c.Query("publishers_only") == "true"}
	if v := c.Query("is_publisher"); v != "" {
		b := v == "true"
		f.IsPublisher = &b
	}
	if vr := c.Query("voice_role"); vr != "" {
		r := model.VoiceRole(vr)
		f.VoiceRole = &r
	}
	return f
}

func (h *Handlers) ListProjectParticipants(c *fiber.Ctx) error {
	limit, offset := page(c, 50)
	f := participantFilter(c)
	ps, total, err := h.svcs.ListProjectParticipants(c.UserContext(), projectID(c), f, limit, offset)
	if err != nil {
		return fail(c, err)
	}
	return list(c, "participants loaded", h.participants(c, ps, nil), total, limit, offset, len(ps))
}

func (h *Handlers) ParticipantDetail(c *fiber.Ctx) error {
	pid, err := uuidParam(c, "participantId")
	if err != nil {
		return fail(c, err)
	}
	p, tracks, sess, err := h.svcs.ParticipantDetail(c.UserContext(), projectID(c), pid)
	if err != nil {
		return fail(c, err)
	}
	if tracks == nil {
		tracks = []model.LiveTrack{}
	}
	return ok(c, fiber.StatusOK, "participant loaded", fiber.Map{
		"participant": dto.ToParticipant(p, sess.HostParticipantID, private(c)), "tracks": tracks,
	})
}

func (h *Handlers) ActiveSpeakers(c *fiber.Ctx) error {
	ps, err := h.svcs.ActiveSpeakers(c.UserContext(), session(c).ID)
	if err != nil {
		return fail(c, err)
	}
	return ok(c, fiber.StatusOK, "active speakers loaded", fiber.Map{"speakers": h.participants(c, ps, session(c).HostParticipantID), "count": len(ps)})
}

func (h *Handlers) Timeline(c *fiber.Ctx) error {
	limit, offset := page(c, 200)
	evs, total, err := h.svcs.Timeline(c.UserContext(), session(c).ID, limit, offset)
	if err != nil {
		return fail(c, err)
	}
	if evs == nil {
		evs = []model.LiveSessionEvent{}
	}
	return list(c, "timeline loaded", evs, total, limit, offset, len(evs))
}

func (h *Handlers) Tracks(c *fiber.Ctx) error {
	limit, offset := page(c, 50)
	ts, total, err := h.svcs.Tracks(c.UserContext(), session(c).ID, limit, offset)
	if err != nil {
		return fail(c, err)
	}
	if ts == nil {
		ts = []model.LiveTrack{}
	}
	return list(c, "tracks loaded", ts, total, limit, offset, len(ts))
}

func (h *Handlers) MediaState(c *fiber.Ctx) error {
	var req dto.MediaStateRequest
	if err := body(c, &req); err != nil {
		return fail(c, err)
	}
	p, err := h.svcs.UpdateMediaState(c.UserContext(), session(c), participant(c), &req)
	if err != nil {
		return fail(c, err)
	}
	return ok(c, fiber.StatusOK, "media state updated", dto.ToParticipant(p, session(c).HostParticipantID, private(c)))
}

// Telemetry (PATCH /participants/:participantId/telemetry). The caller must
// be the participant (token / JWT) — telemetry cannot be spoofed.
func (h *Handlers) Telemetry(c *fiber.Ctx) error {
	pid, err := uuidParam(c, "participantId")
	if err != nil {
		return fail(c, err)
	}
	var req dto.TelemetryRequest
	if err := body(c, &req); err != nil {
		return fail(c, err)
	}
	p, _, sess, err := h.svcs.ParticipantDetail(c.UserContext(), projectID(c), pid)
	if err != nil {
		return fail(c, err)
	}
	if surface(c) == SurfaceSDK {
		c.Locals(localSession, sess)
		me, err := resolveMember(c, h.svcs)
		if err != nil {
			return fail(c, err)
		}
		if me == nil || me.ID != p.ID {
			return fail(c, mediaerr.New(mediaerr.CodeParticipantMismatch, "telemetry can only be reported by the participant itself"))
		}
	}
	out, err := h.svcs.UpdateTelemetry(c.UserContext(), p, &req)
	if err != nil {
		return fail(c, err)
	}
	if out == nil {
		return ok(c, fiber.StatusAccepted, "telemetry accepted (analytics disabled — not stored)", nil)
	}
	return ok(c, fiber.StatusOK, "telemetry updated", dto.ToParticipant(out, sess.HostParticipantID, private(c)))
}

// ── Moderation & self-service ────────────────────────────────────────────────

func (h *Handlers) Moderate(action string) fiber.Handler {
	return func(c *fiber.Ctx) error {
		var req struct {
			Reason                string              `json:"reason"`
			Role                  model.ClassroomRole `json:"role"`
			StageGrantDurationSec int                 `json:"stage_grant_duration_sec"`
		}
		if err := body(c, &req); err != nil {
			return fail(c, err)
		}
		sess := session(c)
		p, err := h.svcs.Moderate(c.UserContext(), actor(c), sess, participant(c), action, service.ModerationInput{Reason: req.Reason, Role: req.Role, StageGrantDurationSec: req.StageGrantDurationSec})
		if err != nil {
			return fail(c, err)
		}
		return ok(c, fiber.StatusOK, "participant "+action, dto.ToParticipant(p, sess.HostParticipantID, private(c)))
	}
}

func (h *Handlers) Self(action string) fiber.Handler {
	return func(c *fiber.Ctx) error {
		var req struct {
			Reason      string            `json:"reason"`
			RequestType model.RequestType `json:"request_type"`
		}
		if err := body(c, &req); err != nil {
			return fail(c, err)
		}
		sess := session(c)
		res, err := h.svcs.SelfService(c.UserContext(), sess, participant(c), action, service.SelfInput{Reason: req.Reason, RequestType: req.RequestType})
		if err != nil {
			return fail(c, err)
		}
		out := fiber.Map{}
		if res.Participant != nil {
			out["participant"] = dto.ToParticipant(res.Participant, sess.HostParticipantID, private(c))
		}
		if res.Request != nil {
			out["request"] = res.Request
		}
		return ok(c, fiber.StatusOK, action, out)
	}
}

func (h *Handlers) PendingRequests(c *fiber.Ctx) error {
	rs, err := h.svcs.PendingRequests(c.UserContext(), session(c).ID)
	if err != nil {
		return fail(c, err)
	}
	if rs == nil {
		rs = []model.PermissionRequest{}
	}
	return ok(c, fiber.StatusOK, "pending requests loaded", fiber.Map{"requests": rs, "total": len(rs)})
}

func (h *Handlers) PermissionAudit(c *fiber.Ctx) error {
	limit, offset := page(c, 50)
	rs, total, err := h.svcs.PermissionAudit(c.UserContext(), session(c).ID, limit, offset)
	if err != nil {
		return fail(c, err)
	}
	if rs == nil {
		rs = []model.PermissionAudit{}
	}
	return list(c, "permission audit loaded", rs, total, limit, offset, len(rs))
}
