// Package api is the Media Engine HTTP transport: one set of handlers served
// on two routers — the Admin API (dashboard JWT + project ownership) and the
// SDK API (API key + optional end-user JWT + participant tokens). Handlers are
// identical on both surfaces; only the actor resolution differs.
package api

import (
	"strconv"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	mediaerr "superso.io/core/internal/modules/media/errors"
	"superso.io/core/internal/modules/media/model"
	"superso.io/core/internal/modules/media/service"
)

// Surface identifies which router served a request.
type Surface string

const (
	SurfaceAdmin Surface = "admin"
	SurfaceSDK   Surface = "sdk"
)

const (
	localSurface     = "media.surface"
	localProject     = "media.project"
	localActor       = "media.actor"
	localSession     = "media.session"
	localParticipant = "media.participant"
	localUserID      = "media.user"
)

func surface(c *fiber.Ctx) Surface {
	s, _ := c.Locals(localSurface).(Surface)
	return s
}

func projectID(c *fiber.Ctx) uuid.UUID {
	id, _ := c.Locals(localProject).(uuid.UUID)
	return id
}

func actor(c *fiber.Ctx) service.Actor {
	a, _ := c.Locals(localActor).(service.Actor)
	return a
}

func setActor(c *fiber.Ctx, a service.Actor) { c.Locals(localActor, a) }

func session(c *fiber.Ctx) *model.LiveSession {
	s, _ := c.Locals(localSession).(*model.LiveSession)
	return s
}

func participant(c *fiber.Ctx) *model.LiveParticipant {
	p, _ := c.Locals(localParticipant).(*model.LiveParticipant)
	return p
}

// userID is the verified end-user JWT subject (nil if none).
func userID(c *fiber.Ctx) *uuid.UUID {
	id, _ := c.Locals(localUserID).(*uuid.UUID)
	return id
}

func private(c *fiber.Ctx) bool { return surface(c) == SurfaceAdmin }

// uuidParam parses a UUID route parameter.
func uuidParam(c *fiber.Ctx, name string) (uuid.UUID, error) {
	id, err := uuid.Parse(c.Params(name))
	if err != nil {
		return uuid.Nil, mediaerr.New(mediaerr.CodeInvalidRequest, "invalid "+name)
	}
	return id, nil
}

// page parses limit/offset query parameters.
// maxPageSize is the largest page any list endpoint returns (the repository
// clamps to the same value, so the echoed limit matches the data).
const maxPageSize = 200

func page(c *fiber.Ctx, def int) (int, int) {
	limit, err := strconv.Atoi(c.Query("limit"))
	if err != nil || limit <= 0 {
		limit = def
	}
	if limit > maxPageSize {
		limit = maxPageSize
	}
	offset, err := strconv.Atoi(c.Query("offset"))
	if err != nil || offset < 0 {
		offset = 0
	}
	return limit, offset
}

// body parses a JSON body (an empty body is allowed).
func body(c *fiber.Ctx, v interface{}) error {
	if len(c.Body()) == 0 {
		return nil
	}
	if err := c.BodyParser(v); err != nil {
		return mediaerr.New(mediaerr.CodeInvalidRequest, "invalid JSON body")
	}
	return nil
}

// ok writes a success envelope.
func ok(c *fiber.Ctx, status int, message string, data interface{}) error {
	return c.Status(status).JSON(fiber.Map{"success": true, "message": message, "data": data})
}

// list writes a paginated list envelope.
func list(c *fiber.Ctx, message string, items interface{}, total int64, limit, offset, n int) error {
	return ok(c, fiber.StatusOK, message, fiber.Map{
		"items": items, "total": total, "limit": limit, "offset": offset,
		"has_more": int64(offset+n) < total,
	})
}

// fail writes a Media error.
func fail(c *fiber.Ctx, err error) error { return mediaerr.Respond(c, err) }
