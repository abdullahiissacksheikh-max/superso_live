package control

import (
	"bytes"
	"encoding/json"
	"errors"
	"mime"
	"strconv"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"superso.io/core/internal/middleware"
	"superso.io/core/internal/modules/functions/management"
	fnruntime "superso.io/core/internal/modules/functions/runtime"
	"superso.io/core/pkg/response"
)

type ManagementHandler struct{ Store *management.Store }

// RegisterManagement must precede RegisterMetadata: static secrets paths must
// never be consumed by the dynamic functionId route. It exposes no secret reads.
func RegisterManagement(router fiber.Router, h ManagementHandler, jwtSecret string) {
	router.Use("/projects/:projectId/functions", NoStore, rejectEncodedBody)
	jwt := middleware.JWTProtected(jwtSecret)
	base := "/projects/:projectId/functions"
	router.Get(base+"/secrets", jwt, h.listSecrets)
	router.Post(base+"/secrets", jwt, h.createSecret)
	router.Get(base+"/secrets/:secretId", jwt, h.getSecret)
	router.Get(base+"/secrets/:secretId/versions", jwt, h.listSecretVersions)
	router.Post(base+"/secrets/:secretId/versions", jwt, h.rotateSecret)
	router.Post(base+"/secrets/:secretId/revoke", jwt, h.revokeSecret)
	router.Delete(base+"/secrets/:secretId", jwt, h.deleteSecret)
	router.Get(base+"/:functionId/configurations", jwt, h.listConfigurations)
	router.Get(base+"/:functionId/configurations/:configurationId", jwt, h.getConfiguration)
	router.Post(base+"/:functionId/configurations", jwt, h.createConfiguration)
}
func managementPrincipal(c *fiber.Ctx) (management.Principal, error) {
	p, e := principal(c)
	return management.Principal{ProjectID: p.ProjectID, DeveloperID: p.DeveloperID}, e
}
func managementError(c *fiber.Ctx, e error) error {
	switch {
	case errors.Is(e, management.ErrInvalid):
		e = ErrInvalid
	case errors.Is(e, management.ErrConflict):
		e = ErrConflict
	case errors.Is(e, management.ErrNotFound):
		e = ErrNotFound
	case errors.Is(e, management.ErrUnavailable):
		e = ErrUnavailable
	}
	return httpError(c, e)
}
func managementOptions(c *fiber.Ctx) (management.ListOptions, error) {
	allowed := map[string]bool{"limit": true, "cursor": true, "status": true, "search": true, "sort": true, "environment": true}
	seen := map[string]bool{}
	valid := true
	c.Context().QueryArgs().VisitAll(func(key, value []byte) {
		k := string(key)
		if !allowed[k] || seen[k] {
			valid = false
		}
		seen[k] = true
	})
	if !valid {
		return management.ListOptions{}, ErrInvalid
	}
	if seen["limit"] && c.Query("limit") == "" {
		return management.ListOptions{}, ErrInvalid
	}
	limit, e := strconv.Atoi(c.Query("limit", "20"))
	if e != nil || limit < 1 || limit > 100 {
		return management.ListOptions{}, ErrInvalid
	}
	return management.ListOptions{Limit: limit, Cursor: c.Query("cursor"), Status: c.Query("status"), Search: c.Query("search"), Sort: c.Query("sort"), Environment: c.Query("environment")}, nil
}
func paramID(c *fiber.Ctx, name string) (uuid.UUID, error) {
	id, e := uuid.Parse(c.Params(name))
	if e != nil || id == uuid.Nil {
		return uuid.Nil, ErrNotFound
	}
	return id, nil
}
func managementMutation(c *fiber.Ctx, body bool) (uuid.UUID, error) {
	if !middleware.BrowserOriginAllowed(c, false) {
		return uuid.Nil, errOrigin
	}
	key, e := uuid.Parse(c.Get("Idempotency-Key"))
	if e != nil || key == uuid.Nil {
		return uuid.Nil, ErrInvalid
	}
	if len(c.Body()) > 320<<10 {
		return uuid.Nil, errPayload
	}
	if body {
		typ, _, e := mime.ParseMediaType(c.Get("Content-Type"))
		if e != nil || typ != "application/json" {
			return uuid.Nil, errMedia
		}
		if fnruntime.ValidateJSON(c.Body(), 320<<10) != nil {
			return uuid.Nil, ErrInvalid
		}
	}
	return key, nil
}

