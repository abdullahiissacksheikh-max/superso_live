package managementcore

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"strconv"
	"strings"

	"github.com/google/uuid"
	"superso.io/core/internal/management"
	"superso.io/core/internal/modules/database/model"
)

type ruleDeclaration struct {
	Scope  string        `json:"scope"`
	Rules  model.RuleSet `json:"rules"`
	Deploy bool          `json:"deploy,omitempty"`
}
type policyDeclaration struct {
	Name       string `json:"name"`
	Expression any    `json:"expression"`
}
type configuration struct {
	Schema    string    `json:"schema"`
	ProjectID uuid.UUID `json:"project_id"`
	BaseURL   string    `json:"base_url"`
	Baseline  *struct {
		ProjectRevision string `json:"project_revision"`
		Digest          string `json:"digest"`
	} `json:"baseline,omitempty"`
	Collections []json.RawMessage   `json:"collections,omitempty"`
	Rules       []ruleDeclaration   `json:"rules,omitempty"`
	Indexes     []json.RawMessage   `json:"indexes,omitempty"`
	Policies    []policyDeclaration `json:"policies,omitempty"`
	Enforcement *enforcementSpec    `json:"enforcement,omitempty"`
	Observed    json.RawMessage     `json:"observed,omitempty"`
	Deletions   []struct {
		ResourceType     string `json:"resource_type"`
		ID               string `json:"id"`
		ExpectedRevision string `json:"expected_revision"`
		Reason           string `json:"reason"`
		ConfirmationName string `json:"confirmation_name"`
	} `json:"deletions,omitempty"`
}

