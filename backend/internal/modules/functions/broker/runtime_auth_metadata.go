package broker

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"reflect"

	"github.com/google/uuid"
	keypolicy "superso.io/core/internal/modules/apikey/policy"
	authservice "superso.io/core/internal/modules/auth/service"
	"superso.io/core/internal/modules/functions/brokercap"
	"superso.io/core/internal/modules/functions/security"
	"superso.io/core/internal/modules/functions/workerengine"
)

type AuthSubjectMetadataReader = authservice.FunctionsSubjectMetadataReader

func (s *Runtime) authSubjectScope(scope Scope, a Authority) (authservice.FunctionsSubjectScope, error) {
	j, c := scope.Job, scope.Claims
	if j.Kind != "execution" || scope.Peer.Pool != "execution" || j.ActorType != "application" || c.ActorType != "application" || j.ActorKeyID == nil || *j.ActorKeyID == uuid.Nil || *j.ActorKeyID != c.ActorKeyID || j.SubjectID == nil || *j.SubjectID == "" || *j.SubjectID != c.SubjectID || a.SubjectID != c.SubjectID || a.Mode != "caller" || a.ProjectID != j.ProjectID || c.ProjectID != j.ProjectID || c.Environment != j.Environment {
		return authservice.FunctionsSubjectScope{}, security.ErrActorRequired
	}
	user, e := uuid.Parse(c.SubjectID)
	if e != nil || user == uuid.Nil {
		return authservice.FunctionsSubjectScope{}, security.ErrActorRequired
	}
	return authservice.FunctionsSubjectScope{ProjectID: j.ProjectID, KeyID: *j.ActorKeyID, SubjectID: user, Environment: j.Environment, ActorType: j.ActorType, Mode: a.Mode}, nil
}

// currentAuthKey uses the ACTUAL native hierarchy. No raw key/hash/credential is
// read. No original HTTP IP/origin evidence is retained, so nonempty lists DENY.
func currentAuthKey(ctx context.Context, tx *sql.Tx, scope authservice.FunctionsSubjectScope) (string, error) {
	if ctx == nil || ctx.Err() != nil || tx == nil || scope.ProjectID == uuid.Nil || scope.KeyID == uuid.Nil {
		return "", security.ErrUnavailable
	}
	var permissions []byte
	var hash sql.NullString
	var unrestricted bool
	e := tx.QueryRowContext(ctx, `SELECT CASE WHEN octet_length(k.permissions::text)<=32768 THEN k.permissions ELSE NULL END,
 (k.allowed_domains IS NULL OR k.allowed_domains IN ('null'::jsonb,'[]'::jsonb)) AND (k.allowed_ips IS NULL OR k.allowed_ips IN ('null'::jsonb,'[]'::jsonb)),
 CASE WHEN octet_length(k.permissions::text)<=32768 AND (k.allowed_domains IS NULL OR k.allowed_domains IN ('null'::jsonb,'[]'::jsonb)) AND (k.allowed_ips IS NULL OR k.allowed_ips IN ('null'::jsonb,'[]'::jsonb)) THEN encode(sha256(convert_to(jsonb_build_array(k.id,k.project_id,k.permissions,k.is_active,k.trusted_server,k.expires_at,k.allowed_domains,k.allowed_ips,p.environment,p.status,p.is_archived)::text,'UTF8')),'hex') ELSE NULL END
 FROM api_keys k JOIN projects p ON p.id=k.project_id WHERE k.id=$1 AND k.project_id=$2 AND k.is_active AND (k.expires_at IS NULL OR isfinite(k.expires_at) AND k.expires_at>clock_timestamp()) AND p.environment::text=$3 AND p.status='active' AND NOT p.is_archived AND NOT EXISTS(SELECT 1 FROM functions_operations WHERE project_id=p.id AND kind='internal_project_delete') FOR SHARE OF k,p`, scope.KeyID, scope.ProjectID, scope.Environment).Scan(&permissions, &unrestricted, &hash)
	if e != nil {
		if errors.Is(e, sql.ErrNoRows) {
			return "", security.ErrDenied
		}
		return "", security.ErrUnavailable
	}
	if !unrestricted || !hash.Valid || !brokerSHA(hash.String) {
		return "", security.ErrDenied
	}
	var perms []string
	if json.Unmarshal(permissions, &perms) != nil {
		return "", security.ErrUnavailable
	}
	if !keypolicy.HasPermission(perms, "read") {
		return "", security.ErrDenied
	}
	return hash.String, nil
}
func (s *Runtime) checkAuthSubject(ctx context.Context, tx *sql.Tx, scope Scope, a Authority) (string, error) {
	if s == nil || s.DB == nil || missingBrokerProvider(s.AuthSubject) || s.AuthSubject.Database() != s.DB {
		return "", security.ErrUnavailable
	}
	native, e := s.authSubjectScope(scope, a)
	if e != nil {
		return "", e
	}
	before, e := currentAuthKey(ctx, tx, native)
	if e != nil {
		return "", e
	}
	subject, e := s.AuthSubject.SnapshotFunctionsSubject(ctx, tx, native)
	if e != nil {
		return "", authSubjectNativeError(e)
	}
	if !brokerSHA(subject) {
		return "", security.ErrUnavailable
	}
	after, e := currentAuthKey(ctx, tx, native)
	if e != nil || before != after {
		return "", security.ErrUnavailable
	}
	body, _ := json.Marshal(struct{ KeyPolicySHA, SubjectPolicySHA string }{before, subject})
	return brokerDigest(body), nil
}

