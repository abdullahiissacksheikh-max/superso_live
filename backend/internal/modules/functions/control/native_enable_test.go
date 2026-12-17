package control

import (
	"context"
	"database/sql"
	"errors"
	"os"
	"testing"
	"time"

	"github.com/google/uuid"
	core "superso.io/core/internal/migrations"
	admin "superso.io/core/internal/modules/admin/migrations"
	"superso.io/core/internal/modules/functions/accounting"
	fmigrations "superso.io/core/internal/modules/functions/migrations"
	"superso.io/core/internal/modules/functions/migrations/testutil"
	"superso.io/core/internal/modules/functions/persistence"
	project "superso.io/core/internal/modules/project/migrations"
)

// This existing owned fixture seeds legacy metadata and synthetic readiness.
// A fake qualification callback below exercises dispatch/guards only. It is not
// a production artifact/worker verifier and must never be installed as one.
func nativeEnableFixture(t *testing.T) (*Store, Principal, uuid.UUID, uuid.UUID, uuid.UUID) {
	t.Helper()
	// The explicit owned recovery directory is supplied only by the finite test
	// controller. Empty preserves the helper's existing legacy fixture behavior.
	db, _ := testutil.NewWithLedger(t, os.Getenv("FUNCTIONS_TEST_CLUSTER_LEDGER_DIR"))
	ctx := context.Background()
	all := append(append(append([]core.Migration{}, admin.All...), project.All...), fmigrations.All...)
	if err := core.NewRunner(db).Run(ctx, all); err != nil {
		t.Fatal(err)
	}
	id := func(query string, args ...any) uuid.UUID {
		t.Helper()
		var value uuid.UUID
		if err := db.QueryRow(query, args...).Scan(&value); err != nil {
			t.Fatal(err)
		}
		return value
	}
	owner := id(`INSERT INTO admins(email,password_hash,full_name,username) VALUES('native-enable@example.invalid','fixture','Native Enable','native-enable') RETURNING id`)
	pid := id(`INSERT INTO projects(developer_id,name,slug) VALUES($1,'Native Enable','native-enable') RETURNING id`, owner)
	runtime := id(`INSERT INTO functions_runtimes(runtime_key,language,toolchain_version,image_digest,adapter_digest,os,arch,protocol,capabilities,status,family) VALUES('node-v1','javascript','synthetic',repeat('a',64),repeat('b',64),'linux','amd64','superso.functions/1','[]','qualified','node') RETURNING id`)
	store := &Store{DB: db.DB}
	principal := Principal{pid, owner}
	function, err := store.CreateDraft(ctx, principal, uuid.New(), Create{Name: "native-enable", RuntimeID: "node-v1"})
	if err != nil {
		t.Fatal(err)
	}
	if _, err = store.PutQuotas(ctx, principal, uuid.New(), QuotaPut{2, 100, 1073741824, 1}); err != nil {
		t.Fatal(err)
	}
	sourceObject := id(`INSERT INTO functions_objects(project_id,environment,kind,storage_key,sha256,size_bytes,state) VALUES($1,'development','source','native-enable-source',repeat('1',64),0,'verified') RETURNING id`, pid)
	source := id(`INSERT INTO functions_sources(project_id,environment,function_id,object_id,manifest,state) VALUES($1,'development',$2,$3,'{}','validated') RETURNING id`, pid, function.ID, sourceObject)
	build := id(`INSERT INTO functions_builds(project_id,environment,function_id,source_id,runtime_id,state,deadline_at) VALUES($1,'development',$2,$3,$4,'succeeded',clock_timestamp()+interval '5 minutes') RETURNING id`, pid, function.ID, source, runtime)
	artifact := id(`INSERT INTO functions_objects(project_id,environment,kind,storage_key,sha256,size_bytes,state,storage_charge_state,storage_charged_bytes) VALUES($1,'development','artifact','native-enable-artifact',repeat('2',64),1,'verified','uncharged',0) RETURNING id`, pid)
	tx, err := store.DB.BeginTx(ctx, nil)
	if err != nil {
		t.Fatal(err)
	}
	ledger := accounting.Ledger{}
	hold, err := ledger.ReserveDirect(ctx, tx, accounting.Scope{ProjectID: pid, Environment: "development"}, 1)
	if err == nil {
		err = ledger.ChargeDirect(ctx, tx, hold, artifact)
	}
	if err != nil {
		tx.Rollback()
		t.Fatal(err)
	}
	if err = tx.Commit(); err != nil {
		t.Fatal(err)
	}
	// Explicitly legacy/unknown signed identity: the synthetic callback tests
	// native dispatch/guards, never real artifact or host qualification.
	version := id(`INSERT INTO functions_versions(project_id,environment,function_id,build_id,runtime_id,object_id,number,manifest) VALUES($1,'development',$2,$3,$4,$5,1,'{}') RETURNING id`, pid, function.ID, build, runtime, artifact)
	configuration := id(`INSERT INTO functions_configurations(project_id,environment,function_id,revision,environment_variables,limits,invocation_policy,content_hash) VALUES($1,'development',$2,1,'{}','{}','{}',repeat('3',64)) RETURNING id`, pid, function.ID)
	deployment := func() uuid.UUID {
		return id(`INSERT INTO functions_deployments(project_id,environment,function_id,version_id,configuration_id,state,expected_generation) VALUES($1,'development',$2,$3,$4,'ready',0) RETURNING id`, pid, function.ID, version, configuration)
	}
	active, other := deployment(), deployment()
	if _, err = store.DB.Exec(`UPDATE functions_deployments SET state='active',activation_generation=1 WHERE id=$1`, active); err != nil {
		t.Fatal(err)
	}
	if _, err = store.DB.Exec(`UPDATE functions_functions SET active_deployment_id=$2,enabled=false,state='disabled',generation=2,policy_epoch=1 WHERE id=$1`, function.ID, active); err != nil {
		t.Fatal(err)
	}
	return store, principal, function.ID, active, other
}

