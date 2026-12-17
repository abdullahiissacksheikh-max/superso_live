package custody

import (
	"context"
	"database/sql"
	"errors"
	"reflect"
	"strings"

	"github.com/google/uuid"
	"superso.io/core/internal/modules/functions/accounting"
	"superso.io/core/internal/modules/functions/artifact"
	"superso.io/core/internal/modules/functions/artifactclosure"
	"superso.io/core/internal/modules/functions/buildplane"
)

// Artifacts publishes encrypted uncharged quarantine. Native terminal settlement
// alone charges the exact artifact ID; physical orphan holds survive rollback.
type Artifacts struct {
	DB      *sql.DB
	Objects *Objects
}

var _ artifactclosure.Publisher = (*Artifacts)(nil)

func (s *Artifacts) Database() *sql.DB {
	if s == nil {
		return nil
	}
	return s.DB
}
func artifactKey(sc accounting.Scope, o accounting.Object) string {
	return strings.Join([]string{"private", sc.ProjectID.String(), sc.Environment, "artifact", o.SHA256, o.ID.String()}, "/")
}
func (s *Artifacts) current(ctx context.Context, tx *sql.Tx, sc artifactclosure.Scope) error {
	if s == nil || s.DB == nil || s.Objects == nil || absent(s.Objects.Gateway) {
		return ErrUnavailable
	}
	return artifactclosure.CheckCurrent(ctx, tx, sc)
}

