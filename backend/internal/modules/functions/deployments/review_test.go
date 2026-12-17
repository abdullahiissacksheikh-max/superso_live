package deployments

import (
	"context"
	"database/sql"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgconn"
)

func reviewTeardown(t *testing.T, f *fixture) {
	t.Helper()
	f.s.TeardownKeys = f.s.ProfileKeys
	f.s.Teardowns = teardownFunc(func(ctx context.Context, tx *sql.Tx, c Cancellation) (Signed, error) {
		clock, e := now(ctx, tx)
		return f.sign(TeardownPurpose, Teardown{TeardownPurpose, c, strings.Repeat("7", 64), clock, clock.Add(time.Minute)}), e
	})
}
func TestReviewCancellationCannotErasePhysicalHistoryInsteadOfMetering(t *testing.T) {
	f := newFixture(t)
	d := f.prepare(t)
	job, lease := f.physical(t, d)
	reviewTeardown(t, f)
	f.s.Settlement = settlementFunc(func(ctx context.Context, tx *sql.Tx, c Cancellation, p Teardown) error {
		if _, e := tx.ExecContext(ctx, `UPDATE functions_jobs SET lease_id=NULL WHERE id=$1`, job); e != nil {
			return e
		}
		_, e := tx.ExecContext(ctx, `DELETE FROM functions_job_leases WHERE id=$1`, lease)
		return e
	})
	got, e := f.s.Cancel(context.Background(), f.p, f.fid, d.ID, uuid.New(), Cancel{"synthetic faulty settlement"})
	if !errors.Is(e, ErrUnavailable) {
		t.Fatalf("erased physical history accepted: state=%s err=%v", got.State, e)
	}
	var n int
	if e = f.s.DB.QueryRow(`SELECT count(*) FROM functions_job_leases WHERE id=$1`, lease).Scan(&n); e != nil || n != 1 {
		t.Fatalf("physical history deletion committed %d %v", n, e)
	}
}
func TestReviewUnchargedArtifactDeniedBeforeExternalValidator(t *testing.T) {
	f := newFixture(t)
	called := false
	f.s.Validator = validatorFunc(func(context.Context, *sql.Tx, Candidate) (Signed, error) { called = true; return Signed{}, nil })
	exec(t, f.s.DB, `UPDATE functions_objects SET storage_charge_state='unknown',storage_charged_bytes=NULL,storage_charge_origin=NULL,storage_charge_ref=NULL,storage_charged_at=NULL WHERE id=(SELECT object_id FROM functions_versions WHERE id=$1)`, f.version)
	if _, e := f.s.Prepare(context.Background(), f.p, f.fid, uuid.New(), Create{f.version, f.config}); !errors.Is(e, ErrUnavailable) || called {
		t.Fatalf("unknown storage admitted/called validator %v %v", e, called)
	}
}
func TestReviewRevokedPinnedSecretDeniedWithoutSecretExposure(t *testing.T) {
	f := newFixture(t)
	var secret, version uuid.UUID
	if e := f.s.DB.QueryRow(`INSERT INTO functions_secrets(project_id,environment,name) VALUES($1,'development','PRIVATE_FIXTURE') RETURNING id`, f.p.ProjectID).Scan(&secret); e != nil {
		t.Fatal(e)
	}
	if e := f.s.DB.QueryRow(`INSERT INTO functions_secret_versions(project_id,environment,secret_id,number,ciphertext,wrapped_key,key_id,nonce,revoked) VALUES($1,'development',$2,1,'synthetic-ciphertext','synthetic-wrapped-key','fixture','synthetic-nonce',true) RETURNING id`, f.p.ProjectID, secret).Scan(&version); e != nil {
		t.Fatal(e)
	}
	exec(t, f.s.DB, `INSERT INTO functions_secret_refs(project_id,environment,configuration_id,secret_id,version_id,name) VALUES($1,'development',$2,$3,$4,'PRIVATE_FIXTURE')`, f.p.ProjectID, f.config, secret, version)
	if _, e := f.s.Prepare(context.Background(), f.p, f.fid, uuid.New(), Create{f.version, f.config}); !errors.Is(e, ErrUnavailable) {
		t.Fatal("revoked pin admitted", e)
	}
	var n int
	f.s.DB.QueryRow(`SELECT count(*) FROM functions_deployments`).Scan(&n)
	if n != 0 {
		t.Fatal("partial readiness committed")
	}
}
func TestReviewProfilePreparationColumnsRemainImmutable(t *testing.T) {
	f := newFixture(t)
	d := f.prepare(t)
	var other uuid.UUID
	if e := f.s.DB.QueryRow(`INSERT INTO functions_configurations(project_id,environment,function_id,revision,environment_variables,limits,invocation_policy,content_hash) SELECT project_id,environment,function_id,2,environment_variables,limits,invocation_policy,repeat('1',64) FROM functions_configurations WHERE id=$1 RETURNING id`, f.config).Scan(&other); e != nil {
		t.Fatal(e)
	}
	for _, q := range []string{`UPDATE functions_deployments SET configuration_id=$2 WHERE id=$1`, `UPDATE functions_deployments SET expected_generation=expected_generation+1 WHERE id=$1 AND $2::uuid IS NOT NULL`, `UPDATE functions_deployments SET created_at=created_at+interval '1 second' WHERE id=$1 AND $2::uuid IS NOT NULL`, `UPDATE functions_deployments SET readiness_profile='{}' WHERE id=$1 AND $2::uuid IS NOT NULL`, `UPDATE functions_deployments SET rollback_of=id WHERE id=$1 AND $2::uuid IS NOT NULL`} {
		_, e := f.s.DB.Exec(q, d.ID, other)
		var pg *pgconn.PgError
		if !errors.As(e, &pg) || pg.Code != "23514" {
			t.Fatalf("immutable preparation changed: %v", e)
		}
	}
}
func TestReviewFaultyPhysicalMeterSettlementRollsBack(t *testing.T) {
	for _, mode := range []string{"missing-meter", "wrong-quantity"} {
		t.Run(mode, func(t *testing.T) {
			f := newFixture(t)
			d := f.prepare(t)
			_, lease := f.physical(t, d)
			reviewTeardown(t, f)
			f.s.Settlement = settlementFunc(func(ctx context.Context, tx *sql.Tx, c Cancellation, p Teardown) error {
				for _, meter := range []string{"duration_ms", "cold_start_ms", "cpu_ms", "memory_mib_ms"} {
					if mode == "missing-meter" && meter == "cpu_ms" {
						continue
					}
					if _, e := tx.ExecContext(ctx, `INSERT INTO functions_usage_records(project_id,environment,meter,quantity,occurred_at,lease_id) VALUES($1,$2,$3,1,clock_timestamp(),$4)`, c.ProjectID, c.Environment, meter, lease); e != nil {
						return e
					}
				}
				cpu := 1
				if mode == "wrong-quantity" {
					cpu = 2
				}
				_, e := tx.ExecContext(ctx, `UPDATE functions_job_leases SET state='canceled',finished_at=clock_timestamp(),duration_ms=1,cold_start_ms=1,cpu_ms=$2,memory_mib_ms=1 WHERE id=$1`, lease, cpu)
				return e
			})
			if _, e := f.s.Cancel(context.Background(), f.p, f.fid, d.ID, uuid.New(), Cancel{"faulty meter fixture"}); !errors.Is(e, ErrUnavailable) {
				t.Fatalf("bad physical accounting accepted %v", e)
			}
			var n int
			f.s.DB.QueryRow(`SELECT count(*) FROM functions_usage_records WHERE lease_id=$1`, lease).Scan(&n)
			if n != 0 {
				t.Fatal("partial physical meters committed")
			}
		})
	}
}

