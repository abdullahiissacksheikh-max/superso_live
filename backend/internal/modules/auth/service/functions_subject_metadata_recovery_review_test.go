package service

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"testing"

	"github.com/google/uuid"
)

func TestFunctionsSubjectNativeRecoveryPrivateFieldsDoNotEnterProjectionOrSnapshot(t *testing.T) {
	f := newFunctionsSubjectFixture(t)
	f.withTx(t, func(ctx context.Context, tx *sql.Tx) {
		before, err := f.reader.ReadFunctionsSubject(ctx, tx, f.scope)
		if err != nil {
			t.Fatal(err)
		}
		snapshot, err := f.reader.SnapshotFunctionsSubject(ctx, tx, f.scope)
		if err != nil {
			t.Fatal(err)
		}
		// These are synthetic private fixture values. Keep the native account's
		// active predicate unchanged while changing all irrelevant private data.
		subjectExec(t, ctx, tx, `UPDATE auth_users SET email='review-contact@example.invalid',full_name='Private changed name',password_hash='changed-private-canary',provider_uid='changed-provider-canary',metadata=jsonb_build_object('private',repeat('x',262144)) WHERE id=$1`, f.scope.SubjectID)
		after, err := f.reader.ReadFunctionsSubject(ctx, tx, f.scope)
		if err != nil {
			t.Fatal(err)
		}
		current, err := f.reader.SnapshotFunctionsSubject(ctx, tx, f.scope)
		if err != nil || current != snapshot {
			t.Fatal("private nonauthority data entered native fingerprint", err)
		}
		a, err := json.Marshal(before)
		if err != nil {
			t.Fatal(err)
		}
		b, err := json.Marshal(after)
		if err != nil || !bytes.Equal(a, b) || len(b) > 512 {
			t.Fatal("private native data changed bounded projection", err)
		}
		// Key ID is metadata to bind, not proof of a real authorized key. Both
		// scopes need the future Runtime's actual original/current key guard.
		other := f.scope
		other.KeyID = uuid.New()
		bound, err := f.reader.SnapshotFunctionsSubject(ctx, tx, other)
		if err != nil || bound == current {
			t.Fatal("scope key metadata was not bound into fingerprint", err)
		}
	})
}
