package management

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"github.com/google/uuid"
	"sort"
	"strings"
	functionsRuntime "superso.io/core/internal/modules/functions/runtime"
	"superso.io/core/internal/modules/functions/security"
	"unicode/utf8"
)

// DecodeConfiguration rejects unknown, duplicate and missing fields before the
// typed domain validation. Byte limits are applied to encoded UTF-8, not runes.
func DecodeConfiguration(body []byte) (ConfigurationCreate, error) {
	var req ConfigurationCreate
	if functionsRuntime.ValidateJSON(body, 320<<10) != nil {
		return req, ErrInvalid
	}
	if !configurationShape(body) {
		return req, ErrInvalid
	}
	decoder := json.NewDecoder(bytes.NewReader(body))
	decoder.DisallowUnknownFields()
	if decoder.Decode(&req) != nil {
		return req, ErrInvalid
	}
	if err := req.validate(); err != nil {
		return req, err
	}
	return req, nil
}
func (req ConfigurationCreate) validate() error {
	if encoded, err := json.Marshal(req); err != nil || len(encoded) > 320<<10 {
		return ErrInvalid
	}
	if req.EnvironmentVariables == nil || req.Secrets == nil || req.Grants == nil || req.InvocationPolicy.AllowedKeyIDs == nil || len(req.EnvironmentVariables) > 50 || len(req.Secrets) > 20 || len(req.Grants) > 20 {
		return ErrInvalid
	}
	env, err := json.Marshal(req.EnvironmentVariables)
	if err != nil || len(env) > 32768 {
		return ErrInvalid
	}
	for name, value := range req.EnvironmentVariables {
		if !validName(name) || !utf8.ValidString(value) || strings.ContainsRune(value, 0) || len(value) > 4096 {
			return ErrInvalid
		}
	}
	seen := map[string]bool{}
	for _, ref := range req.Secrets {
		if !validName(ref.Name) || ref.SecretID == uuid.Nil || ref.VersionID == uuid.Nil || seen[ref.Name] {
			return ErrInvalid
		}
		if _, overlap := req.EnvironmentVariables[ref.Name]; overlap {
			return ErrInvalid
		}
		seen[ref.Name] = true
	}
	limits := req.Limits
	if limits.MemoryMiB < 128 || limits.MemoryMiB > 512 || limits.CPUMillis < 100 || limits.CPUMillis > 1000 || limits.DeadlineSeconds < 1 || limits.DeadlineSeconds > 60 || limits.TmpMiB < 1 || limits.TmpMiB > 64 {
		return ErrInvalid
	}
	policy := req.InvocationPolicy
	if policy.Mode == "anonymous" {
		return ErrUnavailable
	}
	if policy.Mode != "authenticated" && policy.Mode != "server" || policy.MaxPerMinute < 1 || policy.MaxPerMinute > 60 || policy.Mode == "server" && len(policy.AllowedKeyIDs) == 0 {
		return ErrInvalid
	}
	keys := map[uuid.UUID]bool{}
	for _, id := range policy.AllowedKeyIDs {
		if id == uuid.Nil || keys[id] {
			return ErrInvalid
		}
		keys[id] = true
	}
	retry := req.RetryPolicy
	if retry.Mode != "none" && retry.Mode != "idempotent" || retry.MaxAttempts < 1 || retry.MaxAttempts > 3 || retry.Mode == "none" && retry.MaxAttempts != 1 || retry.SideEffects != "none" && retry.SideEffects != "broker_idempotent" {
		return ErrInvalid
	}
	services := map[string]bool{}
	for _, g := range req.Grants {
		if services[g.Service] || g.Mode != "service" && g.Mode != "caller" || g.MaxCalls < 0 || g.MaxCalls > 100 || g.Limits.MaxBytes < 0 || g.Limits.MaxBytes > 262144 || len(g.Actions) < 1 || len(g.Actions) > 20 || len(g.Resources) < 1 || len(g.Resources) > 20 {
			return ErrInvalid
		}
		services[g.Service] = true
		if g.Service != "database" && g.Service != "storage" && g.Service != "realtime" && g.Service != "ai" {
			return ErrUnavailable
		}
		if g.Service != "database" && g.Mode != "service" {
			return ErrUnavailable
		}
		actions := map[string]bool{}
		for _, action := range g.Actions {
			if len(action) > 64 || actions[action] || !strings.HasPrefix(action, g.Service+".") {
				return ErrInvalid
			}
			actions[action] = true
		}
		resources := map[string]bool{}
		for _, resource := range g.Resources {
			if utf8.RuneCountInString(resource) > 200 || resources[resource] {
				return ErrInvalid
			}
			resources[resource] = true
			normalized, e := security.NormalizeResource(resource)
			if e != nil || normalized != resource {
				return ErrInvalid
			}
			candidate := resource
			if g.Service == "database" && len(strings.Split(resource, "/")) == 3 {
				candidate += "/documents/validation-fixture"
			}
			for _, action := range g.Actions {
				parsed, e := security.ParseAction(action, candidate)
				if e != nil || parsed.Service != g.Service {
					return ErrUnavailable
				}
			}
		}
	}
	return nil
}
func normalize(req *ConfigurationCreate) {
	sort.Slice(req.Secrets, func(i, j int) bool { return req.Secrets[i].Name < req.Secrets[j].Name })
	sort.Slice(req.Grants, func(i, j int) bool { return req.Grants[i].Service < req.Grants[j].Service })
	for i := range req.Grants {
		sort.Strings(req.Grants[i].Actions)
		sort.Strings(req.Grants[i].Resources)
	}
	sort.Slice(req.InvocationPolicy.AllowedKeyIDs, func(i, j int) bool {
		return req.InvocationPolicy.AllowedKeyIDs[i].String() < req.InvocationPolicy.AllowedKeyIDs[j].String()
	})
}
func (s *Store) CreateConfiguration(ctx context.Context, p Principal, key, functionID uuid.UUID, req ConfigurationCreate) (Configuration, error) {
	var out Configuration
	if functionID == uuid.Nil {
		return out, ErrInvalid
	}
	if err := req.validate(); err != nil {
		return out, err
	}
	// Copy before canonical ordering so caller-owned arrays are never modified.
	encoded, err := json.Marshal(req)
	if err != nil {
		return out, ErrInvalid
	}
	var copy ConfigurationCreate
	if err = json.Unmarshal(encoded, &copy); err != nil {
		return out, ErrInvalid
	}
	req = copy
	normalize(&req)
	reply, err := s.mutate(ctx, p, key, "M21", functionID, req, false, 201, func(tx *sql.Tx, env string) (any, error) {
		if err := function(ctx, tx, p, env, functionID, true); err != nil {
			return nil, err
		}
		if len(req.Grants) > 0 {
			if s.ValidateGrants == nil {
				return nil, ErrUnavailable
			}
			if err := s.ValidateGrants(ctx, tx, p, env, req.Grants); err != nil {
				return nil, ErrUnavailable
			}
		}
		for _, keyID := range req.InvocationPolicy.AllowedKeyIDs {
			var perms []byte
			var trusted bool
			err := tx.QueryRowContext(ctx, `SELECT permissions,trusted_server FROM api_keys WHERE id=$1 AND project_id=$2 AND is_active AND (expires_at IS NULL OR expires_at>clock_timestamp()) FOR SHARE`, keyID, p.ProjectID).Scan(&perms, &trusted)
			if errors.Is(err, sql.ErrNoRows) {
				return nil, ErrInvalid
			}
			if err != nil {
				return nil, err
			}
			var permissions []string
			if json.Unmarshal(perms, &permissions) != nil || !security.ApplicationScope(permissions, true) || req.InvocationPolicy.Mode == "server" && !trusted {
				return nil, ErrInvalid
			}
		}
		totalBytes := 0
		for _, ref := range req.Secrets {
			var size int
			err := tx.QueryRowContext(ctx, `SELECT octet_length(v.ciphertext)-16 FROM functions_secret_versions v JOIN functions_secrets s ON s.id=v.secret_id WHERE v.id=$1 AND v.secret_id=$2 AND v.project_id=$3 AND v.environment=$4 AND NOT v.revoked AND v.purged_at IS NULL AND NOT s.revoked AND s.deleted_at IS NULL AND octet_length(v.nonce)=12 AND v.wrapped_key IS NOT NULL
 AND NOT EXISTS(SELECT FROM functions_triggers t JOIN functions_secret_versions k ON k.id=t.http_secret_version_id WHERE k.secret_id=s.id AND t.type='signed_http') FOR SHARE OF v,s`, ref.VersionID, ref.SecretID, p.ProjectID, env).Scan(&size)
			if errors.Is(err, sql.ErrNoRows) {
				return nil, ErrInvalid
			}
			if err != nil {
				return nil, err
			}
			if size < 1 || size > 16384 {
				return nil, ErrInvalid
			}
			totalBytes += size
		}
		if totalBytes > 65536 {
			return nil, ErrInvalid
		}
		var revision int64
		if err := tx.QueryRowContext(ctx, `SELECT coalesce(max(revision),0)+1 FROM functions_configurations WHERE function_id=$1`, functionID).Scan(&revision); err != nil {
			return nil, err
		}
		variables, _ := json.Marshal(req.EnvironmentVariables)
		limits, _ := json.Marshal(req.Limits)
		policy, _ := json.Marshal(req.InvocationPolicy)
		retry, _ := json.Marshal(req.RetryPolicy)
		canonical, _ := json.Marshal(req)
		var config Configuration
		err := tx.QueryRowContext(ctx, `INSERT INTO functions_configurations(created_at,project_id,environment,function_id,revision,environment_variables,limits,invocation_policy,retry_policy,content_hash) VALUES(clock_timestamp(),$1,$2,$3,$4,$5,$6,$7,$8,$9) RETURNING id,project_id,environment,created_at,function_id,revision`, p.ProjectID, env, functionID, revision, variables, limits, policy, retry, hash(canonical)).Scan(&config.ID, &config.ProjectID, &config.Environment, &config.CreatedAt, &config.FunctionID, &config.Revision)
		if err != nil {
			return nil, err
		}
		for _, ref := range req.Secrets {
			if _, err = tx.ExecContext(ctx, `INSERT INTO functions_secret_refs(created_at,project_id,environment,configuration_id,secret_id,version_id,name) VALUES(clock_timestamp(),$1,$2,$3,$4,$5,$6)`, p.ProjectID, env, config.ID, ref.SecretID, ref.VersionID, ref.Name); err != nil {
				return nil, err
			}
		}
		for _, g := range req.Grants {
			actions, _ := json.Marshal(g.Actions)
			resources, _ := json.Marshal(g.Resources)
			grantLimits, _ := json.Marshal(struct {
				MaxCalls int `json:"max_calls"`
				MaxBytes int `json:"max_bytes"`
			}{g.MaxCalls, g.Limits.MaxBytes})
			if _, err = tx.ExecContext(ctx, `INSERT INTO functions_grants(created_at,project_id,environment,configuration_id,service,actions,resources,mode,limits) VALUES(clock_timestamp(),$1,$2,$3,$4,$5,$6,$7,$8)`, p.ProjectID, env, config.ID, g.Service, actions, resources, g.Mode, grantLimits); err != nil {
				return nil, err
			}
		}
		config.ConfigurationCreate = req
		return config, nil
	})
	if err != nil {
		return out, err
	}
	err = json.Unmarshal(reply, &out)
	return out, err
}
func readConfiguration(ctx context.Context, tx *sql.Tx, p Principal, env string, functionID, id uuid.UUID) (Configuration, error) {
	return readConfigurationFor(ctx, tx, p.ProjectID, env, functionID, id)
}