func (s *Artifacts) artifactSnapshot(ctx context.Context, tx *sql.Tx, scope artifactclosure.Scope, o accounting.Object) (accounting.Charge, error) {
	if e := s.current(ctx, tx, scope); e != nil {
		return accounting.Charge{}, e
	}
	sc := accounting.Scope{ProjectID: scope.Job.ProjectID, Environment: scope.Job.Environment}
	c, e := (accounting.Ledger{}).Inspect(ctx, tx, sc, o.ID)
	if e != nil || !reflect.DeepEqual(c.Object, o) || o.Kind != "artifact" || o.State != "quarantined" || o.StorageKey != artifactKey(sc, o) || c.State != "uncharged" || !c.Bytes.Valid || c.Bytes.Int64 != 0 {
		return accounting.Charge{}, ErrUnavailable
	}
	return c, nil
}
func (s *Artifacts) sourceSnapshot(ctx context.Context, tx *sql.Tx, scope artifactclosure.Scope) (accounting.Charge, error) {
	if e := s.current(ctx, tx, scope); e != nil {
		return accounting.Charge{}, e
	}
	if scope.Job.SourceObjectID == nil {
		return accounting.Charge{}, ErrUnavailable
	}
	sc := accounting.Scope{ProjectID: scope.Job.ProjectID, Environment: scope.Job.Environment}
	c, e := (accounting.Ledger{}).Inspect(ctx, tx, sc, *scope.Job.SourceObjectID)
	if e != nil || c.Object.Kind != "source" || c.Object.State != "verified" || c.State != "charged" || !c.Bytes.Valid || c.Bytes.Int64 != c.Object.SizeBytes {
		return accounting.Charge{}, ErrUnavailable
	}
	return c, nil
}
func (s *Artifacts) PublishArtifact(ctx context.Context, tx *sql.Tx, scope artifactclosure.Scope, raw []byte) (accounting.Object, error) {
	var out accounting.Object
	if len(raw) < 1 || len(raw) > artifact.MaxArtifactBytes {
		return out, ErrUnavailable
	}
	if e := s.current(ctx, tx, scope); e != nil {
		return out, e
	}
	sc := accounting.Scope{ProjectID: scope.Job.ProjectID, Environment: scope.Job.Environment}
	sha := digest(raw)
	var id uuid.UUID
	e := tx.QueryRowContext(ctx, `SELECT id FROM functions_objects WHERE project_id=$1 AND environment=$2 AND kind='artifact' AND sha256=$3 FOR UPDATE`, sc.ProjectID, sc.Environment, sha).Scan(&id)
	if e == nil {
		c, e := (accounting.Ledger{}).Inspect(ctx, tx, sc, id)
		if e != nil || c.State != "uncharged" || !c.Bytes.Valid || c.Bytes.Int64 != 0 || c.Object.State != "quarantined" || c.Object.SizeBytes != int64(len(raw)) {
			return out, ErrUnavailable
		}
		data, _, e := s.ReadArtifact(ctx, tx, scope, c.Object)
		defer clear(data)
		if e != nil || digest(data) != sha {
			return out, ErrUnavailable
		}
		return c.Object, nil
	}
	if !errors.Is(e, sql.ErrNoRows) {
		return out, ErrUnavailable
	}
	out = accounting.Object{ID: uuid.New(), Kind: "artifact", SHA256: sha, SizeBytes: int64(len(raw)), State: "quarantined"}
	out.StorageKey = artifactKey(sc, out)
	if e = (accounting.Ledger{}).InsertUncharged(ctx, tx, sc, out); e != nil {
		return accounting.Object{}, ErrUnavailable
	}
	before, e := s.artifactSnapshot(ctx, tx, scope, out)
	if e != nil {
		return accounting.Object{}, ErrUnavailable
	}
	if e = s.Objects.put(ctx, tx, objectSpec(sc, out), raw); e != nil {
		return accounting.Object{}, ErrUnavailable
	}
	after, e := s.artifactSnapshot(ctx, tx, scope, out)
	if e != nil || !reflect.DeepEqual(before, after) {
		return accounting.Object{}, ErrUnavailable
	}
	return out, nil
}
func (s *Artifacts) ReadArtifact(ctx context.Context, tx *sql.Tx, scope artifactclosure.Scope, o accounting.Object) ([]byte, buildplane.Signed, error) {
	before, e := s.artifactSnapshot(ctx, tx, scope, o)
	if e != nil {
		return nil, buildplane.Signed{}, e
	}
	sc := accounting.Scope{ProjectID: scope.Job.ProjectID, Environment: scope.Job.Environment}
	spec := objectSpec(sc, o)
	access := context.WithValue(ctx, accessKey{}, Access{tx, spec, "stat"})
	receipt, e := s.Objects.Gateway.Stat(access, spec)
	if e != nil || s.Objects.receipt(ctx, tx, receipt, spec) != nil {
		return nil, buildplane.Signed{}, ErrUnavailable
	}
	raw, e := s.Objects.open(ctx, tx, spec, artifact.MaxArtifactBytes)
	if e != nil {
		return nil, buildplane.Signed{}, ErrUnavailable
	}
	after, e := s.artifactSnapshot(ctx, tx, scope, o)
	if e != nil || !reflect.DeepEqual(before, after) {
		clear(raw)
		return nil, buildplane.Signed{}, ErrUnavailable
	}
	if s.Objects.receipt(ctx, tx, receipt, spec) != nil {
		clear(raw)
		return nil, buildplane.Signed{}, ErrUnavailable
	}
	return raw, receipt, nil
}
func (s *Artifacts) ReadSource(ctx context.Context, tx *sql.Tx, scope artifactclosure.Scope) ([]byte, error) {
	c, e := s.sourceSnapshot(ctx, tx, scope)
	if e != nil {
		return nil, e
	}
	sc := accounting.Scope{ProjectID: scope.Job.ProjectID, Environment: scope.Job.Environment}
	raw, e := s.Objects.open(ctx, tx, objectSpec(sc, c.Object), artifact.MaxSourceBytes)
	if e != nil {
		return nil, ErrUnavailable
	}
	after, e := s.sourceSnapshot(ctx, tx, scope)
	if e != nil || !reflect.DeepEqual(c, after) {
		clear(raw)
		return nil, ErrUnavailable
	}
	return raw, nil
}