func TestNativeEnableAdapterMissingQualificationAndInvalidInputsDeny(t *testing.T) {
	if _, err := NewNativeEnableValidator(nil); !errors.Is(err, ErrUnavailable) {
		t.Fatal("nil qualifier accepted", err)
	}
	var nilValidator *NativeEnableValidator
	if decision, err := nilValidator.ValidateEnable(context.Background(), nil, Principal{}, uuid.Nil, uuid.Nil); decision || !errors.Is(err, ErrUnavailable) {
		t.Fatal("nil receiver", decision, err)
	}
	v, err := NewNativeEnableValidator(func(context.Context, *sql.Tx, persistence.Scope, uuid.UUID, uuid.UUID) (bool, error) {
		t.Fatal("invalid input reached qualifier")
		return true, nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if decision, err := v.ValidateEnable(nil, nil, Principal{}, uuid.Nil, uuid.Nil); decision || !errors.Is(err, ErrUnavailable) {
		t.Fatal("nil context", decision, err)
	}
	if decision, err := v.ValidateEnable(context.Background(), nil, Principal{uuid.New(), uuid.New()}, uuid.New(), uuid.New()); decision || !errors.Is(err, ErrUnavailable) {
		t.Fatal("nil transaction", decision, err)
	}
}

func TestNativeEnableAdapterUsesOriginalTransactionAndReturnsDecisionWithoutMutation(t *testing.T) {
	for _, want := range []bool{false, true} {
		t.Run(map[bool]string{false: "no_revoke", true: "revoke"}[want], func(t *testing.T) {
			s, p, f, d, _ := nativeEnableFixture(t)
			ctx := context.Background()
			tx, err := s.DB.BeginTx(ctx, nil)
			if err != nil {
				t.Fatal(err)
			}
			defer tx.Rollback()
			if _, err = tx.Exec(`UPDATE functions_functions SET description='caller-uncommitted' WHERE id=$1`, f); err != nil {
				t.Fatal(err)
			}
			calls := 0
			v, err := NewNativeEnableValidator(func(gotCtx context.Context, gotTx *sql.Tx, scope persistence.Scope, fid, did uuid.UUID) (bool, error) {
				calls++
				if gotTx != tx || scope != (persistence.Scope{ProjectID: p.ProjectID, OwnerID: p.DeveloperID, Environment: "development"}) || fid != f || did != d {
					t.Fatal("scope or transaction changed")
				}
				deadline, ok := gotCtx.Deadline()
				if !ok || time.Until(deadline) > 10*time.Second {
					t.Fatal("missing bounded context")
				}
				var description string
				if e := gotTx.QueryRow(`SELECT description FROM functions_functions WHERE id=$1`, f).Scan(&description); e != nil || description != "caller-uncommitted" {
					t.Fatal("original transaction not visible", e)
				}
				return want, nil
			})
			if err != nil {
				t.Fatal(err)
			}
			got, err := v.ValidateEnable(ctx, tx, p, f, d)
			if err != nil || got != want || calls != 1 {
				t.Fatal("qualification decision", got, calls, err)
			}
			var generation, epoch int64
			var enabled bool
			if err = tx.QueryRow(`SELECT generation,policy_epoch,enabled FROM functions_functions WHERE id=$1`, f).Scan(&generation, &epoch, &enabled); err != nil || generation != 2 || epoch != 1 || enabled {
				t.Fatal("adapter changed authority", generation, epoch, enabled, err)
			}
			if err = tx.Rollback(); err != nil {
				t.Fatal("adapter ended caller transaction", err)
			}
			var description string
			if err = s.DB.QueryRow(`SELECT description FROM functions_functions WHERE id=$1`, f).Scan(&description); err != nil || description == "caller-uncommitted" {
				t.Fatal("adapter committed caller state", description, err)
			}
		})
	}
}

func TestNativeEnableAdapterOuterUpdateOwnsRevocationAndImmutableReplay(t *testing.T) {
	for _, revoke := range []bool{false, true} {
		t.Run(map[bool]string{false: "no_revoke", true: "revoke"}[revoke], func(t *testing.T) {
			s, p, f, d, _ := nativeEnableFixture(t)
			calls := 0
			v, err := NewNativeEnableValidator(func(context.Context, *sql.Tx, persistence.Scope, uuid.UUID, uuid.UUID) (bool, error) {
				calls++
				return revoke, nil
			})
			if err != nil {
				t.Fatal(err)
			}
			s.EnableValidator = v
			key := uuid.New()
			req := Update{ExpectedGeneration: 2, Enabled: pointer(true)}
			first, err := s.Update(context.Background(), p, f, key, req)
			if err != nil || !first.Enabled || first.Generation != 3 || first.ActiveDeploymentID == nil || *first.ActiveDeploymentID != d {
				t.Fatal("native adapter dispatch", first, err)
			}
			again, err := s.Update(context.Background(), p, f, key, req)
			if err != nil || again.Generation != first.Generation || calls != 1 {
				t.Fatal("replay repeated qualification", calls, err)
			}
			var epoch int64
			want := int64(1)
			if revoke {
				want++
			}
			if err = s.DB.QueryRow(`SELECT policy_epoch FROM functions_functions WHERE id=$1`, f).Scan(&epoch); err != nil || epoch != want {
				t.Fatal("outer revocation not exact once", epoch, want, err)
			}
		})
	}
}

func TestNativeEnableAdapterUnqualifiedNativeStateNeverReachesCallback(t *testing.T) {
	t.Run("qualified_same_family_future_default_differs_from_pinned_active", func(t *testing.T) {
		store, principal, function, deployment, _ := nativeEnableFixture(t)
		var futureRuntime uuid.UUID
		if err := store.DB.QueryRow(`INSERT INTO functions_runtimes(runtime_key,language,toolchain_version,image_digest,adapter_digest,os,arch,protocol,capabilities,status,family) VALUES('node-v2','typescript','synthetic',repeat('4',64),repeat('5',64),'linux','amd64','superso.functions/1','[]','qualified','node') RETURNING id`).Scan(&futureRuntime); err != nil {
			t.Fatal(err)
		}
		future := "node-v2"
		if _, err := store.Update(context.Background(), principal, function, uuid.New(), Update{ExpectedGeneration: 2, RuntimeID: &future}); err != nil {
			t.Fatal("qualified same-family default change", err)
		}
		calls := 0
		validator, err := NewNativeEnableValidator(func(ctx context.Context, tx *sql.Tx, _ persistence.Scope, fid, did uuid.UUID) (bool, error) {
			calls++
			var currentDefault, activeRuntime, buildRuntime uuid.UUID
			query := `SELECT f.runtime_id,v.runtime_id,b.runtime_id FROM functions_functions f JOIN functions_deployments d ON d.id=f.active_deployment_id JOIN functions_versions v ON v.id=d.version_id JOIN functions_builds b ON b.id=v.build_id WHERE f.id=$1 AND d.id=$2`
			if err := tx.QueryRowContext(ctx, query, fid, did).Scan(&currentDefault, &activeRuntime, &buildRuntime); err != nil {
				return false, err
			}
			if currentDefault != futureRuntime || activeRuntime == currentDefault || buildRuntime != activeRuntime {
				t.Fatal("future default replaced immutable active runtime")
			}
			return false, nil
		})
		if err != nil {
			t.Fatal(err)
		}
		store.EnableValidator = validator
		enabled, err := store.Update(context.Background(), principal, function, uuid.New(), Update{ExpectedGeneration: 3, Enabled: pointer(true)})
		if err != nil || !enabled.Enabled || calls != 1 || enabled.ActiveDeploymentID == nil || *enabled.ActiveDeploymentID != deployment || enabled.RuntimeID != future {
			t.Fatal("same-family future default denied pinned active runtime", enabled, calls, err)
		}
	})
	for _, name := range []string{"foreign_owner", "foreign_function", "foreign_deployment", "wrong_pointer", "not_active", "archived", "runtime_revoked", "artifact_unverified", "build_failed"} {
		t.Run(name, func(t *testing.T) {
			s, p, f, d, other := nativeEnableFixture(t)
			calls := 0
			v, _ := NewNativeEnableValidator(func(context.Context, *sql.Tx, persistence.Scope, uuid.UUID, uuid.UUID) (bool, error) {
				calls++
				return true, nil
			})
			var query string
			var args []any
			switch name {
			case "foreign_owner":
				p.DeveloperID = uuid.New()
			case "foreign_function":
				f = uuid.New()
			case "foreign_deployment":
				d = uuid.New()
			case "wrong_pointer":
				query = `UPDATE functions_functions SET active_deployment_id=$2 WHERE id=$1`
				args = []any{f, other}
			case "not_active":
				query = `UPDATE functions_deployments SET state='ready' WHERE id=$1`
				args = []any{d}
			case "archived":
				query = `UPDATE projects SET is_archived=true WHERE id=$1`
				args = []any{p.ProjectID}
			case "runtime_revoked":
				query = `UPDATE functions_runtimes SET status='revoked' WHERE id=(SELECT runtime_id FROM functions_functions WHERE id=$1)`
				args = []any{f}
			case "artifact_unverified":
				query = `UPDATE functions_objects SET state='deleted' WHERE id=(SELECT object_id FROM functions_versions WHERE id=(SELECT version_id FROM functions_deployments WHERE id=$1))`
				args = []any{d}
			case "build_failed":
				query = `UPDATE functions_builds SET state='failed' WHERE id=(SELECT build_id FROM functions_versions WHERE id=(SELECT version_id FROM functions_deployments WHERE id=$1))`
				args = []any{d}
			}
			if query != "" {
				if _, err := s.DB.Exec(query, args...); err != nil {
					t.Fatal(err)
				}
			}
			tx, err := s.DB.BeginTx(context.Background(), nil)
			if err != nil {
				t.Fatal(err)
			}
			defer tx.Rollback()
			decision, err := v.ValidateEnable(context.Background(), tx, p, f, d)
			if decision || !errors.Is(err, ErrUnavailable) || calls != 0 {
				t.Fatal("native state bypass", decision, calls, err)
			}
		})
	}
}

func TestNativeEnableAdapterLateMutationAndCancellationRollBack(t *testing.T) {
	for _, name := range []string{"generation", "epoch", "description", "active_pointer", "archive", "object_key", "error", "canceled_context"} {
		t.Run(name, func(t *testing.T) {
			s, p, f, d, other := nativeEnableFixture(t)
			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()
			v, _ := NewNativeEnableValidator(func(c context.Context, tx *sql.Tx, scope persistence.Scope, fid, did uuid.UUID) (bool, error) {
				var query string
				var args []any
				switch name {
				case "generation":
					query = `UPDATE functions_functions SET generation=generation+1 WHERE id=$1`
					args = []any{f}
				case "epoch":
					query = `UPDATE functions_functions SET policy_epoch=policy_epoch+1 WHERE id=$1`
					args = []any{f}
				case "description":
					query = `UPDATE functions_functions SET description='late-change' WHERE id=$1`
					args = []any{f}
				case "active_pointer":
					query = `UPDATE functions_functions SET active_deployment_id=$2 WHERE id=$1`
					args = []any{f, other}
				case "archive":
					query = `UPDATE projects SET is_archived=true WHERE id=$1`
					args = []any{p.ProjectID}
				case "object_key":
					query = `UPDATE functions_objects SET storage_key=storage_key||'-changed' WHERE id=(SELECT object_id FROM functions_versions WHERE id=(SELECT version_id FROM functions_deployments WHERE id=$1))`
					args = []any{d}
				case "error":
					return true, errors.New("synthetic qualification failure")
				case "canceled_context":
					cancel()
					return true, nil
				}
				if _, err := tx.ExecContext(c, query, args...); err != nil {
					t.Fatal("late mutation fixture", err)
				}
				return true, nil
			})
			s.EnableValidator = v
			_, err := s.Update(ctx, p, f, uuid.New(), Update{ExpectedGeneration: 2, Enabled: pointer(true), Description: pointer("must-not-commit")})
			if !errors.Is(err, ErrUnavailable) {
				t.Fatal("late callback mutation accepted", err)
			}
			var generation, epoch int64
			var enabled, archived bool
			var description string
			var active uuid.UUID
			err = s.DB.QueryRow(`SELECT f.generation,f.policy_epoch,f.enabled,f.description,f.active_deployment_id,p.is_archived FROM functions_functions f JOIN projects p ON p.id=f.project_id WHERE f.id=$1`, f).Scan(&generation, &epoch, &enabled, &description, &active, &archived)
			if err != nil || generation != 2 || epoch != 1 || enabled || archived || description == "late-change" || description == "must-not-commit" || active != d {
				t.Fatal("failed validation leaked authority", generation, epoch, enabled, description, active, archived, err)
			}
		})
	}
}