func readConfigurationFor(ctx context.Context, tx *sql.Tx, project uuid.UUID, env string, functionID, id uuid.UUID) (Configuration, error) {
	var out Configuration
	var variables, limits, policy, retry []byte
	err := tx.QueryRowContext(ctx, `SELECT id,project_id,environment,created_at,function_id,revision,environment_variables,limits,invocation_policy,retry_policy FROM functions_configurations WHERE id=$1 AND project_id=$2 AND environment=$3 AND function_id=$4`, id, project, env, functionID).Scan(&out.ID, &out.ProjectID, &out.Environment, &out.CreatedAt, &out.FunctionID, &out.Revision, &variables, &limits, &policy, &retry)
	if errors.Is(err, sql.ErrNoRows) {
		return out, ErrNotFound
	}
	if err != nil {
		return out, err
	}
	for _, pair := range []struct {
		body []byte
		out  any
	}{{variables, &out.EnvironmentVariables}, {limits, &out.Limits}, {policy, &out.InvocationPolicy}, {retry, &out.RetryPolicy}} {
		if json.Unmarshal(pair.body, pair.out) != nil {
			return out, ErrUnavailable
		}
	}
	out.Secrets = []SecretBinding{}
	out.Grants = []Grant{}
	refs, err := tx.QueryContext(ctx, `SELECT name,secret_id,version_id FROM functions_secret_refs WHERE configuration_id=$1 ORDER BY name`, id)
	if err != nil {
		return out, err
	}
	for refs.Next() {
		var ref SecretBinding
		if err = refs.Scan(&ref.Name, &ref.SecretID, &ref.VersionID); err != nil {
			refs.Close()
			return out, err
		}
		out.Secrets = append(out.Secrets, ref)
	}
	err = refs.Err()
	refs.Close()
	if err != nil {
		return out, err
	}
	grants, err := tx.QueryContext(ctx, `SELECT service,actions,resources,mode,limits FROM functions_grants WHERE configuration_id=$1 ORDER BY service`, id)
	if err != nil {
		return out, err
	}
	for grants.Next() {
		var g Grant
		var actions, resources, limits []byte
		if err = grants.Scan(&g.Service, &actions, &resources, &g.Mode, &limits); err != nil {
			grants.Close()
			return out, err
		}
		var budget struct {
			MaxCalls int `json:"max_calls"`
			MaxBytes int `json:"max_bytes"`
		}
		if json.Unmarshal(actions, &g.Actions) != nil || json.Unmarshal(resources, &g.Resources) != nil || json.Unmarshal(limits, &budget) != nil {
			grants.Close()
			return out, ErrUnavailable
		}
		g.MaxCalls = budget.MaxCalls
		g.Limits.MaxBytes = budget.MaxBytes
		out.Grants = append(out.Grants, g)
	}
	err = grants.Err()
	grants.Close()
	return out, err
}
func (s *Store) GetConfiguration(ctx context.Context, p Principal, functionID, id uuid.UUID) (Configuration, error) {
	var out Configuration
	tx, err := s.DB.BeginTx(ctx, nil)
	if err != nil {
		return out, err
	}
	defer tx.Rollback()
	env, err := project(ctx, tx, p, false)
	if err != nil {
		return out, err
	}
	if err = function(ctx, tx, p, env, functionID, false); err != nil {
		return out, err
	}
	out, err = readConfiguration(ctx, tx, p, env, functionID, id)
	if err != nil {
		return out, err
	}
	return out, tx.Commit()
}

