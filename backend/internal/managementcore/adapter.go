// Package managementcore adapts the management coordinator to the existing Core
// modules. Parsing and enforcement remain in their original authoritative services.
package managementcore

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"slices"
	"sort"
	"strconv"
	"strings"

	"github.com/google/uuid"
	"superso.io/core/internal/authz"
	"superso.io/core/internal/database"
	"superso.io/core/internal/management"
	"superso.io/core/internal/modules/database/model"
	"superso.io/core/internal/modules/database/repository"
	"superso.io/core/internal/modules/database/service"
)

type Adapter struct {
	Collections *CollectionAdapter
	Indexes     *IndexAdapter
	Cursor      CollectionCursor
	Rules       service.TransactionalRulesService
	RulesRepo   repository.TransactionalRulesRepository
	Policies    *authz.Store
	BaseURL     string
}

func New(db *database.DB, rules service.RulesService, policies *authz.Store, baseURL string) (*Adapter, error) {
	r, ok := rules.(service.TransactionalRulesService)
	if !ok || db == nil || policies == nil {
		return nil, errors.New("transactional Core services required")
	}
	u, e := url.Parse(baseURL)
	if e != nil || u.User != nil || u.RawQuery != "" || u.Fragment != "" || u.Host == "" || !strings.HasSuffix(u.Path, "/v1") {
		return nil, errors.New("versioned origin required")
	}
	return &Adapter{Rules: r, RulesRepo: repository.NewRulesRepository(db).(repository.TransactionalRulesRepository), Policies: policies, BaseURL: baseURL}, nil
}
func problem(status int, code string) error {
	return &management.Fault{Status: status, Code: code, Message: code}
}
func mapped(e error) error {
	switch {
	case e == nil:
		return nil
	case errors.Is(e, sql.ErrNoRows), errors.Is(e, model.ErrRuleNotFound):
		return management.ErrNotFound
	case errors.Is(e, model.ErrRuleVersionConflict), errors.Is(e, authz.ErrVersionConflict):
		return problem(409, "VERSION_CONFLICT")
	case errors.Is(e, model.ErrDefaultRuleRequired):
		return problem(422, "DEFAULT_RULE_REQUIRED")
	case errors.Is(e, authz.ErrRoleSourceNotProtected):
		return problem(422, "ROLE_SOURCE_UNSAFE")
	case errors.Is(e, authz.ErrUnknownPolicy):
		return problem(400, "UNKNOWN_POLICY")
	case errors.Is(e, authz.ErrInvalid):
		return problem(422, "RULE_INVALID")
	}
	return e
}
func number(s string) (*int64, error) {
	if s == "" {
		return nil, problem(428, "PRECONDITION_REQUIRED")
	}
	n, e := strconv.ParseInt(s, 10, 64)
	if e != nil || n < 0 {
		return nil, problem(400, "VALIDATION_FAILED")
	}
	return &n, nil
}
func decode(raw json.RawMessage, v any) error { return management.DecodeJSON(raw, v) }
func (a *Adapter) scope(ctx context.Context, tx *sql.Tx, p uuid.UUID, scope string) (*string, error) {
	if scope == "default" {
		return nil, nil
	}
	id, e := uuid.Parse(scope)
	if e != nil {
		return nil, problem(400, "VALIDATION_FAILED")
	}
	var path string
	e = tx.QueryRowContext(ctx, "SELECT path FROM db_collections WHERE project_id=$1 AND id=$2 AND is_deleted=FALSE", p, id).Scan(&path)
	if e != nil {
		return nil, mapped(e)
	}
	return &path, nil
}
func (a *Adapter) policy(ctx context.Context, tx *sql.Tx, p uuid.UUID, name string) (map[string]any, error) {
	def, ok := authz.Defaults[name]
	if !ok {
		return nil, problem(400, "UNKNOWN_POLICY")
	}
	expr := def
	explicit := true
	var raw []byte
	e := tx.QueryRowContext(ctx, "SELECT expression FROM project_policies WHERE project_id=$1 AND name=$2", p, name).Scan(&raw)
	if errors.Is(e, sql.ErrNoRows) {
		explicit = false
	} else if e != nil {
		return nil, e
	} else if e = json.Unmarshal(raw, &expr); e != nil {
		return nil, e
	}
	rev, e := a.Policies.PolicyVersionTx(ctx, tx, p, name)
	if e != nil {
		return nil, e
	}
	return map[string]any{"name": name, "expression": expr, "explicit": explicit, "effective_default": def, "revision": strconv.FormatInt(rev, 10)}, nil
}
func (a *Adapter) modes(ctx context.Context, tx *sql.Tx, p uuid.UUID) (map[string]string, map[string]string, error) {
	view, err := readModeState(ctx, tx, p)
	return view.modes, view.revisions, err
}
func (a *Adapter) Snapshot(ctx context.Context, tx *sql.Tx, p uuid.UUID) (json.RawMessage, map[string]any, error) {
	rules, e := a.RulesRepo.ListAllTx(ctx, tx, p)
	if e != nil {
		return nil, nil, e
	}
	policies := []any{}
	names := []string{}
	for n := range authz.Defaults {
		names = append(names, n)
	}
	sort.Strings(names)
	for _, n := range names {
		v, e := a.policy(ctx, tx, p, n)
		if e != nil {
			return nil, nil, e
		}
		policies = append(policies, v)
	}
	modes, versions, e := a.modes(ctx, tx, p)
	if e != nil {
		return nil, nil, e
	}
	raw, e := a.exportConfiguration(ctx, tx, p, rules, policies, modes, versions)
	// Explicitly describe the implemented slice; a catalog entry is not a physical index.
	return raw, map[string]any{"schema": "superso.infrastructure/v1", "collections": a.Collections != nil, "would_deny": true, "rules": true, "policies": true, "enforcement": true, "declarative_configuration": map[string]any{"existing_collections": true, "new_collection_references": a.Collections != nil, "indexes": false}, "physical_indexes": false}, e
}
func (a *Adapter) Plan(ctx context.Context, tx *sql.Tx, p uuid.UUID, raw json.RawMessage) ([]management.Command, error) {
	return a.planConfiguration(ctx, tx, p, raw)
}

