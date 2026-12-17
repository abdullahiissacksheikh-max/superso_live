// Package brokercap is the dedicated execution-capability cryptographic contract.
// It imports no worker engine and is never an application JWT issuer.
package brokercap

import (
	"bytes"
	"context"
	"crypto/ed25519"
	"encoding/base64"
	"encoding/json"
	"errors"
	"reflect"
	"regexp"
	"strings"
	"time"

	"github.com/google/uuid"
)

const Version = "superso.functions.execution-capability/1"
const Audience = "superso-functions-broker"
const MaxTokenBytes = 8 << 10

var ErrInvalid = errors.New("invalid execution capability")
var ErrUnavailable = errors.New("execution capability key policy unavailable")
var ErrDenied = errors.New("execution capability denied")

type Claims struct {
	Version                string    `json:"version"`
	KeyID                  string    `json:"key_id"`
	Issuer                 string    `json:"issuer"`
	Audience               string    `json:"audience"`
	TokenID                uuid.UUID `json:"token_id"`
	IssuedAt               time.Time `json:"issued_at"`
	ExpiresAt              time.Time `json:"expires_at"`
	WorkerID               uuid.UUID `json:"worker_id"`
	Pool                   string    `json:"pool"`
	CertificateFingerprint string    `json:"certificate_fingerprint"`
	ProjectID              uuid.UUID `json:"project_id"`
	Environment            string    `json:"environment"`
	FunctionID             uuid.UUID `json:"function_id"`
	DeploymentID           uuid.UUID `json:"deployment_id"`
	ConfigurationID        uuid.UUID `json:"configuration_id"`
	ConfigurationRevision  int64     `json:"configuration_revision"`
	ExecutionID            uuid.UUID `json:"execution_id"`
	AttemptID              uuid.UUID `json:"attempt_id"`
	JobID                  uuid.UUID `json:"job_id"`
	LeaseID                uuid.UUID `json:"lease_id"`
	Generation             int64     `json:"generation"`
	PolicyEpoch            int64     `json:"policy_epoch"`
	RuntimeID              uuid.UUID `json:"runtime_id"`
	VersionID              uuid.UUID `json:"version_id"`
	ArtifactID             uuid.UUID `json:"artifact_id"`
	ActorType              string    `json:"actor_type"`
	ActorKeyID             uuid.UUID `json:"actor_key_id"`
	SubjectID              string    `json:"subject_id"`
	// ConfigurationSHA256 is the persisted configuration.content_hash. Runtime
	// separately recomputes management-canonical body/grants integrity.
	ConfigurationSHA256 string `json:"configuration_sha256"`
	GrantsSHA256        string `json:"grants_sha256"`
	PolicySHA256        string `json:"policy_sha256"`
	MaxCalls            int    `json:"max_calls"`
	MaxOutstanding      int    `json:"max_outstanding"`
	MaxRequestBytes     int    `json:"max_request_bytes"`
	MaxResponseBytes    int    `json:"max_response_bytes"`
}

func (Claims) String() string   { return "broker-capability-claims(REDACTED)" }
func (Claims) GoString() string { return "broker-capability-claims(REDACTED)" }

type Verifier interface {
	Verify(context.Context, string, time.Time) (Claims, error)
}
type Signer interface {
	Issue(context.Context, Claims, time.Time) (string, error)
}

// KeyPolicy is mandatory and independently validates current dedicated key
// qualification/revocation for issue or verify. No token selects a key source.
type KeyPolicy interface {
	Allow(context.Context, string, string) error
}
type Options struct {
	ActiveKeyID, Issuer string
	AllowedIssuers      []string
	PrivateKeys         map[string]ed25519.PrivateKey
	PublicKeys          map[string]ed25519.PublicKey
	Policy              KeyPolicy
}
type Ed25519 struct {
	active, issuer string
	issuers        map[string]bool
	private        map[string]ed25519.PrivateKey
	public         map[string]ed25519.PublicKey
	policy         KeyPolicy
}

