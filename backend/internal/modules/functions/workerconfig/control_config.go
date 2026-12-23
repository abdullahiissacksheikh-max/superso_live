package workerconfig

// This is a pure data decoder, not server/bootstrap/qualification authority.
// It never resolves a reference, reads credentials/environment, binds, migrates,
// installs interfaces, starts a pool, or changes the disabled example template.
import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"net/netip"
	"strings"
	"unicode/utf8"
)

const ControlConfigSchema = "superso.functions.worker-control-config/1"
const ControlConfigDisabled = "DISABLED_DATA_ONLY_PENDING_BOOTSTRAP"

var ErrControlConfig = errors.New("functions worker control config invalid")

type ControlConfig struct {
	Schema                    string                `json:"schema"`
	Status                    string                `json:"status"`
	DeploymentStage           string                `json:"deployment_stage"`
	Listen                    ControlListen         `json:"listen"`
	TLS                       ControlTLS            `json:"tls"`
	Database                  ControlDatabase       `json:"database"`
	LeaseReplay               ControlLeaseReplay    `json:"lease_replay"`
	Registry                  ControlRegistry       `json:"registry"`
	Qualifications            ControlQualifications `json:"qualifications"`
	BackendInterfacesRequired []string              `json:"backend_interfaces_required"`
	PoolSlots                 ControlPoolSlots      `json:"pool_slots"`
	MissingDependencyPolicy   string                `json:"missing_dependency_policy"`
	PublicProxyExposure       bool                  `json:"public_proxy_exposure"`
	HealthInterface           string                `json:"health_interface"`
}
type ControlListen struct {
	Address string `json:"numeric_private_or_loopback_ip"`
	Port    int    `json:"port"`
}
type ControlTLS struct {
	MinimumVersion                   string `json:"minimum_version"`
	RequireVerifiedClientCertificate bool   `json:"require_verified_client_certificate"`
	ServerCertificateFile            string `json:"server_certificate_file"`
	ServerPrivateKeyFile             string `json:"server_private_key_file"`
	WorkerClientCAFile               string `json:"worker_client_ca_file"`
}
type ControlDatabase struct {
	URLCredentialFile           string `json:"url_credential_file"`
	ExpectedTargetRecord        string `json:"expected_target_record"`
	LeastPrivilegeRolePolicyRef string `json:"least_privilege_role_policy_ref"`
	RunMigrationsOnStart        bool   `json:"run_migrations_on_start"`
}
type ControlLeaseReplay struct {
	DedicatedKeyID               string `json:"dedicated_key_id"`
	DedicatedKeyCredentialFile   string `json:"dedicated_key_credential_file"`
	ReplayWindowSecondsMax       int    `json:"replay_window_seconds_max"`
	ReuseDashboardJWTOrTenantKey bool   `json:"reuse_dashboard_jwt_or_tenant_key"`
}
type ControlRegistry struct {
	Source                   string `json:"source"`
	Identity                 string `json:"identity"`
	OnlineRevocationRequired bool   `json:"online_revocation_required"`
}
type ControlQualifications struct {
	VerifierKeyInventoryFile string `json:"verifier_key_inventory_file"`
	SignedReceiptIndex       string `json:"signed_receipt_index"`
}
type ControlPoolSlots struct {
	Build     int `json:"build"`
	Execution int `json:"execution"`
	Readiness int `json:"readiness"`
}

// Every object has exact case-sensitive required keys, including false/zero
// flags. Omitting them must not silently gain Go zero-value defaults.
var controlShape = map[string][]string{
	"":               {"schema", "status", "deployment_stage", "listen", "tls", "database", "lease_replay", "registry", "qualifications", "backend_interfaces_required", "pool_slots", "missing_dependency_policy", "public_proxy_exposure", "health_interface"},
	"listen":         {"numeric_private_or_loopback_ip", "port"},
	"tls":            {"minimum_version", "require_verified_client_certificate", "server_certificate_file", "server_private_key_file", "worker_client_ca_file"},
	"database":       {"url_credential_file", "expected_target_record", "least_privilege_role_policy_ref", "run_migrations_on_start"},
	"lease_replay":   {"dedicated_key_id", "dedicated_key_credential_file", "replay_window_seconds_max", "reuse_dashboard_jwt_or_tenant_key"},
	"registry":       {"source", "identity", "online_revocation_required"},
	"qualifications": {"verifier_key_inventory_file", "signed_receipt_index"},
	"pool_slots":     {"build", "execution", "readiness"},
}

