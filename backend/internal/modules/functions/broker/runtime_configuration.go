package broker

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"reflect"
	"sort"

	"github.com/google/uuid"
	"superso.io/core/internal/modules/functions/execution"
	"superso.io/core/internal/modules/functions/management"
	"superso.io/core/internal/modules/functions/nativeauth"
	"superso.io/core/internal/modules/functions/security"
	"superso.io/core/internal/modules/functions/workerengine"
)

func brokerDigest(raw []byte) string { h := sha256.Sum256(raw); return hex.EncodeToString(h[:]) }
func normalizeBrokerGrants(gs []management.Grant) {
	sort.Slice(gs, func(i, j int) bool { return gs[i].Service < gs[j].Service })
	for i := range gs {
		sort.Strings(gs[i].Actions)
		sort.Strings(gs[i].Resources)
	}
}
func canonicalConfig(c *management.ConfigurationCreate) {
	sort.Slice(c.Secrets, func(i, j int) bool { return c.Secrets[i].Name < c.Secrets[j].Name })
	normalizeBrokerGrants(c.Grants)
	sort.Slice(c.InvocationPolicy.AllowedKeyIDs, func(i, j int) bool {
		return c.InvocationPolicy.AllowedKeyIDs[i].String() < c.InvocationPolicy.AllowedKeyIDs[j].String()
	})
}

type loadedBrokerAuthority struct {
	Config                       management.ConfigurationCreate
	Revision                     int64
	Hash, GrantsHash, PolicyHash string
	Policy                       PolicySnapshot
}

