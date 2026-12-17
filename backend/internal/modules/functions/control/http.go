package control

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"mime"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"superso.io/core/internal/middleware"
	"superso.io/core/internal/modules/functions/analytics"
	"superso.io/core/internal/modules/functions/catalog"
	"superso.io/core/internal/modules/functions/deletion"
	"superso.io/core/internal/modules/functions/deployments"
	"superso.io/core/internal/modules/functions/execution"
	fnlogs "superso.io/core/internal/modules/functions/logs"
	"superso.io/core/internal/modules/functions/nativeauth"
	fnruntime "superso.io/core/internal/modules/functions/runtime"
	"superso.io/core/internal/modules/functions/triggers"
	"superso.io/core/pkg/response"
)

// MetadataService enables HTTP tests without using a live shared database.
// Runtime acceptance always requires the actual Store and isolated PostgreSQL.
type MetadataService interface {
	CreateDraft(context.Context, Principal, uuid.UUID, Create) (Function, error)
	Get(context.Context, Principal, uuid.UUID) (Function, error)
	List(context.Context, Principal, ListOptions) (FunctionPage, error)
	Runtimes(context.Context, Principal, ListOptions) (RuntimePage, error)
	Runtime(context.Context, Principal, string) (Runtime, error)
}
type Handler struct{ Service MetadataService }

// RegisterMetadata installs implemented metadata routes only. router is /api/v1;
// JWT/session and owner checks use the native platform identity source. This is
// deliberately not enabled in main until project lifecycle integration passes.
func registerCatalog(router fiber.Router, h Handler, jwtSecret string) {
	router.Use("/projects/:projectId/functions", NoStore, rejectEncodedBody)
	jwt := middleware.JWTProtected(jwtSecret)
	base := "/projects/:projectId/functions"
	router.Post(base, jwt, h.create)
	router.Get(base, jwt, h.list)
	router.Get(base+"/runtimes", jwt, h.runtimes)
	router.Get(base+"/runtimes/:runtimeId", jwt, h.runtime)
}
func RegisterMetadata(router fiber.Router, h Handler, jwtSecret string) {
	registerCatalog(router, h, jwtSecret)
	router.Get("/projects/:projectId/functions/:functionId", middleware.JWTProtected(jwtSecret), h.get)
}

// RegisterOwner orders static runtime/secret routes ahead of every dynamic
// function path, including the valid runtime key "configurations".
func RegisterOwner(router fiber.Router, h Handler, m ManagementHandler, jwtSecret string, builds ...BuildService) {
	router.Use("/projects/:projectId/functions", NoStore, rejectEncodedBody, middleware.JWTProtected(jwtSecret), ownerRequestLimit(m.Store.DB))
	if validation, ok := h.Service.(RuntimeValidationService); ok {
		registerRuntimeValidate(router, validation)
	}
	registerCatalog(router, h, jwtSecret)
	RegisterManagement(router, m, jwtSecret)
	registerQuotas(router, &Store{DB: m.Store.DB, Cursors: m.Store.Cursors})
	registerRetention(router, &Store{DB: m.Store.DB, Cursors: m.Store.Cursors})
	registerAnalytics(router, &analytics.Store{DB: m.Store.DB})
	executionPlane := &OwnerExecutionPlane{DB: m.Store.DB, Service: &execution.Store{DB: m.Store.DB, Authority: nativeauth.Authority{}}}
	if native, ok := h.Service.(*Store); ok && native != nil && native.ExecutionPlane != nil {
		if native.ExecutionPlane.DB == m.Store.DB && native.ExecutionPlane.Service != nil && native.ExecutionPlane.Service.DB == m.Store.DB {
			executionPlane = native.ExecutionPlane
		} else {
			executionPlane = &OwnerExecutionPlane{}
		}
	}
	registerOwnerExecutions(router, executionPlane)
	registerOwnerRetry(router, executionPlane)
	if activation, ok := h.Service.(ActivationService); ok {
		registerActivation(router, activation)
	}
	triggerPlane := &triggers.Store{DB: m.Store.DB, Cursors: m.Store.Cursors}
	if native, ok := h.Service.(*Store); ok && native != nil && native.TriggerPlane != nil && native.TriggerPlane.DB == m.Store.DB && native.TriggerPlane.Cursors == m.Store.Cursors {
		triggerPlane = native.TriggerPlane
	}
	registerTriggers(router, triggerPlane)
	registerDeletion(router, &deletion.Store{DB: m.Store.DB, Cursors: m.Store.Cursors})
	deploymentPlane := &deployments.Store{DB: m.Store.DB}
	if native, ok := h.Service.(*Store); ok && native != nil && native.DeploymentPlane != nil {
		// Dependency injection is trusted Core configuration, never HTTP input.
		// A different connection pool must not cross an environment boundary.
		if native.DeploymentPlane.DB == m.Store.DB {
			deploymentPlane = native.DeploymentPlane
		} else {
			deploymentPlane = &deployments.Store{}
		}
	}
	registerDeployments(router, deploymentPlane)
	logPlane := &fnlogs.Store{DB: m.Store.DB, Cursors: m.Store.Cursors}
	if native, ok := h.Service.(*Store); ok && native != nil && native.LogPlane != nil {
		if native.LogPlane.DB == m.Store.DB {
			logPlane = native.LogPlane
		} else {
			logPlane = &fnlogs.Store{}
		}
	}
	registerLogReads(router, logPlane)
	if len(builds) > 0 {
		registerBuild(router, builds[0])
	}
	router.Patch("/projects/:projectId/functions/:functionId", h.update)
	registerCatalogReads(router, &catalog.Store{DB: m.Store.DB, Cursors: m.Store.Cursors}, jwtSecret)
	router.Get("/projects/:projectId/functions/:functionId", middleware.JWTProtected(jwtSecret), h.get)
}