// readAuthSubject is called ONLY with no existing Core locks. The actual native
// capability helper supplies the current original scope and owned transaction.
func (s *Runtime) readAuthSubject(ctx context.Context, p workerengine.Peer, token string, req Call) (out authservice.FunctionsSubjectMetadata, retErr error) {
	defer func() {
		if retErr != nil {
			out = authservice.FunctionsSubjectMetadata{}
		}
	}()
	if !s.ready() || missingBrokerProvider(s.AuthSubject) || s.AuthSubject.Database() != s.DB || req.Service != "auth" || req.Action != authSubjectAction || req.Resource != authSubjectResource {
		return out, security.ErrUnavailable
	}
	err := s.Engine.WithCapabilityAuthority(ctx, p, token, func(ctx context.Context, tx *sql.Tx, j workerengine.Job, l workerengine.Lease, c brokercap.Claims) error {
		scope, beforeAuthority, a, beforeMax, e := s.currentCall(ctx, tx, p, j, l, c, req)
		if e != nil {
			return e
		}
		native, e := s.authSubjectScope(scope, a)
		if e != nil {
			return e
		}
		row, e := s.AuthSubject.ReadFunctionsSubject(ctx, tx, native)
		if e != nil {
			return authSubjectNativeError(e)
		}
		if row.ID != native.SubjectID || !authSubjectAlias(row.PublicID) {
			return security.ErrDenied
		}
		detached := row
		if row.PublicID != nil {
			value := *row.PublicID
			detached.PublicID = &value
		}
		afterScope, afterAuthority, afterA, afterMax, e := s.currentCall(ctx, tx, p, j, l, c, req)
		if e != nil || !reflect.DeepEqual(afterScope, scope) || !reflect.DeepEqual(afterAuthority, beforeAuthority) || !reflect.DeepEqual(afterA, a) || afterMax != beforeMax {
			return security.ErrUnavailable
		}
		out = detached
		return nil
	})
	return out, err
}
func (g *nativeOperationGuard) authReplayEligibility(ctx context.Context) error {
	s, r := g.runtime, g.request
	return s.Engine.WithCapabilityAuthority(ctx, g.peer, g.token, func(ctx context.Context, tx *sql.Tx, j workerengine.Job, l workerengine.Lease, c brokercap.Claims) error {
		_, _, _, _, e := s.currentCall(ctx, tx, g.peer, j, l, c, r)
		return e
	})
}

// callAuthSubjectCandidate is PRIVATE and UNREGISTERED. Ordinary Runtime.Call
// and global wire/parser allowlists remain the canonical six. Tests of this path
// do not constitute public admission/SDK or qualified-host/runtime acceptance.
func (s *Runtime) callAuthSubjectCandidate(ctx context.Context, p workerengine.Peer, token string, r Call) (Result, error) {
	if ctx == nil || ctx.Err() != nil {
		return Result{}, security.ErrUnavailable
	}
	if r.Service != "auth" || r.Action != authSubjectAction || r.Resource != authSubjectResource || r.ExecutionID == uuid.Nil || r.AttemptID == uuid.Nil || r.OperationID == uuid.Nil || r.Generation < 1 || !authSubjectInput(r.Input, 64<<10) {
		return Result{}, security.ErrDenied
	}
	if s == nil || missingBrokerProvider(s.AuthSubject) || s.AuthSubject.Database() != s.DB {
		return Result{}, security.ErrUnavailable
	}
	return s.callNativeAction(ctx, p, token, r)
}

func authSubjectNativeError(e error) error {
	if errors.Is(e, authservice.ErrFunctionsSubjectDenied) {
		return security.ErrDenied
	}
	return security.ErrUnavailable
}
