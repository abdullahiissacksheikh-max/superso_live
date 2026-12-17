package control

import (
	"bytes"
	"encoding/json"
	"errors"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	fnruntime "superso.io/core/internal/modules/functions/runtime"
	"superso.io/core/internal/modules/functions/triggers"
	"superso.io/core/pkg/response"
)

// This adapter inherits native owner JWT, project request accounting and encoded
// body rejection from RegisterOwner. Missing runtime admission/qualification on
// the store permits disabled metadata only, never simulated trigger activation.
func registerTriggers(router fiber.Router, s *triggers.Store) {
	base := "/projects/:projectId/functions/:functionId/triggers"
	ancestry := func(c *fiber.Ctx, child bool) (triggers.Principal, uuid.UUID, uuid.UUID, error) {
		p, e := principal(c)
		if e != nil {
			return triggers.Principal{}, uuid.Nil, uuid.Nil, e
		}
		fid, e := paramID(c, "functionId")
		if e != nil {
			return triggers.Principal{}, uuid.Nil, uuid.Nil, e
		}
		var tid uuid.UUID
		if child {
			tid, e = paramID(c, "triggerId")
		}
		return triggers.Principal{ProjectID: p.ProjectID, DeveloperID: p.DeveloperID}, fid, tid, e
	}
	list := func(deliveries bool) fiber.Handler {
		return func(c *fiber.Ctx) error {
			p, fid, tid, e := ancestry(c, deliveries)
			if e != nil {
				return httpError(c, e)
			}
			if len(c.BodyRaw()) != 0 {
				return httpError(c, ErrInvalid)
			}
			o, e := managementOptions(c)
			if e != nil {
				return httpError(c, e)
			}
			options := triggers.ListOptions{Limit: o.Limit, Cursor: o.Cursor, Status: o.Status, Search: o.Search, Sort: o.Sort, Environment: o.Environment}
			var page triggers.Page
			if deliveries {
				page, e = s.ListDeliveries(c.UserContext(), p, fid, tid, options)
			} else {
				page, e = s.ListTriggers(c.UserContext(), p, fid, options)
			}
			if e != nil {
				return triggerError(c, e)
			}
			return response.Success(c, 200, "Functions trigger history retrieved", page)
		}
	}
	router.Get(base, list(false))
	router.Get(base+"/:triggerId/deliveries", list(true))
	router.Post(base, func(c *fiber.Ctx) error {
		p, fid, _, e := ancestry(c, false)
		if e != nil {
			return httpError(c, e)
		}
		key, e := triggerMutation(c, true)
		if e != nil {
			return mutationError(c, e)
		}
		var r triggers.Create
		if triggerBody(c, []string{"name", "type", "enabled", "event_type", "resource_filter", "input_template", "http_secret_version_id"}, []string{"name", "type", "enabled"}, &r) != nil {
			return httpError(c, ErrInvalid)
		}
		v, e := s.CreateTrigger(c.UserContext(), p, fid, key, r)
		if e != nil {
			return triggerError(c, e)
		}
		return response.Success(c, 201, "Function trigger created", v)
	})
	router.Get(base+"/:triggerId", func(c *fiber.Ctx) error {
		p, fid, tid, e := ancestry(c, true)
		if e != nil {
			return httpError(c, e)
		}
		if !triggerRead(c) {
			return httpError(c, ErrInvalid)
		}
		v, e := s.GetTrigger(c.UserContext(), p, fid, tid)
		if e != nil {
			return triggerError(c, e)
		}
		return response.Success(c, 200, "Function trigger retrieved", v)
	})
	router.Patch(base+"/:triggerId", func(c *fiber.Ctx) error {
		p, fid, tid, e := ancestry(c, true)
		if e != nil {
			return httpError(c, e)
		}
		key, e := triggerMutation(c, true)
		if e != nil {
			return mutationError(c, e)
		}
		var r triggers.Update
		if triggerBody(c, []string{"enabled", "resource_filter", "input_template", "expected_revision", "http_secret_version_id"}, []string{"expected_revision"}, &r) != nil {
			return httpError(c, ErrInvalid)
		}
		v, e := s.UpdateTrigger(c.UserContext(), p, fid, tid, key, r)
		if e != nil {
			return triggerError(c, e)
		}
		return response.Success(c, 200, "Function trigger updated", v)
	})
	router.Delete(base+"/:triggerId", func(c *fiber.Ctx) error {
		p, fid, tid, e := ancestry(c, true)
		if e != nil {
			return httpError(c, e)
		}
		key, e := triggerMutation(c, false)
		if e != nil {
			return mutationError(c, e)
		}
		v, e := s.DeleteTrigger(c.UserContext(), p, fid, tid, key)
		if e != nil {
			return triggerError(c, e)
		}
		return response.Success(c, 200, "Function trigger deleted", v)
	})
	router.Put(base+"/:triggerId/schedule", func(c *fiber.Ctx) error {
		p, fid, tid, e := ancestry(c, true)
		if e != nil {
			return httpError(c, e)
		}
		key, e := triggerMutation(c, true)
		if e != nil {
			return mutationError(c, e)
		}
		var r triggers.SchedulePut
		keys := []string{"cron", "timezone", "overlap", "misfire", "expected_revision"}
		if triggerBody(c, keys, keys, &r) != nil {
			return httpError(c, ErrInvalid)
		}
		v, e := s.PutSchedule(c.UserContext(), p, fid, tid, key, r)
		if e != nil {
			return triggerError(c, e)
		}
		return response.Success(c, 200, "Function schedule stored", v)
	})
	router.Get(base+"/:triggerId/schedule", func(c *fiber.Ctx) error {
		p, fid, tid, e := ancestry(c, true)
		if e != nil {
			return httpError(c, e)
		}
		if !triggerRead(c) {
			return httpError(c, ErrInvalid)
		}
		v, e := s.GetSchedule(c.UserContext(), p, fid, tid)
		if e != nil {
			return triggerError(c, e)
		}
		return response.Success(c, 200, "Function schedule retrieved", v)
	})
	router.Delete(base+"/:triggerId/schedule", func(c *fiber.Ctx) error {
		p, fid, tid, e := ancestry(c, true)
		if e != nil {
			return httpError(c, e)
		}
		key, e := triggerMutation(c, false)
		if e != nil {
			return mutationError(c, e)
		}
		v, e := s.RemoveSchedule(c.UserContext(), p, fid, tid, key)
		if e != nil {
			return triggerError(c, e)
		}
		return response.Success(c, 200, "Function schedule removed", v)
	})
}

