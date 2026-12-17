package custody

import (
	"context"
	"database/sql"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"superso.io/core/internal/modules/functions/buildplane"
	"superso.io/core/internal/modules/functions/execution"
)

type reviewDelayedOpen struct {
	buildplane.Gateway
	delay time.Duration
}

func (g reviewDelayedOpen) Open(ctx context.Context, s buildplane.ObjectSpec) (io.ReadCloser, buildplane.Signed, error) {
	r, proof, e := g.Gateway.Open(ctx, s)
	if e == nil {
		time.Sleep(g.delay)
	}
	return r, proof, e
}

// These tests use owned temporary cipher roots and disposable PostgreSQL only.
// Host/key/physical-quota policies are explicitly simulated by setup; no tenant
// source, runtime, handler, compiler or VM is executed.
func reviewInputBinding(t *testing.T, f fixture, tx *sql.Tx, body []byte) execution.AuthorizedInput {
	t.Helper()
	fp, e := f.s.Fingerprint(context.Background(), tx, f.scope, "", body)
	if e != nil {
		t.Fatal(e)
	}
	p, e := f.s.Plan(context.Background(), tx, f.scope, digest(body), int64(len(body)))
	if e != nil {
		t.Fatal(e)
	}
	return execution.AuthorizedInput{Scope: f.scope, ObjectID: p.ObjectID, DeploymentID: f.deployment, ConfigurationID: f.configuration, PolicyEpoch: 0, IdempotencyKey: uuid.New(), Fingerprint: fp, InputSHA256: digest(body), PlaintextBytes: len(body), NewBytes: p.NewBytes, DeadlineAt: time.Now().Add(time.Minute)}
}

func TestReviewInputRejectsStaleEpochAndExpiredBindingBeforePublication(t *testing.T) {
	for _, mode := range []string{"epoch", "deadline"} {
		t.Run(mode, func(t *testing.T) {
			f := setup(t)
			tx, e := f.s.DB.BeginTx(context.Background(), nil)
			if e != nil {
				t.Fatal(e)
			}
			defer tx.Rollback()
			body := []byte(`{"review":"prepublication-binding"}`)
			a := reviewInputBinding(t, f, tx, body)
			if mode == "epoch" {
				if _, e = tx.Exec(`UPDATE functions_functions SET policy_epoch=policy_epoch+1 WHERE id=$1`, f.scope.FunctionID); e != nil {
					t.Fatal(e)
				}
			} else {
				a.DeadlineAt = time.Now().Add(-time.Second)
			}
			if _, e = f.s.Publish(context.Background(), tx, a, body); e == nil {
				t.Fatal("stale input binding published")
			}
			if e = filepath.Walk(f.root, func(p string, i os.FileInfo, e error) error {
				if e != nil {
					return e
				}
				if strings.HasSuffix(p, ".object") {
					t.Error("denied binding wrote ciphertext")
				}
				return nil
			}); e != nil {
				t.Fatal(e)
			}
		})
	}
}

func TestReviewUnknownLegacyInputCannotBeDeduplicated(t *testing.T) {
	f := setup(t)
	tx, e := f.s.DB.BeginTx(context.Background(), nil)
	if e != nil {
		t.Fatal(e)
	}
	defer tx.Rollback()
	body := []byte(`{"legacy":true}`)
	if _, e = tx.Exec(`INSERT INTO functions_objects(project_id,environment,kind,storage_key,sha256,size_bytes,state) VALUES($1,'development','input','review-unknown-input',$2,$3,'verified')`, f.scope.Principal.ProjectID, digest(body), len(body)); e != nil {
		t.Fatal(e)
	}
	if _, e = f.s.Plan(context.Background(), tx, f.scope, digest(body), int64(len(body))); e == nil {
		t.Fatal("unknown legacy charge was treated as free dedup")
	}
}

func TestReviewActualCipherCorruptionNeverReturnsVerifiedInput(t *testing.T) {
	f := setup(t)
	ctx := context.Background()
	tx, e := f.s.DB.BeginTx(ctx, nil)
	if e != nil {
		t.Fatal(e)
	}
	a, e := f.publish(t, tx, []byte(`{"review":"cipher-authentication"}`))
	if e != nil {
		t.Fatal(e)
	}
	if e = tx.Commit(); e != nil {
		t.Fatal(e)
	}
	count := 0
	if e = filepath.Walk(f.root, func(p string, i os.FileInfo, e error) error {
		if e != nil {
			return e
		}
		if !strings.HasSuffix(p, ".object") {
			return nil
		}
		count++
		if e = os.Chmod(p, 0600); e != nil {
			return e
		}
		return os.WriteFile(p, []byte("deliberately corrupt owned cipher fixture"), 0600)
	}); e != nil {
		t.Fatal(e)
	}
	if count != 1 {
		t.Fatal("expected one actual encrypted object", count)
	}
	tx, e = f.s.DB.BeginTx(ctx, nil)
	if e != nil {
		t.Fatal(e)
	}
	defer tx.Rollback()
	if _, e = f.s.VerifyInputAtKey(ctx, tx, f.scope, a.ObjectID, a.Fingerprint.KeyID); e == nil {
		t.Fatal("corrupt ciphertext accepted")
	}
}