func principal(c *fiber.Ctx) (Principal, error) {
	d, _ := c.Locals("admin_id").(uuid.UUID)
	p, err := uuid.Parse(c.Params("projectId"))
	v := Principal{p, d}
	if err != nil || !v.valid() {
		return Principal{}, ErrNotFound
	}
	return v, nil
}
func httpError(c *fiber.Ctx, err error) error {
	status, code, msg := 503, "SERVICE_UNAVAILABLE", "Functions service unavailable"
	switch {
	case errors.Is(err, ErrRuntimeUnsupported):
		status, code, msg = 422, "RUNTIME_UNSUPPORTED", "Runtime is not qualified"
	case errors.Is(err, ErrNotFound):
		status, code, msg = 404, "NOT_FOUND", "Functions resource not found"
	case errors.Is(err, ErrConflict):
		status, code, msg = 409, "STATE_CONFLICT", "Functions state conflict"
	case errors.Is(err, ErrInvalid):
		status, code, msg = 400, "VALIDATION_ERROR", "Invalid Functions request"
	}
	return response.CodedError(c, status, code, msg)
}
func decodeCreate(b []byte) (Create, error) {
	var r Create
	if fnruntime.ValidateJSON(b, 65536) != nil {
		return r, ErrInvalid
	}
	var fields map[string]json.RawMessage
	if json.Unmarshal(b, &fields) != nil {
		return r, ErrInvalid
	}
	for key, v := range fields {
		if key != "name" && key != "description" && key != "runtime_id" {
			return r, ErrInvalid
		}
		if bytes.Equal(v, []byte("null")) {
			return r, ErrInvalid
		}
	}
	dec := json.NewDecoder(bytes.NewReader(b))
	dec.DisallowUnknownFields()
	if dec.Decode(&r) != nil {
		return r, ErrInvalid
	}
	var extra any
	if dec.Decode(&extra) != io.EOF {
		return r, ErrInvalid
	}
	return r, r.Validate()
}
func (h Handler) create(c *fiber.Ctx) error {
	p, err := principal(c)
	if err != nil {
		return httpError(c, err)
	}
	if !middleware.BrowserOriginAllowed(c, false) {
		return response.CodedError(c, 403, "ACCESS_DENIED", "Browser origin denied")
	}
	if len(c.Body()) > 65536 {
		return response.CodedError(c, 413, "PAYLOAD_TOO_LARGE", "Request exceeds limit")
	}
	typ, _, e := mime.ParseMediaType(c.Get("Content-Type"))
	if e != nil || typ != "application/json" {
		return response.CodedError(c, 415, "UNSUPPORTED_MEDIA_TYPE", "JSON content type required")
	}
	key, err := uuid.Parse(c.Get("Idempotency-Key"))
	if err != nil || key == uuid.Nil {
		return httpError(c, ErrInvalid)
	}
	req, err := decodeCreate(c.Body())
	if err != nil {
		return httpError(c, err)
	}
	f, err := h.Service.CreateDraft(c.UserContext(), p, key, req)
	if err != nil {
		return httpError(c, err)
	}
	return response.Success(c, 201, "Function created", f)
}
func (h Handler) get(c *fiber.Ctx) error {
	p, e := principal(c)
	if e != nil {
		return httpError(c, e)
	}
	id, e := uuid.Parse(c.Params("functionId"))
	if e != nil {
		return httpError(c, ErrNotFound)
	}
	f, e := h.Service.Get(c.UserContext(), p, id)
	if e != nil {
		return httpError(c, e)
	}
	return response.Success(c, 200, "Function retrieved", f)
}
func (h Handler) list(c *fiber.Ctx) error {
	p, e := principal(c)
	if e != nil {
		return httpError(c, e)
	}
	parsed, e := managementOptions(c)
	if e != nil {
		return httpError(c, e)
	}
	o := ListOptions{Limit: parsed.Limit, Cursor: parsed.Cursor, Status: parsed.Status, Search: parsed.Search, Sort: parsed.Sort, Environment: parsed.Environment}
	if e = o.validate(); e != nil {
		return httpError(c, e)
	}
	page, e := h.Service.List(c.UserContext(), p, o)
	if e != nil {
		return httpError(c, e)
	}
	return response.Success(c, 200, "Functions retrieved", page)
}
func (h Handler) runtimes(c *fiber.Ctx) error {
	p, e := principal(c)
	if e != nil {
		return httpError(c, e)
	}
	parsed, e := managementOptions(c)
	if e != nil {
		return httpError(c, e)
	}
	o := ListOptions{Limit: parsed.Limit, Cursor: parsed.Cursor, Status: parsed.Status, Search: parsed.Search, Sort: parsed.Sort, Environment: parsed.Environment}
	if e = o.validateRuntime(); e != nil {
		return httpError(c, e)
	}
	r, e := h.Service.Runtimes(c.UserContext(), p, o)
	if e != nil {
		return httpError(c, e)
	}
	return response.Success(c, 200, "Qualified runtimes retrieved", r)
}
func (h Handler) runtime(c *fiber.Ctx) error {
	p, e := principal(c)
	if e != nil {
		return httpError(c, e)
	}
	r, e := h.Service.Runtime(c.UserContext(), p, c.Params("runtimeId"))
	if e != nil {
		return httpError(c, e)
	}
	return response.Success(c, 200, "Runtime retrieved", r)
}

