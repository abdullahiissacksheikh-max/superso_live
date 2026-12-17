package handler

import (
	"bytes"
	"encoding/json"
	"errors"
	"strings"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"superso.io/core/internal/modules/auth/dto"
	"superso.io/core/internal/modules/auth/model"
	"superso.io/core/internal/modules/auth/service"
	"superso.io/core/pkg/response"
)

type IdentityHandler struct{ svc service.IdentityService }

func NewIdentityHandler(svc service.IdentityService) *IdentityHandler {
	return &IdentityHandler{svc: svc}
}

func (h *IdentityHandler) GetFields(c *fiber.Ctx) error {
	developerID := mustDeveloperID(c)
	if developerID == uuid.Nil {
		return response.Error(c, fiber.StatusUnauthorized, "unauthorized")
	}
	projectID, err := uuid.Parse(c.Params("projectId"))
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid project id")
	}
	fields, err := h.svc.GetFields(c.UserContext(), projectID, developerID)
	if err != nil {
		return mapAuthError(c, err)
	}
	return response.Success(c, fiber.StatusOK, "identity fields retrieved", fields)
}

func (h *IdentityHandler) ReplaceFields(c *fiber.Ctx) error {
	developerID := mustDeveloperID(c)
	if developerID == uuid.Nil {
		return response.Error(c, fiber.StatusUnauthorized, "unauthorized")
	}
	projectID, err := uuid.Parse(c.Params("projectId"))
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid project id")
	}
	var body struct {
		Fields []model.IdentityField `json:"fields"`
	}
	if err := c.BodyParser(&body); err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid request body")
	}
	fields, err := h.svc.ReplaceFields(c.UserContext(), projectID, developerID, body.Fields)
	if errors.Is(err, service.ErrInvalidIdentityFields) {
		return response.Error(c, fiber.StatusUnprocessableEntity, err.Error())
	}
	if err != nil {
		return mapAuthError(c, err)
	}
	return response.Success(c, fiber.StatusOK, "identity fields saved", fields)
}

func (h *UserHandler) SetRole(c *fiber.Ctx) error {
	developerID := mustDeveloperID(c)
	if developerID == uuid.Nil {
		return response.Error(c, fiber.StatusUnauthorized, "unauthorized")
	}
	projectID, err := uuid.Parse(c.Params("projectId"))
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid project id")
	}
	userID, err := uuid.Parse(c.Params("userId"))
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid user id")
	}
	var body struct {
		Role string `json:"role"`
	}
	if err := c.BodyParser(&body); err != nil || strings.TrimSpace(body.Role) == "" {
		return response.Error(c, fiber.StatusBadRequest, "role is required")
	}
	u, err := h.svc.SetRole(c.UserContext(), projectID, developerID, userID, body.Role)
	if errors.Is(err, service.ErrInvalidIdentityFields) {
		return response.Error(c, fiber.StatusUnprocessableEntity, err.Error())
	}
	if err != nil {
		return mapAuthError(c, err)
	}
	return response.Success(c, fiber.StatusOK, "role updated", u)
}

func (h *UserHandler) UpdateMetadata(c *fiber.Ctx) error {
	developerID := mustDeveloperID(c)
	if developerID == uuid.Nil {
		return response.Error(c, fiber.StatusUnauthorized, "unauthorized")
	}
	projectID, err := uuid.Parse(c.Params("projectId"))
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid project id")
	}
	userID, err := uuid.Parse(c.Params("userId"))
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid user id")
	}
	var body struct {
		Metadata map[string]interface{} `json:"metadata"`
	}
	if err := c.BodyParser(&body); err != nil || body.Metadata == nil {
		return response.Error(c, fiber.StatusBadRequest, "metadata is required")
	}
	u, err := h.svc.UpdateMetadata(c.UserContext(), projectID, developerID, userID, body.Metadata)
	if errors.Is(err, service.ErrInvalidMetadata) {
		return response.Error(c, fiber.StatusUnprocessableEntity, "invalid profile metadata")
	}
	if err != nil {
		return mapAuthError(c, err)
	}
	return response.Success(c, fiber.StatusOK, "metadata updated", u)
}

// UpdateProfile handles PATCH /api/v1/projects/:projectId/auth/users/:userId/profile.
// The body is decoded strictly: unknown fields (ids, verification flags,
// provider data, timestamps) are rejected rather than ignored.
func (h *UserHandler) UpdateProfile(c *fiber.Ctx) error {
	developerID := mustDeveloperID(c)
	if developerID == uuid.Nil {
		return response.Error(c, fiber.StatusUnauthorized, "unauthorized")
	}
	projectID, err := uuid.Parse(c.Params("projectId"))
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid project id")
	}
	userID, err := uuid.Parse(c.Params("userId"))
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid user id")
	}
	var body dto.UpdateUserProfileRequest
	d := json.NewDecoder(bytes.NewReader(c.Body()))
	d.DisallowUnknownFields()
	if err := d.Decode(&body); err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid request body: only full_name, username, email, phone, country and timezone can be edited")
	}
	u, err := h.svc.UpdateProfile(c.UserContext(), projectID, developerID, userID, &body)
	if err != nil {
		return mapAuthError(c, err)
	}
	return response.Success(c, fiber.StatusOK, "profile updated", u)
}
