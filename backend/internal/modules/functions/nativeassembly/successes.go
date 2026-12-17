package nativeassembly

import (
	"context"
	"database/sql"
	"encoding/hex"
	"github.com/google/uuid"
	"reflect"
	"superso.io/core/internal/modules/functions/artifactclosure"
	"superso.io/core/internal/modules/functions/workerengine"
)

// SuccessesMux never grants authority. Native engine must call it inside its
// current original-claim transaction, before its own exact charge/terminal CAS.
// Its immutable targets cannot be changed after construction.
type SuccessesMux struct {
	db                          *sql.DB
	build, execution, readiness DBSuccesses
}

func NewSuccessesMux(db *sql.DB, build, execution, readiness DBSuccesses) (*SuccessesMux, error) {
	if db == nil || missing(build) || missing(execution) || build.Database() != db || execution.Database() != db {
		return nil, workerengine.ErrUnavailable
	}
	if !missing(readiness) && readiness.Database() != db {
		return nil, workerengine.ErrUnavailable
	}
	// Typed-nil optional provider is invalid configuration, not an absent default.
	if readiness != nil && missing(readiness) {
		return nil, workerengine.ErrUnavailable
	}
	return &SuccessesMux{db, build, execution, readiness}, nil
}
func (s *SuccessesMux) Commit(ctx context.Context, tx *sql.Tx, p workerengine.Peer, j workerengine.Job, l workerengine.Lease, f workerengine.Finish) (workerengine.SuccessAccounting, error) {
	empty := workerengine.SuccessAccounting{}
	if s == nil || s.db == nil || ctx == nil || ctx.Err() != nil || tx == nil || p.ID == uuid.Nil || p.Pool != j.Kind || !digest(p.CertificateFingerprint) || j.ID == uuid.Nil || j.ProjectID == uuid.Nil || j.FunctionID == uuid.Nil || j.ResourceID == uuid.Nil || j.PolicyEpoch < 0 || (j.Environment != "development" && j.Environment != "production") || l.JobID != j.ID || l.Kind != j.Kind || l.ProjectID != j.ProjectID || l.Environment != j.Environment || l.FunctionID != j.FunctionID || l.ResourceID != j.ResourceID || l.LeaseID == uuid.Nil || l.Generation < 1 || len(l.LeaseToken) < 32 || len(l.LeaseToken) > 256 || f.Kind != j.Kind || f.Outcome != "succeeded" || f.LeaseID != l.LeaseID || f.Generation != l.Generation || f.LeaseToken != l.LeaseToken || j.DeadlineAt.IsZero() || !l.DeadlineAt.Equal(j.DeadlineAt) {
		return empty, workerengine.ErrUnavailable
	}
	var target DBSuccesses
	switch j.Kind {
	case "build":
		if j.BuildID == nil || *j.BuildID != j.ResourceID || j.ExecutionID != nil || l.ExecutionAttemptID != nil {
			return empty, workerengine.ErrUnavailable
		}
		target = s.build
	case "execution":
		if j.ExecutionID == nil || *j.ExecutionID != j.ResourceID || l.ExecutionAttemptID == nil || *l.ExecutionAttemptID == uuid.Nil || !matchesDeploymentArtifact(j, l) {
			return empty, workerengine.ErrUnavailable
		}
		target = s.execution
	case "readiness":
		if j.DeploymentID == nil || *j.DeploymentID != j.ResourceID || j.ExecutionID != nil || !matchesDeploymentArtifact(j, l) || l.ExecutionAttemptID != nil {
			return empty, workerengine.ErrUnavailable
		}
		target = s.readiness
	default:
		return empty, workerengine.ErrUnavailable
	}
	if missing(target) || target.Database() != s.db {
		return empty, workerengine.ErrUnavailable
	}
	// Exactly one adapter, same arguments/transaction; no ledger write here.
	out, err := target.Commit(ctx, tx, p, j, l, f)
	if err != nil {
		return empty, err
	}
	// Keep terminal accounting's kind-specific result contract even when an
	// explicitly provided readiness adapter returns an inappropriate projection.
	if out.NewStorageBytes != 0 {
		return empty, workerengine.ErrUnavailable
	}
	switch j.Kind {
	case "build":
		if out.VersionID == nil || *out.VersionID == uuid.Nil || out.ResultObjectID != nil || f.ArtifactID == nil || len(out.StorageObjectIDs) != 1 || out.StorageObjectIDs[0] != *f.ArtifactID {
			return empty, workerengine.ErrUnavailable
		}
	case "execution":
		if out.ResultObjectID == nil || *out.ResultObjectID == uuid.Nil || out.VersionID != nil || len(out.StorageObjectIDs) != 1 || out.StorageObjectIDs[0] != *out.ResultObjectID {
			return empty, workerengine.ErrUnavailable
		}
	case "readiness":
		if out.VersionID != nil || out.ResultObjectID != nil || len(out.StorageObjectIDs) != 0 {
			return empty, workerengine.ErrUnavailable
		}
	}
	return out, nil
}
func missing(v any) bool {
	if v == nil {
		return true
	}
	r := reflect.ValueOf(v)
	switch r.Kind() {
	case reflect.Pointer, reflect.Interface, reflect.Func, reflect.Map, reflect.Slice, reflect.Chan:
		return r.IsNil()
	}
	return false
}
func digest(s string) bool {
	if len(s) != 64 {
		return false
	}
	b, e := hex.DecodeString(s)
	return e == nil && hex.EncodeToString(b) == s
}

// Build wrapper adds only database identity to the actual native adapter.
type buildSuccesses struct{ *artifactclosure.Store }

func (s buildSuccesses) Database() *sql.DB {
	if s.Store == nil {
		return nil
	}
	return s.Store.DB
}

// Execution and readiness jobs carry their artifact's source build in the
// sealed claim. The engine verifies the signed deployment and current job.
// Match the hydrated lineage against the lease without treating it as a
// build job or stripping fields from the proof passed to the adapter.
func matchesDeploymentArtifact(j workerengine.Job, l workerengine.Lease) bool {
	for _, id := range []*uuid.UUID{j.DeploymentID, j.BuildID, j.SourceID, j.VersionID, j.ArtifactID, j.ConfigurationID, l.SourceID, l.ArtifactID} {
		if id == nil || *id == uuid.Nil {
			return false
		}
	}
	return *j.SourceID == *l.SourceID && *j.ArtifactID == *l.ArtifactID &&
		j.RuntimeID != uuid.Nil && j.RuntimeKey != "" && j.Runtime.ID == j.RuntimeKey && j.Runtime.Status == "qualified"
}