var errOrigin = errors.New("origin denied")
var errPayload = errors.New("payload too large")
var errMedia = errors.New("media type denied")

func mutationError(c *fiber.Ctx, e error) error {
	switch {
	case errors.Is(e, errOrigin):
		return response.CodedError(c, 403, "ACCESS_DENIED", "Browser origin denied")
	case errors.Is(e, errPayload):
		return response.CodedError(c, 413, "PAYLOAD_TOO_LARGE", "Request exceeds limit")
	case errors.Is(e, errMedia):
		return response.CodedError(c, 415, "UNSUPPORTED_MEDIA_TYPE", "JSON content type required")
	}
	return managementError(c, e)
}
func strictFields(c *fiber.Ctx, required []string, v any) error {
	var fields map[string]json.RawMessage
	if json.Unmarshal(c.Body(), &fields) != nil || fields == nil || len(fields) != len(required) {
		return ErrInvalid
	}
	for _, key := range required {
		b, ok := fields[key]
		if !ok || bytes.Equal(b, []byte("null")) {
			return ErrInvalid
		}
	}
	d := json.NewDecoder(bytes.NewReader(c.Body()))
	d.DisallowUnknownFields()
	if d.Decode(v) != nil {
		return ErrInvalid
	}
	return nil
}
func (h ManagementHandler) listSecrets(c *fiber.Ctx) error {
	p, e := managementPrincipal(c)
	if e != nil {
		return managementError(c, e)
	}
	o, e := managementOptions(c)
	if e != nil {
		return managementError(c, e)
	}
	v, e := h.Store.ListSecrets(c.UserContext(), p, o)
	if e != nil {
		return managementError(c, e)
	}
	return response.Success(c, 200, "Secret metadata retrieved", v)
}
func (h ManagementHandler) getSecret(c *fiber.Ctx) error {
	p, e := managementPrincipal(c)
	if e != nil {
		return managementError(c, e)
	}
	id, e := paramID(c, "secretId")
	if e != nil {
		return managementError(c, e)
	}
	v, e := h.Store.GetSecret(c.UserContext(), p, id)
	if e != nil {
		return managementError(c, e)
	}
	return response.Success(c, 200, "Secret metadata retrieved", v)
}
func (h ManagementHandler) createSecret(c *fiber.Ctx) error {
	p, e := managementPrincipal(c)
	if e != nil {
		return managementError(c, e)
	}
	key, e := managementMutation(c, true)
	if e != nil {
		return mutationError(c, e)
	}
	var req struct {
		Name  string `json:"name"`
		Value string `json:"value"`
	}
	if e = strictFields(c, []string{"name", "value"}, &req); e != nil {
		return managementError(c, e)
	}
	value := []byte(req.Value)
	req.Value = ""
	defer clear(value)
	v, e := h.Store.CreateSecret(c.UserContext(), p, key, req.Name, value)
	if e != nil {
		return managementError(c, e)
	}
	return response.Success(c, 201, "Secret created", v)
}
func (h ManagementHandler) listSecretVersions(c *fiber.Ctx) error {
	p, e := managementPrincipal(c)
	if e != nil {
		return managementError(c, e)
	}
	id, e := paramID(c, "secretId")
	if e != nil {
		return managementError(c, e)
	}
	o, e := managementOptions(c)
	if e != nil {
		return managementError(c, e)
	}
	v, e := h.Store.ListSecretVersions(c.UserContext(), p, id, o)
	if e != nil {
		return managementError(c, e)
	}
	return response.Success(c, 200, "Secret version metadata retrieved", v)
}
func (h ManagementHandler) rotateSecret(c *fiber.Ctx) error {
	p, e := managementPrincipal(c)
	if e != nil {
		return managementError(c, e)
	}
	id, e := paramID(c, "secretId")
	if e != nil {
		return managementError(c, e)
	}
	key, e := managementMutation(c, true)
	if e != nil {
		return mutationError(c, e)
	}
	var req struct {
		Value string `json:"value"`
	}
	if e = strictFields(c, []string{"value"}, &req); e != nil {
		return managementError(c, e)
	}
	value := []byte(req.Value)
	req.Value = ""
	defer clear(value)
	v, e := h.Store.RotateSecret(c.UserContext(), p, key, id, value)
	if e != nil {
		return managementError(c, e)
	}
	return response.Success(c, 201, "Secret version created", v)
}
func (h ManagementHandler) revokeSecret(c *fiber.Ctx) error {
	p, e := managementPrincipal(c)
	if e != nil {
		return managementError(c, e)
	}
	id, e := paramID(c, "secretId")
	if e != nil {
		return managementError(c, e)
	}
	key, e := managementMutation(c, true)
	if e != nil {
		return mutationError(c, e)
	}
	var req struct {
		VersionID uuid.UUID `json:"version_id"`
		Reason    string    `json:"reason"`
	}
	if e = strictFields(c, []string{"version_id", "reason"}, &req); e != nil {
		return managementError(c, e)
	}
	v, e := h.Store.RevokeSecretVersion(c.UserContext(), p, key, id, req.VersionID, req.Reason)
	if e != nil {
		return managementError(c, e)
	}
	return response.Success(c, 200, "Secret version revoked", v)
}
func (h ManagementHandler) deleteSecret(c *fiber.Ctx) error {
	p, e := managementPrincipal(c)
	if e != nil {
		return managementError(c, e)
	}
	id, e := paramID(c, "secretId")
	if e != nil {
		return managementError(c, e)
	}
	key, e := managementMutation(c, false)
	if e != nil {
		return mutationError(c, e)
	}
	if len(c.Body()) != 0 {
		return managementError(c, ErrInvalid)
	}
	v, e := h.Store.DeleteSecret(c.UserContext(), p, key, id)
	if e != nil {
		return managementError(c, e)
	}
	return response.Success(c, 202, "Secret purge accepted", v)
}
func (h ManagementHandler) listConfigurations(c *fiber.Ctx) error {
	p, e := managementPrincipal(c)
	if e != nil {
		return managementError(c, e)
	}
	id, e := paramID(c, "functionId")
	if e != nil {
		return managementError(c, e)
	}
	o, e := managementOptions(c)
	if e != nil {
		return managementError(c, e)
	}
	v, e := h.Store.ListConfigurations(c.UserContext(), p, id, o)
	if e != nil {
		return managementError(c, e)
	}
	return response.Success(c, 200, "Configurations retrieved", v)
}
func (h ManagementHandler) getConfiguration(c *fiber.Ctx) error {
	p, e := managementPrincipal(c)
	if e != nil {
		return managementError(c, e)
	}
	id, e := paramID(c, "functionId")
	if e != nil {
		return managementError(c, e)
	}
	config, e := paramID(c, "configurationId")
	if e != nil {
		return managementError(c, e)
	}
	v, e := h.Store.GetConfiguration(c.UserContext(), p, id, config)
	if e != nil {
		return managementError(c, e)
	}
	return response.Success(c, 200, "Configuration retrieved", v)
}
func (h ManagementHandler) createConfiguration(c *fiber.Ctx) error {
	p, e := managementPrincipal(c)
	if e != nil {
		return managementError(c, e)
	}
	id, e := paramID(c, "functionId")
	if e != nil {
		return managementError(c, e)
	}
	key, e := managementMutation(c, true)
	if e != nil {
		return mutationError(c, e)
	}
	req, e := management.DecodeConfiguration(c.Body())
	if e != nil {
		return managementError(c, e)
	}
	v, e := h.Store.CreateConfiguration(c.UserContext(), p, key, id, req)
	if e != nil {
		return managementError(c, e)
	}
	return response.Success(c, 201, "Immutable configuration created", v)
}