func TestReviewRollbackLeavesExplicitPhysicalOrphanWithoutLogicalCharge(t *testing.T) {
	f := setup(t)
	tx, e := f.s.DB.BeginTx(context.Background(), nil)
	if e != nil {
		t.Fatal(e)
	}
	if _, e = f.publish(t, tx, []byte(`{"review":"rollback-orphan"}`)); e != nil {
		t.Fatal(e)
	}
	if e = tx.Rollback(); e != nil {
		t.Fatal(e)
	}
	var used, reserved, objects int64
	if e = f.s.DB.QueryRow(`SELECT storage_bytes,reserved_storage_bytes,(SELECT count(*) FROM functions_objects WHERE kind='input') FROM functions_quotas WHERE project_id=$1`, f.scope.Principal.ProjectID).Scan(&used, &reserved, &objects); e != nil {
		t.Fatal(e)
	}
	if used != 0 || reserved != 0 || objects != 0 {
		t.Fatal("rollback retained logical charge", used, reserved, objects)
	}
	count := 0
	if e = filepath.Walk(f.root, func(p string, i os.FileInfo, e error) error {
		if e != nil {
			return e
		}
		if strings.HasSuffix(p, ".object") {
			count++
		}
		return nil
	}); e != nil {
		t.Fatal(e)
	}
	if count != 1 {
		t.Fatal("physical orphan obligation changed; review reconciliation boundary", count)
	}
}

func TestReviewDedupPublicationRechecksDeadlineAfterCipherIO(t *testing.T) {
	f := setup(t)
	ctx := context.Background()
	body := []byte(`{"review":"dedup-deadline"}`)
	tx, e := f.s.DB.BeginTx(ctx, nil)
	if e != nil {
		t.Fatal(e)
	}
	if _, e = f.publish(t, tx, body); e != nil {
		t.Fatal(e)
	}
	if e = tx.Commit(); e != nil {
		t.Fatal(e)
	}
	tx, e = f.s.DB.BeginTx(ctx, nil)
	if e != nil {
		t.Fatal(e)
	}
	defer tx.Rollback()
	a := reviewInputBinding(t, f, tx, body)
	if a.NewBytes != 0 {
		t.Fatal("expected existing charged input")
	}
	a.DeadlineAt = time.Now().Add(60 * time.Millisecond)
	f.s.Objects.Gateway = reviewDelayedOpen{Gateway: f.s.Objects.Gateway, delay: 100 * time.Millisecond}
	if _, e = f.s.Publish(ctx, tx, a, body); e == nil {
		t.Fatal("dedup publisher returned success after absolute deadline")
	}
}

func TestReviewValidSecondProjectCannotVerifyFirstProjectInput(t *testing.T) {
	f := setup(t)
	ctx := context.Background()
	tx, e := f.s.DB.BeginTx(ctx, nil)
	if e != nil {
		t.Fatal(e)
	}
	a, e := f.publish(t, tx, []byte(`{"review":"tenant-ancestry"}`))
	if e != nil {
		t.Fatal(e)
	}
	if e = tx.Commit(); e != nil {
		t.Fatal(e)
	}
	var project, function uuid.UUID
	if e = f.s.DB.QueryRow(`INSERT INTO projects(developer_id,name,slug) VALUES($1,'Second valid project','cipher-review-second') RETURNING id`, f.scope.Principal.OwnerID).Scan(&project); e != nil {
		t.Fatal(e)
	}
	if e = f.s.DB.QueryRow(`INSERT INTO functions_functions(project_id,environment,name,runtime_id,state) SELECT $1,'development','second',runtime_id,'draft' FROM functions_functions WHERE id=$2 RETURNING id`, project, f.scope.FunctionID).Scan(&function); e != nil {
		t.Fatal(e)
	}
	other := f.scope
	other.Principal.ProjectID = project
	other.FunctionID = function
	tx, e = f.s.DB.BeginTx(ctx, nil)
	if e != nil {
		t.Fatal(e)
	}
	defer tx.Rollback()
	// Prove both project/function ancestry and current owner are real and valid;
	// this denial cannot be explained by a random nonexistent parent.
	if e = f.s.authorize(ctx, tx, other); e != nil {
		t.Fatal("valid second project was not authorized", e)
	}
	if _, e = f.s.VerifyInputAtKey(ctx, tx, other, a.ObjectID, a.Fingerprint.KeyID); e == nil {
		t.Fatal("second project verified first project's input")
	}
}
