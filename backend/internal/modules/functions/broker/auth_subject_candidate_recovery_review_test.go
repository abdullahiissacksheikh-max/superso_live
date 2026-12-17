package broker

import (
	"context"
	"database/sql"
	"errors"
	"testing"

	"github.com/google/uuid"
	authservice "superso.io/core/internal/modules/auth/service"
	"superso.io/core/internal/modules/functions/management"
	"superso.io/core/internal/modules/functions/security"
)

type recoveryAuthKeyMutationReader struct {
	AuthSubjectMetadataReader
	key uuid.UUID
}

func (r recoveryAuthKeyMutationReader) SnapshotFunctionsSubject(ctx context.Context, tx *sql.Tx, scope authservice.FunctionsSubjectScope) (string, error) {
	hash, err := r.AuthSubjectMetadataReader.SnapshotFunctionsSubject(ctx, tx, scope)
	if err == nil {
		_, err = tx.ExecContext(ctx, `UPDATE api_keys SET permissions='["functions:invoke"]' WHERE id=$1`, r.key)
	}
	return hash, err
}

func TestAuthSubjectCandidateRecoveryNativeSnapshotCannotDropCurrentReadPolicy(t *testing.T) {
	f := newAuthNativeFixture(t)
	f.r.AuthSubject = recoveryAuthKeyMutationReader{f.r.AuthSubject, f.key}
	tx, err := f.db.Begin()
	if err != nil {
		t.Fatal(err)
	}
	defer tx.Rollback()
	hash, err := f.r.checkAuthSubject(context.Background(), tx, f.s, f.a)
	if !errors.Is(err, security.ErrUnavailable) || hash != "" {
		t.Fatal("metadata callback changed native read permission without denial", err)
	}
	if err := tx.Rollback(); err != nil {
		t.Fatal(err)
	}
	var original bool
	if err := f.db.QueryRow(`SELECT permissions='["write","functions:invoke"]'::jsonb FROM api_keys WHERE id=$1`, f.key).Scan(&original); err != nil || !original {
		t.Fatal("caller rollback did not preserve native key policy", original, err)
	}
	// Scope/lease authentication remains SIMULATED exactly as in the author
	// component fixture. This is not a real Engine/cipher operation pipeline.
}

func TestAuthSubjectCandidateRecoveryEveryLayerNarrowsBytesAndCalls(t *testing.T) {
	for index, name := range []string{"configuration", "project", "environment", "admitted", "current"} {
		t.Run(name, func(t *testing.T) {
			grant := management.Grant{Service: "auth", Actions: []string{authSubjectAction}, Resources: []string{authSubjectResource}, Mode: "caller", MaxCalls: 10, Limits: management.GrantLimits{MaxBytes: 512}}
			a := loadedBrokerAuthority{Config: management.ConfigurationCreate{Grants: []management.Grant{grant}}, Policy: PolicySnapshot{Project: []management.Grant{grant}, Environment: []management.Grant{grant}, Admitted: []management.Grant{grant}, Current: []management.Grant{grant}}}
			layers := []*[]management.Grant{&a.Config.Grants, &a.Policy.Project, &a.Policy.Environment, &a.Policy.Admitted, &a.Policy.Current}
			(*layers[index])[0].Limits.MaxBytes = 79
			(*layers[index])[0].MaxCalls = 2
			req := Call{Service: "auth", Action: authSubjectAction, Resource: authSubjectResource, Input: []byte(`{}`)}
			if _, max, err := a.authorizeAuthSubjectCandidate(req, uuid.NewString(), 1); err != nil || max != 79 {
				t.Fatal("positive layer byte/call ceiling was widened", max, err)
			}
			if _, _, err := a.authorizeAuthSubjectCandidate(req, uuid.NewString(), 2); err == nil {
				t.Fatal("one layer cumulative call ceiling was ignored")
			}
			(*layers[index])[0].Limits.MaxBytes = 0
			if _, _, err := a.authorizeAuthSubjectCandidate(req, uuid.NewString(), 0); err == nil {
				t.Fatal("one layer zero-byte deny became unlimited")
			}
		})
	}
}
