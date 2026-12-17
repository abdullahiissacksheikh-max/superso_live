package broker

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"reflect"
	"regexp"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/google/uuid"
	aiservice "superso.io/core/internal/modules/ai/service"
	authservice "superso.io/core/internal/modules/auth/service"
	"superso.io/core/internal/modules/functions/brokercap"
	fnruntime "superso.io/core/internal/modules/functions/runtime"
	"superso.io/core/internal/modules/functions/security"
	"superso.io/core/internal/modules/functions/workerengine"
)

type Runtime struct {
	// ExternalDocumentEvents permits only independently authorized external creates.
	ExternalDocumentEvents bool

	AuthSubject          AuthSubjectMetadataReader // optional PRIVATE candidate; public six unchanged
	DB                   *sql.DB
	Engine               *workerengine.Store
	Signer               brokercap.Signer
	Policy               BrokerPolicy
	Fingerprints         OperationFingerprints
	Results              ResponseCustody
	Database             Database
	Storage              FileMetadataService // optional; nil keeps metadata unavailable
	Realtime             RealtimePublisher   // optional; never defaults to a void broadcaster
	RealtimeMaxPerSecond int                 // mandatory positive operator cap for publish
	AI                   aiservice.AIService // optional; nil keeps ai.chat unavailable
}

var _ Service = (*Runtime)(nil)

func (s *Runtime) ready() bool {
	return s != nil && s.DB != nil && s.Engine != nil && s.Engine.DB == s.DB && !missingBrokerProvider(s.Engine.BrokerCapabilities) && !missingBrokerProvider(s.Signer) && !missingBrokerProvider(s.Policy) && !missingBrokerProvider(s.Fingerprints) && !missingBrokerProvider(s.Results) && s.Results.Database() == s.DB && !missingBrokerProvider(s.Database.Rules) && !missingBrokerProvider(s.Database.Documents)
}
func canonicalBrokerJSON(raw []byte, max int) (json.RawMessage, error) {
	if fnruntime.ValidateJSON(raw, max) != nil {
		return nil, security.ErrDenied
	}
	var v any
	d := json.NewDecoder(bytes.NewReader(raw))
	d.UseNumber()
	if d.Decode(&v) != nil {
		return nil, security.ErrDenied
	}
	b, err := json.Marshal(v)
	if err != nil || len(b) > max {
		return nil, security.ErrDenied
	}
	return b, nil
}

// ValidWireCall validates the canonical W09 DTO only; it grants no authority and
// does not enable later service adapters. Native providers remain mandatory.
func ValidWireCall(c Call) bool {
	if c.ExecutionID == uuid.Nil || c.AttemptID == uuid.Nil || c.OperationID == uuid.Nil || c.Generation < 1 || !utf8.ValidString(c.Resource) || utf8.RuneCountInString(c.Resource) > 200 {
		return false
	}
	a, err := security.ParseAction(c.Action, c.Resource)
	if err != nil || a.Service != c.Service || a.Resource != c.Resource {
		return false
	}
	raw, err := json.Marshal(c)
	if err != nil || len(raw) > 64<<10 {
		return false
	}
	var fields map[string]json.RawMessage
	if json.Unmarshal(c.Input, &fields) != nil || fields == nil {
		return false
	}
	switch c.Action {
	case "database.document.get", "database.document.delete", "storage.file.metadata":
		return len(fields) == 0
	case "ai.chat":
		// ai.chat requires a "messages" array; model/provider/temperature/max_tokens are optional.
		var msgs []json.RawMessage
		return fields["messages"] != nil && json.Unmarshal(fields["messages"], &msgs) == nil && len(msgs) > 0 && len(msgs) <= 50
	case "database.document.create", "database.document.update":
		var data map[string]json.RawMessage
		return len(fields) == 1 && fields["data"] != nil && json.Unmarshal(fields["data"], &data) == nil && data != nil && len(data) <= 100
	case "realtime.channel.publish":
		var event string
		parts := strings.Split(c.Resource, "/")
		return len(fields) == 2 && fields["data"] != nil && json.Unmarshal(fields["event"], &event) == nil && utf8.ValidString(event) && utf8.RuneCountInString(event) >= 1 && utf8.RuneCountInString(event) <= 100 && len(parts) == 3 && brokerChannel.MatchString(parts[2])
	}
	return false
}

var brokerChannel = regexp.MustCompile(`^[A-Za-z0-9_.:-]+$`)