// DecodeControlConfig accepts at most16KiB of complete UTF8 JSON. The returned
// value remains inert. Callers must separately bind approved directories/target
// policy/current credentials/native dependencies and qualification before any
// actual bootstrap; decode success is not permission or evidence for activation.
func DecodeControlConfig(raw []byte) (ControlConfig, error) {
	var empty ControlConfig
	if len(raw) == 0 || len(raw) > 16*1024 || !utf8.Valid(raw) {
		return empty, ErrControlConfig
	}
	decoder := json.NewDecoder(bytes.NewReader(raw))
	decoder.UseNumber()
	nodes := 0
	if auditControlJSON(decoder, 0, &nodes) != nil {
		return empty, ErrControlConfig
	}
	if _, e := decoder.Token(); e != io.EOF {
		return empty, ErrControlConfig
	}
	var top map[string]json.RawMessage
	if json.Unmarshal(raw, &top) != nil || exactControlObject(top, controlShape[""]) != nil {
		return empty, ErrControlConfig
	}
	for name, keys := range controlShape {
		if name == "" {
			continue
		}
		var object map[string]json.RawMessage
		if json.Unmarshal(top[name], &object) != nil || exactControlObject(object, keys) != nil {
			return empty, ErrControlConfig
		}
	}
	var value ControlConfig
	strict := json.NewDecoder(bytes.NewReader(raw))
	strict.DisallowUnknownFields()
	if strict.Decode(&value) != nil || !value.valid() {
		return empty, ErrControlConfig
	}
	return value, nil
}
func exactControlObject(object map[string]json.RawMessage, keys []string) error {
	if object == nil || len(object) != len(keys) {
		return ErrControlConfig
	}
	for _, key := range keys {
		raw, ok := object[key]
		if !ok || bytes.Equal(bytes.TrimSpace(raw), []byte("null")) {
			return ErrControlConfig
		}
	}
	return nil
}
func auditControlJSON(d *json.Decoder, depth int, nodes *int) error {
	(*nodes)++
	if depth > 8 || *nodes > 256 {
		return ErrControlConfig
	}
	token, e := d.Token()
	if e != nil {
		return ErrControlConfig
	}
	if text, ok := token.(string); ok {
		if len(text) > 256 {
			return ErrControlConfig
		}
		for _, c := range []byte(text) {
			if c < 0x20 || c > 0x7e {
				return ErrControlConfig
			}
		}
		if strings.ContainsAny(text, "@$\\") || strings.Contains(text, "{{") || strings.Contains(text, "}}") {
			return ErrControlConfig
		}
	}
	if token == nil {
		return ErrControlConfig
	}
	delimiter, ok := token.(json.Delim)
	if !ok {
		return nil
	}
	switch delimiter {
	case '{':
		seen := map[string]bool{}
		for d.More() {
			key, e := d.Token()
			if e != nil {
				return ErrControlConfig
			}
			name, ok := key.(string)
			if !ok || len(name) > 80 || seen[name] {
				return ErrControlConfig
			}
			seen[name] = true
			if e = auditControlJSON(d, depth+1, nodes); e != nil {
				return e
			}
		}
		end, e := d.Token()
		if e != nil || end != json.Delim('}') {
			return ErrControlConfig
		}
	case '[':
		for d.More() {
			if e = auditControlJSON(d, depth+1, nodes); e != nil {
				return e
			}
		}
		end, e := d.Token()
		if e != nil || end != json.Delim(']') {
			return ErrControlConfig
		}
	default:
		return ErrControlConfig
	}
	return nil
}
func controlName(name string) bool {
	if len(name) == 0 || len(name) > 64 || name == "." || name == ".." || name[0] == '.' || strings.Contains(name, "..") {
		return false
	}
	first := name[0]
	if !(first >= 'a' && first <= 'z' || first >= 'A' && first <= 'Z' || first >= '0' && first <= '9') {
		return false
	}
	lower := strings.ToLower(name)
	for _, placeholder := range []string{"placeholder", "replace_me", "replaceme", "change_me", "changeme"} {
		if strings.Contains(lower, placeholder) {
			return false
		}
	}
	if lower == "todo" || lower == "tbd" || lower == "unset" {
		return false
	}
	for _, c := range []byte(name) {
		if !(c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c >= '0' && c <= '9' || c == '-' || c == '_' || c == '.') {
			return false
		}
	}
	return true
}

