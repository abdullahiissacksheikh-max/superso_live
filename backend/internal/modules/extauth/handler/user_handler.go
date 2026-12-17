package handler

import (
	"context"
	"errors"
	"log/slog"
	"strings"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	authErrors "superso.io/core/internal/modules/auth/errors"
	authModel "superso.io/core/internal/modules/auth/model"
	extDto "superso.io/core/internal/modules/extauth/dto"
	extErrors "superso.io/core/internal/modules/extauth/errors"
	extMiddleware "superso.io/core/internal/modules/extauth/middleware"
	extSvc "superso.io/core/internal/modules/extauth/service"
	"superso.io/core/pkg/response"
)

// Audit event types for /v1/users/* operations (auth_activity, ARCH-08).
// Metadata carries the actor and operation only, never field values.
const (
	eventUserCreatedByAdmin  authModel.EventType = "user_created_by_admin"
	eventUserUpdatedByAdmin  authModel.EventType = "user_updated_by_admin"
	eventUserDisabledByAdmin authModel.EventType = "user_disabled_by_admin"
	eventUserEnabledByAdmin  authModel.EventType = "user_enabled_by_admin"
	eventUserDeletedByAdmin  authModel.EventType = "user_deleted_by_admin"
)

// UserHandler handles all /v1/users/* endpoints.
//
// Authorization is decided before the handler by
// extMiddleware.PrivilegedUserAccess (trusted server key, legacy users:admin
// key or a users.* project policy). The handler adds the guardrails of
// ARCH-08: a policy-authorised user cannot update, disable or delete
// themselves; role, verification flags, identities and passwords are never
// changed here; ids outside the key's project are 404; every operation is
// logged with actor, operation and target id.
type UserHandler struct {
	userSvc    extSvc.UserService
	sessionSvc extSvc.SessionService
	creator    extSvc.UserCreator
	tracking   extSvc.TrackingService
}

// NewUserHandler constructs a UserHandler.
func NewUserHandler(userSvc extSvc.UserService, sessionSvc extSvc.SessionService) *UserHandler {
	return &UserHandler{userSvc: userSvc, sessionSvc: sessionSvc}
}

// WithCreator enables POST /v1/users. Without it the route answers 503.
func (h *UserHandler) WithCreator(c extSvc.UserCreator) *UserHandler {
	h.creator = c
	return h
}

// WithAudit records privileged operations in the auth activity log.
func (h *UserHandler) WithAudit(t extSvc.TrackingService) *UserHandler {
	h.tracking = t
	return h
}

// ActiveActor rejects a policy-authorised request whose acting user no
// longer exists in the project or is disabled (finite access tokens are not
// tied to a live session). Key-authorised requests pass through.
func (h *UserHandler) ActiveActor(c *fiber.Ctx) error {
	kind, id := extMiddleware.UserAdminActor(c)
	if kind != "user" {
		return c.Next()
	}
	uid, err := uuid.Parse(id)
	if err != nil {
		return response.AuthError(c, fiber.StatusUnauthorized, extErrors.ErrInvalidAccessToken.Code, extErrors.ErrInvalidAccessToken.Message, 0, nil)
	}
	actor, err := h.userSvc.GetAdminByID(c.UserContext(), uid, extMiddleware.GetProjectID(c))
	if err != nil {
		return response.AuthError(c, fiber.StatusUnauthorized, extErrors.ErrInvalidAccessToken.Code, extErrors.ErrInvalidAccessToken.Message, 0, nil)
	}
	if actor.Disabled {
		return response.AuthError(c, fiber.StatusForbidden, extErrors.ErrAccountDisabled.Code, extErrors.ErrAccountDisabled.Message, 0, nil)
	}
	return c.Next()
}

// List returns a paginated list of users for the project.
// GET /v1/users
func (h *UserHandler) List(c *fiber.Ctx) error {
	projectID := extMiddleware.GetProjectID(c)

	q := &extDto.ListUsersQuery{
		Search:   c.Query("search"),
		Provider: c.Query("provider"),
		Status:   c.Query("status"),
		Page:     c.QueryInt("page", 1),
		Limit:    c.QueryInt("limit", 20),
	}

	users, total, err := h.userSvc.List(c.UserContext(), projectID, q)
	if err != nil {
		return internalError(c, err)
	}
	h.audit(c, "list", uuid.Nil, "")

	page := q.Page
	limit := q.Limit
	if limit <= 0 {
		limit = 20
	}
	totalPages := (total + limit - 1) / limit

	return ok(c, "Users retrieved", fiber.Map{
		"users":       users,
		"total":       total,
		"page":        page,
		"limit":       limit,
		"total_pages": totalPages,
	}, nil)
}

