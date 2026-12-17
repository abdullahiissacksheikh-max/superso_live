package application

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"mime"
	"strings"
	"superso.io/core/internal/modules/functions/execution"
	fnruntime "superso.io/core/internal/modules/functions/runtime"
	"superso.io/core/pkg/response"
	"time"
	"unicode/utf8"
)

// Register mounts only A01–A04. router is the existing /v1 application router;
// it must apply native verified authentication before these handlers. There is
// no fallback resolver or public owner/worker operation in this package.
func Register(router fiber.Router, h Handler) {
	router.Use("/functions", func(c *fiber.Ctx) error {
		c.Set("Cache-Control", "no-store")
		if len(c.Context().Request.Header.Peek("Content-Encoding")) != 0 {
			return response.CodedError(c, 415, "UNSUPPORTED_MEDIA_TYPE", "Encoded Functions request bodies are not supported")
		}
		if len(c.Context().QueryArgs().QueryString()) > 0 {
			return httpError(c, ErrInvalid)
		}
		return c.Next()
	})
	router.Get("/functions/executions/:executionId/result", h.result)
	router.Get("/functions/executions/:executionId", h.status)
	router.Post("/functions/executions/:executionId/cancel", h.cancel)
	router.Post("/functions/:functionId/invoke", h.invoke)
}
func httpError(c *fiber.Ctx, err error) error {
	status, code, message := 503, "CAPABILITY_UNAVAILABLE", "Qualified Functions capability unavailable"
	switch {
	case errors.Is(err, ErrUnauthenticated):
		status, code, message = 401, "UNAUTHENTICATED", "Application authentication required"
	case errors.Is(err, ErrActorContext):
		status, code, message = 403, "ACTOR_CONTEXT_REQUIRED", "Verified application actor required"
	case errors.Is(err, execution.ErrNotFound):
		status, code, message = 404, "NOT_FOUND", "Functions resource not found"
	case errors.Is(err, execution.ErrDenied):
		status, code, message = 403, "ACCESS_DENIED", "Functions access denied"
	case errors.Is(err, ErrInvalid), errors.Is(err, execution.ErrInvalid):
		status, code, message = 400, "VALIDATION_ERROR", "Invalid Functions request"
	case errors.Is(err, execution.ErrConflict):
		status, code, message = 409, "IDEMPOTENCY_CONFLICT", "Conflicting Functions request"
	case errors.Is(err, ErrPending):
		status, code, message = 409, "RESULT_NOT_READY", "Execution result not ready"
	case errors.Is(err, ErrExpired):
		status, code, message = 410, "RESULT_EXPIRED", "Execution result expired"
	case errors.Is(err, execution.ErrQuota):
		status, code, message = 429, "QUOTA_EXCEEDED", "Functions quota exceeded"
		c.Set("Retry-After", "60")
	case errors.Is(err, execution.ErrRate):
		status, code, message = 429, "RATE_LIMIT_EXCEEDED", "Functions rate exceeded"
		c.Set("Retry-After", "60")
	}
	return response.CodedError(c, status, code, message)
}
func (h Handler) actor(c *fiber.Ctx, operation string) (execution.Principal, error) {
	if capabilityMissing(h.Actors) || capabilityMissing(h.Service) {
		return execution.Principal{}, ErrUnavailable
	}
	p, err := h.Actors.Resolve(c, operation)
	if err != nil {
		return p, err
	}
	if p.ProjectID == uuid.Nil || p.KeyID == uuid.Nil || p.OwnerID != uuid.Nil || p.Environment != "development" && p.Environment != "production" || !utf8.ValidString(p.SubjectID) || len(p.SubjectID) > 200 || strings.ContainsRune(p.SubjectID, 0) {
		return execution.Principal{}, execution.ErrDenied
	}
	return p, nil
}
func pathID(c *fiber.Ctx, name string) (uuid.UUID, error) {
	id, err := uuid.Parse(c.Params(name))
	if err != nil || id == uuid.Nil {
		return uuid.Nil, execution.ErrNotFound
	}
	return id, nil
}
func mutation(c *fiber.Ctx) (uuid.UUID, error) {
	if len(c.Context().Request.Header.Peek("Content-Encoding")) != 0 {
		return uuid.Nil, fiber.NewError(415, "Encoded body unsupported")
	}
	if len(c.BodyRaw()) > 320<<10 {
		return uuid.Nil, fiber.NewError(413, "Request exceeds limit")
	}
	typ, _, err := mime.ParseMediaType(c.Get("Content-Type"))
	if err != nil || typ != "application/json" {
		return uuid.Nil, fiber.NewError(415, "JSON content type required")
	}
	count := 0
	c.Context().Request.Header.VisitAll(func(k, v []byte) {
		if bytes.EqualFold(k, []byte("Idempotency-Key")) {
			count++
		}
	})
	if count != 1 {
		return uuid.Nil, ErrInvalid
	}
	key, err := uuid.Parse(c.Get("Idempotency-Key"))
	if err != nil || key == uuid.Nil {
		return uuid.Nil, ErrInvalid
	}
	return key, nil
}
func boundaryError(c *fiber.Ctx, err error) error {
	var f *fiber.Error
	if errors.As(err, &f) {
		code := "UNSUPPORTED_MEDIA_TYPE"
		if f.Code == 413 {
			code = "PAYLOAD_TOO_LARGE"
		}
		return response.CodedError(c, f.Code, code, f.Message)
	}
	return httpError(c, err)
}
func strictFields(body []byte, names ...string) (map[string]json.RawMessage, error) {
	if fnruntime.ValidateJSON(body, 320<<10) != nil {
		return nil, ErrInvalid
	}
	var fields map[string]json.RawMessage
	if json.Unmarshal(body, &fields) != nil || len(fields) != len(names) {
		return nil, ErrInvalid
	}
	for _, name := range names {
		if fields[name] == nil {
			return nil, ErrInvalid
		}
	}
	return fields, nil
}
func terminal(state string) bool {
	return state == "succeeded" || state == "failed" || state == "timed_out" || state == "canceled" || state == "dead_letter"
}
func (h Handler) invoke(c *fiber.Ctx) error {
	p, err := h.actor(c, "A01")
	if err != nil {
		return httpError(c, err)
	}
	id, err := pathID(c, "functionId")
	if err != nil {
		return httpError(c, err)
	}
	key, err := mutation(c)
	if err != nil {
		return boundaryError(c, err)
	}
	fields, err := strictFields(c.BodyRaw(), "input", "mode")
	if err != nil {
		return httpError(c, err)
	}
	var mode string
	if json.Unmarshal(fields["mode"], &mode) != nil || mode != "sync" && mode != "async" {
		return httpError(c, ErrInvalid)
	}
	if len(fields["input"]) > 256<<10 {
		return response.CodedError(c, 413, "PAYLOAD_TOO_LARGE", "Input exceeds limit")
	}
	if fnruntime.ValidateJSON(fields["input"], 256<<10) != nil {
		return httpError(c, ErrInvalid)
	}
	input := append(json.RawMessage{}, fields["input"]...)
	defer clear(input)
	out, status, err := h.InvokeAuthorized(c.UserContext(), p, execution.InputAdmission{FunctionID: id, IdempotencyKey: key, Mode: mode, Input: input})
	if err != nil {
		return httpError(c, err)
	}
	message := "Execution accepted"
	if status == 200 {
		message = "Execution completed"
	}
	return response.Success(c, status, message, out)
}

