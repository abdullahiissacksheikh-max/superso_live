package service

import (
	"context"
	"sync"

	"github.com/google/uuid"
	"superso.io/core/internal/authz"
	dbErrors "superso.io/core/internal/modules/database/errors"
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

	// ARCH-08 policy evaluation.
	// Expr returns the effective deployed expression for an operation (deny
	// when nothing is deployed).
	Expr(ctx context.Context, projectID uuid.UUID, collection, operation string) (*authz.Expr, error)
	// AllowExpr evaluates an already-loaded expression (realtime delivery
	// loads the rule once per broadcast, closure review M2).
	AllowExpr(ctx context.Context, projectID uuid.UUID, e *authz.Expr, userID string, res *authz.Resource) (bool, error)
	// Allow evaluates an operation on one document (res may be nil when the
	// operation has no single document; ownership forms then deny).
	Allow(ctx context.Context, projectID uuid.UUID, collection, operation, userID string, res *authz.Resource) (bool, error)
	// Scope evaluates the list rule as a server-side filter.
	Scope(ctx context.Context, projectID uuid.UUID, collection, userID string) (authz.Scope, error)
	// CheckRoleSources verifies that every role-source collection referenced
	// by the project's rules, its service policies and extra is
	// write-protected.
	CheckRoleSources(ctx context.Context, projectID uuid.UUID, extra ...*authz.Expr) error
	// IsRoleSource reports whether a collection is referenced by a role
	// expression in the project's rules or service policies.
	IsRoleSource(ctx context.Context, projectID uuid.UUID, collection string) (bool, error)
	// RoleSourceReview lists role documents written by the user they
	// describe (created or last updated by that user) — documents that may
	// have been planted before the collection was protected (review C F4).
	RoleSourceReview(ctx context.Context, projectID uuid.UUID) ([]RoleReviewItem, error)
}

// RoleReviewItem is one role document to review (ids only, no data).
type RoleReviewItem struct {
	Collection string `json:"collection"`
	DocID      string `json:"doc_id"`
	CreatedBy  string `json:"created_by,omitempty"`
	UpdatedBy  string `json:"updated_by,omitempty"`
}

// PolicyLister returns the project's service-policy expressions (ARCH-08),
// so role sources referenced only by service policies are protected too.
type PolicyLister func(ctx context.Context, projectID uuid.UUID) ([]interface{}, error)

type rulesService struct {
	docs     repository.DocumentRepository
	repo     repository.RulesRepository
	roles    authz.RoleSource
	policies PolicyLister
	// locks serializes rule saves, deploys, deletes and default
	// provisioning per project, so a protection check cannot race a
	// concurrent change (review C F5; single API instance).
	locks sync.Map // projectID → *sync.Mutex
}

func (s *rulesService) lock(projectID uuid.UUID) func() {
	v, _ := s.locks.LoadOrStore(projectID, &sync.Mutex{})
	m := v.(*sync.Mutex)
	m.Lock()
	return m.Unlock
}

func NewRulesService(repo repository.RulesRepository) RulesService {
	return &rulesService{repo: repo}
}

// SetRoleSource wires role lookups (ARCH-08).
func (s *rulesService) SetRoleSource(r authz.RoleSource) { s.roles = r }

// SetPolicyLister wires service policies into role-source protection.
func (s *rulesService) SetPolicyLister(p PolicyLister) { s.policies = p }

// Upsert validates every expression (grammar, list filterability) and the
// project's role-source protection with the new rules in place before
// storing (ARCH-08).
func (s *rulesService) Upsert(ctx context.Context, projectID uuid.UUID, collection *string, rules model.RuleSet) (*model.Rules, error) {
	if err := validateRuleSet(rules); err != nil {
		return nil, err
	}
	defer s.lock(projectID)()
	if err := s.checkProtection(ctx, projectID, collection, &rules, false); err != nil {
		return nil, err
	}
	return s.repo.Upsert(ctx, projectID, collection, rules)
}

func (s *rulesService) Get(ctx context.Context, projectID uuid.UUID, collection *string) (*model.Rules, error) {
	// Try collection-specific rules first; fall back to project default.
	if collection != nil {
		r, err := s.repo.Get(ctx, projectID, collection)
		if err != nil {
			// Review C F6: never fall back to a (weaker) project default on
			// a read error; callers deny on error.
			return nil, err
		}
		if r.Version > 0 {
			return r, nil
		}
	}
	return s.repo.Get(ctx, projectID, nil)
}

func (s *rulesService) ListAll(ctx context.Context, projectID uuid.UUID) ([]*model.Rules, error) {
	return s.repo.ListAll(ctx, projectID)
}

func (s *rulesService) Deploy(ctx context.Context, projectID uuid.UUID, collection *string, deployedBy string) error {
	defer s.lock(projectID)()
	if err := s.checkProtection(ctx, projectID, nil, nil, false); err != nil {
		return err
	}
	return s.repo.Deploy(ctx, projectID, collection, deployedBy)
}