// Create creates an end user in the key's project (users.create).
// POST /v1/users
func (h *UserHandler) Create(c *fiber.Ctx) error {
	if h.creator == nil {
		return c.Status(fiber.StatusServiceUnavailable).JSON(extDto.APIResponse{Success: false, Message: "user creation is not available"})
	}
	projectID := extMiddleware.GetProjectID(c)

	var req extDto.CreateUserRequest
	if err := c.BodyParser(&req); err != nil {
		return badRequest(c, "invalid request body")
	}
	user, err := h.creator.CreateUser(c.UserContext(), projectID, &req)
	switch {
	case errors.Is(err, extSvc.ErrContactRequired):
		return c.Status(fiber.StatusUnprocessableEntity).JSON(extDto.APIResponse{Success: false, Message: err.Error(), Error: "CONTACT_REQUIRED"})
	case errors.Is(err, extSvc.ErrInvalidEmail):
		return c.Status(fiber.StatusUnprocessableEntity).JSON(extDto.APIResponse{Success: false, Message: err.Error(), Error: "INVALID_EMAIL"})
	case err != nil:
		return domainError(c, err)
	}
	h.audit(c, "create", user.ID, eventUserCreatedByAdmin)
	return created(c, "User created", user, nil)
}

// GetByID retrieves a single user.
// GET /v1/users/:id
func (h *UserHandler) GetByID(c *fiber.Ctx) error {
	projectID := extMiddleware.GetProjectID(c)

	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return badRequest(c, "invalid user id")
	}

	user, err := h.userSvc.GetAdminByID(c.UserContext(), id, projectID)
	if err != nil {
		return userNotFound(c, err)
	}
	h.audit(c, "read", id, "")
	return ok(c, "User retrieved", user, nil)
}

// Update patches a user's profile fields (full_name, username, avatar_url,
// country, timezone, metadata). Role, verification flags, identities and
// passwords are not part of the request type and cannot be changed here.
// PATCH /v1/users/:id
func (h *UserHandler) Update(c *fiber.Ctx) error {
	projectID := extMiddleware.GetProjectID(c)

	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return badRequest(c, "invalid user id")
	}
	if h.isSelf(c, id) {
		return selfActionNotAllowed(c)
	}
	if protected, err := extMiddleware.ProtectedAdminTarget(c, id); protected {
		return err
	}

	var req extDto.UpdateUserRequest
	if err := c.BodyParser(&req); err != nil {
		return badRequest(c, "invalid request body")
	}

	// AUD-019: resolve the target in the key's project first, so an id of
	// another project (or none) is 404, never a validation error.
	if _, err := h.userSvc.GetAdminByID(c.UserContext(), id, projectID); err != nil {
		return userNotFound(c, err)
	}
	user, err := h.userSvc.UpdateUser(c.UserContext(), id, projectID, &req)
	if err != nil {
		if isUserNotFound(err) {
			return userNotFound(c, err)
		}
		return domainError(c, err)
	}
	h.audit(c, "update", id, eventUserUpdatedByAdmin)
	return ok(c, "User updated", user, nil)
}

// Delete soft-deletes a user.
// DELETE /v1/users/:id
func (h *UserHandler) Delete(c *fiber.Ctx) error {
	projectID := extMiddleware.GetProjectID(c)

	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return badRequest(c, "invalid user id")
	}
	if h.isSelf(c, id) {
		return selfActionNotAllowed(c)
	}
	if protected, err := extMiddleware.ProtectedAdminTarget(c, id); protected {
		return err
	}
	if _, err := h.userSvc.GetAdminByID(c.UserContext(), id, projectID); err != nil {
		return userNotFound(c, err)
	}

	if err := h.userSvc.Delete(c.UserContext(), id, projectID, h.sessionSvc); err != nil {
		return userNotFound(c, err)
	}
	h.audit(c, "delete", id, eventUserDeletedByAdmin)
	return ok(c, "User deleted", nil, nil)
}