func loadBrokerConfig(ctx context.Context, tx *sql.Tx, s Scope) (loadedBrokerAuthority, error) {
	var a loadedBrokerAuthority
	var env, limits, invocation, retry []byte
	if s.Job.ConfigurationID == nil {
		return a, security.ErrUnavailable
	}
	err := tx.QueryRowContext(ctx, `SELECT revision,content_hash,environment_variables,limits,invocation_policy,retry_policy FROM functions_configurations WHERE id=$1 AND project_id=$2 AND environment=$3 AND function_id=$4 FOR SHARE`, s.Job.ConfigurationID, s.Job.ProjectID, s.Job.Environment, s.Job.FunctionID).Scan(&a.Revision, &a.Hash, &env, &limits, &invocation, &retry)
	if err != nil {
		return a, security.ErrUnavailable
	}
	for _, v := range []struct {
		raw []byte
		out any
	}{{env, &a.Config.EnvironmentVariables}, {limits, &a.Config.Limits}, {invocation, &a.Config.InvocationPolicy}, {retry, &a.Config.RetryPolicy}} {
		if len(v.raw) > 320<<10 || json.Unmarshal(v.raw, v.out) != nil {
			return a, security.ErrUnavailable
		}
	}
	if a.Config.EnvironmentVariables == nil || a.Config.InvocationPolicy.AllowedKeyIDs == nil {
		return a, security.ErrUnavailable
	}
	a.Config.Secrets = []management.SecretBinding{}
	a.Config.Grants = []management.Grant{}
	rows, err := tx.QueryContext(ctx, `SELECT r.name,r.secret_id,r.version_id,coalesce(r.project_id=$2 AND r.environment=$3 AND s.project_id=r.project_id AND s.environment=r.environment AND v.project_id=r.project_id AND v.environment=r.environment AND v.secret_id=s.id AND NOT s.revoked AND s.deleted_at IS NULL AND NOT v.revoked AND v.purged_at IS NULL,false) FROM functions_secret_refs r LEFT JOIN functions_secrets s ON s.id=r.secret_id LEFT JOIN functions_secret_versions v ON v.id=r.version_id WHERE r.configuration_id=$1 ORDER BY r.name LIMIT 21 FOR SHARE OF r`, s.Job.ConfigurationID, s.Job.ProjectID, s.Job.Environment)
	if err != nil {
		return a, security.ErrUnavailable
	}
	for rows.Next() {
		var r management.SecretBinding
		var allowed bool
		if rows.Scan(&r.Name, &r.SecretID, &r.VersionID, &allowed) != nil || !allowed {
			rows.Close()
			return a, security.ErrUnavailable
		}
		a.Config.Secrets = append(a.Config.Secrets, r)
	}
	err = rows.Err()
	rows.Close()
	if err != nil || len(a.Config.Secrets) > 20 {
		return a, security.ErrUnavailable
	}
	rows, err = tx.QueryContext(ctx, `SELECT service,actions,resources,mode,limits,project_id=$2 AND environment=$3 FROM functions_grants WHERE configuration_id=$1 ORDER BY service LIMIT 21 FOR SHARE`, s.Job.ConfigurationID, s.Job.ProjectID, s.Job.Environment)
	if err != nil {
		return a, security.ErrUnavailable
	}
	for rows.Next() {
		var g management.Grant
		var actions, resources, rawLimits []byte
		var scoped bool
		if rows.Scan(&g.Service, &actions, &resources, &g.Mode, &rawLimits, &scoped) != nil || !scoped || len(actions) > 320<<10 || len(resources) > 320<<10 || len(rawLimits) > 4096 || json.Unmarshal(actions, &g.Actions) != nil || json.Unmarshal(resources, &g.Resources) != nil {
			rows.Close()
			return a, security.ErrUnavailable
		}
		var l struct {
			MaxCalls int `json:"max_calls"`
			MaxBytes int `json:"max_bytes"`
		}
		if json.Unmarshal(rawLimits, &l) != nil {
			rows.Close()
			return a, security.ErrUnavailable
		}
		g.MaxCalls = l.MaxCalls
		g.Limits.MaxBytes = l.MaxBytes
		a.Config.Grants = append(a.Config.Grants, g)
	}
	err = rows.Err()
	rows.Close()
	if err != nil || len(a.Config.Grants) > 20 {
		return a, security.ErrUnavailable
	}
	canonicalConfig(&a.Config)
	raw, err := json.Marshal(a.Config)
	if err != nil || len(raw) > 320<<10 || brokerDigest(raw) != a.Hash {
		return a, security.ErrUnavailable
	}
	grants, _ := json.Marshal(a.Config.Grants)
	a.GrantsHash = brokerDigest(grants)
	return a, nil
}
func brokerCurrentActor(ctx context.Context, tx *sql.Tx, s Scope) error {
	j := s.Job
	// No owner or application identity is inferred for producer-backed jobs.
	// The engine rechecks the immutable delivery before and after this callback.
	if j.ActorType == "trigger" {
		if !workerengine.TriggerAuthorized(ctx, tx, j) {
			return security.ErrDenied
		}
		return nil
	}
	p := execution.Principal{ProjectID: j.ProjectID, Environment: j.Environment}
	if j.ActorType == "application" {
		if j.ActorKeyID == nil {
			return security.ErrDenied
		}
		p.KeyID = *j.ActorKeyID
		if j.SubjectID != nil {
			p.SubjectID = *j.SubjectID
		}
	} else if j.ActorType == "owner" {
		if tx.QueryRowContext(ctx, `SELECT developer_id FROM projects WHERE id=$1`, j.ProjectID).Scan(&p.OwnerID) != nil {
			return security.ErrDenied
		}
	} else {
		return security.ErrDenied
	}
	return (nativeauth.Authority{}).Authorize(ctx, tx, p, "invoke-status")
}
func logicalBrokerSnapshot(ctx context.Context, tx *sql.Tx, s Scope) (string, error) {
	if s.Job.ExecutionID == nil {
		return "", security.ErrDenied
	}
	var quota, ops []byte
	var count int
	if tx.QueryRowContext(ctx, `SELECT to_jsonb(q)-'updated_at'-'created_at' FROM functions_quotas q WHERE project_id=$1`, s.Job.ProjectID).Scan(&quota) != nil {
		return "", security.ErrUnavailable
	}
	err := tx.QueryRowContext(ctx, `SELECT count(*),coalesce(jsonb_agg(to_jsonb(o)-'updated_at' ORDER BY id),'[]'::jsonb) FROM (SELECT *,response_reserved_bytes AS hold_schema_present FROM functions_service_operations WHERE execution_id=$1 ORDER BY id LIMIT 101) o`, s.Job.ExecutionID).Scan(&count, &ops)
	if err != nil || count > 100 || len(quota) > 320<<10 || len(ops) > 320<<10 {
		return "", security.ErrUnavailable
	}
	return brokerDigest(append(quota, ops...)), nil
}
func (s *Runtime) authority(ctx context.Context, tx *sql.Tx, scope Scope) (loadedBrokerAuthority, error) {
	if err := brokerCurrentActor(ctx, tx, scope); err != nil {
		return loadedBrokerAuthority{}, err
	}
	a, err := loadBrokerConfig(ctx, tx, scope)
	if err != nil {
		return a, err
	}
	snapshot, err := logicalBrokerSnapshot(ctx, tx, scope)
	if err != nil {
		return a, err
	}
	detached := detachedScope(scope)
	configJSON, _ := json.Marshal(a.Config)
	var config management.ConfigurationCreate
	if json.Unmarshal(configJSON, &config) != nil {
		return a, security.ErrUnavailable
	}
	p, err := s.Policy.Snapshot(ctx, tx, detached, config)
	if err != nil || !reflect.DeepEqual(detached, scope) || !reflect.DeepEqual(config, a.Config) || ctx.Err() != nil {
		return a, security.ErrUnavailable
	}
	now, err := logicalBrokerSnapshot(ctx, tx, scope)
	if err != nil || now != snapshot {
		return a, security.ErrUnavailable
	}
	after, err := loadBrokerConfig(ctx, tx, scope)
	if err != nil || !reflect.DeepEqual(a, after) {
		return a, security.ErrUnavailable
	}
	if err = brokerCurrentActor(ctx, tx, scope); err != nil {
		return a, err
	}
	a.Policy, a.PolicyHash, err = CanonicalPolicy(p)
	if err != nil {
		return a, err
	}
	return a, nil
}

