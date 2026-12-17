package dashboardmanagement

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"mime"
	"reflect"
	"strconv"
	"strings"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"superso.io/core/internal/management"
	"superso.io/core/internal/managementcore"
	"superso.io/core/pkg/response"
)

// HTTPService is the owner-intent service boundary, never a credential issuer
// interface. RegisterHTTP does not install bindings, workers or migrations.
type HTTPService interface {
	Context(context.Context, OwnerSession) (*Context, error)
	Create(context.Context, OwnerSession, CreateRequest, string) (*View, error)
	Get(context.Context, OwnerSession, uuid.UUID) (*View, error)
	Apply(context.Context, OwnerSession, uuid.UUID, uuid.UUID, string, string) (*View, error)
	Cancel(context.Context, OwnerSession, uuid.UUID, string) (*View, error)
}

// HTTPAuth must be supplied by first-party wiring: Session is the canonical
// dashboard JWT middleware and Owner is managementauth.Service.Owner. Both are
// mandatory; this adapter neither parses tokens nor accepts request identities.
// Limit must reuse canonical owner-read/owner-write buckets; no separate limiter
// is implemented here. All dependencies are required before routes are published.
type HTTPAuth struct {
	Session fiber.Handler
	Owner   func(recent bool) fiber.Handler
	Limit   func(write bool) fiber.Handler
}

type createHTTPIntent struct {
	Kind               Kind                         `json:"kind"`
	BaseRevision       string                       `json:"base_revision"`
	Index              *managementcore.IndexSpec    `json:"index,omitempty"`
	ResourceID         *uuid.UUID                   `json:"resource_id,omitempty"`
	ExpectedRevision   *string                      `json:"expected_revision,omitempty"`
	ExpectedGeneration *string                      `json:"expected_generation,omitempty"`
	TTL                *managementcore.IndexTTLSpec `json:"ttl,omitempty"`
	PriorOperationID   *uuid.UUID                   `json:"prior_operation_id,omitempty"`
}
type applyHTTPIntent struct {
	ApprovalID         uuid.UUID `json:"approval_id"`
	ExpectedPlanDigest string    `json:"expected_plan_digest"`
}

func httpIntentInvalid() error { return &management.Fault{Status: 400, Code: "VALIDATION_FAILED"} }
func httpIntentNil(v any) bool {
	if v == nil {
		return true
	}
	r := reflect.ValueOf(v)
	switch r.Kind() {
	case reflect.Pointer, reflect.Map, reflect.Slice, reflect.Chan, reflect.Func, reflect.Interface:
		return r.IsNil()
	}
	return false
}
func httpIntentError(c *fiber.Ctx, e error) error {
	// Only explicitly classified errors supply a status/code. No underlying
	// diagnostic or error message is returned, including SQL/auth dependencies.
	var classified interface {
		HTTPStatus() int
		ErrorCode() string
	}
	if errors.As(e, &classified) {
		status, code := classified.HTTPStatus(), classified.ErrorCode()
		valid := len(code) > 0 && len(code) <= 80
		for _, ch := range code {
			if !(ch >= 'A' && ch <= 'Z' || ch >= '0' && ch <= '9' || ch == '_') {
				valid = false
			}
		}
		if status >= 400 && status <= 599 && valid {
			return response.CodedError(c, status, code, "management request failed")
		}
	}
	return response.CodedError(c, 503, "MANAGEMENT_UNAVAILABLE", "management operation unavailable")
}
func httpIntentUUID(value string) (uuid.UUID, error) {
	id, e := uuid.Parse(value)
	if e != nil || id == uuid.Nil || id.String() != value {
		return uuid.Nil, httpIntentInvalid()
	}
	return id, nil
}
func httpIntentRevision(value string, positive bool) bool {
	n, e := strconv.ParseInt(value, 10, 64)
	return e == nil && n >= 0 && (!positive || n > 0) && strconv.FormatInt(n, 10) == value
}
func httpIntentOwner(c *fiber.Ctx) (OwnerSession, error) {
	project, ok := c.Locals("management_owner_project").(uuid.UUID)
	owner, okOwner := c.Locals("admin_id").(uuid.UUID)
	version, okVersion := c.Locals("admin_session_version").(int64)
	path, e := httpIntentUUID(c.Params("projectId"))
	if !ok || !okOwner || !okVersion || e != nil || project == uuid.Nil || owner == uuid.Nil || version < 0 || path != project {
		return OwnerSession{}, &management.Fault{Status: 403, Code: "DASHBOARD_INTENT_BINDING_INVALID"}
	}
	return OwnerSession{ProjectID: project, OwnerID: owner, SessionVersion: version}, nil
}

