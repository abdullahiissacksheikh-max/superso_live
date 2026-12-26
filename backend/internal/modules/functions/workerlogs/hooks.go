package workerlogs

import (
	"bytes"
	"context"
	"database/sql"
	"reflect"

	"superso.io/core/internal/modules/functions/accounting"
	"superso.io/core/internal/modules/functions/buildplane"
)

func detached[T any](p *T) *T {
	if p == nil {
		return nil
	}
	v := *p
	return &v
}

// Every hook receives its own snapshot, never the original immutable locals or
// another hook's snapshot. Keep all reference-bearing fields explicit as the
// native DTO evolves; the profile currently contains only value fields.
func cloneScope(s Scope) Scope {
	j := &s.Job
	if j.BuildProfile != nil {
		value := buildplane.CloneRecordedBuildProfile(*j.BuildProfile)
		j.BuildProfile = &value
	}
	j.ActorKeyID = detached(j.ActorKeyID)
	j.SubjectID = detached(j.SubjectID)
	j.SourceObjectID = detached(j.SourceObjectID)
	j.VersionID = detached(j.VersionID)
	j.ExecutionID = detached(j.ExecutionID)
	j.DeploymentID = detached(j.DeploymentID)
	j.BuildID = detached(j.BuildID)
	j.SourceID = detached(j.SourceID)
	j.ArtifactID = detached(j.ArtifactID)
	j.ConfigurationID = detached(j.ConfigurationID)
	j.ReadinessProfile = detached(j.ReadinessProfile)
	j.Runtime.Capabilities = bytes.Clone(j.Runtime.Capabilities)
	j.WorkerCapabilities = bytes.Clone(j.WorkerCapabilities)
	s.Lease.ArtifactID = detached(s.Lease.ArtifactID)
	s.Lease.SourceID = detached(s.Lease.SourceID)
	s.Lease.ExecutionAttemptID = detached(s.Lease.ExecutionAttemptID)
	return s
}
func cloneObject(o accounting.Object) accounting.Object {
	o.ManifestSHA256 = detached(o.ManifestSHA256)
	o.SigningKeyID = detached(o.SigningKeyID)
	return o
}

func (s *Store) redact(ctx context.Context, tx *sql.Tx, scope Scope, content string) error {
	input := cloneScope(scope)
	raw := []byte(content)
	defer clear(raw)
	e := s.Redactor.Validate(ctx, tx, input, raw)
	if e != nil || !reflect.DeepEqual(input, scope) || string(raw) != content {
		return ErrUnavailable
	}
	return nil
}
func (s *Store) verify(ctx context.Context, tx *sql.Tx, scope Scope, o accounting.Object, fresh bool) error {
	input := cloneScope(scope)
	object := cloneObject(o)
	// Only the exact uncharged result of this transaction's successful PublishLog
	// may use receipt-based verification. Dedup and replay always open committed bytes.
	verify := s.Publisher.VerifyLog
	if v, ok := s.Publisher.(interface {
		VerifyNewLog(context.Context, *sql.Tx, Scope, accounting.Object) error
	}); fresh && ok {
		verify = v.VerifyNewLog
	}
	e := verify(ctx, tx, input, object)
	if e != nil || !reflect.DeepEqual(input, scope) || !reflect.DeepEqual(object, o) {
		return ErrUnavailable
	}
	return nil
}
func (s *Store) publish(ctx context.Context, tx *sql.Tx, scope Scope, content string) (accounting.Object, error) {
	input := cloneScope(scope)
	raw := []byte(content)
	defer clear(raw)
	o, e := s.Publisher.PublishLog(ctx, tx, input, raw)
	if e != nil || !reflect.DeepEqual(input, scope) || string(raw) != content {
		return accounting.Object{}, ErrUnavailable
	}
	return cloneObject(o), nil
}