// CanonicalPolicy is shared with the offline authority preparer. It validates
// snapshot limits and returns a detached, normalized copy and its claims hash.
func CanonicalPolicy(p PolicySnapshot) (PolicySnapshot, string, error) {
	var a loadedBrokerAuthority
	b, err := json.Marshal(p)
	if err != nil || len(b) > 320<<10 || json.Unmarshal(b, &a.Policy) != nil {
		return PolicySnapshot{}, "", security.ErrUnavailable
	}
	if !brokerSHA(a.Policy.EvidenceSHA256) || len(a.Policy.Project) == 0 || len(a.Policy.Environment) == 0 || len(a.Policy.Admitted) == 0 || len(a.Policy.Current) == 0 || a.Policy.MaxCalls < 1 || a.Policy.MaxCalls > 100 || a.Policy.MaxOutstanding < 1 || a.Policy.MaxOutstanding > 8 || a.Policy.MaxRequestBytes < 1 || a.Policy.MaxRequestBytes > 64<<10 || a.Policy.MaxResponseBytes < 1 || a.Policy.MaxResponseBytes > 256<<10 {
		return PolicySnapshot{}, "", security.ErrUnavailable
	}
	for _, layer := range []*[]management.Grant{&a.Policy.Project, &a.Policy.Environment, &a.Policy.Admitted, &a.Policy.Current} {
		if len(*layer) > 20 {
			return PolicySnapshot{}, "", security.ErrUnavailable
		}
		normalizeBrokerGrants(*layer)
	}
	b, _ = json.Marshal(a.Policy)
	a.PolicyHash = brokerDigest(b)
	return a.Policy, a.PolicyHash, nil

}
func brokerSHA(s string) bool {
	b, err := hex.DecodeString(s)
	return err == nil && len(b) == 32 && hex.EncodeToString(b) == s
}
func (a loadedBrokerAuthority) layers() [][]management.Grant {
	return [][]management.Grant{a.Config.Grants, a.Policy.Project, a.Policy.Environment, a.Policy.Admitted, a.Policy.Current}
}
func securityLayer(gs []management.Grant) []security.Grant {
	out := make([]security.Grant, len(gs))
	for i, g := range gs {
		out[i] = security.Grant{Service: g.Service, Actions: g.Actions, Resources: g.Resources, Mode: g.Mode, MaxCalls: g.MaxCalls}
	}
	return out
}
func (a loadedBrokerAuthority) authorize(c Call, subject string, calls int) (Authority, int, error) {
	return a.authorizeWith(c, subject, calls, security.Authorize)
}
func (a loadedBrokerAuthority) authorizeAuthSubjectCandidate(c Call, subject string, calls int) (Authority, int, error) {
	if c.Service != "auth" || c.Action != authSubjectAction || c.Resource != authSubjectResource {
		return Authority{}, 0, security.ErrDenied
	}
	return a.authorizeWith(c, subject, calls, security.AuthorizeAuthSubjectCandidate)
}
func (a loadedBrokerAuthority) authorizeWith(c Call, subject string, calls int, authorize func(string, string, string, string, int, ...[]security.Grant) error) (Authority, int, error) {
	if authorize == nil {
		return Authority{}, 0, security.ErrUnavailable
	}
	mode := ""
	for _, g := range a.Config.Grants {
		if g.Service == c.Service {
			mode = g.Mode
		}
	}
	if mode == "caller" && subject == "" {
		return Authority{}, 0, security.ErrActorRequired
	}
	authority := Authority{Mode: mode, ProjectID: uuid.Nil, SubjectID: subject, PriorCalls: calls}
	maxBytes := 256 << 10
	for _, layer := range a.layers() {
		allowedBytes := 0
		for _, g := range layer {
			if g.Limits.MaxBytes < 0 || g.Limits.MaxBytes > 256<<10 {
				return authority, 0, security.ErrDenied
			}
			if authorize(c.Action, c.Resource, subject, mode, calls, securityLayer([]management.Grant{g})) == nil && g.Limits.MaxBytes > allowedBytes {
				allowedBytes = g.Limits.MaxBytes
			}
		}
		if allowedBytes == 0 {
			return authority, 0, security.ErrDenied
		}
		if allowedBytes < maxBytes {
			maxBytes = allowedBytes
		}
		authority.Layers = append(authority.Layers, securityLayer(layer))
	}
	if err := authorize(c.Action, c.Resource, subject, mode, calls, authority.Layers...); err != nil {
		return authority, 0, err
	}
	return authority, maxBytes, nil
}
