package custody

import (
	"archive/zip"
	"bytes"
	"context"
	"crypto/rand"
	"database/sql"
	"encoding/json"
	"io"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"
	"superso.io/core/internal/modules/functions/accounting"
	"superso.io/core/internal/modules/functions/artifact"
	"superso.io/core/internal/modules/functions/artifactclosure"
	"superso.io/core/internal/modules/functions/migrations/testutil"
	fnruntime "superso.io/core/internal/modules/functions/runtime"
	"superso.io/core/internal/modules/functions/workerengine"
)

type artifactFixture struct {
	fixture
	closure *artifactclosure.Store
	peer    workerengine.Peer
	lease   *workerengine.Lease
	build   uuid.UUID
}

func setupArtifact(t *testing.T) artifactFixture {
	t.Helper()
	f := setup(t)
	ctx := context.Background()
	db := f.s.DB
	id := func(q string, args ...any) uuid.UUID {
		t.Helper()
		var out uuid.UUID
		if e := db.QueryRow(q, args...).Scan(&out); e != nil {
			t.Fatal(e)
		}
		return out
	}
	var runtime uuid.UUID
	if e := db.QueryRow(`SELECT runtime_id FROM functions_functions WHERE id=$1`, f.scope.FunctionID).Scan(&runtime); e != nil {
		t.Fatal(e)
	}
	manifest, _ := json.Marshal(fnruntime.SourceManifest{RuntimeID: "custody-fixture", EntryPoint: "handler.mjs", DependencyManifest: "package.json", Lockfile: "package-lock.json", Protocol: fnruntime.Protocol})
	var sourceBytes bytes.Buffer
	zw := zip.NewWriter(&sourceBytes)
	for _, entry := range []struct {
		name string
		body []byte
	}{{"manifest.json", manifest}, {"handler.mjs", []byte("// inert fixture, never imported")}, {"package.json", []byte(`{"name":"fixture"}`)}, {"package-lock.json", []byte(`{"lockfileVersion":3,"packages":{}}`)}} {
		h := &zip.FileHeader{Name: entry.name, Method: zip.Store}
		h.SetMode(0444)
		w, _ := zw.CreateHeader(h)
		w.Write(entry.body)
	}
	zw.Close()
	raw := sourceBytes.Bytes()
	sc := accounting.Scope{ProjectID: f.scope.Principal.ProjectID, Environment: "development"}
	obj := accounting.Object{ID: uuid.New(), Kind: "source", SHA256: digest(raw), SizeBytes: int64(len(raw)), State: "verified"}
	obj.StorageKey = strings.Join([]string{"private", sc.ProjectID.String(), sc.Environment, "source", obj.SHA256, obj.ID.String()}, "/")
	tx, e := db.BeginTx(ctx, nil)
	if e != nil {
		t.Fatal(e)
	}
	defer tx.Rollback()
	ledger := accounting.Ledger{}
	hold, e := ledger.ReserveDirect(ctx, tx, sc, obj.SizeBytes)
	if e != nil {
		t.Fatal(e)
	}
	if e = ledger.InsertUncharged(ctx, tx, sc, obj); e != nil {
		t.Fatal(e)
	}
	if e = f.s.Objects.put(ctx, tx, objectSpec(sc, obj), raw); e != nil {
		t.Fatal(e)
	}
	if e = ledger.ChargeDirect(ctx, tx, hold, obj.ID); e != nil {
		t.Fatal(e)
	}
	if e = tx.Commit(); e != nil {
		t.Fatal(e)
	}
	source := id(`INSERT INTO functions_sources(project_id,environment,function_id,object_id,manifest,state) VALUES($1,'development',$2,$3,$4,'validated') RETURNING id`, sc.ProjectID, f.scope.FunctionID, obj.ID, manifest)
	build := id(`INSERT INTO functions_builds(project_id,environment,function_id,source_id,runtime_id,state,deadline_at) VALUES($1,'development',$2,$3,$4,'queued',clock_timestamp()+interval '5 minutes') RETURNING id`, sc.ProjectID, f.scope.FunctionID, source, runtime)
	id(`INSERT INTO functions_jobs(project_id,environment,kind,function_id,build_id,state,available_at,deadline_at) SELECT $1,'development','build',$2,id,'queued',clock_timestamp(),deadline_at FROM functions_builds WHERE id=$3 RETURNING id`, sc.ProjectID, f.scope.FunctionID, build)
	if _, e = db.Exec(`UPDATE functions_quotas SET reserved_storage_bytes=reserved_storage_bytes+104857600 WHERE project_id=$1`, sc.ProjectID); e != nil {
		t.Fatal(e)
	}
	if _, e = db.Exec(`INSERT INTO functions_reservations(project_id,environment,build_id,kind,budget,expires_at) SELECT $1,'development',id,'build','{"schema":"superso.functions.build-reservation/1","artifact_storage_bytes":104857600,"build_slots":1,"charged_artifact_bytes":0}',deadline_at FROM functions_builds WHERE id=$2`, sc.ProjectID, build); e != nil {
		t.Fatal(e)
	}
	testutil.InstallOfflineBuild(t, db, build)
	worker := id(`INSERT INTO functions_workers(pool,certificate_fingerprint,capabilities) VALUES('build',repeat('f',64),'{}') RETURNING id`)
	peer := workerengine.Peer{ID: worker, Pool: "build", CertificateFingerprint: strings.Repeat("f", 64)}
	key := make([]byte, 32)
	rand.Read(key)
	cipher, e := workerengine.NewAESReplayCipher("fixture-build-replay", map[string][]byte{"fixture-build-replay": key})
	clear(key)
	if e != nil {
		t.Fatal(e)
	}
	engine := &workerengine.Store{DB: db, Cipher: cipher, Qualifications: resultQualification{}, Assignments: resultAssignment{}, BuildPolicyKeys: testutil.TestOfflineBuildKeys(), BuildAdmissionPolicyHash: testutil.TestOfflineAdmissionSHA256(), PoolSlots: map[string]int{"build": 2}}
	l, e := engine.Claim(ctx, peer, workerengine.ClaimRequest{Pool: "build", ClaimRequestID: uuid.New(), RuntimeIDs: []string{"custody-fixture"}})
	if e != nil || l == nil {
		t.Fatal("native build claim", e)
	}
	budget, e := NewTransferBudget(1)
	if e != nil {
		t.Fatal(e)
	}
	store := &artifactclosure.Store{DB: db, Engine: engine, Publisher: &Artifacts{DB: db, Objects: f.s.Objects}, Transfers: budget}
	return artifactFixture{f, store, peer, l, build}
}
func artifactLeaseProof(l *workerengine.Lease) workerengine.Proof {
	return workerengine.Proof{LeaseID: l.LeaseID, Generation: l.Generation, LeaseToken: l.LeaseToken}
}
func TestArtifactUploadNativeV3EncryptedQuarantineAndExactReplay(t *testing.T) {
	f := setupArtifact(t)
	ctx := context.Background()
	raw := []byte("trusted-native-artifact-quarantine-never-execute")
	for i := 0; i < 2; i++ {
		ack, e := f.closure.Upload(ctx, f.peer, f.lease.JobID, artifactLeaseProof(f.lease), io.NopCloser(bytes.NewReader(raw)))
		if e != nil || !ack.Accepted {
			t.Fatal("native upload", i, e)
		}
	}
	var valid bool
	e := f.s.DB.QueryRow(`SELECT (SELECT count(*)=1 FROM functions_idempotency WHERE operation='internal_worker_artifact_upload') AND (SELECT count(*)=1 FROM functions_objects WHERE kind='artifact' AND state='quarantined' AND storage_charge_state='uncharged' AND storage_charged_bytes=0) AND reserved_storage_bytes=105906176 FROM functions_quotas WHERE project_id=$1`, f.scope.Principal.ProjectID).Scan(&valid)
	if e != nil || !valid {
		t.Fatal("quarantine/precharge/replay", valid, e)
	}
	if ack, e := f.closure.Upload(ctx, f.peer, f.lease.JobID, artifactLeaseProof(f.lease), io.NopCloser(strings.NewReader("different"))); e == nil || ack.Accepted {
		t.Fatal("conflicting second physical upload accepted")
	}
	if e = filepath.Walk(f.root, func(p string, i os.FileInfo, e error) error {
		if e != nil {
			return e
		}
		if i.Mode().IsRegular() {
			b, e := os.ReadFile(p)
			if e != nil {
				return e
			}
			if bytes.Contains(b, raw) {
				t.Fatal("plaintext artifact persisted")
			}
		}
		return nil
	}); e != nil {
		t.Fatal(e)
	}
}
func TestArtifactUploadFailsClosedAndPreservesDeployment(t *testing.T) {
	for _, mode := range []string{"worker-revoked", "epoch", "quota", "missing-key", "gateway-policy", "no-budget", "wrong-proof", "no-scanner"} {
		t.Run(mode, func(t *testing.T) {
			f := setupArtifact(t)
			ctx := context.Background()
			switch mode {
			case "worker-revoked":
				f.s.DB.Exec(`UPDATE functions_workers SET revoked_at=clock_timestamp() WHERE id=$1`, f.peer.ID)
			case "epoch":
				f.s.DB.Exec(`UPDATE functions_functions SET policy_epoch=policy_epoch+1 WHERE id=$1`, f.scope.FunctionID)
			case "quota":
				if _, e := f.s.DB.Exec(`UPDATE functions_quotas SET reserved_storage_bytes=0 WHERE project_id=$1`, f.scope.Principal.ProjectID); e != nil {
					t.Fatal(e)
				}
			case "missing-key":
				f.keys.revoked.Store(true)
			case "gateway-policy":
				f.policy.denied.Store(true)
			case "no-budget":
				f.closure.Transfers = nil
			case "wrong-proof":
				f.lease.LeaseToken = strings.Repeat("x", 32)
			}
			ack, e := f.closure.Upload(ctx, f.peer, f.lease.JobID, artifactLeaseProof(f.lease), io.NopCloser(strings.NewReader("trusted bytes")))
			if mode == "no-scanner" {
				if e != nil || !ack.Accepted {
					t.Fatal(e)
				}
				var o uuid.UUID
				f.s.DB.QueryRow(`SELECT id FROM functions_objects WHERE kind='artifact' AND state='quarantined'`).Scan(&o)
				_, e = f.closure.Register(ctx, f.peer, f.lease.JobID, artifactclosure.Register{Proof: artifactLeaseProof(f.lease), SHA256: digest([]byte("trusted bytes")), SizeBytes: 13, ManifestSHA256: strings.Repeat("a", 64), SBOMSHA256: strings.Repeat("b", 64)})
				if e == nil {
					t.Fatal("missing scanner/sealer promoted")
				}
			} else if e == nil || ack.Accepted {
				t.Fatal("unqualified upload accepted")
			}
			var same bool
			if e = f.s.DB.QueryRow(`SELECT active_deployment_id=$2 FROM functions_functions WHERE id=$1`, f.scope.FunctionID, f.deployment).Scan(&same); e != nil || !same {
				t.Fatal("old deployment changed", e)
			}
		})
	}
}
func TestArtifactCustodyLateCallbackRevocationRollsBackMetadata(t *testing.T) {
	f := setupArtifact(t)
	base := f.closure.Publisher.(*Artifacts)
	f.closure.Publisher = &revokingArtifactPublisher{Artifacts: base, worker: f.peer.ID}
	ack, e := f.closure.Upload(context.Background(), f.peer, f.lease.JobID, artifactLeaseProof(f.lease), io.NopCloser(strings.NewReader("rollback fixture")))
	if e == nil || ack.Accepted {
		t.Fatal("late revocation ACK")
	}
	var count int
	f.s.DB.QueryRow(`SELECT count(*) FROM functions_objects WHERE kind='artifact' AND state='quarantined'`).Scan(&count)
	if count != 0 {
		t.Fatal("rolled back quarantine metadata survived")
	}
}