func configurationShape(body []byte) bool {
	var tree any
	if json.Unmarshal(body, &tree) != nil {
		return false
	}
	var noNull func(any) bool
	noNull = func(value any) bool {
		switch v := value.(type) {
		case nil:
			return false
		case map[string]any:
			for _, child := range v {
				if !noNull(child) {
					return false
				}
			}
		case []any:
			for _, child := range v {
				if !noNull(child) {
					return false
				}
			}
		}
		return true
	}
	if !noNull(tree) {
		return false
	}
	object, ok := tree.(map[string]any)
	if !ok {
		return false
	}
	required := func(value any, keys ...string) bool {
		m, ok := value.(map[string]any)
		if !ok {
			return false
		}
		for _, key := range keys {
			if _, ok := m[key]; !ok {
				return false
			}
		}
		return true
	}
	if !required(object, "environment_variables", "secrets", "grants", "limits", "invocation_policy", "retry_policy") || !required(object["limits"], "memory_mib", "cpu_millis", "deadline_seconds", "tmp_mib") || !required(object["invocation_policy"], "mode", "allowed_key_ids", "max_per_minute") || !required(object["retry_policy"], "mode", "max_attempts", "side_effects") {
		return false
	}
	refs, ok := object["secrets"].([]any)
	if !ok {
		return false
	}
	for _, ref := range refs {
		if !required(ref, "name", "secret_id", "version_id") {
			return false
		}
	}
	grants, ok := object["grants"].([]any)
	if !ok {
		return false
	}
	for _, grant := range grants {
		if !required(grant, "service", "actions", "resources", "mode", "max_calls", "limits") || !required(grant.(map[string]any)["limits"], "max_bytes") {
			return false
		}
	}
	return true
}