func claimsFor(scope Scope, a loadedBrokerAuthority, now, expiry time.Time) brokercap.Claims {
	j, l, p := scope.Job, scope.Lease, scope.Peer
	key := uuid.Nil
	subject := ""
	if j.ActorKeyID != nil {
		key = *j.ActorKeyID
	}
	if j.SubjectID != nil {
		subject = *j.SubjectID
	}
	return brokercap.Claims{TokenID: uuid.New(), IssuedAt: now.UTC(), ExpiresAt: expiry.UTC(), WorkerID: p.ID, Pool: "execution", CertificateFingerprint: p.CertificateFingerprint, ProjectID: j.ProjectID, Environment: j.Environment, FunctionID: j.FunctionID, DeploymentID: *j.DeploymentID, ConfigurationID: *j.ConfigurationID, ConfigurationRevision: a.Revision, ExecutionID: *j.ExecutionID, AttemptID: *l.ExecutionAttemptID, JobID: j.ID, LeaseID: l.LeaseID, Generation: l.Generation, PolicyEpoch: j.PolicyEpoch, RuntimeID: j.RuntimeID, VersionID: *j.VersionID, ArtifactID: *j.ArtifactID, ActorType: j.ActorType, ActorKeyID: key, SubjectID: subject, ConfigurationSHA256: a.Hash, GrantsSHA256: a.GrantsHash, PolicySHA256: a.PolicyHash, MaxCalls: a.Policy.MaxCalls, MaxOutstanding: a.Policy.MaxOutstanding, MaxRequestBytes: a.Policy.MaxRequestBytes, MaxResponseBytes: a.Policy.MaxResponseBytes}
}
func (s *Runtime) Issue(ctx context.Context, p workerengine.Peer, id uuid.UUID, proof workerengine.Proof) (out Capability, retErr error) {
	defer func() {
		if retErr != nil {
			out = Capability{}
		}
	}()
	if !s.ready() {
		return out, security.ErrUnavailable
	}
	if p.Pool != "execution" {
		return out, security.ErrDenied
	}
	ctx, cancel := context.WithTimeout(ctx, time.Second)
	defer cancel()
	err := s.Engine.WithObjectAuthority(ctx, p, id, proof, func(ctx context.Context, tx *sql.Tx, j workerengine.Job, l workerengine.Lease) error {
		if j.Kind != "execution" || j.ExecutionID == nil || j.ConfigurationID == nil || j.DeploymentID == nil || j.VersionID == nil || j.ArtifactID == nil || l.ExecutionAttemptID == nil {
			return security.ErrDenied
		}
		scope := Scope{Peer: p, Job: j, Lease: l}
		a, err := s.authority(ctx, tx, scope)
		if err != nil {
			return err
		}
		var now, end time.Time
		if tx.QueryRowContext(ctx, `SELECT clock_timestamp(),least(j.deadline_at,j.lease_expires_at,l.lease_expires_at) FROM functions_jobs j JOIN functions_job_leases l ON l.id=j.lease_id AND l.job_id=j.id WHERE j.id=$1 AND l.id=$2`, j.ID, l.LeaseID).Scan(&now, &end) != nil {
			return security.ErrUnavailable
		}
		expiry := now.Add(time.Minute)
		if end.Before(expiry) {
			expiry = end
		}
		if !expiry.After(now) {
			return workerengine.ErrStale
		}
		c := claimsFor(scope, a, now, expiry)
		token, err := s.Signer.Issue(brokercap.WithTransaction(ctx, tx), c, now)
		if err != nil {
			return security.ErrUnavailable
		}
		// Signer key policy is a callback boundary, so recheck full current policy/body.
		after, err := s.authority(ctx, tx, scope)
		if err != nil || !reflect.DeepEqual(a, after) {
			return security.ErrUnavailable
		}
		out = Capability{Token: token, ExpiresAt: expiry.UTC(), PolicyEpoch: j.PolicyEpoch}
		return nil
	})
	if err != nil {
		return out, err
	}
	return out, nil
}
func claimsPolicy(c brokercap.Claims, a loadedBrokerAuthority) bool {
	return c.ConfigurationRevision == a.Revision && c.ConfigurationSHA256 == a.Hash && c.GrantsSHA256 == a.GrantsHash && c.PolicySHA256 == a.PolicyHash && c.MaxCalls == a.Policy.MaxCalls && c.MaxOutstanding == a.Policy.MaxOutstanding && c.MaxRequestBytes == a.Policy.MaxRequestBytes && c.MaxResponseBytes == a.Policy.MaxResponseBytes
}
func (s *Runtime) currentCall(ctx context.Context, tx *sql.Tx, p workerengine.Peer, j workerengine.Job, l workerengine.Lease, c brokercap.Claims, req Call) (Scope, loadedBrokerAuthority, Authority, int, error) {
	scope := Scope{Peer: p, Job: j, Lease: l, Claims: c}
	var empty loadedBrokerAuthority
	if req.ExecutionID != c.ExecutionID || req.AttemptID != c.AttemptID || req.Generation != c.Generation {
		return scope, empty, Authority{}, 0, security.ErrDenied
	}
	if req.Service == "auth" {
		if req.Action != authSubjectAction || req.Resource != authSubjectResource || !authSubjectInput(req.Input, 64<<10) {
			return scope, empty, Authority{}, 0, security.ErrDenied
		}
		if missingBrokerProvider(s.AuthSubject) || s.AuthSubject.Database() != s.DB {
			return scope, empty, Authority{}, 0, security.ErrUnavailable
		}
		if j.ActorType != "application" || j.ActorKeyID == nil || j.SubjectID == nil || *j.SubjectID == "" {
			return scope, empty, Authority{}, 0, security.ErrActorRequired
		}
	}
	a, err := s.authority(ctx, tx, scope)
	if err != nil {
		return scope, a, Authority{}, 0, err
	}
	if !claimsPolicy(c, a) {
		return scope, a, Authority{}, 0, security.ErrDenied
	}
	var auth Authority
	var maxBytes int
	if req.Service == "auth" {
		auth, maxBytes, err = a.authorizeAuthSubjectCandidate(req, c.SubjectID, 0)
	} else {
		auth, maxBytes, err = a.authorize(req, c.SubjectID, 0)
	}
	auth.ProjectID = j.ProjectID
	if err != nil {
		return scope, a, auth, 0, err
	}
	raw, _ := json.Marshal(req)
	if len(raw) > a.Policy.MaxRequestBytes || len(req.Input) > maxBytes {
		return scope, a, auth, 0, security.ErrDenied
	}
	if maxBytes > a.Policy.MaxResponseBytes {
		maxBytes = a.Policy.MaxResponseBytes
	}
	if req.Service == "auth" && maxBytes > authSubjectMaxBytes {
		maxBytes = authSubjectMaxBytes
	}
	scope.MaxResponseBytes = int64(maxBytes)
	if req.Service == "auth" {
		hash, e := s.checkAuthSubject(ctx, tx, scope, auth)
		if e != nil {
			return scope, a, auth, 0, e
		}
		scope.NativePolicySHA256 = hash
	}
	if req.Service == "storage" {
		if missingBrokerProvider(s.Storage) || s.Storage.MetadataDatabase() != s.DB {
			return scope, a, auth, 0, security.ErrUnavailable
		}
		parts := strings.Split(req.Resource, "/")
		if len(parts) != 3 {
			return scope, a, auth, 0, security.ErrDenied
		}
		id, err := uuid.Parse(parts[2])
		if err != nil || s.Storage.CheckFileMetadataAccess(ctx, tx, id, j.ProjectID, maxBytes) != nil {
			return scope, a, auth, 0, security.ErrDenied
		}
	}
	if req.Service == "realtime" {
		if missingBrokerProvider(s.Realtime) || s.Realtime.RealtimeDatabase() != s.DB || s.RealtimeMaxPerSecond < 1 || s.RealtimeMaxPerSecond > 1000 {
			return scope, a, auth, 0, security.ErrUnavailable
		}
		limit := maxBytes
		if limit > 64<<10 {
			limit = 64 << 10
		}
		domain := Realtime{Publisher: s.Realtime, MaxBytes: limit, MaxPerSecond: s.RealtimeMaxPerSecond}
		policy, err := domain.Check(ctx, tx, auth, Request{OperationID: req.OperationID, Action: req.Action, Resource: req.Resource, Input: req.Input})
		if err != nil || policy.Environment != j.Environment {
			return scope, a, auth, 0, security.ErrUnavailable
		}
		raw, err := json.Marshal(struct {
			Policy       any
			OperatorRate int
		}{policy, s.RealtimeMaxPerSecond})
		if err != nil {
			return scope, a, auth, 0, security.ErrUnavailable
		}
		scope.NativePolicySHA256 = brokerDigest(raw)
	}
	return scope, a, auth, maxBytes, nil
}
func (s *Runtime) Call(ctx context.Context, p workerengine.Peer, token string, req Call) (out Result, retErr error) {
	defer func() {
		if retErr != nil {
			clear(out.Output)
			out = Result{}
		}
	}()
	if !s.ready() {
		return out, security.ErrUnavailable
	}
	if p.Pool != "execution" {
		return out, security.ErrDenied
	}
	// Guard before operation reservation or EnsureDefault can mutate native
	// state. No guest role, including service mode, proves event ancestry.
	if s.ExternalDocumentEvents && req.Action == "database.document.create" {
		return out, security.ErrDenied
	}
	if !ValidWireCall(req) {
		return out, security.ErrDenied
	}
	if req.Service != "database" && req.Service != "storage" && req.Service != "realtime" && req.Service != "ai" {
		return out, security.ErrUnavailable
	}
	if req.Service == "ai" && missingBrokerProvider(s.AI) {
		return out, security.ErrUnavailable
	}
	if req.Service == "storage" && (missingBrokerProvider(s.Storage) || s.Storage.MetadataDatabase() != s.DB) {
		return out, security.ErrUnavailable
	}
	if req.Service == "realtime" && (missingBrokerProvider(s.Realtime) || s.Realtime.RealtimeDatabase() != s.DB || s.RealtimeMaxPerSecond < 1 || s.RealtimeMaxPerSecond > 1000) {
		return out, security.ErrUnavailable
	}
	return s.callNativeAction(ctx, p, token, req)
}

