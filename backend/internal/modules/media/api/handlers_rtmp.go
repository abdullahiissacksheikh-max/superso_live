package api

// F12-RTMP: external media ingest source handlers.

import (
	"crypto/subtle"
	"os"

	"github.com/gofiber/fiber/v2"
	mediaerr "superso.io/core/internal/modules/media/errors"
)

// CreateRtmpSource registers a new RTMP ingest source for a session.
// Body: {"name": "obs-stream"}
// Returns the source with the plaintext stream key (only on creation).
func (h *Handlers) CreateRtmpSource(c *fiber.Ctx) error {
	sess := session(c)
	var req struct {
		Name string `json:"name"`
	}
	if err := body(c, &req); err != nil {
		return fail(c, err)
	}
	if req.Name == "" {
		return fail(c, mediaerr.New(mediaerr.CodeInvalidRequest, "name required"))
	}
	src, plainKey, err := h.svcs.CreateRtmpSource(c.UserContext(), sess.ID, sess.ProjectID, req.Name)
	if err != nil {
		return fail(c, err)
	}
	return ok(c, fiber.StatusCreated, "RTMP source created", fiber.Map{
		"id":                src.ID,
		"session_id":        src.SessionID,
		"name":              src.Name,
		"stream_key":        plainKey,
		"stream_key_prefix": src.StreamKeyPrefix,
		"state":             src.State,
		"ingest_url":        src.IngestURL,
		"created_at":        src.CreatedAt,
		"updated_at":        src.UpdatedAt,
	})
}

// ListRtmpSources returns all RTMP sources for a session.
func (h *Handlers) ListRtmpSources(c *fiber.Ctx) error {
	sess := session(c)
	sources, err := h.svcs.ListRtmpSources(c.UserContext(), sess.ID)
	if err != nil {
		return fail(c, err)
	}
	return ok(c, fiber.StatusOK, "RTMP sources loaded", sources)
}

// RegenerateStreamKey replaces the stream key for an RTMP source.
func (h *Handlers) RegenerateStreamKey(c *fiber.Ctx) error {
	sess := session(c)
	sourceID, err := uuidParam(c, "sourceId")
	if err != nil {
		return fail(c, err)
	}
	src, plainKey, err := h.svcs.RegenerateStreamKey(c.UserContext(), sourceID, sess.ID, sess.ProjectID)
	if err != nil {
		return fail(c, err)
	}
	return ok(c, fiber.StatusOK, "stream key regenerated", fiber.Map{
		"id":                src.ID,
		"session_id":        src.SessionID,
		"name":              src.Name,
		"stream_key":        plainKey,
		"stream_key_prefix": src.StreamKeyPrefix,
		"state":             src.State,
		"ingest_url":        src.IngestURL,
		"created_at":        src.CreatedAt,
		"updated_at":        src.UpdatedAt,
	})
}

// DeleteRtmpSource removes an RTMP source.
func (h *Handlers) DeleteRtmpSource(c *fiber.Ctx) error {
	sess := session(c)
	sourceID, err := uuidParam(c, "sourceId")
	if err != nil {
		return fail(c, err)
	}
	if err := h.svcs.DeleteRtmpSource(c.UserContext(), sourceID, sess.ID, sess.ProjectID); err != nil {
		return fail(c, err)
	}
	return c.SendStatus(fiber.StatusNoContent)
}

// RtmpWebhook processes ingest server publish/unpublish events.
// Auth: X-Rtmp-Secret header must match MEDIA_RTMP_WEBHOOK_SECRET env var.
//
// Accepts either:
//   - {key_hash, event} — the caller pre-hashed the key (SHA-256 hex), or
//   - {plain_key, event} — the plain stream key; the server hashes it.
//     This supports mediamtx runOnPublish passing the raw key from the RTMP URL path.
func (h *Handlers) RtmpWebhook(c *fiber.Ctx) error {
	secret := os.Getenv("MEDIA_RTMP_WEBHOOK_SECRET")
	if secret == "" {
		return c.SendStatus(fiber.StatusNotFound)
	}
	if subtle.ConstantTimeCompare([]byte(c.Get("X-Rtmp-Secret")), []byte(secret)) != 1 {
		return c.SendStatus(fiber.StatusUnauthorized)
	}
	var req struct {
		KeyHash  string `json:"key_hash"`
		PlainKey string `json:"plain_key"`
		Event    string `json:"event"` // publish | publish_done
	}
	if err := body(c, &req); err != nil {
		return fail(c, err)
	}
	if req.Event == "" {
		return fail(c, mediaerr.New(mediaerr.CodeInvalidRequest, "event required"))
	}
	keyHash := req.KeyHash
	if keyHash == "" && req.PlainKey != "" {
		keyHash = h.svcs.HashStreamKey(req.PlainKey)
	}
	if keyHash == "" {
		return fail(c, mediaerr.New(mediaerr.CodeInvalidRequest, "key_hash or plain_key required"))
	}
	if h.svcs.RoutesOwners() || c.Get(ownerEpochHeader) != "" {
		obj, e := h.svcs.ActiveRepository().GetRtmpSourceByKeyHash(c.UserContext(), keyHash)
		if e != nil {
			return c.SendStatus(fiber.StatusNotFound)
		}
		if handled, e := routeCallback(c, h.svcs, obj.SessionID); handled {
			return e
		}
	}
	if err := h.svcs.HandleRtmpPublisher(c.UserContext(), keyHash, req.PlainKey, req.Event); err != nil {
		return fail(c, err)
	}
	return ok(c, fiber.StatusOK, "webhook processed", nil)
}