func triggerRead(c *fiber.Ctx) bool {
	return len(c.Context().URI().QueryString()) == 0 && len(c.BodyRaw()) == 0
}
func triggerMutation(c *fiber.Ctx, body bool) (uuid.UUID, error) {
	if len(c.Context().URI().QueryString()) != 0 || !body && len(c.BodyRaw()) != 0 {
		return uuid.Nil, ErrInvalid
	}
	return managementMutation(c, body)
}
func triggerBody(c *fiber.Ctx, allowed, required []string, out any) error {
	b := c.BodyRaw()
	if fnruntime.ValidateJSON(b, 320<<10) != nil {
		return ErrInvalid
	}
	var fields map[string]json.RawMessage
	if json.Unmarshal(b, &fields) != nil || fields == nil {
		return ErrInvalid
	}
	for k, v := range fields {
		found := false
		for _, key := range allowed {
			if k == key {
				found = true
				break
			}
		}
		if !found || k != "input_template" && bytes.Equal(bytes.TrimSpace(v), []byte("null")) {
			return ErrInvalid
		}
	}
	for _, k := range required {
		if _, ok := fields[k]; !ok {
			return ErrInvalid
		}
	}
	d := json.NewDecoder(bytes.NewReader(b))
	d.DisallowUnknownFields()
	if d.Decode(out) != nil {
		return ErrInvalid
	}
	return nil
}
func triggerError(c *fiber.Ctx, e error) error {
	switch {
	case errors.Is(e, triggers.ErrInvalid):
		e = ErrInvalid
	case errors.Is(e, triggers.ErrNotFound):
		e = ErrNotFound
	case errors.Is(e, triggers.ErrConflict):
		e = ErrConflict
	case errors.Is(e, triggers.ErrUnavailable):
		e = ErrUnavailable
	}
	return httpError(c, e)
}