// callNativeAction is shared native machinery AFTER the public six-action gate
// or the private fixed Auth candidate gate. It exposes no new public action.
func (s *Runtime) callNativeAction(ctx context.Context, p workerengine.Peer, token string, req Call) (out Result, retErr error) {
	defer func() {
		if retErr != nil {
			clear(out.Output)
			out = Result{}
		}
	}()
	if !s.ready() {
		return out, security.ErrUnavailable
	}
	if p.Pool != "execution" {
		return out, security.ErrDenied
	}
	input, err := canonicalBrokerJSON(req.Input, 64<<10)
	if err != nil {
		return out, err
	}
	defer clear(input)
	req.Input = input
	var scope Scope
	var auth Authority
	err = s.Engine.WithCapabilityAuthority(ctx, p, token, func(ctx context.Context, tx *sql.Tx, j workerengine.Job, l workerengine.Lease, c brokercap.Claims) error {
		var e error
		scope, _, auth, _, e = s.currentCall(ctx, tx, p, j, l, c, req)
		return e
	})
	if err != nil {
		return out, err
	}
	// No Core lock remains while native Rules or Documents use their own pool.
	bounded, cancel := context.WithDeadline(ctx, scope.Claims.ExpiresAt)
	defer cancel()
	guard := &nativeOperationGuard{runtime: s, peer: p, token: token, request: req}
	r := Request{OperationID: req.OperationID, Action: req.Action, Resource: req.Resource, Input: req.Input}
	var result json.RawMessage
	if req.Service == "auth" {
		result, err = (AuthMetadata{Guard: guard, MaxBytes: int(scope.MaxResponseBytes), read: func(ctx context.Context) (authservice.FunctionsSubjectMetadata, error) {
			return s.readAuthSubject(ctx, p, token, req)
		}}).Call(bounded, auth, r)
	} else if req.Service == "storage" {
		result, err = (Storage{Files: s.Storage, Guard: guard, MaxBytes: int(scope.MaxResponseBytes)}).Call(bounded, auth, r)
	} else if req.Service == "realtime" {
		limit := int(scope.MaxResponseBytes)
		if limit > 64<<10 {
			limit = 64 << 10
		}
		result, err = (Realtime{Publisher: s.Realtime, Guard: guard, MaxBytes: limit, MaxPerSecond: s.RealtimeMaxPerSecond}).Call(bounded, auth, r)
	} else if req.Service == "ai" {
		result, err = (AIBroker{AI: s.AI, Guard: guard, MaxBytes: int(scope.MaxResponseBytes)}).Call(bounded, auth, r)
	} else {
		db := s.Database
		db.Guard = guard
		result, err = db.Call(bounded, auth, r)
	}
	if err != nil {
		return out, err
	}
	out = Result{OperationID: req.OperationID, Output: result}
	return out, nil
}
func nativeRuleOperation(action string) string {
	return map[string]string{"database.document.get": "read", "database.document.create": "create", "database.document.update": "update", "database.document.delete": "delete"}[action]
}
func (s *Runtime) authorizeReplayRule(ctx context.Context, a Authority, r Request, maxBytes int) error {
	if r.Action == "ai.chat" {
		// No native resource rule exists; the grant and policy layers were
		// already rechecked, and a replay spends nothing.
		return nil
	}
	if r.Action == "realtime.channel.publish" {
		if maxBytes > 64<<10 {
			maxBytes = 64 << 10
		}
		_, err := (Realtime{Publisher: s.Realtime, MaxBytes: maxBytes, MaxPerSecond: s.RealtimeMaxPerSecond}).standaloneCheck(ctx, a, r)
		return err
	}
	if r.Action == "storage.file.metadata" {
		// Recheck current native file/bucket authorization outside Core locks.
		// The encrypted original result, not this fresh projection, is replayed.
		_, err := (Storage{Files: s.Storage, MaxBytes: maxBytes}).current(ctx, a, r)
		return err
	}
	parts := strings.Split(r.Resource, "/")
	if len(parts) != 5 {
		return security.ErrDenied
	}
	var subject *string
	if a.Mode == "caller" && a.SubjectID != "" {
		v := a.SubjectID
		subject = &v
	}
	ok, err := s.Database.Rules.Evaluate(ctx, a.ProjectID, parts[2], nativeRuleOperation(r.Action), subject)
	if err != nil || !ok {
		return security.ErrDenied
	}
	return nil
}
