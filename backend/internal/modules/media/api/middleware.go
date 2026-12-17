package api

import (
	"strings"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	extMiddleware "superso.io/core/internal/modules/extauth/middleware"
	extSvc "superso.io/core/internal/modules/extauth/service"
	mediaerr "superso.io/core/internal/modules/media/errors"
	"superso.io/core/internal/modules/media/model"
	"superso.io/core/internal/modules/media/service"
	projectRepo "superso.io/core/internal/modules/project/repository"
)

// ParticipantTokenHeader carries a participant token on REST calls.
// #nosec G101 -- error codes, column lists, header names, URLs or JSON key names; no secret value
const ParticipantTokenHeader = "X-Media-Participant-Token"

// adminProject runs after middleware.JWTProtected: it requires the
// authenticated developer to own :projectId (existing project repository —
// the same ownership rule every other admin module enforces).
func adminProject(projects projectRepo.ProjectRepository) fiber.Handler {
	return func(c *fiber.Ctx) error {
		adminID, ok := c.Locals("admin_id").(uuid.UUID)
		if !ok || adminID == uuid.Nil {
			return fail(c, mediaerr.New(mediaerr.CodeUnauthorized, "admin authentication required"))
		}
		pid, err := uuidParam(c, "projectId")
		if err != nil {
			return fail(c, err)
		}
		if _, err := projects.FindByID(c.UserContext(), pid, adminID); err != nil {
			return fail(c, mediaerr.New(mediaerr.CodeProjectAccessDenied, "project not found or not owned by you"))
		}
		c.Locals(localSurface, SurfaceAdmin)
		c.Locals(localProject, pid)
		setActor(c, service.AdminActor(pid, adminID))
		return c.Next()
	}
}

// sdkProject runs after the API-key middleware and optionally resolves an
// end-user JWT (Authorization: Bearer) scoped to the key's project.
func sdkProject(secret string) fiber.Handler {
	return func(c *fiber.Ctx) error {
		pid := extMiddleware.GetProjectID(c)
		if pid == uuid.Nil {
			return fail(c, mediaerr.New(mediaerr.CodeUnauthorized, "API key required"))
		}
		c.Locals(localSurface, SurfaceSDK)
		c.Locals(localProject, pid)
		a := service.Actor{Kind: service.ActorAPIKey, ProjectID: pid}
		if tok := bearer(c); tok != "" {
			uid, err := verifyEndUser(secret, pid, tok)
			if err != nil {
				return fail(c, err)
			}
			c.Locals(localUserID, uid)
			a.UserID = uid
		}
		setActor(c, a)
		return c.Next()
	}
}

func bearer(c *fiber.Ctx) string {
	h := c.Get("Authorization")
	if len(h) > 7 && strings.EqualFold(h[:7], "bearer ") {
		return strings.TrimSpace(h[7:])
	}
	return ""
}

// verifyEndUser validates an end-user access token with the Auth module's
// JWT service (project-scoped signing key).
func verifyEndUser(secret string, projectID uuid.UUID, token string) (*uuid.UUID, error) {
	claims, err := extSvc.NewJWTService(secret, projectID).ValidateAccessToken(token)
	if err != nil || claims.ProjectID != projectID.String() {
		return nil, mediaerr.New(mediaerr.CodeUnauthorized, "invalid or expired access token")
	}
	uid, err := uuid.Parse(claims.UserID)
	if err != nil {
		return nil, mediaerr.New(mediaerr.CodeUnauthorized, "invalid access token subject")
	}
	return &uid, nil
}

// requireUser rejects SDK requests without a valid end-user JWT.
func requireUser() fiber.Handler {
	return func(c *fiber.Ctx) error {
		if surface(c) == SurfaceSDK && userID(c) == nil {
			return fail(c, mediaerr.New(mediaerr.CodeUnauthorized, "this action requires a signed-in user (Authorization: Bearer <access token>)"))
		}
		return c.Next()
	}
}

// sessionScope loads :sessionId (or :roomId for voice rooms) and requires it
// to belong to the caller's project — tenant isolation layer 1.
func sessionScope(svcs *service.MediaServices, param string, voiceOnly bool) fiber.Handler {
	return func(c *fiber.Ctx) error {
		sid, err := uuidParam(c, param)
		if err != nil {
			return fail(c, err)
		}
		sess, err := svcs.SessionInProject(c.UserContext(), projectID(c), sid)
		if err != nil {
			return fail(c, err)
		}
		if voiceOnly && !sess.VoiceRoom {
			return fail(c, mediaerr.New(mediaerr.CodeSessionNotFound, "voice room not found"))
		}
		if handled, e := routeOwner(c, svcs, sess, false); handled {
			return e
		}
		c.Locals(localSession, sess)
		return c.Next()
	}
}