// fasthttp normalizes singleton headers (including Content-Type) during parse.
// Inspect only raw header NAMES, without retaining/logging credential values,
// to reject ambiguous duplicates before authentication or command handling.
func httpIntentDuplicateHeader(c *fiber.Ctx) bool {
	keys := []string{"Content-Type", "Idempotency-Key", "Authorization", "Cookie", "X-Request-ID"}
	counts := make([]int, len(keys))
	for _, line := range bytes.Split(c.Request().Header.RawHeaders(), []byte("\r\n")) {
		colon := bytes.IndexByte(line, ':')
		if colon < 0 {
			continue
		}
		name := bytes.TrimSpace(line[:colon])
		for i, key := range keys {
			if bytes.EqualFold(name, []byte(key)) {
				counts[i]++
				if counts[i] > 1 {
					return true
				}
			}
		}
	}
	for _, key := range keys {
		if len(c.Request().Header.PeekAll(key)) > 1 {
			return true
		}
	}
	return false
}

func httpIntentObject(c *fiber.Ctx, target any, keys ...string) (map[string]json.RawMessage, error) {
	if len(c.Request().Header.PeekAll("Content-Type")) != 1 {
		return nil, httpIntentInvalid()
	}
	content, _, e := mime.ParseMediaType(c.Get("Content-Type"))
	if e != nil || content != "application/json" {
		return nil, httpIntentInvalid()
	}
	raw := c.Body()
	if e = management.DecodeJSON(raw, target); e != nil {
		return nil, e
	}
	var fields map[string]json.RawMessage
	if e = json.Unmarshal(raw, &fields); e != nil || fields == nil {
		return nil, httpIntentInvalid()
	}
	for key := range fields {
		found := false
		for _, allowed := range keys {
			if key == allowed {
				found = true
				break
			}
		}
		if !found {
			return nil, httpIntentInvalid()
		}
	}
	return fields, nil
}
func httpIntentOnly(fields map[string]json.RawMessage, required, optional []string) bool {
	for _, key := range required {
		raw, ok := fields[key]
		if !ok || string(raw) == "null" {
			return false
		}
	}
	for key := range fields {
		allowed := false
		for _, list := range [][]string{required, optional} {
			for _, k := range list {
				if key == k {
					allowed = true
				}
			}
		}
		if !allowed {
			return false
		}
	}
	return true
}
func httpIntentCreate(c *fiber.Ctx) (CreateRequest, error) {
	var body createHTTPIntent
	fields, e := httpIntentObject(c, &body, "kind", "base_revision", "index", "resource_id", "expected_revision", "expected_generation", "ttl", "prior_operation_id")
	if e != nil {
		return CreateRequest{}, e
	}
	if !httpIntentRevision(body.BaseRevision, false) {
		return CreateRequest{}, httpIntentInvalid()
	}
	headers := c.Request().Header.PeekAll("Idempotency-Key")
	if len(headers) != 1 {
		return CreateRequest{}, httpIntentInvalid()
	}
	key, e := httpIntentUUID(string(headers[0]))
	if e != nil {
		return CreateRequest{}, e
	}
	request := CreateRequest{Kind: body.Kind, BaseRevision: body.BaseRevision, IdempotencyKey: key}
	if body.Kind == KindIndexRecover {
		if !httpIntentOnly(fields, []string{"kind", "base_revision", "prior_operation_id"}, nil) || body.PriorOperationID == nil || *body.PriorOperationID == uuid.Nil {
			return request, httpIntentInvalid()
		}
		request.PriorRecoveryOperationID = body.PriorOperationID
		return request, nil
	}
	command := management.Command{ID: "index-intent"}
	var spec any
	switch body.Kind {
	case KindIndexCreate:
		if !httpIntentOnly(fields, []string{"kind", "base_revision", "index"}, nil) || body.Index == nil || body.Index.CollectionID == uuid.Nil {
			return request, httpIntentInvalid()
		}
		command.Method, command.Route, command.ExpectedRevision = "POST", "/database/indexes", "0"
		spec = body.Index
	case KindIndexRebuild, KindIndexDelete, KindIndexTTL:
		required := []string{"kind", "base_revision", "resource_id", "expected_revision"}
		if body.Kind == KindIndexRebuild {
			required = append(required, "expected_generation")
		}
		if body.Kind == KindIndexTTL {
			required = append(required, "ttl")
		}
		if !httpIntentOnly(fields, required, nil) || body.ResourceID == nil || *body.ResourceID == uuid.Nil || body.ExpectedRevision == nil || !httpIntentRevision(*body.ExpectedRevision, true) {
			return request, httpIntentInvalid()
		}
		command.Route = "/database/indexes/" + body.ResourceID.String()
		command.ExpectedRevision = *body.ExpectedRevision
		switch body.Kind {
		case KindIndexRebuild:
			if body.ExpectedGeneration == nil || !httpIntentRevision(*body.ExpectedGeneration, false) {
				return request, httpIntentInvalid()
			}
			command.Method = "POST"
			command.Route += "/rebuild"
			spec = struct {
				ExpectedGeneration string `json:"expected_generation"`
			}{*body.ExpectedGeneration}
		case KindIndexDelete:
			command.Method = "DELETE"
			spec = struct{}{}
		case KindIndexTTL:
			if body.TTL == nil {
				return request, httpIntentInvalid()
			}
			command.Method = "PATCH"
			command.Route += "/ttl"
			spec = body.TTL
		}
	default:
		return request, httpIntentInvalid()
	}
	command.Spec, e = json.Marshal(spec)
	if e != nil {
		return request, httpIntentInvalid()
	}
	// Core remains the authoritative spec validator and scope/risk normalizer.
	normalized, e := management.NormalizeDashboardIntentCommand(command)
	if e != nil {
		return request, e
	}
	request.Command = &normalized
	return request, nil
}

