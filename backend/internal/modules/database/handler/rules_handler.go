package handler

import (
	"errors"
	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"strconv"
	"strings"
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

	rules, err := h.svc.ListAll(c.UserContext(), projectID)
	if err != nil {
		return response.Error(c, fiber.StatusInternalServerError, "failed to list rules")
	}

	result := make([]ruleResponse, 0, len(rules))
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
	if col := strings.Clone(c.Params("collection")); col != "" {
		collection = &col
	}

	rules, err := h.svc.Get(c.UserContext(), projectID, collection)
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

	expected, err := ruleExpectedRevision(c)
	if err != nil {
		return response.CodedError(c, 400, "VERSION_CONFLICT", "invalid rule precondition")
	}
	var rules *model.Rules
	if transactional, ok := h.svc.(dbSvc.TransactionalRulesService); ok {
		actor, _ := c.Locals("admin_id").(uuid.UUID)
		if actor == uuid.Nil {
			return response.Error(c, 401, "authentication required")
		}
		rules, err = transactional.SaveDraft(c.UserContext(), projectID, req.Collection, ruleSet, expected, actor.String())
	} else {
		rules, err = h.svc.Upsert(c.UserContext(), projectID, req.Collection, ruleSet)
	}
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
	collection := strings.Clone(c.Params("collection"))
	if collection == "" {
		return response.Error(c, fiber.StatusBadRequest, "collection is required")
	}
	expected, err := ruleExpectedRevision(c)
	if err != nil {
		return response.CodedError(c, 400, "VERSION_CONFLICT", "invalid rule precondition")
	}
	if transactional, ok := h.svc.(dbSvc.TransactionalRulesService); ok {
		actor, _ := c.Locals("admin_id").(uuid.UUID)
		if actor == uuid.Nil {
			return response.Error(c, 401, "authentication required")
		}
		err = transactional.DeleteRevision(c.UserContext(), projectID, collection, expected, actor.String())
	} else {
		err = h.svc.Delete(c.UserContext(), projectID, collection)
	}
	if err != nil {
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

	developerID, ok := c.Locals("admin_id").(uuid.UUID)
	if !ok || developerID == uuid.Nil {
		return response.Error(c, fiber.StatusUnauthorized, "authentication required")
	}
	deployedBy := developerID.String()

	expected, err := ruleExpectedRevision(c)
	if err != nil {
		return response.CodedError(c, 400, "VERSION_CONFLICT", "invalid rule precondition")
	}
	if transactional, ok := h.svc.(dbSvc.TransactionalRulesService); ok {
		err = transactional.DeployRevision(c.UserContext(), projectID, req.Collection, expected, 0, deployedBy)
	} else {
		err = h.svc.Deploy(c.UserContext(), projectID, req.Collection, deployedBy)
	}
	if err != nil {
		return rulesError(c, err, "failed to deploy rules")
	}
	return response.Success(c, fiber.StatusOK, "rules deployed", nil)
}

// ── helpers ───────────────────────────────────────────────────────────────────

type ruleResponse struct {
	dto.RulesResponse
	HeadRevision  string         `json:"head_revision"`
	DraftRevision string         `json:"draft_revision"`
	LiveRevision  *string        `json:"live_revision"`
	LiveRules     *model.RuleSet `json:"live_rules,omitempty"`
}

func rulesToResponse(r *model.Rules) ruleResponse {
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
	var live *string
	if r.LiveRevision != nil {
		v := strconv.Itoa(*r.LiveRevision)
		live = &v
	}
	return ruleResponse{res, strconv.FormatInt(r.HeadRevision, 10), strconv.Itoa(r.Version), live, r.LiveRules}
}
func ruleExpectedRevision(c *fiber.Ctx) (*int64, error) {
	v := c.Get("If-Match")
	if v == "" {
		return nil, nil
	}
	n, err := strconv.ParseInt(strings.Trim(v, "\""), 10, 64)
	if err != nil || n < 0 {
		return nil, model.ErrRuleVersionConflict
	}
	return &n, nil
}

// rulesError maps validation errors (INVALID_RULES 400,
// ROLE_SOURCE_NOT_PROTECTED 422; ARCH-08) to coded responses.
func rulesError(c *fiber.Ctx, err error, fallback string) error {
	if errors.Is(err, model.ErrRuleNotFound) {
		return response.CodedError(c, 404, "RULE_NOT_FOUND", "rule not found")
	}
	if errors.Is(err, model.ErrRuleVersionConflict) {
		return response.CodedError(c, 409, "VERSION_CONFLICT", "rule version conflict")
	}
	if errors.Is(err, model.ErrDefaultRuleRequired) {
		return response.CodedError(c, 422, "DEFAULT_RULE_REQUIRED", "default rule cannot be deleted")
	}
	var de *dbErrors.DatabaseError
	if dbErrors.As(err, &de) {
		return response.CodedError(c, de.StatusCode, de.Code, de.Message)
	}
	var coded interface {
		HTTPStatus() int
		ErrorCode() string
	}
	if errors.As(err, &coded) {
		return response.CodedError(c, coded.HTTPStatus(), coded.ErrorCode(), "configuration mutation rejected")
	}
	return response.Error(c, fiber.StatusInternalServerError, fallback)
}
