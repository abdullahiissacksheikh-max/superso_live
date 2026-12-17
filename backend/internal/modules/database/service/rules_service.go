package service

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"sort"
	"sync"

	"github.com/google/uuid"
	"superso.io/core/internal/authz"
	dbErrors "superso.io/core/internal/modules/database/errors"
	"superso.io/core/internal/modules/database/model"
	"superso.io/core/internal/modules/database/repository"
	"superso.io/core/internal/modules/database/validator"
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

// TransactionalRulesService is the management/policy adapter boundary. Expected
// head revisions are mandatory for management calls; nil is reserved for legacy
// dashboard/system wrappers. Mutations share the caller's audit transaction.
type TransactionalRulesService interface {
	EnsureDefaultTx(context.Context, *sql.Tx, uuid.UUID, string, string) error
	EnsureDefaultAroundTx(context.Context, *sql.Tx, uuid.UUID, string, string, func(func() error) error) error
	RoleSourcesTx(context.Context, *sql.Tx, uuid.UUID) ([]string, error)
	RulesService
	SetMutationHook(func(context.Context, *sql.Tx, uuid.UUID) error)
	SetMutationRecorder(func(context.Context, *sql.Tx, uuid.UUID, func() error) error)
	SaveDraft(context.Context, uuid.UUID, *string, model.RuleSet, *int64, string) (*model.Rules, error)
	SaveDraftTx(context.Context, *sql.Tx, uuid.UUID, *string, model.RuleSet, *int64, string) (*model.Rules, error)
	DeployRevision(context.Context, uuid.UUID, *string, *int64, int, string) error
	DeployRevisionTx(context.Context, *sql.Tx, uuid.UUID, *string, *int64, int, string) error
	DeleteRevision(context.Context, uuid.UUID, string, *int64, string) error
	DeleteTx(context.Context, *sql.Tx, uuid.UUID, string, *int64, string) error
	RollbackTx(context.Context, *sql.Tx, uuid.UUID, *string, int, *int64, string) (*model.Rules, error)
	ValidateTx(context.Context, *sql.Tx, uuid.UUID, *string, model.RuleSet) error
	ValidatePolicyTx(context.Context, *sql.Tx, uuid.UUID, string, interface{}) error
	History(context.Context, uuid.UUID, *string, int, int) ([]model.RuleRevision, error)
}

