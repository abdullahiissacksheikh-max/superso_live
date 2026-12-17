package managementcore

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"net/url"
	"strconv"
	"strings"

	"github.com/google/uuid"
	"superso.io/core/internal/authz"
	"superso.io/core/internal/management"
	"superso.io/core/internal/modules/database/model"
)

func ruleView(scope string, r *model.Rules, explicit bool, source string) map[string]any {
	var live any
	if r.LiveRevision != nil {
		live = strconv.Itoa(*r.LiveRevision)
	}
	hash, _ := contentDigest(r.Rules)
	return map[string]any{"digest": hash, "scope": scope, "head_revision": strconv.FormatInt(r.HeadRevision, 10), "draft_revision": strconv.Itoa(r.Version), "live_revision": live, "rules": r.Rules, "live_rules": r.LiveRules, "explicit": explicit, "effective_source": source}
}
func (a *Adapter) Read(ctx context.Context, tx *sql.Tx, p uuid.UUID, route string, query url.Values) (any, string, error) {
	if route == "/security/would-deny" || route == "/security/would-deny/summary" {
		return a.readEvidence(ctx, tx, p, route, query)
	}
	if route == "/database/collections" || strings.HasPrefix(route, "/database/collections/") {
		return a.readCollection(ctx, tx, p, route, query)
	}
	if route == "/database/indexes" || strings.HasPrefix(route, "/database/indexes/") {
		return a.readIndex(ctx, tx, p, route, query)
	}
	if route == "/policies" {
		return a.readPolicyInventory(ctx, tx, p, query)
	}
	if route == "/database/rules" {
		return a.readRuleInventory(ctx, tx, p, query)
	}
	if scope, history := ruleHistoryRoute(route); history {
		return a.readRuleHistory(ctx, tx, p, scope, query)
	}
	for name, values := range query {
		if name != "revision" || len(values) != 1 {
			return nil, "", problem(400, "VALIDATION_FAILED")
		}
	}
	// Historical selection is explicit history API, never silently ignored.
	parts := strings.Split(strings.Trim(route, "/"), "/")
	if len(parts) == 3 && parts[0] == "database" && parts[1] == "rules" {
		c, e := a.scope(ctx, tx, p, parts[2])
		if e != nil {
			return nil, "", e
		}
		if requested := query.Get("revision"); requested != "" {
			version, err := number(requested)
			if err != nil || *version < 1 || *version > 2147483647 {
				return nil, "", problem(400, "VALIDATION_FAILED")
			}
			r, err := a.RulesRepo.RevisionTx(ctx, tx, p, c, int(*version))
			if err != nil {
				return nil, "", mapped(err)
			}
			head, err := a.RulesRepo.GetHeadTx(ctx, tx, p, c)
			if err != nil {
				return nil, "", err
			}
			view := historicalRuleView(parts[2], head, r)
			hash, err := contentDigest(view)
			return view, hash, err
		}
		r, e := a.RulesRepo.GetTx(ctx, tx, p, c)
		if e != nil {
			return nil, "", e
		}
		explicit := r.Version > 0
		source := parts[2]
		if !explicit && c != nil {
			r, e = a.RulesRepo.GetTx(ctx, tx, p, nil)
			if e != nil {
				return nil, "", e
			}
			source = "default"
		}
		if r.LiveRevision == nil {
			source = "deny"
		}
		return ruleView(parts[2], r, explicit, source), strconv.FormatInt(r.HeadRevision, 10), nil
	}
	if len(parts) == 2 && parts[0] == "policies" {
		if query.Get("revision") != "" {
			return nil, "", problem(400, "VALIDATION_FAILED")
		}
		v, e := a.policy(ctx, tx, p, parts[1])
		if e != nil {
			return nil, "", e
		}
		return v, v["revision"].(string), nil
	}
	if route == "/security/enforcement" {
		if query.Get("revision") != "" {
			return nil, "", problem(400, "VALIDATION_FAILED")
		}
		state, e := readModeState(ctx, tx, p)
		if e != nil {
			return nil, "", e
		}
		version := modeETag(state.revisions)
		return map[string]any{"services": state.modes, "revision": version, "service_revisions": state.revisions, "service_updated_at": state.updatedAt, "limitations": []string{"would-deny counts are best effort, not flow coverage"}}, version, nil
	}
	return nil, "", problem(422, "CAPABILITY_UNSUPPORTED")
}
func (a *Adapter) ValidateResource(ctx context.Context, tx *sql.Tx, p uuid.UUID, route string, raw json.RawMessage) (management.Validation, error) {
	if route == "/database/indexes/validate" {
		if a.Indexes == nil {
			return management.Validation{}, problem(503, "MANAGEMENT_UNAVAILABLE")
		}
		return a.Indexes.ValidateTx(ctx, tx, p, raw)
	}
	if route == "/database/collections/validate" {
		return a.validateCollection(ctx, tx, p, raw)
	}
	v := management.Validation{Errors: []management.Diagnostic{}, Warnings: []management.Diagnostic{}, Dependencies: []string{}}
	var rev int64
	if e := tx.QueryRowContext(ctx, "SELECT COALESCE((SELECT revision FROM management_project_heads WHERE project_id=$1),0)", p).Scan(&rev); e != nil {
		return v, e
	}
	v.ProjectRevision = strconv.FormatInt(rev, 10)
	var e error
	var proposed json.RawMessage
	switch route {
	case "/database/rules/validate":
		var in struct {
			Scope         string          `json:"scope"`
			Rules         model.RuleSet   `json:"rules"`
			Configuration json.RawMessage `json:"configuration,omitempty"`
		}
		if e = decode(raw, &in); e == nil {
			if len(in.Configuration) == 0 {
				var c *string
				c, e = a.scope(ctx, tx, p, in.Scope)
				if e == nil {
					e = a.Rules.ValidateTx(ctx, tx, p, c, in.Rules)
				}
			} else {
				var config configuration
				e = decode(in.Configuration, &config)
				if e == nil {
					replaced := false
					for i := range config.Rules {
						if config.Rules[i].Scope == in.Scope {
							config.Rules[i].Rules = in.Rules
							replaced = true
						}
					}
					if !replaced {
						config.Rules = append(config.Rules, ruleDeclaration{Scope: in.Scope, Rules: in.Rules})
					}
					proposed, _ = json.Marshal(config)
				}
			}
		}
	case "/policies/validate":
		var in struct {
			Name          string          `json:"name"`
			Expression    any             `json:"expression"`
			Configuration json.RawMessage `json:"configuration,omitempty"`
		}
		if e = decode(raw, &in); e == nil {
			if _, exists := authz.Defaults[in.Name]; !exists {
				e = authz.ErrUnknownPolicy
			} else {
				var expr *authz.Expr
				expr, e = authz.Parse(in.Expression)
				if e == nil && containsOwnership(expr) {
					e = authz.ErrInvalid
				}
			}
			if e == nil && len(in.Configuration) == 0 {
				e = a.Rules.ValidatePolicyTx(ctx, tx, p, in.Name, in.Expression)
			} else if e == nil {
				var config configuration
				e = decode(in.Configuration, &config)
				if e == nil {
					replaced := false
					for i := range config.Policies {
						if config.Policies[i].Name == in.Name {
							config.Policies[i].Expression = in.Expression
							replaced = true
						}
					}
					if !replaced {
						config.Policies = append(config.Policies, policyDeclaration{Name: in.Name, Expression: in.Expression})
					}
					proposed, _ = json.Marshal(config)
				}
			}
		}
	default:
		e = problem(422, "CAPABILITY_UNSUPPORTED")
	}
	if e == nil && len(proposed) > 0 {
		var commands []management.Command
		commands, e = a.planConfiguration(ctx, tx, p, proposed)
		if e == nil {
			_, e = a.Validate(ctx, tx, p, commands)
		}
	}
	if e != nil {
		code := "VALIDATION_FAILED"
		if f, ok := mapped(e).(*management.Fault); ok {
			code = f.Code
		}
		v.Errors = append(v.Errors, management.Diagnostic{Path: "/", Code: code})
		return v, nil
	}
	var normalized any
	if e = management.DecodeJSON(raw, &normalized); e != nil {
		return v, e
	}
	v.Normalized = normalized
	v.Digest, e = contentDigest(normalized)
	if e != nil {
		return v, e
	}
	v.Valid = true
	return v, nil
}
func contentDigest(value any) (string, error) {
	raw, e := json.Marshal(value)
	if e != nil {
		return "", e
	}
	raw, e = management.CanonicalJSON(raw)
	if e != nil {
		return "", e
	}
	sum := sha256.Sum256(raw)
	return hex.EncodeToString(sum[:]), nil
}

func containsOwnership(e *authz.Expr) bool {
	if e.Kind == authz.KindOwner || e.Kind == authz.KindOwnerField {
		return true
	}
	for _, c := range e.Children {
		if containsOwnership(c) {
			return true
		}
	}
	return false
}