func TestReviewCancellationRequiresSameOriginalPhysicalIncarnation(t *testing.T) {
	for _, mode := range []string{"replacement", "worker", "generation", "token"} {
		t.Run(mode, func(t *testing.T) {
			f := newFixture(t)
			d := f.prepare(t)
			job, original := f.physical(t, d)
			reviewTeardown(t, f)
			var otherWorker uuid.UUID
			if e := f.s.DB.QueryRow(`INSERT INTO functions_workers(pool,certificate_fingerprint,capabilities) VALUES('readiness',repeat('6',64),'{}') RETURNING id`).Scan(&otherWorker); e != nil {
				t.Fatal(e)
			}
			// Compare complete persisted tuples, including the pending cancellation
			// flags, after either the SQL observer or deployment guard rejects drift.
			snapshot := func() string {
				t.Helper()
				var raw string
				if e := f.s.DB.QueryRow(`SELECT jsonb_build_object('lease',to_jsonb(l),'job',to_jsonb(j),'deployment',to_jsonb(d))::text FROM functions_job_leases l JOIN functions_jobs j ON j.id=l.job_id JOIN functions_deployments d ON d.id=j.deployment_id WHERE l.id=$1`, original).Scan(&raw); e != nil {
					t.Fatal(e)
				}
				return raw
			}
			before := snapshot()
			meteringReached := false
			f.s.Settlement = settlementFunc(func(ctx context.Context, tx *sql.Tx, c Cancellation, p Teardown) error {
				lease := original
				switch mode {
				case "replacement":
					if _, e := tx.ExecContext(ctx, `UPDATE functions_jobs SET lease_id=NULL WHERE id=$1`, job); e != nil {
						return e
					}
					if _, e := tx.ExecContext(ctx, `DELETE FROM functions_job_leases WHERE id=$1`, original); e != nil {
						return e
					}
					if e := tx.QueryRowContext(ctx, `INSERT INTO functions_job_leases(project_id,environment,job_id,worker_id,generation,kind,claim_request_id,lease_token_hash,lease_expires_at,leased_at,state) VALUES($1,$2,$3,$4,1,'readiness',uuid_generate_v4(),repeat('8',64),clock_timestamp()+interval '10 seconds',clock_timestamp(),'running') RETURNING id`, c.ProjectID, c.Environment, job, c.Leases[0].WorkerID).Scan(&lease); e != nil {
						return e
					}
				case "worker":
					if _, e := tx.ExecContext(ctx, `UPDATE functions_job_leases SET worker_id=$2 WHERE id=$1`, lease, otherWorker); e != nil {
						return e
					}
				case "generation":
					if _, e := tx.ExecContext(ctx, `UPDATE functions_job_leases SET generation=generation+1 WHERE id=$1`, lease); e != nil {
						return e
					}
				case "token":
					if _, e := tx.ExecContext(ctx, `UPDATE functions_job_leases SET lease_token_hash=repeat('5',64) WHERE id=$1`, lease); e != nil {
						return e
					}
				}
				meteringReached = true
				for _, meter := range []string{"duration_ms", "cold_start_ms", "cpu_ms", "memory_mib_ms"} {
					if _, e := tx.ExecContext(ctx, `INSERT INTO functions_usage_records(project_id,environment,meter,quantity,occurred_at,lease_id) VALUES($1,$2,$3,1,clock_timestamp(),$4)`, c.ProjectID, c.Environment, meter, lease); e != nil {
						return e
					}
				}
				_, e := tx.ExecContext(ctx, `UPDATE functions_job_leases SET state='canceled',finished_at=clock_timestamp(),duration_ms=1,cold_start_ms=1,cpu_ms=1,memory_mib_ms=1 WHERE id=$1`, lease)
				return e
			})
			got, e := f.s.Cancel(context.Background(), f.p, f.fid, d.ID, uuid.New(), Cancel{"faulty incarnation fixture"})
			if mode == "worker" || mode == "generation" {
				// Migration008 now rejects impossible immutable identity changes
				// before settlement reaches metering or the deployment comparison.
				var pg *pgconn.PgError
				if !errors.As(e, &pg) || pg.Code != "23514" || pg.Message != "immutable analytics physical ancestry" || meteringReached {
					t.Fatalf("changed %s bypassed early ancestry guard: state=%s err=%v metering=%v", mode, got.State, e, meteringReached)
				}
			} else if !errors.Is(e, ErrUnavailable) || !meteringReached {
				// Replacement and token drift still exercise the deployment-specific
				// original-incarnation guard after the faulty settlement callback.
				t.Fatalf("changed %s physical incarnation accepted state=%s err=%v metering=%v", mode, got.State, e, meteringReached)
			}
			if after := snapshot(); after != before {
				t.Fatal("rejected physical incarnation changed persisted lease/job/deployment cancellation state")
			}
			var n int
			if e := f.s.DB.QueryRow(`SELECT count(*) FROM functions_usage_records`).Scan(&n); e != nil {
				t.Fatal(e)
			}
			if n != 0 {
				t.Fatal("changed physical incarnation usage committed")
			}
		})
	}
}
