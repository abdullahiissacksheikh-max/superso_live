package workerengine_test

import (
	"bytes"
	"context"
	"crypto/ed25519"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"

	"github.com/google/uuid"
	"superso.io/core/internal/modules/functions/custody"
	obs "superso.io/core/internal/modules/functions/hostobservation"
	sp "superso.io/core/internal/modules/functions/supervisorproof"
	w "superso.io/core/internal/modules/functions/workerengine"
	"superso.io/core/internal/modules/functions/workerlogs"
)

// Real authority executable, disposable SQL claim and settlement. Independent
// signatures and counters below are synthetic. There is no VMM in this test.
func TestSupervisedTerminalAndRestart(t *testing.T) {
	base, e := os.MkdirTemp("/tmp", "sfn-end-")
	if e != nil {
		t.Fatal(e)
	}
	defer os.RemoveAll(base)
	bin := filepath.Join(base, "authority")
	build := exec.Command("go", "build", "-o", bin, "../../../../cmd/functions-authority")
	build.Env = append(os.Environ(), "GOPROXY=off")
	if e := build.Run(); e != nil {
		t.Fatal("authority build", e)
	}
	t.Run("author-policy", func(t *testing.T) { testExecutionPolicy(t, bin) })
	for _, mode := range []string{"normal", "worker-lost"} {
		t.Run(mode, func(t *testing.T) {
			f, l := closureFixture(t)
			ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
			defer cancel()
			dir := filepath.Join(base, mode)
			if e := os.Mkdir(dir, 0700); e != nil {
				t.Fatal(e)
			}
			observer, signer, _ := ed25519.GenerateKey(nil)
			online, issuer, _ := ed25519.GenerateKey(nil)
			defer clear(signer)
			defer clear(issuer)
			deployment := uuid.New()
			socket := filepath.Join(base, mode+".sock")
			encode := func(x any) []byte {
				raw, e := json.Marshal(x)
				if e != nil {
					t.Fatal(e)
				}
				return raw
			}
			hash := func(raw []byte) string { h := sha256.Sum256(raw); return hex.EncodeToString(h[:]) }
			profile := encode(struct {
				Stage, Role, Socket, Directory string
				Deployment                     uuid.UUID
				Observer                       ed25519.PublicKey
				Seed                           []byte
			}{"development", "physical", socket, dir, deployment, observer, issuer.Seed()})
			defer clear(profile)
			path := filepath.Join(base, mode+".json")
			if e := os.WriteFile(path, profile, 0600); e != nil {
				t.Fatal(e)
			}
			start := func() func() {
				cmd := exec.CommandContext(ctx, bin, "run", path, hash(profile))
				cmd.Env = []string{}
				if e := cmd.Start(); e != nil {
					t.Fatal(e)
				}
				stop := func() {
					_ = cmd.Process.Signal(os.Interrupt)
					if e := cmd.Wait(); e != nil {
						t.Error("authority shutdown", e)
					}
				}
				for until := time.Now().Add(4 * time.Second); time.Now().Before(until); {
					if st, e := os.Lstat(socket); e == nil && st.Mode()&os.ModeSocket != 0 && st.Mode().Perm() == 0660 {
						return stop
					}
					time.Sleep(10 * time.Millisecond)
				}
				stop()
				t.Fatal("authority not ready")
				return nil
			}
			stop := start()
			defer func() {
				if stop != nil {
					stop()
				}
			}()
			authority, e := sp.Connect(dir, socket, deployment, online)
			if e != nil {
				t.Fatal(e)
			}
			defer authority.Close()
			var scope w.Physical
			e = f.store.WithAuthority(ctx, f.peer, l.JobID, proof(l), func(_ context.Context, _ *sql.Tx, j w.Job, lease w.Lease) error {
				var err error
				scope, err = w.PhysicalScope(f.peer, j, lease)
				return err
			})
			if e != nil || scope.Lease.LeaseToken != "" {
				t.Fatal("sealed scope", e)
			}
			offer := func(purpose string, subject, result any) {
				now := time.Now().Unix()
				s := sp.Statement{Deployment: deployment.String(), Purpose: purpose, Binding: hash(encode(subject)), Issued: now, Expires: now + 120, Result: encode(result)}
				data := encode(sp.Envelope{Statement: s, Signature: ed25519.Sign(signer, append([]byte(sp.Domain), encode(s)...))})
				if e := os.WriteFile(filepath.Join(dir, purpose+"-"+s.Binding+".json"), data, 0600); e != nil {
					t.Fatal(e)
				}
			}
			f.store.Metering = authority
			f.store.Teardown = authority
			f.store.LogFinalization = &workerlogs.FlushVerifier{DB: f.db.DB, Receipts: authority, Custody: &custody.Logs{DB: f.db.DB}}
			finish := failed(l)
			offer("meter", scope, w.Measurements{Allocation: w.Allocation{MemoryMiB: 1024, CPUMillis: 1000, MaxDurationMS: 300000}, DurationMS: finish.DurationMS, CPUMS: finish.CPUMS, PeakMemoryBytes: finish.PeakMemoryBytes, ColdStartMS: finish.ColdStartMS})
			if _, e := f.store.Complete(ctx, f.peer, l.JobID, finish); e == nil {
				t.Fatal("no independent stop")
			}
			offer("stopped", scope, true)
			if _, e := f.store.Complete(ctx, f.peer, l.JobID, finish); e == nil {
				t.Fatal("no independent EOF")
			}
			offer("drained-eof", workerlogs.FlushBinding{JobID: l.JobID, LeaseID: l.LeaseID, WorkerID: f.peer.ID, ProjectID: l.ProjectID, Environment: l.Environment, Kind: l.Kind, Generation: l.Generation, PolicyEpoch: scope.Job.PolicyEpoch}, []workerlogs.FlushChunk{})
			bad := finish
			bad.CPUMS++
			if _, e := f.store.Complete(ctx, f.peer, l.JobID, bad); e == nil {
				t.Fatal("altered measurements")
			}
			var intact bool
			if e := f.db.QueryRow(`SELECT reserved_storage_bytes=105906176 AND NOT EXISTS(SELECT 1 FROM functions_usage_records WHERE lease_id=$1) FROM functions_quotas WHERE project_id=$2`, l.LeaseID, l.ProjectID).Scan(&intact); e != nil || !intact {
				t.Fatal("rollback", e)
			}
			stop()
			stop = nil
			stop = start()
			state := "failed"
			if mode == "worker-lost" {
				if _, e := f.db.Exec(`UPDATE functions_job_leases SET lease_expires_at=clock_timestamp()-interval '6 seconds' WHERE id=$1`, l.LeaseID); e != nil {
					t.Fatal(e)
				}
				if r, e := f.store.RecoverExpired(ctx, authority, 1); e != nil || r.Blocked != 1 || r.Settled != 0 {
					t.Fatal("no recovery intent", r, e)
				}
				offer("recover", scope, true)
				if r, e := f.store.RecoverExpired(ctx, authority, 1); e != nil || r.Settled != 1 {
					t.Fatal("recovery", r, e)
				}
				if _, e := f.store.Complete(ctx, f.peer, l.JobID, finish); e == nil {
					t.Fatal("late worker report")
				}
				if r, e := f.store.RecoverExpired(ctx, authority, 1); e != nil || r.Settled != 0 || r.Blocked != 0 {
					t.Fatal("recovery replay", r, e)
				}
				state = "uncertain"
			} else {
				for i := 0; i < 2; i++ {
					if ack, e := f.store.Complete(ctx, f.peer, l.JobID, finish); e != nil || !ack.Accepted {
						t.Fatal("settlement/replay", e)
					}
				}
			}
			var paid bool
			e = f.db.QueryRow(`SELECT q.reserved_storage_bytes=0 AND r.settled_at IS NOT NULL AND l.state=$1 AND l.logs_closed_at IS NOT NULL AND NOT l.logs_incomplete AND j.state='terminal' AND (SELECT count(*) FROM functions_usage_records WHERE lease_id=l.id)=4 FROM functions_job_leases l JOIN functions_jobs j ON j.lease_id=l.id JOIN functions_reservations r ON r.build_id=j.build_id JOIN functions_quotas q ON q.project_id=j.project_id WHERE l.id=$2`, state, l.LeaseID).Scan(&paid)
			if e != nil || !paid {
				t.Fatal("terminal evidence", e)
			}
		})
	}
}