type rulesService struct {
	mutationHook     func(context.Context, *sql.Tx, uuid.UUID) error
	mutationRecorder func(context.Context, *sql.Tx, uuid.UUID, func() error) error
	docs             repository.DocumentRepository
	repo             repository.RulesRepository
	roles            authz.RoleSource
	policies         PolicyLister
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
	if _, ok := s.repo.(repository.TransactionalRulesRepository); ok {
		return s.SaveDraft(ctx, projectID, collection, rules, nil, "")
	}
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
	if _, ok := s.repo.(repository.TransactionalRulesRepository); ok {
		return s.DeployRevision(ctx, projectID, collection, nil, 0, deployedBy)
	}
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
	if _, ok := s.repo.(repository.TransactionalRulesRepository); ok {
		return s.DeleteRevision(ctx, projectID, collection, nil, "")
	}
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
	var rules *model.Rules
	var err error
	if repo, ok := s.repo.(repository.TransactionalRulesRepository); ok {
		rules, err = repo.GetLive(ctx, projectID, &collection)
		if err == nil && rules.Version == 0 {
			rules, err = repo.GetLive(ctx, projectID, nil)
		}
	} else {
		rules, err = s.Get(ctx, projectID, &collection)
	}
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
	var pol []interface{}
	if s.policies != nil {
		pol, err = s.policies(ctx, projectID)
		if err != nil {
			return err
		}
	}
	return checkRuleGraph(candidateRuleRows(rows, collection, candidate, remove, false), pol, extra...)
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
		if live := liveRuleSet(r); live != nil {
			vals = append(vals, live.Read, live.Write, live.Create, live.Update, live.Delete, live.List)
		}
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
		if live := liveRuleSet(r); live != nil {
			vals = append(vals, live.Read, live.Write, live.Create, live.Update, live.Delete, live.List)
		}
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
func (s *rulesService) EnsureDefaultTx(ctx context.Context, tx *sql.Tx, projectID uuid.UUID, collection, provisionedBy string) error {
	return s.ensureDefaultTx(ctx, tx, projectID, collection, provisionedBy, false, nil)
}

// EnsureDefaultAroundTx shares the exact default-selection logic, invoking
// around only when initialization really writes; no-op paths stay data-plane.
func (s *rulesService) EnsureDefaultAroundTx(ctx context.Context, tx *sql.Tx, p uuid.UUID, collection, actor string, around func(func() error) error) error {
	return s.ensureDefaultTx(ctx, tx, p, collection, actor, false, around)
}
func (s *rulesService) ensureDefaultTx(ctx context.Context, tx *sql.Tx, projectID uuid.UUID, collection, provisionedBy string, record bool, around func(func() error) error) error {
	repo, e := s.txRepo()
	if e != nil {
		return e
	}
	// Recheck in the graph transaction: handler preflight can race a delete.
	if err := repository.GuardCollectionTx(ctx, tx, projectID, collection); err != nil {
		return err
	}
	current, err := repo.GetHeadTx(ctx, tx, projectID, &collection)
	if err != nil {
		return err
	}
	if current.Version > 0 {
		return nil
	}
	def, err := repo.GetTx(ctx, tx, projectID, nil)
	if err != nil {
		return err
	}
	if def.LiveRevision != nil || (def.Version > 0 && def.IsDeployed) {
		return nil
	}
	rules := model.AuthRuleSet
	rows, err := repo.ListAllTx(ctx, tx, projectID)
	if err != nil {
		return err
	}
	policies, err := policyExpressionsTx(ctx, tx, projectID, "", nil)
	if err != nil {
		return err
	}
	if graphUsesRoleSource(rows, policies, collection) {
		rules = model.RuleSet{Read: "auth", Write: false}
	}
	if record && s.mutationHook != nil {
		if err = s.mutationHook(ctx, tx, projectID); err != nil {
			return err
		}
	}
	apply := func() error {
		if _, err := s.SaveDraftTx(ctx, tx, projectID, &collection, rules, nil, provisionedBy); err != nil {
			return err
		}
		return s.DeployRevisionTx(ctx, tx, projectID, &collection, nil, 0, provisionedBy)
	}
	if around != nil {
		return around(apply)
	}
	if record && s.mutationRecorder != nil {
		return s.mutationRecorder(authz.WithMutationDetails(ctx, provisionedBy, "rules.initialize", collection), tx, projectID, apply)
	}
	return apply()
}
func (s *rulesService) EnsureDefault(ctx context.Context, projectID uuid.UUID, collection, provisionedBy string) error {
	if repo, ok := s.repo.(repository.TransactionalRulesRepository); ok {
		return repo.InProjectTx(ctx, projectID, func(tx *sql.Tx) error {
			return s.ensureDefaultTx(ctx, tx, projectID, collection, provisionedBy, true, nil)
		})
	}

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
	def, err := s.repo.Get(ctx, projectID, nil)
	if err != nil {
		// An unavailable default must not be replaced by a weaker auth-only rule.
		return err
	}
	if def.Version > 0 && def.IsDeployed {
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

// SetMutationHook integrates legacy dashboard/system mutations into the
// management coordinator revision and active-operation gate. Tx methods do not
// invoke it because management applies increment the project revision once.
func (s *rulesService) SetMutationHook(h func(context.Context, *sql.Tx, uuid.UUID) error) {
	s.mutationHook = h
}
func (s *rulesService) SetMutationRecorder(fn func(context.Context, *sql.Tx, uuid.UUID, func() error) error) {
	s.mutationRecorder = fn
}
func (s *rulesService) txRepo() (repository.TransactionalRulesRepository, error) {
	r, ok := s.repo.(repository.TransactionalRulesRepository)
	if !ok {
		return nil, errors.New("transactional rules unavailable")
	}
	return r, nil
}
func (s *rulesService) legacyTx(ctx context.Context, p uuid.UUID, fn func(*sql.Tx) error) error {
	r, e := s.txRepo()
	if e != nil {
		return e
	}
	return r.InProjectTx(ctx, p, func(tx *sql.Tx) error {
		if s.mutationHook != nil {
			if e := s.mutationHook(ctx, tx, p); e != nil {
				return e
			}
		}
		if s.mutationRecorder != nil {
			return s.mutationRecorder(ctx, tx, p, func() error { return fn(tx) })
		}
		return fn(tx)
	})
}
func (s *rulesService) SaveDraft(ctx context.Context, p uuid.UUID, c *string, rules model.RuleSet, expected *int64, actor string) (out *model.Rules, err error) {
	err = s.legacyTx(authz.WithMutationDetails(ctx, actor, "rules.draft", ""), p, func(tx *sql.Tx) error {
		var e error
		out, e = s.SaveDraftTx(ctx, tx, p, c, rules, expected, actor)
		return e
	})
	return
}
func (s *rulesService) SaveDraftTx(ctx context.Context, tx *sql.Tx, p uuid.UUID, c *string, rules model.RuleSet, expected *int64, actor string) (*model.Rules, error) {
	if err := s.ValidateTx(ctx, tx, p, c, rules); err != nil {
		return nil, err
	}
	r, e := s.txRepo()
	if e != nil {
		return nil, e
	}
	return r.UpsertTx(ctx, tx, p, c, rules, expected, actor)
}
func (s *rulesService) DeployRevision(ctx context.Context, p uuid.UUID, c *string, expected *int64, revision int, actor string) error {
	return s.legacyTx(authz.WithMutationDetails(ctx, actor, "rules.deploy", ""), p, func(tx *sql.Tx) error { return s.DeployRevisionTx(ctx, tx, p, c, expected, revision, actor) })
}
func (s *rulesService) DeployRevisionTx(ctx context.Context, tx *sql.Tx, p uuid.UUID, c *string, expected *int64, revision int, actor string) error {
	r, e := s.txRepo()
	if e != nil {
		return e
	}
	if e = repository.LockRuleProject(ctx, tx, p); e != nil {
		return e
	}
	current, e := r.GetTx(ctx, tx, p, c)
	if e != nil {
		return e
	}
	if current.Version == 0 {
		return model.ErrRuleNotFound
	}
	if e = validateRuleSet(current.Rules); e != nil {
		return e
	}
	rows, e := r.ListAllTx(ctx, tx, p)
	if e != nil {
		return e
	}
	pol, e := policyExpressionsTx(ctx, tx, p, "", nil)
	if e != nil {
		return e
	}
	if e = checkRuleGraph(candidateRuleRows(rows, c, &current.Rules, false, true), pol); e != nil {
		return e
	}
	return r.DeployTx(ctx, tx, p, c, expected, revision, actor)
}
func (s *rulesService) DeleteRevision(ctx context.Context, p uuid.UUID, c string, expected *int64, actor string) error {
	return s.legacyTx(authz.WithMutationDetails(ctx, actor, "rules.delete", ""), p, func(tx *sql.Tx) error { return s.DeleteTx(ctx, tx, p, c, expected, actor) })
}
func (s *rulesService) DeleteTx(ctx context.Context, tx *sql.Tx, p uuid.UUID, c string, expected *int64, actor string) error {
	if c == "" {
		return model.ErrDefaultRuleRequired
	}
	r, e := s.txRepo()
	if e != nil {
		return e
	}
	if e = repository.LockRuleProject(ctx, tx, p); e != nil {
		return e
	}
	rows, e := r.ListAllTx(ctx, tx, p)
	if e != nil {
		return e
	}
	pol, e := policyExpressionsTx(ctx, tx, p, "", nil)
	if e != nil {
		return e
	}
	if e = checkRuleGraph(candidateRuleRows(rows, &c, nil, true, false), pol); e != nil {
		return e
	}
	return r.DeleteTx(ctx, tx, p, c, expected, actor)
}
func (s *rulesService) RollbackTx(ctx context.Context, tx *sql.Tx, p uuid.UUID, c *string, revision int, expected *int64, actor string) (*model.Rules, error) {
	r, e := s.txRepo()
	if e != nil {
		return nil, e
	}
	if e = repository.LockRuleProject(ctx, tx, p); e != nil {
		return nil, e
	}
	v, e := r.RevisionTx(ctx, tx, p, c, revision)
	if e != nil {
		return nil, e
	}
	if e = s.ValidateTx(ctx, tx, p, c, v.Rules); e != nil {
		return nil, e
	}
	return r.RollbackTx(ctx, tx, p, c, revision, expected, actor)
}
func (s *rulesService) ValidateTx(ctx context.Context, tx *sql.Tx, p uuid.UUID, c *string, rules model.RuleSet) error {
	if c != nil {
		if err := validator.ValidateCollectionPath(*c); err != nil {
			return err
		}
	}
	if e := validateRuleSet(rules); e != nil {
		return e
	}
	r, e := s.txRepo()
	if e != nil {
		return e
	}
	if e = repository.LockRuleProject(ctx, tx, p); e != nil {
		return e
	}
	rows, e := r.ListAllTx(ctx, tx, p)
	if e != nil {
		return e
	}
	pol, e := policyExpressionsTx(ctx, tx, p, "", nil)
	if e != nil {
		return e
	}
	return checkRuleGraph(candidateRuleRows(rows, c, &rules, false, false), pol)
}
func (s *rulesService) ValidatePolicyTx(ctx context.Context, tx *sql.Tx, p uuid.UUID, name string, expr interface{}) error {
	if _, known := authz.Defaults[name]; !known {
		return authz.ErrUnknownPolicy
	}
	if e := repository.LockRuleProject(ctx, tx, p); e != nil {
		return e
	}
	r, e := s.txRepo()
	if e != nil {
		return e
	}
	rows, e := r.ListAllTx(ctx, tx, p)
	if e != nil {
		return e
	}
	pol, e := policyExpressionsTx(ctx, tx, p, name, expr)
	if e != nil {
		return e
	}
	return checkRuleGraph(rows, pol)
}
func (s *rulesService) History(ctx context.Context, p uuid.UUID, c *string, before, limit int) (out []model.RuleRevision, err error) {
	r, e := s.txRepo()
	if e != nil {
		return nil, e
	}
	err = r.InProjectTx(ctx, p, func(tx *sql.Tx) error { var e error; out, e = r.HistoryTx(ctx, tx, p, c, before, limit); return e })
	return
}
func policyExpressionsTx(ctx context.Context, tx *sql.Tx, p uuid.UUID, replace string, expr interface{}) ([]interface{}, error) {
	rows, e := tx.QueryContext(ctx, `SELECT name,expression FROM project_policies WHERE project_id=$1`, p)
	if e != nil {
		return nil, e
	}
	defer rows.Close()
	out := []interface{}{}
	for rows.Next() {
		var name string
		var raw []byte
		if e = rows.Scan(&name, &raw); e != nil {
			return nil, e
		}
		if name == replace {
			continue
		}
		var v interface{}
		if e = json.Unmarshal(raw, &v); e != nil {
			return nil, e
		}
		out = append(out, v)
	}
	if e = rows.Err(); e != nil {
		return nil, e
	}
	if replace != "" {
		out = append(out, expr)
	}
	return out, nil
}
func candidateRuleRows(rows []*model.Rules, c *string, rules *model.RuleSet, remove, deploy bool) []*model.Rules {
	out := []*model.Rules{}
	found := false
	same := func(v *string) bool { return v == nil && c == nil || v != nil && c != nil && *v == *c }
	for _, row := range rows {
		copy := *row
		if same(row.Collection) {
			found = true
			if remove {
				continue
			}
			if rules != nil {
				copy.Rules = *rules
				copy.IsDeployed = false
				if deploy {
					v := copy.Version
					copy.LiveRules = rules
					copy.LiveRevision = &v
				}
			}
		}
		out = append(out, &copy)
	}
	if !found && !remove && rules != nil {
		out = append(out, &model.Rules{Collection: c, Rules: *rules})
	}
	return out
}
func liveRuleSet(r *model.Rules) *model.RuleSet {
	if r.LiveRules != nil {
		return r.LiveRules
	}
	if r.IsDeployed {
		return &r.Rules
	}
	return nil
}
func graphUsesRoleSource(rows []*model.Rules, pol []interface{}, collection string) bool {
	vals := append([]interface{}{}, pol...)
	for _, r := range rows {
		for _, set := range []*model.RuleSet{&r.Rules, liveRuleSet(r)} {
			if set != nil {
				vals = append(vals, set.Read, set.Write, set.Create, set.Update, set.Delete, set.List)
			}
		}
	}
	for _, v := range vals {
		for _, c := range authz.MustParseOrDeny(v).RoleCollections() {
			if c == collection {
				return true
			}
		}
	}
	return false
}

// checkRuleGraph evaluates both prospective draft and live protection against
// the union of referenced role sources. Saving a safe draft cannot mask an
// unsafe live source, nor can removing a draft reference unprotect a live role.
func checkRuleGraph(rows []*model.Rules, pol []interface{}, extra ...*authz.Expr) error {
	var expressions []*authz.Expr
	expressions = append(expressions, extra...)
	for _, r := range rows {
		for _, set := range []*model.RuleSet{&r.Rules, liveRuleSet(r)} {
			if set == nil {
				continue
			}
			for _, v := range []interface{}{set.Read, set.Write, set.Create, set.Update, set.Delete, set.List} {
				if v != nil {
					expressions = append(expressions, authz.MustParseOrDeny(v))
				}
			}
		}
	}
	for _, v := range pol {
		expressions = append(expressions, authz.MustParseOrDeny(v))
	}
	for _, live := range []bool{false, true} {
		resolve := func(col, op string) *authz.Expr {
			var exact, def *model.Rules
			for _, r := range rows {
				if r.Collection == nil {
					def = r
				} else if *r.Collection == col {
					exact = r
				}
			}
			row := exact
			if row == nil {
				row = def
			}
			if row == nil {
				return &authz.Expr{Kind: authz.KindDeny}
			}
			set := &row.Rules
			if live {
				set = liveRuleSet(row)
			}
			if set == nil {
				return &authz.Expr{Kind: authz.KindDeny}
			}
			return authz.MustParseOrDeny(ruleExpr(*set, op))
		}
		violations := authz.CheckRoleSources(expressions, resolve)
		if len(violations) > 0 {
			return dbErrors.NewRoleSourceError(violations[0].Collection, violations[0].Operation)
		}
	}
	return nil
}

// RoleSourcesTx enumerates the authoritative prospective dependency graph for
// atomic collection deletion. Both live and draft references must remain safe.
func (s *rulesService) RoleSourcesTx(ctx context.Context, tx *sql.Tx, p uuid.UUID) ([]string, error) {
	if err := repository.LockRuleProject(ctx, tx, p); err != nil {
		return nil, err
	}
	repo, err := s.txRepo()
	if err != nil {
		return nil, err
	}
	rows, err := repo.ListAllTx(ctx, tx, p)
	if err != nil {
		return nil, err
	}
	policies, err := policyExpressionsTx(ctx, tx, p, "", nil)
	if err != nil {
		return nil, err
	}
	vals := append([]interface{}{}, policies...)
	for _, row := range rows {
		for _, set := range []*model.RuleSet{&row.Rules, liveRuleSet(row)} {
			if set != nil {
				vals = append(vals, set.Read, set.Write, set.Create, set.Update, set.Delete, set.List)
			}
		}
	}
	seen := map[string]bool{}
	out := []string{}
	for _, v := range vals {
		for _, c := range authz.MustParseOrDeny(v).RoleCollections() {
			if !seen[c] {
				seen[c] = true
				out = append(out, c)
			}
		}
	}
	sort.Strings(out)
	return out, nil
}
