package handler

import (
	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"superso.io/core/internal/modules/database/dto"
	dbErrors "superso.io/core/internal/modules/database/errors"
	"superso.io/core/internal/modules/database/model"
	dbSvc "superso.io/core/internal/modules/database/service"
	"superso.io/core/pkg/response"
)

// RulesHandler manages security rules for collections.
type RulesHandler struct {
	svc dbSvc.RulesService
}

func NewRulesHandler(svc dbSvc.RulesService) *RulesHandler {
	return &RulesHandler{svc: svc}
}

// ListRules returns all security rule sets for a project.
// GET /api/v1/projects/:projectId/database/rules
func (h *RulesHandler) ListRules(c *fiber.Ctx) error {
	projectID, err := uuid.Parse(c.Params("projectId"))
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid project ID")
	}

	rules, err := h.svc.ListAll(c.Context(), projectID)
	if err != nil {
		return response.Error(c, fiber.StatusInternalServerError, "failed to list rules")
	}

	result := make([]dto.RulesResponse, 0, len(rules))
	for _, r := range rules {
		result = append(result, rulesToResponse(r))
	}
	return response.Success(c, fiber.StatusOK, "rules loaded", result)
}

// GetRules returns the security rules for a specific collection (or project default).
// GET /api/v1/projects/:projectId/database/rules/default
// GET /api/v1/projects/:projectId/database/rules/collection/:collection
func (h *RulesHandler) GetRules(c *fiber.Ctx) error {
	projectID, err := uuid.Parse(c.Params("projectId"))
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid project ID")
	}

	var collection *string
	if col := c.Params("collection"); col != "" {
		collection = &col
	}

	rules, err := h.svc.Get(c.Context(), projectID, collection)
	if err != nil {
		return response.Error(c, fiber.StatusInternalServerError, "failed to get rules")
	}
	return response.Success(c, fiber.StatusOK, "rules loaded", rulesToResponse(rules))
}

// UpsertRules creates or updates security rules.
// PUT /api/v1/projects/:projectId/database/rules
func (h *RulesHandler) UpsertRules(c *fiber.Ctx) error {
	projectID, err := uuid.Parse(c.Params("projectId"))
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid project ID")
	}

	var req dto.UpsertRulesRequest
	if err := c.BodyParser(&req); err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid request body")
	}

	ruleSet := model.RuleSet{
		Read:   req.Rules.Read,
		Write:  req.Rules.Write,
		Create: req.Rules.Create,
		Update: req.Rules.Update,
		Delete: req.Rules.Delete,
		List:   req.Rules.List,
	}

	rules, err := h.svc.Upsert(c.Context(), projectID, req.Collection, ruleSet)
	if err != nil {
		return rulesError(c, err, "failed to save rules")
	}
	return response.Success(c, fiber.StatusOK, "rules saved", rulesToResponse(rules))
}

// DeleteRules removes a collection-specific rule set.
// DELETE /api/v1/projects/:projectId/database/rules/collection/:collection
func (h *RulesHandler) DeleteRules(c *fiber.Ctx) error {
	projectID, err := uuid.Parse(c.Params("projectId"))
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid project ID")
	}
	collection := c.Params("collection")
	if collection == "" {
		return response.Error(c, fiber.StatusBadRequest, "collection is required")
	}
	if err := h.svc.Delete(c.Context(), projectID, collection); err != nil {
		return rulesError(c, err, "failed to delete rules")
	}
	return response.Success(c, fiber.StatusOK, "rules deleted", nil)
}

// DeployRules deploys the current draft rules.
// POST /api/v1/projects/:projectId/database/rules/deploy
func (h *RulesHandler) DeployRules(c *fiber.Ctx) error {
	projectID, err := uuid.Parse(c.Params("projectId"))
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid project ID")
	}

	var req dto.DeployRulesRequest
	if err := c.BodyParser(&req); err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid request body")
	}

	deployedBy := ""
	if id, ok := c.Locals("admin_id").(string); ok {
		deployedBy = id
	}

	if err := h.svc.Deploy(c.Context(), projectID, req.Collection, deployedBy); err != nil {
		return rulesError(c, err, "failed to deploy rules")
	}
	return response.Success(c, fiber.StatusOK, "rules deployed", nil)
}

// ── helpers ───────────────────────────────────────────────────────────────────

func rulesToResponse(r *model.Rules) dto.RulesResponse {
	res := dto.RulesResponse{
		ID:         r.ID.String(),
		Collection: r.Collection,
		Rules: dto.RuleSetDTO{
			Read:   r.Rules.Read,
			Write:  r.Rules.Write,
			Create: r.Rules.Create,
			Update: r.Rules.Update,
			Delete: r.Rules.Delete,
			List:   r.Rules.List,
		},
		Version:    r.Version,
		IsDeployed: r.IsDeployed,
		UpdatedAt:  model.FormatTimestamp(r.UpdatedAt),
	}
	res.DeployedAt = model.FormatTimestampPtr(r.DeployedAt)
	return res
}

// rulesError maps validation errors (INVALID_RULES 400,
// ROLE_SOURCE_NOT_PROTECTED 422; ARCH-08) to coded responses.
func rulesError(c *fiber.Ctx, err error, fallback string) error {
	var de *dbErrors.DatabaseError
	if dbErrors.As(err, &de) {
		return response.CodedError(c, de.StatusCode, de.Code, de.Message)
	}
	return response.Error(c, fiber.StatusInternalServerError, fallback)
}