// Use the real job returned by the authenticated SQL claim. The offline
// operator fixture possesses only the test signing key, never the API key.
func testExecutionPolicy(t *testing.T, bin string) {
	f, execution := reviewNonBuild(t, "execution")
	req := request()
	req.Pool = "execution"
	ctx := context.Background()
	l, e := f.store.Claim(ctx, f.peer, req)
	if e != nil || l == nil {
		t.Fatal("claim", e)
	}
	var j w.Job
	if e := f.store.WithAuthority(ctx, f.peer, l.JobID, proof(l), func(_ context.Context, _ *sql.Tx, job w.Job, _ w.Lease) error { j = job; return nil }); e != nil {
		t.Fatal(e)
	}
	var same bool
	e = f.db.QueryRow(`SELECT e.deployment_id=$2 AND d.configuration_id=$3 AND d.version_id=$4 AND v.object_id=$5 AND v.build_id=$6 AND v.runtime_id=$7 AND b.source_id=$8 AND e.actor_type=$9 AND f.policy_epoch=$10 AND q.id=$11 AND q.deadline_at=$12 AND r.runtime_key=$13 AND r.status='qualified' AND r.image_digest=$14 AND r.adapter_digest=$15
    FROM functions_executions e JOIN functions_deployments d ON d.id=e.deployment_id JOIN functions_versions v ON v.id=d.version_id JOIN functions_builds b ON b.id=v.build_id JOIN functions_functions f ON f.id=e.function_id JOIN functions_jobs q ON q.execution_id=e.id JOIN functions_runtimes r ON r.id=v.runtime_id WHERE e.id=$1`, execution, j.DeploymentID, j.ConfigurationID, j.VersionID, j.ArtifactID, j.BuildID, j.RuntimeID, j.SourceID, j.ActorType, j.PolicyEpoch, j.ID, j.DeadlineAt, j.RuntimeKey, j.Runtime.ImageDigest, j.Runtime.AdapterDigest).Scan(&same)
	if e != nil || !same || j.ProjectID != f.project || j.FunctionID != f.function || j.ResourceID != execution || j.ExecutionID == nil || *j.ExecutionID != execution {
		t.Fatal("identity", e)
	}
	pin, _, _ := ed25519.GenerateKey(nil)
	public, key, _ := ed25519.GenerateKey(nil)
	defer clear(key)
	now := time.Now().Unix()
	in := struct {
		Stage           string
		Deployment      uuid.UUID
		Pin             obs.Pin
		Subject         sp.QualifiedJob
		Issued, Expires int64
	}{"staging", uuid.New(), obs.Pin{Pool: "execution", Runtime: j.RuntimeKey, Key: pin}, sp.QualifiedJob{Peer: f.peer, Job: j}, now, now + 120}
	invoke := func(v any, args ...string) ([]byte, error) {
		b, e := json.Marshal(v)
		if e != nil {
			t.Fatal(e)
		}
		cmd := exec.Command(bin, args...)
		cmd.Env = []string{}
		cmd.Stdin = bytes.NewReader(b)
		return cmd.Output()
	}
	template := in
	template.Subject.Job.ID, template.Subject.Job.ResourceID, template.Subject.Job.ExecutionID, template.Subject.Job.DeadlineAt = uuid.Nil, uuid.Nil, nil, time.Time{}
	for _, purpose := range []string{"execution-job", "execution-recover", "peer"} {
		live, e := invoke(in, "prepare", purpose)
		if e != nil {
			t.Fatal("preparation", purpose, e)
		}
		offline, e := invoke(template, "prepare", purpose)
		if e != nil || !bytes.Equal(live, offline) {
			t.Fatal("binding drift", purpose, e)
		}
		material := struct {
			Message, Signature []byte
			Observer           ed25519.PublicKey
		}{offline, ed25519.Sign(key, offline), public}
		packet, e := invoke(material, "assemble")
		var signed sp.Envelope
		if e != nil || json.Unmarshal(packet, &signed) != nil || signed.Statement.Purpose != purpose || signed.Statement.Deployment != in.Deployment.String() || !ed25519.Verify(public, live, signed.Signature) {
			t.Fatal("bad assembly", e)
		}
		material.Signature[0] ^= 1
		if _, e := invoke(material, "assemble"); e == nil {
			t.Fatal("corrupt endorsement")
		}
	}
	template.Subject.Job.ID = j.ID
	if _, e := invoke(template, "prepare", "execution-job"); e == nil {
		t.Fatal("partial identity")
	}
	if _, e := invoke(in, "prepare", "stopped"); e == nil {
		t.Fatal("manufactured stop")
	}
}