func (a *Adapter) Validate(ctx context.Context, tx *sql.Tx, p uuid.UUID, commands []management.Command) (map[string]any, error) {
	if e := management.LockProject(ctx, tx, p); e != nil {
		return nil, e
	}
	if _, e := tx.ExecContext(ctx, "SAVEPOINT superso_management_preview"); e != nil {
		return nil, e
	}
	cleanup := func() {
		tx.ExecContext(ctx, "ROLLBACK TO SAVEPOINT superso_management_preview")
		tx.ExecContext(ctx, "RELEASE SAVEPOINT superso_management_preview")
	}
	weak := false
	broadening := false
	changes := []any{}
	collectionChanges := []any{}
	confirmationNames := []string{}
	destructive := false
	for _, c := range commands {
		if strings.HasPrefix(c.Route, "/database/collections") {
			impact, e := a.collectionImpact(ctx, tx, p, c)
			if e != nil {
				cleanup()
				return nil, e
			}
			collectionChanges = append(collectionChanges, impact)
			if names, ok := impact["confirmation_names"].([]string); ok {
				confirmationNames = append(confirmationNames, names...)
			}
		}
		before, liveChange, e := a.liveEffect(ctx, tx, p, c)
		if e != nil {
			cleanup()
			return nil, e
		}
		if c.Route == "/security/enforcement" {
			var in enforcementSpec
			if e := decode(c.Spec, &in); e != nil {
				cleanup()
				return nil, e
			}
			old, _, e := a.modes(ctx, tx, p)
			if e != nil {
				cleanup()
				return nil, e
			}
			for name, mode := range in.Services {
				if old[name] == authz.ModeEnforced && mode == authz.ModeReportOnly {
					weak = true
				}
			}
		}
		if c.Method == "DELETE" {
			destructive = true
		}
		if _, e := a.Apply(ctx, tx, p, c); e != nil {
			cleanup()
			return nil, mapped(e)
		}
		if liveChange {
			after, _, e := a.liveEffect(ctx, tx, p, c)
			if e != nil {
				cleanup()
				return nil, e
			}
			if !sameJSON(before, after) {
				mayBroaden := !knownDeny(after)
				broadening = broadening || mayBroaden
				changes = append(changes, map[string]any{"resource": c.Route, "before": encoded(before), "after": encoded(after), "may_broaden_access": mayBroaden})
			}
		}
	}
	cleanup()
	return map[string]any{"weakening": weak || broadening, "enforcement_weakening": weak, "access_broadening": broadening, "effective_changes": changes, "collection_changes": collectionChanges, "confirmation_names": confirmationNames, "destructive": destructive, "counts": map[string]int{"commands": len(commands)}, "recovery_limits": []string{"configuration rollback does not restore document data or provider effects"}}, nil
}