// RegisterHTTP registers first-party owner intents on an /api/v1 router. It is
// enabled only by explicit Core composition. Session -> Owner -> Limit -> typed handler is the only
// path; no implicit confirmation, auto-apply, raw Command or credential response.
func RegisterHTTP(api fiber.Router, svc HTTPService, auth HTTPAuth) error {
	if httpIntentNil(api) || httpIntentNil(svc) || auth.Session == nil || auth.Owner == nil || auth.Limit == nil {
		return errors.New("dashboard intent HTTP dependencies required")
	}
	recent, owner := auth.Owner(true), auth.Owner(false)
	writeLimit, readLimit := auth.Limit(true), auth.Limit(false)
	if recent == nil || owner == nil || writeLimit == nil || readLimit == nil {
		return errors.New("dashboard owner middleware required")
	}
	g := api.Group("/projects/:projectId/management/intents", func(c *fiber.Ctx) error {
		c.Set("Cache-Control", "no-store")
		c.Set("Pragma", "no-cache")
		rid := c.GetRespHeader("X-Request-ID")
		if id, e := uuid.Parse(rid); e == nil && id != uuid.Nil {
			rid = id.String()
		} else {
			rid = uuid.NewString()
			if values := c.Request().Header.PeekAll("X-Request-ID"); len(values) == 1 {
				if id, e := httpIntentUUID(string(values[0])); e == nil {
					rid = id.String()
				}
			}
		}
		c.Set("X-Request-ID", rid)
		if httpIntentDuplicateHeader(c) {
			return httpIntentError(c, httpIntentInvalid())
		}
		return c.Next()
	}, auth.Session)
	common := func(c *fiber.Ctx) (OwnerSession, error) {
		if len(c.Request().URI().QueryString()) != 0 {
			return OwnerSession{}, httpIntentInvalid()
		}
		return httpIntentOwner(c)
	}
	g.Post("/", recent, writeLimit, func(c *fiber.Ctx) error {
		o, e := common(c)
		if e != nil {
			return httpIntentError(c, e)
		}
		request, e := httpIntentCreate(c)
		if e != nil {
			return httpIntentError(c, e)
		}
		view, e := svc.Create(c.UserContext(), o, request, c.GetRespHeader("X-Request-ID"))
		if e != nil {
			return httpIntentError(c, e)
		}
		if view == nil {
			return httpIntentError(c, errors.New("missing intent view"))
		}
		return response.Success(c, 201, "management intent planned", view)
	})
	// Register the fixed read route before the UUID route.
	g.Get("/context", owner, readLimit, func(c *fiber.Ctx) error {
		o, e := common(c)
		if e != nil {
			return httpIntentError(c, e)
		}
		if len(c.Body()) != 0 {
			return httpIntentError(c, httpIntentInvalid())
		}
		view, e := svc.Context(c.UserContext(), o)
		if e != nil {
			return httpIntentError(c, e)
		}
		if view == nil {
			return httpIntentError(c, errors.New("missing intent context"))
		}
		return response.Success(c, 200, "management intent context", view)
	})
	g.Get("/:intentId", owner, readLimit, func(c *fiber.Ctx) error {
		o, e := common(c)
		if e != nil {
			return httpIntentError(c, e)
		}
		id, e := httpIntentUUID(c.Params("intentId"))
		if e != nil || len(c.Body()) != 0 {
			return httpIntentError(c, httpIntentInvalid())
		}
		view, e := svc.Get(c.UserContext(), o, id)
		if e != nil {
			return httpIntentError(c, e)
		}
		if view == nil {
			return httpIntentError(c, errors.New("missing intent view"))
		}
		return response.Success(c, 200, "management intent", view)
	})
	g.Post("/:intentId/apply", recent, writeLimit, func(c *fiber.Ctx) error {
		o, e := common(c)
		if e != nil {
			return httpIntentError(c, e)
		}
		id, e := httpIntentUUID(c.Params("intentId"))
		if e != nil {
			return httpIntentError(c, e)
		}
		var request applyHTTPIntent
		fields, e := httpIntentObject(c, &request, "approval_id", "expected_plan_digest")
		if e != nil {
			return httpIntentError(c, e)
		}
		if !httpIntentOnly(fields, []string{"approval_id", "expected_plan_digest"}, nil) || request.ApprovalID == uuid.Nil || len(request.ExpectedPlanDigest) != 64 || strings.Trim(request.ExpectedPlanDigest, "0123456789abcdef") != "" || len(c.Request().Header.PeekAll("Idempotency-Key")) != 0 {
			return httpIntentError(c, httpIntentInvalid())
		}
		view, e := svc.Apply(c.UserContext(), o, id, request.ApprovalID, request.ExpectedPlanDigest, c.GetRespHeader("X-Request-ID"))
		if e != nil {
			return httpIntentError(c, e)
		}
		if view == nil {
			return httpIntentError(c, errors.New("missing intent view"))
		}
		return response.Success(c, 202, "management intent operation", view)
	})
	g.Post("/:intentId/cancel", recent, writeLimit, func(c *fiber.Ctx) error {
		o, e := common(c)
		if e != nil {
			return httpIntentError(c, e)
		}
		id, e := httpIntentUUID(c.Params("intentId"))
		if e != nil {
			return httpIntentError(c, e)
		}
		if len(c.Request().Header.PeekAll("Idempotency-Key")) != 0 {
			return httpIntentError(c, httpIntentInvalid())
		}
		if len(c.Body()) != 0 {
			var empty struct{}
			fields, e := httpIntentObject(c, &empty)
			if e != nil {
				return httpIntentError(c, e)
			}
			if len(fields) != 0 {
				return httpIntentError(c, httpIntentInvalid())
			}
		}
		view, e := svc.Cancel(c.UserContext(), o, id, c.GetRespHeader("X-Request-ID"))
		if e != nil {
			return httpIntentError(c, e)
		}
		if view == nil {
			return httpIntentError(c, errors.New("missing intent view"))
		}
		return response.Success(c, 200, "management intent cancellation requested", view)
	})
	return nil
}
