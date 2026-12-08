package service

import (
	"context"

	"github.com/google/uuid"
	"superso.io/core/internal/modules/database/model"
	"superso.io/core/internal/modules/database/repository"
)

// RulesService manages security rules for collections.
type RulesService interface {
	Upsert(ctx context.Context, projectID uuid.UUID, collection *string, rules model.RuleSet) (*model.Rules, error)
	Get(ctx context.Context, projectID uuid.UUID, collection *string) (*model.Rules, error)
	ListAll(ctx context.Context, projectID uuid.UUID) ([]*model.Rules, error)
	Deploy(ctx context.Context, projectID uuid.UUID, collection *string, deployedBy string) error
	// Delete removes a collection-specific rule set. Default rules cannot be deleted.
	Delete(ctx context.Context, projectID uuid.UUID, collection string) error
	// Evaluate determines whether an operation is allowed given the current rules.
	Evaluate(ctx context.Context, projectID uuid.UUID, collection, operation string, authUID *string) (bool, error)
	// EnsureDefault provisions and immediately deploys a default rule set for a
	// collection, but ONLY if that collection has no rule row of its own yet.
	// This is the collection-initialization hook: called once from
	// CollectionService.Create so a brand-new collection is never left in the
	// silent "no rules configured" deny-all state that Evaluate treats as
	// Version == 0. If the collection already has its own rule row — deployed
	// or still in draft, permissive or a deliberate deny-all — this is a no-op;
	// an admin's existing configuration is never overwritten or re-deployed.
	// The project-level default rule set (collection == nil) is never touched.
	EnsureDefault(ctx context.Context, projectID uuid.UUID, collection, provisionedBy string) error
}

type rulesService struct {
	repo repository.RulesRepository
}

func NewRulesService(repo repository.RulesRepository) RulesService {
	return &rulesService{repo: repo}
}

func (s *rulesService) Upsert(ctx context.Context, projectID uuid.UUID, collection *string, rules model.RuleSet) (*model.Rules, error) {
	return s.repo.Upsert(ctx, projectID, collection, rules)
}

func (s *rulesService) Get(ctx context.Context, projectID uuid.UUID, collection *string) (*model.Rules, error) {
	// Try collection-specific rules first; fall back to project default.
	if collection != nil {
		r, err := s.repo.Get(ctx, projectID, collection)
		if err == nil && r.Version > 0 {
			return r, nil
		}
	}
	return s.repo.Get(ctx, projectID, nil)
}

func (s *rulesService) ListAll(ctx context.Context, projectID uuid.UUID) ([]*model.Rules, error) {
	return s.repo.ListAll(ctx, projectID)
}

func (s *rulesService) Deploy(ctx context.Context, projectID uuid.UUID, collection *string, deployedBy string) error {
	return s.repo.Deploy(ctx, projectID, collection, deployedBy)
}

func (s *rulesService) Delete(ctx context.Context, projectID uuid.UUID, collection string) error {
	return s.repo.Delete(ctx, projectID, collection)
}

// Evaluate checks the effective rules for an operation.
// For dashboard operations (no authUID needed), always allow.
// For SDK operations, check deployed rules.
func (s *rulesService) Evaluate(ctx context.Context, projectID uuid.UUID, collection, operation string, authUID *string) (bool, error) {
	rules, err := s.Get(ctx, projectID, &collection)
	if err != nil || rules.Version == 0 {
		// No rules configured → deny all by default.
		return false, nil
	}
	if !rules.IsDeployed {
		return false, nil
	}

	var expr interface{}
	switch operation {
	case "read", "get":
		expr = rules.Rules.Read
	case "list":
		if rules.Rules.List != nil {
			expr = rules.Rules.List
		} else {
			expr = rules.Rules.Read
		}
	case "create":
		if rules.Rules.Create != nil {
			expr = rules.Rules.Create
		} else {
			expr = rules.Rules.Write
		}
	case "update", "patch":
		if rules.Rules.Update != nil {
			expr = rules.Rules.Update
		} else {
			expr = rules.Rules.Write
		}
	case "delete":
		if rules.Rules.Delete != nil {
			expr = rules.Rules.Delete
		} else {
			expr = rules.Rules.Write
		}
	default:
		expr = rules.Rules.Write
	}

	return evaluateExpr(expr, authUID), nil
}

// EnsureDefault is the collection-initialization hook. It provisions a
// default, authenticated-only rule set (model.AuthRuleSet: read/write — and
// by extension create/update/delete/list, which Evaluate falls back to Write
// for when unset — all requiring a valid auth.uid, never public/anonymous)
// and deploys it immediately, but ONLY when the collection has no rule row
// of its own at all yet.
//
// Uses s.repo.Get directly (not s.Get) specifically to bypass the
// project-default fallback: s.Get would return the project-level default
// rules for a collection with no row of its own, masking the very condition
// this function needs to detect. A collection-specific row's Version is 0
// only when repo.scan hit sql.ErrNoRows and fabricated the deny-all
// sentinel — i.e. truly nothing has ever been configured for this exact
// collection name.
//
// Idempotent and safe to call on every collection create/rename: once a
// collection has its own row — however it got there, whatever it contains,
// deployed or still in draft — this is permanently a no-op for it. An
// admin's deliberate configuration (including an intentional deny-all) is
// never overwritten, and the project-level default (collection == nil) is
// never touched by this function.
func (s *rulesService) EnsureDefault(ctx context.Context, projectID uuid.UUID, collection, provisionedBy string) error {
	existing, err := s.repo.Get(ctx, projectID, &collection)
	if err != nil {
		return err
	}
	if existing.Version > 0 {
		// This collection already has its own rule row — respect it as-is.
		return nil
	}
	// ARCH-03: a deployed project-level default governs collections without
	// their own row. Provisioning an auth-only row here would silently
	// override a stricter default (e.g. deny-all), so leave it in force.
	if def, err := s.repo.Get(ctx, projectID, nil); err == nil && def.Version > 0 && def.IsDeployed {
		return nil
	}
	if _, err := s.repo.Upsert(ctx, projectID, &collection, model.AuthRuleSet); err != nil {
		return err
	}
	return s.repo.Deploy(ctx, projectID, &collection, provisionedBy)
}

// evaluateExpr evaluates a rule expression against the current request context.
// Supports: bool, "auth" (requires authenticated user), "public" (allow all).
func evaluateExpr(expr interface{}, authUID *string) bool {
	switch v := expr.(type) {
	case bool:
		return v
	case string:
		switch v {
		case "auth", "authenticated":
			return authUID != nil && *authUID != ""
		case "public", "true":
			return true
		case "false", "deny":
			return false
		}
		return false
	default:
		return false
	}
}