type ruleDraft struct {
	Scope string        `json:"scope"`
	Rules model.RuleSet `json:"rules"`
}
type enforcementSpec struct {
	Services            map[string]string `json:"services"`
	CoverageEvidenceIDs []string          `json:"coverage_evidence_ids,omitempty"`
}

func (a *Adapter) Apply(ctx context.Context, tx *sql.Tx, p uuid.UUID, c management.Command) (management.Step, error) {
	actor, ok := management.ActorFromContext(ctx)
	if !ok || actor.ProjectID != p {
		return management.Step{}, problem(401, "MANAGEMENT_UNAUTHENTICATED")
	}
	parts := strings.Split(strings.Trim(c.Route, "/"), "/")
	if len(parts) >= 2 && parts[0] == "database" && parts[1] == "collections" {
		return a.applyCollection(ctx, tx, p, c)
	}
	step := management.Step{ResourceID: c.Route}
	if len(parts) >= 2 && parts[0] == "database" && parts[1] == "rules" {
		scope := ""
		var target *string
		var e error
		if len(parts) == 2 && c.Method == "POST" {
			var in ruleDraft
			if e = decode(c.Spec, &in); e != nil {
				return step, e
			}
			scope = in.Scope
			target, e = a.scope(ctx, tx, p, scope)
			if e != nil {
				return step, e
			}
			current, e := a.RulesRepo.GetHeadTx(ctx, tx, p, target)
			if e != nil {
				return step, e
			}
			if current.Version != 0 && !current.IsDeleted {
				return step, problem(409, "VERSION_CONFLICT")
			}
			zero := current.HeadRevision
			initial, e := a.Rules.SaveDraftTx(ctx, tx, p, target, model.DefaultRuleSet, &zero, actor.ActorID.String())
			if e != nil {
				return step, mapped(e)
			}
			head := initial.HeadRevision
			if e = a.Rules.DeployRevisionTx(ctx, tx, p, target, &head, initial.Version, actor.ActorID.String()); e != nil {
				return step, mapped(e)
			}
			head++
			saved, e := a.Rules.SaveDraftTx(ctx, tx, p, target, in.Rules, &head, actor.ActorID.String())
			if e != nil {
				return step, mapped(e)
			}
			step.Revision = strconv.FormatInt(saved.HeadRevision, 10)
			return step, nil
		}
		if len(parts) < 3 {
			return step, problem(422, "CAPABILITY_UNSUPPORTED")
		}
		scope = parts[2]
		target, e = a.scope(ctx, tx, p, scope)
		if e != nil {
			return step, e
		}
		expected, e := number(c.ExpectedRevision)
		if e != nil {
			return step, e
		}
		switch {
		case c.Method == "PUT" && len(parts) == 4 && parts[3] == "draft":
			var in struct {
				Rules model.RuleSet `json:"rules"`
			}
			if e = decode(c.Spec, &in); e != nil {
				return step, e
			}
			current, e := a.RulesRepo.GetHeadTx(ctx, tx, p, target)
			if e != nil {
				return step, e
			}
			if current.Version == 0 || current.IsDeleted {
				return step, management.ErrNotFound
			}
			saved, e := a.Rules.SaveDraftTx(ctx, tx, p, target, in.Rules, expected, actor.ActorID.String())
			if e != nil {
				return step, mapped(e)
			}
			step.Revision = strconv.FormatInt(saved.HeadRevision, 10)
		case c.Method == "POST" && len(parts) == 4 && parts[3] == "deploy":
			var in struct {
				DraftRevision string `json:"draft_revision"`
			}
			if e = decode(c.Spec, &in); e != nil {
				return step, e
			}
			v, e := strconv.Atoi(in.DraftRevision)
			if e != nil || v < 1 {
				return step, problem(400, "VALIDATION_FAILED")
			}
			if e = a.Rules.DeployRevisionTx(ctx, tx, p, target, expected, v, actor.ActorID.String()); e != nil {
				return step, mapped(e)
			}
			step.Revision = strconv.FormatInt(*expected+1, 10)
		case c.Method == "POST" && len(parts) == 4 && parts[3] == "rollback":
			var in struct {
				TargetRevision string `json:"target_revision"`
			}
			if e = decode(c.Spec, &in); e != nil {
				return step, e
			}
			v, e := strconv.Atoi(in.TargetRevision)
			if e != nil || v < 1 {
				return step, problem(400, "VALIDATION_FAILED")
			}
			saved, e := a.Rules.RollbackTx(ctx, tx, p, target, v, expected, actor.ActorID.String())
			if e != nil {
				return step, mapped(e)
			}
			head := saved.HeadRevision
			if e = a.Rules.DeployRevisionTx(ctx, tx, p, target, &head, saved.Version, actor.ActorID.String()); e != nil {
				return step, mapped(e)
			}
			step.Revision = strconv.FormatInt(head+1, 10)
		case c.Method == "DELETE" && len(parts) == 3:
			if target == nil {
				return step, problem(422, "DEFAULT_RULE_REQUIRED")
			}
			if e = a.Rules.DeleteTx(ctx, tx, p, *target, expected, actor.ActorID.String()); e != nil {
				return step, mapped(e)
			}
			step.Revision = strconv.FormatInt(*expected+1, 10)
		default:
			return step, problem(422, "CAPABILITY_UNSUPPORTED")
		}
		return step, nil
	}
	if len(parts) == 2 && parts[0] == "policies" {
		expected, e := number(c.ExpectedRevision)
		if e != nil {
			return step, e
		}
		if c.Method == "PUT" {
			var in struct {
				Expression any `json:"expression"`
			}
			if e = decode(c.Spec, &in); e != nil {
				return step, e
			}
			e = a.Policies.SetPolicyTx(ctx, tx, p, parts[1], in.Expression, actor.ActorID.String(), expected)
			if e != nil {
				return step, mapped(e)
			}
		} else if c.Method == "DELETE" {
			if e = a.Policies.DeletePolicyTx(ctx, tx, p, parts[1], expected); e != nil {
				return step, mapped(e)
			}
		} else {
			return step, problem(422, "CAPABILITY_UNSUPPORTED")
		}
		step.Revision = strconv.FormatInt(*expected+1, 10)
		return step, nil
	}
	if c.Route == "/security/enforcement" && c.Method == "PUT" {
		var in enforcementSpec
		if e := decode(c.Spec, &in); e != nil {
			return step, e
		}
		if len(in.Services) == 0 {
			return step, problem(400, "VALIDATION_FAILED")
		}
		// Multi-service CAS is bound to the exact vector returned by enforcement.get.
		_, versions, e := a.modes(ctx, tx, p)
		if e != nil {
			return step, e
		}
		vector := modeETag(versions)
		if c.ExpectedRevision != vector {
			return step, problem(409, "VERSION_CONFLICT")
		}
		names := []string{}
		for n := range in.Services {
			names = append(names, n)
		}
		sort.Strings(names)
		for _, n := range names {
			mode := in.Services[n]
			v, e := a.Policies.ModeVersionTx(ctx, tx, p, n)
			if e != nil {
				return step, mapped(e)
			}
			old := authz.ModeEnforced
			e = tx.QueryRowContext(ctx, "SELECT mode FROM project_security_settings WHERE project_id=$1 AND service=$2", p, n).Scan(&old)
			if e != nil && !errors.Is(e, sql.ErrNoRows) {
				return step, e
			}
			if old == authz.ModeEnforced && mode == authz.ModeReportOnly && !actor.Has("security.weaken") {
				return step, problem(403, "INSUFFICIENT_SCOPE")
			}
			if mode == authz.ModeEnforced && old != mode && !slices.ContainsFunc(in.CoverageEvidenceIDs, func(id string) bool {
				return strings.TrimSpace(id) != ""
			}) {
				return step, problem(400, "COVERAGE_EVIDENCE_REQUIRED")
			}
			if e = a.Policies.SetModeTx(ctx, tx, p, n, mode, &v); e != nil {
				return step, mapped(e)
			}
		}
		_, after, e := a.modes(ctx, tx, p)
		if e != nil {
			return step, e
		}
		step.Revision = modeETag(after)
		return step, nil
	}
	return step, problem(422, "CAPABILITY_UNSUPPORTED")
}
func modeETag(v map[string]string) string {
	return fmt.Sprintf("ai:%s,notifications:%s,storage:%s", v[authz.ServiceAI], v[authz.ServiceNotifications], v[authz.ServiceStorage])
}

var _ management.Adapter = (*Adapter)(nil)
var _ management.ResourceReader = (*Adapter)(nil)