// participantScope loads :participantId and requires it to belong to the
// scoped session.
func participantScope(svcs *service.MediaServices) fiber.Handler {
	return func(c *fiber.Ctx) error {
		pid, err := uuidParam(c, "participantId")
		if err != nil {
			return fail(c, err)
		}
		p, err := svcs.ParticipantInSession(c.UserContext(), session(c).ID, pid)
		if err != nil {
			return fail(c, err)
		}
		c.Locals(localParticipant, p)
		return c.Next()
	}
}

// resolveMember resolves the SDK caller's own participant row in the scoped
// session (by end-user JWT or participant token). Returns nil if the caller
// is not a participant.
func resolveMember(c *fiber.Ctx, svcs *service.MediaServices) (*model.LiveParticipant, error) {
	sess := session(c)
	if tok := c.Get(ParticipantTokenHeader); tok != "" {
		claims, err := svcs.Tokens().Verify(tok)
		if err != nil || claims.SessionID != sess.ID || claims.ProjectID != sess.ProjectID {
			return nil, mediaerr.New(mediaerr.CodeUnauthorized, "invalid participant token")
		}
		p, err := svcs.ParticipantInSession(c.UserContext(), sess.ID, claims.ParticipantID)
		if err != nil {
			return nil, mediaerr.New(mediaerr.CodeUnauthorized, "invalid participant token")
		}
		if uid := userID(c); uid != nil && (p.UserID == nil || *p.UserID != *uid) {
			return nil, mediaerr.New(mediaerr.CodeParticipantMismatch, "participant token belongs to a different user")
		}
		return p, nil
	}
	if uid := userID(c); uid != nil {
		return svcs.ParticipantByUser(c.UserContext(), sess.ID, *uid)
	}
	return nil, nil
}

// requireHostOrServer admits a privileged participant, or a trusted server key
// acting for the project.
func requireHostOrServer(svcs *service.MediaServices) fiber.Handler {
	host := requireHost(svcs)
	return func(c *fiber.Ctx) error {
		if extMiddleware.IsTrustedServer(c) {
			return c.Next()
		}
		return host(c)
	}
}

// canManage reports whether the caller runs this session: the dashboard, a
// trusted server or a privileged participant.
func canManage(c *fiber.Ctx, svcs *service.MediaServices) bool {
	if surface(c) == SurfaceAdmin || extMiddleware.IsTrustedServer(c) {
		return true
	}
	me, err := resolveMember(c, svcs)
	return err == nil && me != nil && !me.Status.IsRemoved() && service.IsPrivileged(session(c), me)
}

// requireHost (SDK) requires the caller to be a privileged participant of
// the scoped session; the resolved participant becomes the actor. Admin
// requests pass through with the admin actor.
func requireHost(svcs *service.MediaServices) fiber.Handler {
	return func(c *fiber.Ctx) error {
		if surface(c) == SurfaceAdmin {
			return c.Next()
		}
		me, err := resolveMember(c, svcs)
		if err != nil {
			return fail(c, err)
		}
		if me == nil {
			return fail(c, mediaerr.New(mediaerr.CodeNotHost, "you are not a participant of this session"))
		}
		if me.Status.IsRemoved() || !service.IsPrivileged(session(c), me) {
			return fail(c, mediaerr.New(mediaerr.CodeNotHost, "this action requires host, teacher, co-host or moderator privileges"))
		}
		setActor(c, service.ParticipantActor(projectID(c), me))
		return c.Next()
	}
}

// requireSelf (SDK) requires the caller to prove they ARE the target
// participant (participant token or matching end-user JWT). Admin requests
// act on behalf of the participant.
func requireSelf(svcs *service.MediaServices) fiber.Handler {
	return func(c *fiber.Ctx) error {
		target := participant(c)
		if surface(c) == SurfaceAdmin {
			setActor(c, service.ParticipantActor(projectID(c), target))
			return c.Next()
		}
		me, err := resolveMember(c, svcs)
		if err != nil {
			return fail(c, err)
		}
		if me == nil || me.ID != target.ID {
			return fail(c, mediaerr.New(mediaerr.CodeParticipantMismatch,
				"act as this participant with its participant token ("+ParticipantTokenHeader+") or its user's access token"))
		}
		setActor(c, service.ParticipantActor(projectID(c), me))
		return c.Next()
	}
}

// requireSelfOrHost accepts the participant themselves or a privileged host.
func requireSelfOrHost(svcs *service.MediaServices) fiber.Handler {
	return func(c *fiber.Ctx) error {
		if surface(c) == SurfaceAdmin {
			return c.Next()
		}
		me, err := resolveMember(c, svcs)
		if err != nil {
			return fail(c, err)
		}
		target := participant(c)
		if me != nil && !me.Status.IsRemoved() && (me.ID == target.ID || service.IsPrivileged(session(c), me)) {
			setActor(c, service.ParticipantActor(projectID(c), me))
			return c.Next()
		}
		return fail(c, mediaerr.New(mediaerr.CodeParticipantMismatch, "only the participant or a host can do this"))
	}
}
