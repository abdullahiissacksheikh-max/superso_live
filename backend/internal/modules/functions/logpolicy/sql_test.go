package logpolicy

import (
	"bytes"
	"context"
	"database/sql"
	"strings"
	"testing"

	"github.com/google/uuid"
	"superso.io/core/internal/modules/functions/management"
	"superso.io/core/internal/modules/functions/security"
	"superso.io/core/internal/modules/functions/workerengine"
	"superso.io/core/internal/modules/functions/workerlogs"
)

// These authority hooks are SIMULATED metadata qualification. Actual SQL and
// management-compatible encryption run; no qualified host, tenant code or keys.
type qualified struct{ deny, mutate bool }

func (q qualified) Validate(_ context.Context, _ *sql.Tx, s workerlogs.Scope) (string, error) {
	if q.mutate && s.Job.BuildID != nil {
		*s.Job.BuildID = uuid.New()
	}
	if q.deny {
		return "", ErrUnavailable
	}
	return strings.Repeat("f", 64), nil
}
func scopeFor(t *testing.T, f fixture, pool string) workerlogs.Scope {
	t.Helper()
	r := request()
	r.Pool = pool
	l, e := f.store.Claim(context.Background(), f.peer, r)
	if e != nil || l == nil {
		t.Fatal("claim", e)
	}
	var scope workerlogs.Scope
	e = f.store.WithLogAuthority(context.Background(), f.peer, l.JobID, proof(l), func(_ context.Context, _ *sql.Tx, j workerengine.Job, l workerengine.Lease) error {
		scope = DetachedScope(workerlogs.Scope{Job: j, Lease: l})
		return nil
	})
	if e != nil {
		t.Fatal(e)
	}
	return scope
}
func TestQualifiedBuildCaptureHasNoTenantPatternsButNeverImplicitTrust(t *testing.T) {
	for _, mode := range []string{"qualified", "missing-authority", "denied-authority", "mutated-authority", "missing-keys", "closed", "epoch", "wrong-token"} {
		t.Run(mode, func(t *testing.T) {
			f := setup(t)
			scope := scopeFor(t, f, "build")
			s := &Store{DB: f.db.DB, Keys: &fixtureKeys{key: bytes.Repeat([]byte{1}, 32)}, Authority: qualified{}}
			switch mode {
			case "missing-authority":
				s.Authority = nil
			case "denied-authority":
				s.Authority = qualified{deny: true}
			case "mutated-authority":
				s.Authority = qualified{mutate: true}
			case "missing-keys":
				s.Keys = nil
			case "closed":
				if _, e := f.db.Exec(`UPDATE functions_job_leases SET logs_closed_at=clock_timestamp(),logs_incomplete=true WHERE id=$1`, scope.Lease.LeaseID); e != nil {
					t.Fatal(e)
				}
			case "epoch":
				if _, e := f.db.Exec(`UPDATE functions_functions SET policy_epoch=policy_epoch+1 WHERE id=$1`, f.function); e != nil {
					t.Fatal(e)
				}
			case "wrong-token":
				scope.Lease.LeaseToken = strings.Repeat("z", 32)
			}
			p, e := s.Current(context.Background(), scope)
			if mode == "qualified" {
				if e != nil {
					t.Fatal(e)
				}
				defer p.Destroy()
				if p.Fingerprint() == "" || p.Validate([]byte("non-sensitive build metadata\n")) != nil {
					t.Fatal("qualified empty tenant policy")
				}
			} else if e == nil {
				p.Destroy()
				t.Fatal("unqualified/stale policy accepted")
			}
		})
	}
}
func executionFixture(t *testing.T) (fixture, uuid.UUID) {
	t.Helper()
	f := setup(t)
	id := func(q string, args ...any) uuid.UUID {
		t.Helper()
		var v uuid.UUID
		if e := f.db.QueryRow(q, args...).Scan(&v); e != nil {
			t.Fatal(e)
		}
		return v
	}
	exec := func(q string, args ...any) {
		t.Helper()
		if _, e := f.db.Exec(q, args...); e != nil {
			t.Fatal(e)
		}
	}
	exec(`UPDATE functions_jobs SET state='terminal' WHERE build_id=$1`, f.build)
	exec(`UPDATE functions_builds SET state='succeeded' WHERE id=$1`, f.build)
	exec(`UPDATE functions_reservations SET settled_at=clock_timestamp() WHERE build_id=$1`, f.build)
	obj := id(`INSERT INTO functions_objects(project_id,environment,kind,storage_key,sha256,size_bytes,state) VALUES($1,'development','artifact','policy-fixture-artifact',repeat('a',64),2,'verified') RETURNING id`, f.project)
	ver := id(`INSERT INTO functions_versions(project_id,environment,function_id,build_id,runtime_id,object_id,number,manifest) VALUES($1,'development',$2,$3,$4,$5,1,'{}') RETURNING id`, f.project, f.function, f.build, f.runtime, obj)
	cfg := id(`INSERT INTO functions_configurations(project_id,environment,function_id,revision,environment_variables,limits,invocation_policy,content_hash) VALUES($1,'development',$2,1,'{"ENV_TOKEN":"environment-literal"}','{"memory_mib":256,"cpu_millis":500,"deadline_seconds":30,"tmp_mib":64}','{"mode":"authenticated","allowed_key_ids":[],"max_per_minute":60}',repeat('3',64)) RETURNING id`, f.project, f.function)
	dep := id(`INSERT INTO functions_deployments(project_id,environment,function_id,version_id,configuration_id,state,activation_generation) VALUES($1,'development',$2,$3,$4,'active',1) RETURNING id`, f.project, f.function, ver, cfg)
	exec(`UPDATE functions_functions SET state='enabled',enabled=true,active_deployment_id=$2 WHERE id=$1`, f.function, dep)
	execution := id(`INSERT INTO functions_executions(project_id,environment,function_id,deployment_id,actor_type,state,deadline_at) VALUES($1,'development',$2,$3,'owner','queued',clock_timestamp()+interval '30 seconds') RETURNING id`, f.project, f.function, dep)
	id(`INSERT INTO functions_jobs(project_id,environment,kind,function_id,execution_id,state,available_at,deadline_at) SELECT $1,'development','execution',$2,id,'queued',clock_timestamp(),deadline_at FROM functions_executions WHERE id=$3 RETURNING id`, f.project, f.function, execution)
	exec(`INSERT INTO functions_reservations(project_id,environment,execution_id,kind,budget,expires_at) SELECT $1,'development',id,'execution','{"schema":"superso.functions.execution-reservation/1","storage_bytes":1310720,"cpu_ms":15000,"memory_mib_ms":7680000,"max_attempts":1}',deadline_at FROM functions_executions WHERE id=$2`, f.project, execution)
	exec(`UPDATE functions_quotas SET queued=1,running=0,reserved_storage_bytes=1310720 WHERE project_id=$1`, f.project)
	exec(`UPDATE functions_workers SET pool='execution' WHERE id=$1`, f.peer.ID)
	f.peer.Pool = "execution"
	f.store.PoolSlots = map[string]int{"execution": 2}
	return f, cfg
}
func TestPinnedSecretSQLPolicyUsesActualEnvelopeAndNeverLatest(t *testing.T) {
	for _, mode := range []string{"valid", "rotated-active", "revoked-version", "tampered-envelope", "missing-key", "cross-project"} {
		t.Run(mode, func(t *testing.T) {
			f, cfg := executionFixture(t)
			var secret, version uuid.UUID
			if e := f.db.QueryRow(`INSERT INTO functions_secrets(project_id,environment,name) VALUES($1,'development','TOKEN') RETURNING id`, f.project).Scan(&secret); e != nil {
				t.Fatal(e)
			}
			key := bytes.Repeat([]byte{17}, 32)
			sealer, e := management.NewDedicatedKeys("retained-fixture", key, bytes.Repeat([]byte{18}, 32))
			if e != nil {
				t.Fatal(e)
			}
			c, w, n, e := sealer.Seal(context.Background(), security.SecretBinding{ProjectID: f.project, Environment: "development", SecretID: secret, Version: 1, KeyID: "retained-fixture"}, []byte("pinned-literal"))
			if e != nil {
				t.Fatal(e)
			}
			if e = f.db.QueryRow(`INSERT INTO functions_secret_versions(project_id,environment,secret_id,number,ciphertext,wrapped_key,nonce,key_id) VALUES($1,'development',$2,1,$3,$4,$5,'retained-fixture') RETURNING id`, f.project, secret, c, w, n).Scan(&version); e != nil {
				t.Fatal(e)
			}
			if _, e = f.db.Exec(`INSERT INTO functions_secret_refs(project_id,environment,configuration_id,secret_id,version_id,name) VALUES($1,'development',$2,$3,$4,'TOKEN')`, f.project, cfg, secret, version); e != nil {
				t.Fatal(e)
			}
			scope := scopeFor(t, f, "execution")
			keys := &fixtureKeys{key: key}
			s := &Store{DB: f.db.DB, Keys: keys, Authority: qualified{}}
			switch mode {
			case "rotated-active":
				if _, e = f.db.Exec(`UPDATE functions_secrets SET active_version_id=NULL WHERE id=$1`, secret); e != nil {
					t.Fatal(e)
				}
			case "revoked-version":
				if _, e = f.db.Exec(`UPDATE functions_secret_versions SET revoked=true WHERE id=$1`, version); e != nil {
					t.Fatal(e)
				}
			case "tampered-envelope":
				if _, e = f.db.Exec(`UPDATE functions_secret_versions SET nonce=decode(repeat('00',12),'hex') WHERE id=$1`, version); e != nil {
					t.Fatal(e)
				}
			case "missing-key":
				keys.key = nil
			case "cross-project":
				scope.Job.ProjectID = uuid.New()
			}
			p, e := s.Current(context.Background(), scope)
			if mode == "valid" || mode == "rotated-active" {
				if e != nil {
					t.Fatal(e)
				}
				defer p.Destroy()
				if p.Validate([]byte("contains pinned-literal here\n")) == nil || p.Validate([]byte("contains environment-literal here\n")) == nil || p.Validate([]byte("safe content\n")) != nil {
					t.Fatal("pinned material policy incorrect")
				}
			} else if e == nil {
				p.Destroy()
				t.Fatal("invalid pinned policy accepted")
			}
		})
	}
}
