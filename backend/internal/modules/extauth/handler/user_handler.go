package handler

import (
	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	extDto "superso.io/core/internal/modules/extauth/dto"
	extMiddleware "superso.io/core/internal/modules/extauth/middleware"
	extSvc "superso.io/core/internal/modules/extauth/service"
)

// UserHandler handles all /v1/users/* endpoints.
type UserHandler struct {
	userSvc    extSvc.UserService
	sessionSvc extSvc.SessionService
}

// NewUserHandler constructs a UserHandler.
func NewUserHandler(userSvc extSvc.UserService, sessionSvc extSvc.SessionService) *UserHandler {
	return &UserHandler{userSvc: userSvc, sessionSvc: sessionSvc}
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

	users, total, err := h.userSvc.List(c.Context(), projectID, q)
	if err != nil {
		return internalError(c, err)
	}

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

// GetByID retrieves a single user.
// GET /v1/users/:id
func (h *UserHandler) GetByID(c *fiber.Ctx) error {
	projectID := extMiddleware.GetProjectID(c)

	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return badRequest(c, "invalid user id")
	}

	user, err := h.userSvc.GetByID(c.Context(), id, projectID)
	if err != nil {
		return notFound(c, err.Error())
	}
	return ok(c, "User retrieved", user, nil)
}

// Update patches a user's profile fields.
// PATCH /v1/users/:id
func (h *UserHandler) Update(c *fiber.Ctx) error {
	projectID := extMiddleware.GetProjectID(c)

	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return badRequest(c, "invalid user id")
	}

	var req extDto.UpdateUserRequest
	if err := c.BodyParser(&req); err != nil {
		return badRequest(c, "invalid request body")
	}

	user, err := h.userSvc.UpdateUser(c.Context(), id, projectID, &req)
	if err != nil {
		return notFound(c, err.Error())
	}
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

	if err := h.userSvc.Delete(c.Context(), id, projectID, h.sessionSvc); err != nil {
		return notFound(c, err.Error())
	}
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

	user, err := h.userSvc.Disable(c.Context(), id, projectID)
	if err != nil {
		return notFound(c, err.Error())
	}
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

	user, err := h.userSvc.Enable(c.Context(), id, projectID)
	if err != nil {
		return notFound(c, err.Error())
	}
	return ok(c, "User enabled", user, nil)
}
