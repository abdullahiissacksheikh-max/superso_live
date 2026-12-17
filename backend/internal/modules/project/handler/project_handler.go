package handler

import (
	"errors"
	"log/slog"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"superso.io/core/internal/modules/project/dto"
	projectErrors "superso.io/core/internal/modules/project/errors"
	"superso.io/core/internal/modules/project/service"
	"superso.io/core/internal/modules/project/validator"
	"superso.io/core/pkg/response"
)

// ProjectHandler handles HTTP requests for the project domain.
type ProjectHandler struct {
	service service.ProjectService
}

// NewProjectHandler constructs a ProjectHandler.
func NewProjectHandler(svc service.ProjectService) *ProjectHandler {
	return &ProjectHandler{service: svc}
}

// ── Handlers ──────────────────────────────────────────────────────────────────

// Create handles POST /api/v1/projects
func (h *ProjectHandler) Create(c *fiber.Ctx) error {
	developerID := h.mustDeveloperID(c)
	if developerID == uuid.Nil {
		return response.Error(c, fiber.StatusUnauthorized, "unauthorized")
	}

	var req dto.CreateProjectRequest
	if err := c.BodyParser(&req); err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid request body")
	}

	if errs := validator.ValidateCreate(&req); len(errs) > 0 {
		return c.Status(fiber.StatusUnprocessableEntity).JSON(fiber.Map{
			"success": false,
			"errors":  errs,
		})
	}

	project, err := h.service.Create(c.UserContext(), developerID, &req)
	if err != nil {
		return h.mapServiceError(c, err)
	}

	return response.Success(c, fiber.StatusCreated, "project created", project)
}

// List handles GET /api/v1/projects
func (h *ProjectHandler) List(c *fiber.Ctx) error {
	developerID := h.mustDeveloperID(c)
	if developerID == uuid.Nil {
		return response.Error(c, fiber.StatusUnauthorized, "unauthorized")
	}

	search := c.Query("q", "")

	projects, err := h.service.List(c.UserContext(), developerID, search)
	if err != nil {
		return h.mapServiceError(c, err)
	}

	// Return an empty array rather than null when there are no projects.
	if projects == nil {
		projects = []*dto.ProjectResponse{}
	}

	return response.Success(c, fiber.StatusOK, "projects retrieved", projects)
}

// GetByID handles GET /api/v1/projects/:id
func (h *ProjectHandler) GetByID(c *fiber.Ctx) error {
	developerID := h.mustDeveloperID(c)
	if developerID == uuid.Nil {
		return response.Error(c, fiber.StatusUnauthorized, "unauthorized")
	}

	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid project id")
	}

	project, err := h.service.GetByID(c.UserContext(), id, developerID)
	if err != nil {
		return h.mapServiceError(c, err)
	}

	return response.Success(c, fiber.StatusOK, "project retrieved", project)
}

// Update handles PUT /api/v1/projects/:id
func (h *ProjectHandler) Update(c *fiber.Ctx) error {
	developerID := h.mustDeveloperID(c)
	if developerID == uuid.Nil {
		return response.Error(c, fiber.StatusUnauthorized, "unauthorized")
	}

	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid project id")
	}

	var req dto.UpdateProjectRequest
	if err := c.BodyParser(&req); err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid request body")
	}

	if errs := validator.ValidateUpdate(&req); len(errs) > 0 {
		return c.Status(fiber.StatusUnprocessableEntity).JSON(fiber.Map{
			"success": false,
			"errors":  errs,
		})
	}

	project, err := h.service.Update(c.UserContext(), id, developerID, &req)
	if err != nil {
		return h.mapServiceError(c, err)
	}

	return response.Success(c, fiber.StatusOK, "project updated", project)
}

// Archive handles PUT /api/v1/projects/:id/archive — toggles archive state.
func (h *ProjectHandler) Archive(c *fiber.Ctx) error {
	developerID := h.mustDeveloperID(c)
	if developerID == uuid.Nil {
		return response.Error(c, fiber.StatusUnauthorized, "unauthorized")
	}

	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid project id")
	}

	project, err := h.service.Archive(c.UserContext(), id, developerID)
	if err != nil {
		return h.mapServiceError(c, err)
	}

	msg := "project archived"
	if !project.IsArchived {
		msg = "project restored"
	}

	return response.Success(c, fiber.StatusOK, msg, project)
}

