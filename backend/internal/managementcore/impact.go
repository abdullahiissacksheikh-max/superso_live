package managementcore

import (
	"context"
	"database/sql"
	"encoding/json"
	"strings"

	"github.com/google/uuid"
	"superso.io/core/internal/management"
	"superso.io/core/internal/modules/database/model"
)

func (a *Adapter) liveEffect(ctx context.Context, tx *sql.Tx, p uuid.UUID, c management.Command) (any, bool, error) {
	parts := strings.Split(strings.Trim(c.Route, "/"), "/")
	if len(parts) == 2 && parts[0] == "policies" {
		v, e := a.policy(ctx, tx, p, parts[1])
		if e != nil {
			return nil, true, e
		}
		return v["expression"], true, nil
	}
	if len(parts) >= 2 && parts[0] == "database" && parts[1] == "rules" {
		if len(parts) == 4 && parts[3] == "draft" {
			return nil, false, nil
		}
		scope := ""
		if len(parts) == 2 {
			var in ruleDraft
			if e := decode(c.Spec, &in); e != nil {
				return nil, true, e
			}
			scope = in.Scope
		} else {
			scope = parts[2]
		}
		path, e := a.scope(ctx, tx, p, scope)
		if e != nil {
			return nil, true, e
		}
		r, e := a.RulesRepo.GetTx(ctx, tx, p, path)
		if e != nil {
			return nil, true, e
		}
		if r.Version == 0 && path != nil {
			r, e = a.RulesRepo.GetTx(ctx, tx, p, nil)
			if e != nil {
				return nil, true, e
			}
		}
		if r.LiveRules == nil {
			return model.DefaultRuleSet, true, nil
		}
		return *r.LiveRules, true, nil
	}
	return nil, false, nil
}

// Only an explicit all-deny result proves tightening without solving arbitrary
// application role-expression implication. Other changed live expressions are
// conservatively labelled possible broadening and disclosed verbatim to owner.
func knownDeny(v any) bool {
	if b, ok := v.(bool); ok {
		return !b
	}
	rules, ok := v.(model.RuleSet)
	if !ok {
		return false
	}
	read, rok := rules.Read.(bool)
	write, wok := rules.Write.(bool)
	if !rok || !wok || read || write {
		return false
	}
	for _, op := range []any{rules.List, rules.Create, rules.Update, rules.Delete} {
		if op == nil {
			continue
		}
		b, ok := op.(bool)
		if !ok || b {
			return false
		}
	}
	return true
}
func encoded(v any) json.RawMessage { raw, _ := json.Marshal(v); return raw }