type revokingArtifactPublisher struct {
	*Artifacts
	worker uuid.UUID
}

func (p *revokingArtifactPublisher) PublishArtifact(ctx context.Context, tx *sql.Tx, sc artifactclosure.Scope, raw []byte) (accounting.Object, error) {
	o, e := p.Artifacts.PublishArtifact(ctx, tx, sc, raw)
	if e == nil {
		_, e = tx.ExecContext(ctx, `UPDATE functions_workers SET revoked_at=clock_timestamp() WHERE id=$1`, p.worker)
	}
	return o, e
}

type zeroArtifactReader struct{}

func (zeroArtifactReader) Read(p []byte) (int, error) { clear(p); return len(p), nil }

type blockingArtifactReader struct {
	done chan struct{}
	once sync.Once
}

func (b *blockingArtifactReader) Read([]byte) (int, error) { <-b.done; return 0, io.ErrClosedPipe }
func (b *blockingArtifactReader) Close() error             { b.once.Do(func() { close(b.done) }); return nil }
func TestArtifactUploadOverflowAndDeadlineReleaseSharedSlot(t *testing.T) {
	for _, mode := range []string{"overflow", "deadline"} {
		t.Run(mode, func(t *testing.T) {
			f := setupArtifact(t)
			var input io.Reader = io.NopCloser(io.LimitReader(zeroArtifactReader{}, artifact.MaxArtifactBytes+1))
			if mode == "deadline" {
				input = &blockingArtifactReader{done: make(chan struct{})}
				if _, e := f.s.DB.Exec(`UPDATE functions_jobs SET lease_expires_at=clock_timestamp()+interval '200 milliseconds' WHERE id=$1`, f.lease.JobID); e != nil {
					t.Fatal(e)
				}
			}
			started := time.Now()
			ack, e := f.closure.Upload(context.Background(), f.peer, f.lease.JobID, artifactLeaseProof(f.lease), input)
			if e == nil || ack.Accepted {
				t.Fatal("overflow/deadline ACK")
			}
			if mode == "deadline" && time.Since(started) > 3*time.Second {
				t.Fatal("blocking body exceeded current lease deadline")
			}
			release, e := f.closure.Transfers.Acquire(context.Background())
			if e != nil || release == nil {
				t.Fatal("upload failure leaked global slot", e)
			}
			release()
			var n int
			if e = f.s.DB.QueryRow(`SELECT count(*) FROM functions_idempotency WHERE operation='internal_worker_artifact_upload'`).Scan(&n); e != nil || n != 0 {
				t.Fatal("failed upload persisted ACK metadata", n, e)
			}
		})
	}
}