func sameJSON(a, b any) bool {
	x, e := json.Marshal(a)
	if e != nil {
		return false
	}
	y, e := json.Marshal(b)
	return e == nil && string(x) == string(y)
}
func (a *Adapter) exportConfiguration(ctx context.Context, tx *sql.Tx, p uuid.UUID, rules []*model.Rules, policies []any, modes, versions map[string]string) (json.RawMessage, error) {
	ids := map[string]string{}
	collectionSpecs := []collectionSpec{}
	observedCollections := []map[string]any{}
	rows, e := tx.QueryContext(ctx, "SELECT path,id::text,name,is_deleted,managed_tombstone,managed_revision FROM db_collections WHERE project_id=$1 ORDER BY path", p)
	if e != nil {
		return nil, e
	}
	for rows.Next() {
		var path, id, name string
		var deleted, tombstone bool
		var revision int64
		if e = rows.Scan(&path, &id, &name, &deleted, &tombstone, &revision); e != nil {
			rows.Close()
			return nil, e
		}
		ids[path] = id
		observedCollections = append(observedCollections, map[string]any{"id": id, "path": path, "name": name, "deleted": deleted, "tombstone": tombstone, "revision": strconv.FormatInt(revision, 10)})
		if !deleted && !tombstone {
			collectionSpecs = append(collectionSpecs, collectionSpec{Path: path, Name: name})
		}
	}
	if e = rows.Err(); e != nil {
		rows.Close()
		return nil, e
	}
	rows.Close()
	config := configuration{Schema: "superso.infrastructure/v1", ProjectID: p, BaseURL: a.BaseURL, Rules: []ruleDeclaration{}, Policies: []policyDeclaration{}, Enforcement: &enforcementSpec{Services: modes}}
	for _, spec := range collectionSpecs {
		parts := strings.Split(spec.Path, "/")
		if len(parts) > 1 {
			if raw := ids[strings.Join(parts[:len(parts)-2], "/")]; raw != "" {
				id, err := uuid.Parse(raw)
				if err != nil {
					return nil, err
				}
				spec.ParentID = &id
			}
		}
		raw, err := json.Marshal(spec)
		if err != nil {
			return nil, err
		}
		config.Collections = append(config.Collections, raw)
	}
	for _, r := range rules {
		if r.IsDeleted {
			continue
		}
		scope := "default"
		if r.Collection != nil {
			scope = ids[*r.Collection]
			if scope == "" {
				scope = "ref:" + *r.Collection
			}
		}
		config.Rules = append(config.Rules, ruleDeclaration{Scope: scope, Rules: r.Rules, Deploy: r.IsDeployed})
	}
	for _, item := range policies {
		v := item.(map[string]any)
		config.Policies = append(config.Policies, policyDeclaration{Name: v["name"].(string), Expression: v["expression"]})
	}
	indexes, observedIndexes, err := a.exportIndexes(ctx, tx, p, ids)
	if err != nil {
		return nil, err
	}
	config.Indexes = indexes
	config.Observed, _ = json.Marshal(map[string]any{"collections": observedCollections, "indexes": observedIndexes, "rule_heads": rules, "policies": policies, "enforcement_versions": versions})
	return json.Marshal(config)
}
func (a *Adapter) planConfiguration(ctx context.Context, tx *sql.Tx, p uuid.UUID, raw json.RawMessage) ([]management.Command, error) {
	var config configuration
	if e := decode(raw, &config); e != nil {
		return nil, e
	}
	if config.Schema != "superso.infrastructure/v1" || config.ProjectID != p || config.BaseURL != a.BaseURL {
		return nil, problem(400, "VALIDATION_FAILED")
	}
	if config.Baseline != nil {
		var revision int64
		e := tx.QueryRowContext(ctx, "SELECT revision FROM management_project_heads WHERE project_id=$1", p).Scan(&revision)
		if e != nil {
			return nil, e
		}
		if config.Baseline.ProjectRevision != strconv.FormatInt(revision, 10) {
			return nil, problem(409, "VERSION_CONFLICT")
		}
	}
	if config.Baseline != nil && config.Baseline.Digest != "" {
		current, _, e := a.Snapshot(ctx, tx, p)
		if e != nil {
			return nil, e
		}
		normalized, e := management.CanonicalJSON(current)
		if e != nil {
			return nil, e
		}
		sum := sha256.Sum256(normalized)
		if hex.EncodeToString(sum[:]) != config.Baseline.Digest {
			return nil, problem(409, "VERSION_CONFLICT")
		}
	}
	// Preview writes are transaction-local and always rolled back. Stable
	// managed IDs make the returned canonical routes identical during apply.
	if _, e := tx.ExecContext(ctx, "SAVEPOINT superso_configuration_collections"); e != nil {
		return nil, e
	}
	defer func() {
		tx.ExecContext(ctx, "ROLLBACK TO SAVEPOINT superso_configuration_collections")
		tx.ExecContext(ctx, "RELEASE SAVEPOINT superso_configuration_collections")
	}()
	commands, collectionDependencies, e := a.previewDeclaredCollections(ctx, tx, p, config.Collections)
	if e != nil {
		return nil, e
	}
	indexCommands, e := a.planDeclaredIndexes(ctx, tx, p, config.Indexes, collectionDependencies)
	if e != nil {
		return nil, e
	}
	commands = append(commands, indexCommands...)
	seen := map[string]bool{}
	for _, decl := range config.Rules {
		scope := decl.Scope
		if strings.HasPrefix(scope, "ref:") {
			var id string
			e := tx.QueryRowContext(ctx, "SELECT id::text FROM db_collections WHERE project_id=$1 AND path=$2 AND is_deleted=FALSE", p, strings.TrimPrefix(scope, "ref:")).Scan(&id)
			if e != nil {
				return nil, mapped(e)
			}
			scope = id
		}
		key := "rule:" + scope
		if seen[key] {
			return nil, problem(400, "VALIDATION_FAILED")
		}
		seen[key] = true
		path, e := a.scope(ctx, tx, p, scope)
		if e != nil {
			return nil, e
		}
		current, e := a.RulesRepo.GetHeadTx(ctx, tx, p, path)
		if e != nil {
			return nil, e
		}
		head := current.HeadRevision
		version := current.Version
		var dependency []string
		if current.Version == 0 || current.IsDeleted || !sameJSON(current.Rules, decl.Rules) {
			id := "rule-save-" + scope
			var spec []byte
			method, route := "PUT", "/database/rules/"+scope+"/draft"
			if current.Version == 0 || current.IsDeleted {
				method = "POST"
				route = "/database/rules"
				spec, _ = json.Marshal(ruleDraft{Scope: scope, Rules: decl.Rules})
				head = current.HeadRevision + 3
				version = current.Version + 2
			} else {
				spec, _ = json.Marshal(map[string]any{"rules": decl.Rules})
				head++
				version++
			}
			expected := ""
			if method == "PUT" {
				expected = strconv.FormatInt(current.HeadRevision, 10)
			}
			dependencies := []string{}
			if path != nil {
				if dependency := collectionDependencies[*path]; dependency != "" {
					dependencies = append(dependencies, dependency)
				}
			}
			commands = append(commands, management.Command{ID: id, Method: method, Route: route, Spec: spec, ExpectedRevision: expected, Dependencies: dependencies})
			dependency = []string{id}
		}
		if decl.Deploy && (len(dependency) > 0 || !current.IsDeployed) {
			spec, _ := json.Marshal(map[string]string{"draft_revision": strconv.Itoa(version)})
			commands = append(commands, management.Command{ID: "rule-deploy-" + scope, Method: "POST", Route: "/database/rules/" + scope + "/deploy", Spec: spec, ExpectedRevision: strconv.FormatInt(head, 10), Dependencies: dependency})
		}
	}
	for _, decl := range config.Policies {
		key := "policy:" + decl.Name
		if seen[key] {
			return nil, problem(400, "VALIDATION_FAILED")
		}
		seen[key] = true
		current, e := a.policy(ctx, tx, p, decl.Name)
		if e != nil {
			return nil, e
		}
		if sameJSON(current["expression"], decl.Expression) {
			continue
		}
		spec, _ := json.Marshal(map[string]any{"expression": decl.Expression})
		commands = append(commands, management.Command{ID: "policy-" + decl.Name, Method: "PUT", Route: "/policies/" + decl.Name, Spec: spec, ExpectedRevision: current["revision"].(string)})
	}
	if config.Enforcement != nil {
		if len(config.Enforcement.Services) == 0 {
			return nil, problem(400, "VALIDATION_FAILED")
		}
		for name, mode := range config.Enforcement.Services {
			if name != "notifications" && name != "storage" && name != "ai" {
				return nil, problem(400, "VALIDATION_FAILED")
			}
			if mode != "report_only" && mode != "enforced" {
				return nil, problem(400, "VALIDATION_FAILED")
			}
		}

		modes, versions, e := a.modes(ctx, tx, p)
		if e != nil {
			return nil, e
		}
		changed := false
		for name, mode := range config.Enforcement.Services {
			if modes[name] != mode {
				changed = true
			}
		}
		if changed {
			spec, _ := json.Marshal(config.Enforcement)
			commands = append(commands, management.Command{ID: "enforcement", Method: "PUT", Route: "/security/enforcement", Spec: spec, ExpectedRevision: modeETag(versions)})
		}
	}
	for _, d := range config.Deletions {
		if d.Reason == "" || d.ExpectedRevision == "" {
			return nil, problem(400, "VALIDATION_FAILED")
		}
		route := ""
		switch d.ResourceType {
		case "policy":
			route = "/policies/" + d.ID
		case "rule":
			route = "/database/rules/" + d.ID
		case "index":
			route = "/database/indexes/" + d.ID
		default:
			return nil, problem(422, "CAPABILITY_UNSUPPORTED")
		}
		commands = append(commands, management.Command{ID: "delete-" + d.ResourceType + "-" + d.ID, Method: "DELETE", Route: route, Spec: json.RawMessage(`{}`), ExpectedRevision: d.ExpectedRevision})
	}
	// Identical state has nothing to apply; report it explicitly rather than mutate.
	if len(commands) == 0 {
		return commands, nil
	}
	// Protect caller-owned struct data from later accidental mutation in adapters.
	return commands, nil
}