var keyPattern = regexp.MustCompile(`^[A-Za-z0-9_-]{1,64}$`)
var actorPattern = regexp.MustCompile(`^[a-z][a-z0-9_]{0,31}$`)
var digestPattern = regexp.MustCompile(`^[0-9a-f]{64}$`)

func missing(v any) bool {
	if v == nil {
		return true
	}
	r := reflect.ValueOf(v)
	switch r.Kind() {
	case reflect.Pointer, reflect.Interface, reflect.Map, reflect.Func, reflect.Slice, reflect.Chan:
		return r.IsNil()
	}
	return false
}
func NewEd25519(o Options) (*Ed25519, error) {
	if missing(o.Policy) || len(o.Issuer) < 1 || len(o.Issuer) > 120 || len(o.AllowedIssuers) < 1 || len(o.AllowedIssuers) > 10 {
		return nil, ErrUnavailable
	}
	s := &Ed25519{active: o.ActiveKeyID, issuer: o.Issuer, issuers: map[string]bool{}, private: map[string]ed25519.PrivateKey{}, public: map[string]ed25519.PublicKey{}, policy: o.Policy}
	for _, i := range o.AllowedIssuers {
		if len(i) < 1 || len(i) > 120 || strings.ContainsRune(i, 0) {
			return nil, ErrInvalid
		}
		s.issuers[i] = true
	}
	if !s.issuers[o.Issuer] {
		return nil, ErrInvalid
	}
	for id, key := range o.PublicKeys {
		if !keyPattern.MatchString(id) || len(key) != ed25519.PublicKeySize {
			return nil, ErrInvalid
		}
		s.public[id] = bytes.Clone(key)
	}
	for id, key := range o.PrivateKeys {
		if !keyPattern.MatchString(id) || len(key) != ed25519.PrivateKeySize {
			return nil, ErrInvalid
		}
		pub := key.Public().(ed25519.PublicKey)
		if old := s.public[id]; old != nil && !bytes.Equal(old, pub) {
			return nil, ErrInvalid
		}
		s.private[id] = bytes.Clone(key)
		s.public[id] = bytes.Clone(pub)
	}
	if len(s.public) == 0 || (s.active != "" && (!keyPattern.MatchString(s.active) || s.private[s.active] == nil)) {
		return nil, ErrUnavailable
	}
	return s, nil
}
func Validate(c Claims, now time.Time) error {
	if now.IsZero() || c.Version != Version || c.Audience != Audience || !keyPattern.MatchString(c.KeyID) || len(c.Issuer) < 1 || len(c.Issuer) > 120 || strings.ContainsRune(c.Issuer, 0) || c.Pool != "execution" || !digestPattern.MatchString(c.CertificateFingerprint) || c.Environment != "development" && c.Environment != "production" || c.ConfigurationRevision < 1 || c.Generation < 1 || c.PolicyEpoch < 0 || !actorPattern.MatchString(c.ActorType) || !digestPattern.MatchString(c.ConfigurationSHA256) || !digestPattern.MatchString(c.GrantsSHA256) || !digestPattern.MatchString(c.PolicySHA256) {
		return ErrInvalid
	}
	for _, id := range []uuid.UUID{c.TokenID, c.WorkerID, c.ProjectID, c.FunctionID, c.DeploymentID, c.ConfigurationID, c.ExecutionID, c.AttemptID, c.JobID, c.LeaseID, c.RuntimeID, c.VersionID, c.ArtifactID} {
		if id == uuid.Nil {
			return ErrInvalid
		}
	}
	if c.IssuedAt.IsZero() || c.ExpiresAt.IsZero() || c.IssuedAt.After(now) || !c.ExpiresAt.After(now) || !c.ExpiresAt.After(c.IssuedAt) || c.ExpiresAt.Sub(c.IssuedAt) > time.Minute || c.IssuedAt.Location() != time.UTC || c.ExpiresAt.Location() != time.UTC {
		return ErrDenied
	}
	if c.ActorType == "application" {
		if c.ActorKeyID == uuid.Nil {
			return ErrInvalid
		}
	} else if c.ActorKeyID != uuid.Nil || c.SubjectID != "" {
		return ErrInvalid
	}
	if c.SubjectID != "" {
		if id, err := uuid.Parse(c.SubjectID); err != nil || id == uuid.Nil {
			return ErrInvalid
		}
	}
	if c.MaxCalls < 1 || c.MaxCalls > 100 || c.MaxOutstanding < 1 || c.MaxOutstanding > 8 || c.MaxRequestBytes < 1 || c.MaxRequestBytes > 64<<10 || c.MaxResponseBytes < 1 || c.MaxResponseBytes > 256<<10 {
		return ErrInvalid
	}
	return nil
}
func domain(raw []byte) []byte {
	return append([]byte("superso.functions.broker-capability-ed25519/1\x00"), raw...)
}
func (s *Ed25519) Issue(ctx context.Context, c Claims, now time.Time) (string, error) {
	if s == nil || s.private[s.active] == nil || missing(s.policy) || ctx.Err() != nil {
		return "", ErrUnavailable
	}
	c.Version = Version
	c.Audience = Audience
	c.Issuer = s.issuer
	c.KeyID = s.active
	c.IssuedAt = c.IssuedAt.UTC()
	c.ExpiresAt = c.ExpiresAt.UTC()
	if Validate(c, now) != nil {
		return "", ErrInvalid
	}
	if s.policy.Allow(ctx, s.active, "issue") != nil {
		return "", ErrUnavailable
	}
	raw, err := json.Marshal(c)
	if err != nil || len(raw) > 8<<10 {
		return "", ErrInvalid
	}
	defer clear(raw)
	signature := ed25519.Sign(s.private[s.active], domain(raw))
	if s.policy.Allow(ctx, s.active, "issue") != nil || ctx.Err() != nil {
		return "", ErrUnavailable
	}
	return "sfc1." + base64.RawURLEncoding.EncodeToString(raw) + "." + base64.RawURLEncoding.EncodeToString(signature), nil
}
func (s *Ed25519) Verify(ctx context.Context, token string, now time.Time) (Claims, error) {
	var c Claims
	if s == nil || missing(s.policy) || ctx.Err() != nil {
		return c, ErrUnavailable
	}
	if len(token) < 1 || len(token) > MaxTokenBytes {
		return c, ErrInvalid
	}
	p := strings.Split(token, ".")
	if len(p) != 3 || p[0] != "sfc1" {
		return c, ErrInvalid
	}
	raw, err := base64.RawURLEncoding.Strict().DecodeString(p[1])
	if err != nil || len(raw) > 8<<10 {
		return c, ErrInvalid
	}
	defer clear(raw)
	signature, err := base64.RawURLEncoding.Strict().DecodeString(p[2])
	if err != nil || len(signature) != ed25519.SignatureSize {
		return c, ErrInvalid
	}
	d := json.NewDecoder(bytes.NewReader(raw))
	d.DisallowUnknownFields()
	if d.Decode(&c) != nil {
		return Claims{}, ErrInvalid
	}
	canonical, err := json.Marshal(c)
	if err != nil || !bytes.Equal(raw, canonical) {
		return Claims{}, ErrInvalid
	}
	if Validate(c, now) != nil || !s.issuers[c.Issuer] {
		return Claims{}, ErrDenied
	}
	key := s.public[c.KeyID]
	if len(key) != ed25519.PublicKeySize || s.policy.Allow(ctx, c.KeyID, "verify") != nil {
		return Claims{}, ErrUnavailable
	}
	if !ed25519.Verify(key, domain(raw), signature) {
		return Claims{}, ErrDenied
	}
	if s.policy.Allow(ctx, c.KeyID, "verify") != nil || ctx.Err() != nil {
		return Claims{}, ErrUnavailable
	}
	return c, nil
}