// Delete removes a collection's rules; refused when the collection is a
// role source and the remaining effective rules (project default) would
// leave it writable.
func (s *rulesService) Delete(ctx context.Context, projectID uuid.UUID, collection string) error {
	c := collection
	defer s.lock(projectID)()
	if err := s.checkProtection(ctx, projectID, &c, nil, true); err != nil {
		return err
	}
	return s.repo.Delete(ctx, projectID, collection)
}

// Evaluate checks the effective rules for an operation without a document
// (ownership forms deny). Kept for callers that have no document context.
func (s *rulesService) Evaluate(ctx context.Context, projectID uuid.UUID, collection, operation string, authUID *string) (bool, error) {
	uid := ""
	if authUID != nil {
		uid = *authUID
	}
	return s.Allow(ctx, projectID, collection, operation, uid, nil)
}

// ruleExpr returns the raw expression of an operation from a rule set,
// applying the list → read and create/update/delete → write fallbacks.
func ruleExpr(r model.RuleSet, operation string) interface{} {
	switch operation {
	case "read", "get":
		return r.Read
	case "list":
		if r.List != nil {
			return r.List
		}
		return r.Read
	case "create":
		if r.Create != nil {
			return r.Create
		}
		return r.Write
	case "update", "patch":
		if r.Update != nil {
			return r.Update
		}
		return r.Write
	case "delete":
		if r.Delete != nil {
			return r.Delete
		}
		return r.Write
	}
	return r.Write
}

func (s *rulesService) Expr(ctx context.Context, projectID uuid.UUID, collection, operation string) (*authz.Expr, error) {
	rules, err := s.Get(ctx, projectID, &collection)
	if err != nil || rules.Version == 0 || !rules.IsDeployed {
		// No deployed rules → deny all by default.
		return &authz.Expr{Kind: authz.KindDeny}, nil
	}
	return authz.MustParseOrDeny(ruleExpr(rules.Rules, operation)), nil
}

func (s *rulesService) Allow(ctx context.Context, projectID uuid.UUID, collection, operation, userID string, res *authz.Resource) (bool, error) {
	e, err := s.Expr(ctx, projectID, collection, operation)
	if err != nil {
		return false, err
	}
	ok, err := authz.NewEvaluator(s.roles, projectID).Allow(ctx, e, authz.Subject{UserID: userID}, res)
	if err != nil {
		return false, err
	}
	return ok, nil
}

func (s *rulesService) AllowExpr(ctx context.Context, projectID uuid.UUID, e *authz.Expr, userID string, res *authz.Resource) (bool, error) {
	return authz.NewEvaluator(s.roles, projectID).Allow(ctx, e, authz.Subject{UserID: userID}, res)
}

func (s *rulesService) Scope(ctx context.Context, projectID uuid.UUID, collection, userID string) (authz.Scope, error) {
	e, err := s.Expr(ctx, projectID, collection, "list")
	if err != nil {
		return authz.Scope{}, err
	}
	return authz.NewEvaluator(s.roles, projectID).Scope(ctx, e, authz.Subject{UserID: userID})
}

// validateRuleSet rejects expressions outside the grammar and list rules
// that cannot become a server-side filter.
func validateRuleSet(r model.RuleSet) error {
	for _, op := range []struct {
		name string
		v    interface{}
	}{{"read", r.Read}, {"write", r.Write}, {"create", r.Create}, {"update", r.Update}, {"delete", r.Delete}, {"list", r.List}} {
		if op.v == nil && op.name != "read" && op.name != "write" {
			continue
		}
		e, err := authz.Parse(op.v)
		if err != nil {
			return dbErrors.NewInvalidRulesError(op.name, err)
		}
		if op.name == "read" || op.name == "list" {
			if err := authz.ValidateListRule(e); err != nil {
				return dbErrors.NewInvalidRulesError(op.name, err)
			}
		}
	}
	return nil
}