func NoStore(c *fiber.Ctx) error {
	response.EnsureRequestID(c)
	c.Set("Cache-Control", "no-store")
	return c.Next()
}

// Fiber Body automatically decompresses encoded requests. Reject encoding before
// any handler reads a body, so transport caps also bound decoded allocation.
func rejectEncodedBody(c *fiber.Ctx) error {
	if len(c.Context().Request.Header.Peek("Content-Encoding")) != 0 {
		return response.CodedError(c, 415, "UNSUPPORTED_MEDIA_TYPE", "Encoded Functions request bodies are not supported")
	}
	return c.Next()
}

func (h Handler) update(c *fiber.Ctx) error {
	p, e := principal(c)
	if e != nil {
		return httpError(c, e)
	}
	id, e := paramID(c, "functionId")
	if e != nil {
		return httpError(c, e)
	}
	if len(c.Context().URI().QueryString()) != 0 {
		return httpError(c, ErrInvalid)
	}
	key, e := managementMutation(c, true)
	if e != nil {
		return mutationError(c, e)
	}
	var fields map[string]json.RawMessage
	if json.Unmarshal(c.Body(), &fields) != nil || len(fields) < 2 {
		return httpError(c, ErrInvalid)
	}
	for k, v := range fields {
		if (k != "expected_generation" && k != "description" && k != "enabled" && k != "runtime_id") || bytes.Equal(v, []byte("null")) {
			return httpError(c, ErrInvalid)
		}
	}
	if _, ok := fields["expected_generation"]; !ok {
		return httpError(c, ErrInvalid)
	}
	var req Update
	d := json.NewDecoder(bytes.NewReader(c.Body()))
	d.DisallowUnknownFields()
	if d.Decode(&req) != nil || req.validate() != nil {
		return httpError(c, ErrInvalid)
	}
	service, ok := h.Service.(interface {
		Update(context.Context, Principal, uuid.UUID, uuid.UUID, Update) (Function, error)
	})
	if !ok {
		return httpError(c, ErrUnavailable)
	}
	v, e := service.Update(c.UserContext(), p, id, key, req)
	if e != nil {
		return httpError(c, e)
	}
	return response.Success(c, 200, "Function updated", v)
}