// Disable disables a user account.
// POST /v1/users/disable
func (h *UserHandler) Disable(c *fiber.Ctx) error {
	projectID := extMiddleware.GetProjectID(c)

	var req extDto.DisableEnableRequest
	if err := c.BodyParser(&req); err != nil || req.UserID == "" {
		return badRequest(c, "user_id is required")
	}

	id, err := uuid.Parse(req.UserID)
	if err != nil {
		return badRequest(c, "invalid user_id")
	}
	if h.isSelf(c, id) {
		return selfActionNotAllowed(c)
	}
	if protected, err := extMiddleware.ProtectedAdminTarget(c, id); protected {
		return err
	}

	user, err := h.userSvc.Disable(c.UserContext(), id, projectID)
	if err != nil {
		return userNotFound(c, err)
	}
	h.audit(c, "disable", id, eventUserDisabledByAdmin)
	return ok(c, "User disabled", user, nil)
}

// Enable re-enables a user account.
// POST /v1/users/enable
func (h *UserHandler) Enable(c *fiber.Ctx) error {
	projectID := extMiddleware.GetProjectID(c)

	var req extDto.DisableEnableRequest
	if err := c.BodyParser(&req); err != nil || req.UserID == "" {
		return badRequest(c, "user_id is required")
	}

	id, err := uuid.Parse(req.UserID)
	if err != nil {
		return badRequest(c, "invalid user_id")
	}
	if protected, err := extMiddleware.ProtectedAdminTarget(c, id); protected {
		return err
	}

	user, err := h.userSvc.Enable(c.UserContext(), id, projectID)
	if err != nil {
		return userNotFound(c, err)
	}
	h.audit(c, "enable", id, eventUserEnabledByAdmin)
	return ok(c, "User enabled", user, nil)
}

// ── helpers ──────────────────────────────────────────────────────────────────

// isSelf reports whether a policy-authorised user targets their own account.
func (h *UserHandler) isSelf(c *fiber.Ctx, target uuid.UUID) bool {
	kind, id := extMiddleware.UserAdminActor(c)
	return kind == "user" && id == target.String()
}

func selfActionNotAllowed(c *fiber.Ctx) error {
	return c.Status(fiber.StatusConflict).JSON(extDto.APIResponse{
		Success: false,
		Message: "you cannot perform this operation on your own account",
		Error:   "SELF_ACTION_NOT_ALLOWED",
	})
}

func isUserNotFound(err error) bool {
	return errors.Is(err, extErrors.ErrUserNotFound) || errors.Is(err, authErrors.ErrUserNotFound)
}

// userNotFound writes 404 for a missing or other-project user. Unexpected
// failures stay 500 and are logged.
func userNotFound(c *fiber.Ctx, err error) error {
	if err != nil && !isUserNotFound(err) {
		return internalError(c, err)
	}
	return c.Status(fiber.StatusNotFound).JSON(extDto.APIResponse{
		Success: false,
		Message: extErrors.ErrUserNotFound.Message,
		Error:   extErrors.ErrUserNotFound.Code,
	})
}

// audit logs every privileged user operation (actor, operation, target id;
// never field values) and, for mutations, appends an auth_activity entry on
// the target user.
func (h *UserHandler) audit(c *fiber.Ctx, operation string, target uuid.UUID, event authModel.EventType) {
	kind, actor := extMiddleware.UserAdminActor(c)
	projectID := extMiddleware.GetProjectID(c)
	targetID := ""
	if target != uuid.Nil {
		targetID = target.String()
	}
	slog.Info("users admin: operation",
		"project_id", projectID, "operation", operation, "target_user_id", targetID,
		"actor_type", kind, "actor_id", actor)
	if event == "" || h.tracking == nil || target == uuid.Nil {
		return
	}
	meta := map[string]string{"actor_type": kind, "actor_id": actor, "operation": operation, "via": "v1_users"}
	ip, ua := strings.Clone(clientIP(c)), strings.Clone(clientUA(c))
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		h.tracking.RecordActivity(ctx, target, projectID, event, ip, ua, meta)
	}()
}