// Key IDs are identifiers, not filesystem arguments. Match the bounded shared
// [A-Za-z0-9_-] alphabet without inheriting basename-leading/dot rules.
func controlKeyID(id string) bool {
	if len(id) == 0 || len(id) > 64 {
		return false
	}
	for _, c := range []byte(id) {
		if !(c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c >= '0' && c <= '9' || c == '_' || c == '-') {
			return false
		}
	}
	lower := strings.ToLower(id)
	for _, placeholder := range []string{"placeholder", "replace_me", "replaceme", "change_me", "changeme"} {
		if strings.Contains(lower, placeholder) {
			return false
		}
	}
	return lower != "todo" && lower != "tbd" && lower != "unset"
}
func (v ControlConfig) valid() bool {
	if v.Schema != ControlConfigSchema || v.Status != ControlConfigDisabled || (v.DeploymentStage != "development" && v.DeploymentStage != "staging" && v.DeploymentStage != "production") {
		return false
	}
	address, e := netip.ParseAddr(v.Listen.Address)
	if e != nil || address.Zone() != "" || address.Is4In6() || address.String() != v.Listen.Address || !(address.IsPrivate() || address.IsLoopback()) || v.Listen.Port < 1024 || v.Listen.Port > 65535 {
		return false
	}
	if v.TLS.MinimumVersion != "TLS1.3" || !v.TLS.RequireVerifiedClientCertificate || v.Database.RunMigrationsOnStart || v.LeaseReplay.ReuseDashboardJWTOrTenantKey || v.PublicProxyExposure {
		return false
	}
	if v.Registry.Source != "functions_workers" || v.Registry.Identity != "verified_leaf_DER_SHA256" || !v.Registry.OnlineRevocationRequired || v.MissingDependencyPolicy != "REFUSE_CLAIMS_AND_SUCCESS" || v.HealthInterface != "PENDING_REVIEWED_LOCAL_HEALTH_INTERFACE_NOT_A_CURRENT_HTTP_ROUTE" {
		return false
	}
	names := []string{v.TLS.ServerCertificateFile, v.TLS.ServerPrivateKeyFile, v.TLS.WorkerClientCAFile, v.Database.URLCredentialFile, v.Database.ExpectedTargetRecord, v.Database.LeastPrivilegeRolePolicyRef, v.LeaseReplay.DedicatedKeyCredentialFile, v.Qualifications.VerifierKeyInventoryFile, v.Qualifications.SignedReceiptIndex}
	seen := map[string]bool{}
	for _, name := range names {
		folded := strings.ToLower(name) // Names are ASCII; Unicode folding is unnecessary.
		if !controlName(name) || seen[folded] {
			return false
		}
		seen[folded] = true
	}
	if v.Database.ExpectedTargetRecord != "worker-control-"+v.DeploymentStage+"-database-target.json" || v.Database.LeastPrivilegeRolePolicyRef != "worker-control-"+v.DeploymentStage+"-role-policy.json" {
		return false
	}
	if !controlKeyID(v.LeaseReplay.DedicatedKeyID) || v.LeaseReplay.ReplayWindowSecondsMax < 1 || v.LeaseReplay.ReplayWindowSecondsMax > 60 {
		return false
	}
	required := map[string]bool{"Cipher": false, "Qualifications": false, "Assignments": false, "Successes": false, "Teardown": false}
	if len(v.BackendInterfacesRequired) != len(required) {
		return false
	}
	for _, name := range v.BackendInterfacesRequired {
		already, ok := required[name]
		if !ok || already {
			return false
		}
		required[name] = true
	}
	if v.PoolSlots.Build < 0 || v.PoolSlots.Build > 64 || v.PoolSlots.Execution < 0 || v.PoolSlots.Execution > 64 || v.PoolSlots.Readiness < 0 || v.PoolSlots.Readiness > 64 {
		return false
	}
	return v.PoolSlots.Build+v.PoolSlots.Execution+v.PoolSlots.Readiness <= 64
}