func (h Handler) status(c *fiber.Ctx) error {
	p, err := h.actor(c, "A02")
	if err != nil {
		return httpError(c, err)
	}
	id, err := pathID(c, "executionId")
	if err != nil {
		return httpError(c, err)
	}
	e, err := h.Service.Status(c.UserContext(), p, id)
	if err != nil {
		return httpError(c, err)
	}
	return response.Success(c, 200, "Execution retrieved", e)
}
func (h Handler) result(c *fiber.Ctx) error {
	p, err := h.actor(c, "A03")
	if err != nil {
		return httpError(c, err)
	}
	id, err := pathID(c, "executionId")
	if err != nil {
		return httpError(c, err)
	}
	e, err := h.Service.Status(c.UserContext(), p, id)
	if err != nil {
		return httpError(c, err)
	}
	if !terminal(e.State) {
		return httpError(c, ErrPending)
	}
	r, err := h.readResult(c.UserContext(), p, e, "A03")
	if err != nil {
		return httpError(c, err)
	}
	return response.Success(c, 200, "Execution result retrieved", r)
}
func (h Handler) readResult(ctx context.Context, p execution.Principal, e execution.Execution, operation string) (Result, error) {
	if capabilityMissing(h.Results) {
		return Result{}, ErrUnavailable
	}
	r, err := h.Results.Read(ctx, p, e, operation)
	if err != nil {
		return Result{}, err
	}
	if r.ExecutionID != e.ID || r.State != e.State || !terminal(r.State) || r.ExpiresAt.IsZero() {
		return Result{}, ErrUnavailable
	}
	if !r.ExpiresAt.After(time.Now()) {
		return Result{}, ErrExpired
	}
	if r.State == "succeeded" {
		if r.Error != nil || fnruntime.ValidateJSON(r.Output, 256<<10) != nil {
			return Result{}, ErrUnavailable
		}
	} else {
		if len(r.Output) > 0 || r.Error == nil || r.Error.Code == "" || len(r.Error.Code) > 64 || !utf8.ValidString(r.Error.Message) || len(r.Error.Message) > 4096 || strings.ContainsRune(r.Error.Message, 0) {
			return Result{}, ErrUnavailable
		}
	}
	return r, nil
}
func (h Handler) cancel(c *fiber.Ctx) error {
	p, err := h.actor(c, "A04")
	if err != nil {
		return httpError(c, err)
	}
	id, err := pathID(c, "executionId")
	if err != nil {
		return httpError(c, err)
	}
	key, err := mutation(c)
	if err != nil {
		return boundaryError(c, err)
	}
	fields, err := strictFields(c.BodyRaw(), "reason")
	if err != nil || bytes.Equal(fields["reason"], []byte("null")) {
		return httpError(c, ErrInvalid)
	}
	var reason string
	if json.Unmarshal(fields["reason"], &reason) != nil || !utf8.ValidString(reason) || utf8.RuneCountInString(reason) > 200 || strings.ContainsRune(reason, 0) {
		return httpError(c, ErrInvalid)
	}
	e, err := h.Service.Cancel(c.UserContext(), p, id, key, reason)
	if err != nil {
		return httpError(c, err)
	}
	return response.Success(c, 202, "Cancellation requested", e)
}
