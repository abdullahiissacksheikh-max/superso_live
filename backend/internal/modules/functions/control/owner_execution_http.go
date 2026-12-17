package control

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"superso.io/core/internal/modules/functions/application"
	"superso.io/core/internal/modules/functions/execution"
	"superso.io/core/internal/modules/functions/nativeauth"
	fnruntime "superso.io/core/internal/modules/functions/runtime"
	"superso.io/core/internal/modules/functions/waiter"
	"superso.io/core/pkg/response"
)

// OwnerExecutionPlane shares the durable native engine and custody adapters.
// It is not an application authentication resolver or another execution engine.
type OwnerExecutionPlane struct {
	DB      *sql.DB
	Service *execution.Store
	Results application.ResultReader
	Waiter  application.Waiter
}

func (s *OwnerExecutionPlane) actor(ctx context.Context, p Principal, fid uuid.UUID) (execution.Principal, error) {
	var out execution.Principal
	if s == nil || s.DB == nil || s.Service == nil || s.Service.DB != s.DB {
		return out, ErrUnavailable
	}
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	tx, e := s.DB.BeginTx(ctx, nil)
	if e != nil {
		return out, e
	}
	defer tx.Rollback()
	env, e := lockedProject(ctx, tx, p, false)
	if e != nil {
		return out, e
	}
	out = execution.Principal{ProjectID: p.ProjectID, OwnerID: p.DeveloperID, Environment: env}
	if e = (nativeauth.Authority{}).Authorize(ctx, tx, out, "status"); e != nil {
		return execution.Principal{}, e
	}
	var exists bool
	e = tx.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM functions_functions WHERE id=$1 AND project_id=$2 AND environment=$3)`, fid, p.ProjectID, env).Scan(&exists)
	if e != nil {
		return execution.Principal{}, e
	}
	if !exists {
		return execution.Principal{}, ErrNotFound
	}
	if e = tx.Commit(); e != nil {
		return execution.Principal{}, e
	}
	return out, nil
}
func (s *OwnerExecutionPlane) handler() application.Handler {
	if s == nil {
		return application.Handler{}
	}
	w := s.Waiter
	if w == nil {
		w = waiter.Polling{Service: s.Service}
	}
	return application.Handler{Service: s.Service, Results: s.Results, Waiter: w}
}
func ownerExecutionBody(c *fiber.Ctx, names ...string) (map[string]json.RawMessage, error) {
	if fnruntime.ValidateJSON(c.BodyRaw(), 320<<10) != nil {
		return nil, ErrInvalid
	}
	var fields map[string]json.RawMessage
	if json.Unmarshal(c.BodyRaw(), &fields) != nil || len(fields) != len(names) {
		return nil, ErrInvalid
	}
	for _, name := range names {
		if fields[name] == nil {
			return nil, ErrInvalid
		}
	}
	return fields, nil
}
func ownerExecutionError(c *fiber.Ctx, e error) error {
	switch {
	case errors.Is(e, execution.ErrNotFound):
		e = ErrNotFound
	case errors.Is(e, execution.ErrInvalid), errors.Is(e, application.ErrInvalid):
		e = ErrInvalid
	case errors.Is(e, execution.ErrConflict):
		e = ErrConflict
	case errors.Is(e, execution.ErrDenied):
		return response.CodedError(c, 403, "ACCESS_DENIED", "Functions access denied")
	case errors.Is(e, application.ErrPending):
		return response.CodedError(c, 409, "RESULT_NOT_READY", "Execution result not ready")
	case errors.Is(e, application.ErrExpired):
		return response.CodedError(c, 410, "RESULT_EXPIRED", "Execution result expired")
	case errors.Is(e, execution.ErrQuota):
		c.Set("Retry-After", "60")
		return response.CodedError(c, 429, "QUOTA_EXCEEDED", "Functions quota exceeded")
	case errors.Is(e, execution.ErrRate):
		c.Set("Retry-After", "60")
		return response.CodedError(c, 429, "RATE_LIMIT_EXCEEDED", "Functions request rate exceeded")
	}
	return httpError(c, e)
}
func registerOwnerExecutions(router fiber.Router, s *OwnerExecutionPlane) {
	base := "/projects/:projectId/functions/:functionId"
	request := func(operation string) fiber.Handler {
		return func(c *fiber.Ctx) error {
			p, e := principal(c)
			if e != nil {
				return httpError(c, e)
			}
			fid, e := paramID(c, "functionId")
			if e != nil {
				return httpError(c, e)
			}
			if len(c.Context().URI().QueryString()) != 0 {
				return httpError(c, ErrInvalid)
			}
			var eid uuid.UUID
			if operation != "invoke" {
				eid, e = paramID(c, "executionId")
				if e != nil {
					return httpError(c, e)
				}
			}
			var key uuid.UUID
			if operation == "result" {
				if len(c.BodyRaw()) != 0 {
					return httpError(c, ErrInvalid)
				}
			} else {
				key, e = triggerMutation(c, true)
				if e != nil {
					return mutationError(c, e)
				}
			}
			actor, e := s.actor(c.UserContext(), p, fid)
			if e != nil {
				return ownerExecutionError(c, e)
			}
			h := s.handler()
			switch operation {
			case "invoke":
				fields, e := ownerExecutionBody(c, "input", "mode")
				if e != nil {
					return httpError(c, e)
				}
				if len(fields["input"]) > 256<<10 {
					return response.CodedError(c, 413, "PAYLOAD_TOO_LARGE", "Input exceeds limit")
				}
				var mode string
				if json.Unmarshal(fields["mode"], &mode) != nil || mode != "sync" && mode != "async" {
					return httpError(c, ErrInvalid)
				}
				out, status, e := h.InvokeAuthorized(c.UserContext(), actor, execution.InputAdmission{FunctionID: fid, IdempotencyKey: key, Mode: mode, Input: fields["input"]})
				if e != nil {
					return ownerExecutionError(c, e)
				}
				message := "Execution accepted"
				if status == 200 {
					message = "Execution completed"
				}
				return response.Success(c, status, message, out)
			case "result":
				out, e := h.ResultAuthorized(c.UserContext(), actor, fid, eid)
				if e != nil {
					return ownerExecutionError(c, e)
				}
				return response.Success(c, 200, "Execution result retrieved", out)
			case "cancel":
				fields, e := ownerExecutionBody(c, "reason")
				if e != nil {
					return httpError(c, e)
				}
				var reason string
				if string(fields["reason"]) == "null" || json.Unmarshal(fields["reason"], &reason) != nil || !utf8.ValidString(reason) || utf8.RuneCountInString(reason) > 200 || strings.ContainsRune(reason, 0) {
					return httpError(c, ErrInvalid)
				}
				current, e := s.Service.Status(c.UserContext(), actor, eid)
				if e != nil {
					return ownerExecutionError(c, e)
				}
				if current.ID != eid || current.FunctionID != fid || current.ProjectID != actor.ProjectID || current.Environment != actor.Environment {
					return httpError(c, ErrNotFound)
				}
				out, e := s.Service.Cancel(c.UserContext(), actor, eid, key, reason)
				if e != nil {
					return ownerExecutionError(c, e)
				}
				if out.ID != eid || out.FunctionID != fid || out.ProjectID != actor.ProjectID || out.Environment != actor.Environment || out.DeploymentID != current.DeploymentID {
					return httpError(c, ErrUnavailable)
				}
				return response.Success(c, 202, "Cancellation requested", out)
			}
			return httpError(c, ErrInvalid)
		}
	}
	router.Post(base+"/invoke", request("invoke"))
	router.Get(base+"/executions/:executionId/result", request("result"))
	router.Post(base+"/executions/:executionId/cancel", request("cancel"))
}