// checkProtection verifies role-source protection over the project's rule
// rows, with an optional candidate change: replace (collection → candidate)
// or remove (collection deleted). Rows are considered whether deployed or
// draft (conservative).
func (s *rulesService) checkProtection(ctx context.Context, projectID uuid.UUID, collection *string, candidate *model.RuleSet, remove bool, extra ...*authz.Expr) error {
	rows, err := s.repo.ListAll(ctx, projectID)
	if err != nil {
		return err
	}
	byCol := map[string]model.RuleSet{}
	var def *model.RuleSet
	for _, r := range rows {
		if r.Collection == nil {
			d := r.Rules
			def = &d
			continue
		}
		byCol[*r.Collection] = r.Rules
	}
	if collection != nil {
		if remove {
			delete(byCol, *collection)
		} else if candidate != nil {
			byCol[*collection] = *candidate
		}
	} else if candidate != nil {
		d := *candidate
		def = &d
	}
	var exprs []*authz.Expr
	exprs = append(exprs, extra...)
	for _, r := range byCol {
		for _, v := range []interface{}{r.Read, r.Write, r.Create, r.Update, r.Delete, r.List} {
			if v != nil {
				exprs = append(exprs, authz.MustParseOrDeny(v))
			}
		}
	}
	if def != nil {
		for _, v := range []interface{}{def.Read, def.Write, def.Create, def.Update, def.Delete, def.List} {
			if v != nil {
				exprs = append(exprs, authz.MustParseOrDeny(v))
			}
		}
	}
	if s.policies != nil {
		pol, err := s.policies(ctx, projectID)
		if err != nil {
			return err
		}
		for _, v := range pol {
			exprs = append(exprs, authz.MustParseOrDeny(v))
		}
	}
	violations := authz.CheckRoleSources(exprs, func(col, op string) *authz.Expr {
		if r, ok := byCol[col]; ok {
			return authz.MustParseOrDeny(ruleExpr(r, op))
		}
		if def != nil {
			return authz.MustParseOrDeny(ruleExpr(*def, op))
		}
		// No rules at all → deny (protected).
		return &authz.Expr{Kind: authz.KindDeny}
	})
	if len(violations) > 0 {
		return dbErrors.NewRoleSourceError(violations[0].Collection, violations[0].Operation)
	}
	return nil
}

func (s *rulesService) CheckRoleSources(ctx context.Context, projectID uuid.UUID, extra ...*authz.Expr) error {
	return s.checkProtection(ctx, projectID, nil, nil, false, extra...)
}

// SetDocuments wires the document repository for role-source review.
func (s *rulesService) SetDocuments(d repository.DocumentRepository) { s.docs = d }

func (s *rulesService) RoleSourceReview(ctx context.Context, projectID uuid.UUID) ([]RoleReviewItem, error) {
	cols, err := s.roleSources(ctx, projectID)
	if err != nil || s.docs == nil {
		return nil, err
	}
	out := []RoleReviewItem{}
	for _, c := range cols {
		for offset := 0; offset < 10000; offset += 500 {
			docs, _, err := s.docs.List(ctx, projectID, c, 500, offset)
			if err != nil {
				return nil, err
			}
			for _, d := range docs {
				cb, ub := "", ""
				if d.CreatedBy != nil {
					cb = *d.CreatedBy
				}
				if d.UpdatedBy != nil {
					ub = *d.UpdatedBy
				}
				if cb == d.DocID || ub == d.DocID {
					out = append(out, RoleReviewItem{Collection: c, DocID: d.DocID, CreatedBy: cb, UpdatedBy: ub})
				}
			}
			if len(docs) < 500 {
				break
			}
		}
	}
	return out, nil
}

// roleSources lists every collection referenced by a role expression in
// the project's rules or service policies.
func (s *rulesService) roleSources(ctx context.Context, projectID uuid.UUID) ([]string, error) {
	rows, err := s.repo.ListAll(ctx, projectID)
	if err != nil {
		return nil, err
	}
	var vals []interface{}
	for _, r := range rows {
		vals = append(vals, r.Rules.Read, r.Rules.Write, r.Rules.Create, r.Rules.Update, r.Rules.Delete, r.Rules.List)
	}
	if s.policies != nil {
		pol, err := s.policies(ctx, projectID)
		if err != nil {
			return nil, err
		}
		vals = append(vals, pol...)
	}
	seen := map[string]bool{}
	var out []string
	for _, v := range vals {
		if v == nil {
			continue
		}
		for _, c := range authz.MustParseOrDeny(v).RoleCollections() {
			if !seen[c] {
				seen[c] = true
				out = append(out, c)
			}
		}
	}
	return out, nil
}

func (s *rulesService) IsRoleSource(ctx context.Context, projectID uuid.UUID, collection string) (bool, error) {
	rows, err := s.repo.ListAll(ctx, projectID)
	if err != nil {
		return false, err
	}
	var vals []interface{}
	for _, r := range rows {
		vals = append(vals, r.Rules.Read, r.Rules.Write, r.Rules.Create, r.Rules.Update, r.Rules.Delete, r.Rules.List)
	}
	if s.policies != nil {
		pol, err := s.policies(ctx, projectID)
		if err != nil {
			return false, err
		}
		vals = append(vals, pol...)
	}
	for _, v := range vals {
		if v == nil {
			continue
		}
		for _, c := range authz.MustParseOrDeny(v).RoleCollections() {
			if c == collection {
				return true, nil
			}
		}
	}
	return false, nil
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
	defer s.lock(projectID)()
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
	rs := model.AuthRuleSet
	// ARCH-08: a collection referenced as a role source is never provisioned
	// as user-writable.
	if src, err := s.IsRoleSource(ctx, projectID, collection); err != nil {
		return err
	} else if src {
		rs = model.RuleSet{Read: "auth", Write: false}
	}
	if _, err := s.repo.Upsert(ctx, projectID, &collection, rs); err != nil {
		return err
	}
	return s.repo.Deploy(ctx, projectID, &collection, provisionedBy)
}