// ArchiveExplicit handles POST /api/v1/projects/:id/archive (idempotent).
func (h *ProjectHandler) ArchiveExplicit(c *fiber.Ctx) error {
	return h.setState(c, true)
}

// Restore handles POST /api/v1/projects/:id/restore (idempotent).
func (h *ProjectHandler) Restore(c *fiber.Ctx) error {
	return h.setState(c, false)
}

func (h *ProjectHandler) setState(c *fiber.Ctx, archived bool) error {
	developerID := h.mustDeveloperID(c)
	if developerID == uuid.Nil {
		return response.Error(c, fiber.StatusUnauthorized, "unauthorized")
	}
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid project id")
	}
	var project *dto.ProjectResponse
	msg := "project archived"
	if archived {
		project, err = h.service.ArchiveProject(c.UserContext(), id, developerID)
	} else {
		project, err = h.service.RestoreProject(c.UserContext(), id, developerID)
		msg = "project restored"
	}
	if err != nil {
		return h.mapServiceError(c, err)
	}
	return response.Success(c, fiber.StatusOK, msg, project)
}

// Delete handles DELETE /api/v1/projects/:id[?force_external=true]
//
// Permanently deletes the project and all project-owned data (see
// service.DeleteProject). If a cleanup step fails, the project row remains
// archived; completed cleanup may already have removed resources. A 409 PROJECT_DELETE_INCOMPLETE lists the
// steps; the request can be retried. force_external=true continues past a
// failure to remove objects from the project's external storage provider
// (those objects are then left in that provider account).
func (h *ProjectHandler) Delete(c *fiber.Ctx) error {
	developerID := h.mustDeveloperID(c)
	if developerID == uuid.Nil {
		return response.Error(c, fiber.StatusUnauthorized, "unauthorized")
	}

	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid project id")
	}

	res, err := h.service.DeleteProject(c.UserContext(), id, developerID,
		service.DeleteOptions{ForceExternal: c.QueryBool("force_external", false)})
	if err != nil {
		if errors.Is(err, service.ErrDeletionInProgress) {
			return response.CodedError(c, fiber.StatusConflict, "PROJECT_DELETE_IN_PROGRESS", err.Error())
		}
		if ce, ok := service.IsCleanupIncomplete(err); ok {
			return response.CodedErrorWithDetails(c, fiber.StatusConflict, "PROJECT_DELETE_INCOMPLETE",
				ce.Error()+". The project remains archived; completed cleanup steps may already have removed resources. Retry the deletion, or fix the failing step",
				map[string]interface{}{"steps": ce.Steps})
		}
		return h.mapServiceError(c, err)
	}

	return response.Success(c, fiber.StatusOK, "project permanently deleted", res)
}

// ── Helpers ───────────────────────────────────────────────────────────────────

// mustDeveloperID extracts the admin UUID from Fiber locals set by JWTProtected middleware.
// The admin ID is the developer ID for projects.
func (h *ProjectHandler) mustDeveloperID(c *fiber.Ctx) uuid.UUID {
	id, _ := c.Locals("admin_id").(uuid.UUID)
	return id
}

// mapServiceError translates domain errors to HTTP responses.
func (h *ProjectHandler) mapServiceError(c *fiber.Ctx, err error) error {
	switch {
	case errors.Is(err, projectErrors.ErrProjectDeletionFenced):
		return response.CodedError(c, fiber.StatusConflict, "PROJECT_DELETE_INCOMPLETE", projectErrors.ErrProjectDeletionFenced.Error())
	case errors.Is(err, projectErrors.ErrFunctionsPreventRelabel):
		return response.CodedError(c, fiber.StatusConflict, "FUNCTIONS_ENVIRONMENT_CONFLICT", projectErrors.ErrFunctionsPreventRelabel.Error())
	case errors.Is(err, projectErrors.ErrProjectNotFound):
		return response.Error(c, fiber.StatusNotFound, err.Error())
	case errors.Is(err, projectErrors.ErrNotProjectOwner):
		return response.Error(c, fiber.StatusNotFound, projectErrors.ErrProjectNotFound.Error())
	case errors.Is(err, projectErrors.ErrSlugAlreadyExists):
		return response.Error(c, fiber.StatusConflict, err.Error())
	default:
		slog.Error("unhandled project service error", "error", err)
		return response.Error(c, fiber.StatusInternalServerError, "internal server error")
	}
}
