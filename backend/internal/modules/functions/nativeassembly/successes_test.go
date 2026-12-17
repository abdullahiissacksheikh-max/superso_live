package nativeassembly

import (
	"context"
	"database/sql"
	"errors"
	"github.com/google/uuid"
	"strings"
	"superso.io/core/internal/modules/functions/migrations/testutil"
	"superso.io/core/internal/modules/functions/workerengine"
	"testing"
	"time"
)

type trackedSuccess struct {
	db    *sql.DB
	want  *sql.Tx
	calls int
	out   workerengine.SuccessAccounting
	err   error
}

func (s *trackedSuccess) Database() *sql.DB { return s.db }
func (s *trackedSuccess) Commit(ctx context.Context, tx *sql.Tx, p workerengine.Peer, j workerengine.Job, l workerengine.Lease, f workerengine.Finish) (workerengine.SuccessAccounting, error) {
	s.calls++
	if tx != s.want {
		return workerengine.SuccessAccounting{}, errors.New("different transaction")
	}
	if _, e := tx.ExecContext(ctx, `INSERT INTO assembly_marker(id,kind) VALUES($1,$2)`, j.ID, j.Kind); e != nil {
		return workerengine.SuccessAccounting{}, e
	}
	return s.out, s.err
}
func muxPhysical(kind string) (workerengine.Peer, workerengine.Job, workerengine.Lease, workerengine.Finish) {
	p := workerengine.Peer{ID: uuid.New(), Pool: kind, CertificateFingerprint: strings.Repeat("a", 64)}
	j := workerengine.Job{ID: uuid.New(), ProjectID: uuid.New(), FunctionID: uuid.New(), ResourceID: uuid.New(), Environment: "development", Kind: kind, DeadlineAt: time.Now().Add(time.Minute)}
	l := workerengine.Lease{JobID: j.ID, LeaseID: uuid.New(), Kind: kind, ProjectID: j.ProjectID, Environment: j.Environment, FunctionID: j.FunctionID, ResourceID: j.ResourceID, Generation: 2, LeaseToken: strings.Repeat("x", 32), DeadlineAt: j.DeadlineAt}
	f := workerengine.Finish{Proof: workerengine.Proof{LeaseID: l.LeaseID, Generation: l.Generation, LeaseToken: l.LeaseToken}, Kind: kind, Outcome: "succeeded"}
	switch kind {
	case "build":
		j.BuildID = &j.ResourceID
		id := uuid.New()
		f.ArtifactID = &id
	case "execution":
		j.ExecutionID = &j.ResourceID
		deployment := uuid.New()
		j.DeploymentID = &deployment
		f.Output = []byte("{}")
		id := uuid.New()
		l.ExecutionAttemptID = &id
	case "readiness":
		j.DeploymentID = &j.ResourceID
		valid := true
		f.ProtocolValid = &valid
	}
	if kind != "build" {
		build, version, source, artifact, configuration := uuid.New(), uuid.New(), uuid.New(), uuid.New(), uuid.New()
		j.BuildID, j.VersionID, j.SourceID, j.ArtifactID, j.ConfigurationID = &build, &version, &source, &artifact, &configuration
		j.RuntimeID = uuid.New()
		j.RuntimeKey = "test-runtime"
		j.Runtime.ID, j.Runtime.Status = j.RuntimeKey, "qualified"
		sourceID, artifactID := source, artifact
		l.SourceID, l.ArtifactID = &sourceID, &artifactID
	}
	l.ExpiresAt = j.DeadlineAt.Add(-time.Second)
	return p, j, l, f
}
func TestSuccessMuxUsesOneOriginalKindAndExistingSQLTransaction(t *testing.T) {
	db, _ := testutil.New(t)
	if _, e := db.Exec(`CREATE TABLE assembly_marker(id uuid PRIMARY KEY,kind text NOT NULL)`); e != nil {
		t.Fatal(e)
	}
	for _, kind := range []string{"build", "execution", "readiness"} {
		t.Run(kind, func(t *testing.T) {
			p, j, l, f := muxPhysical(kind)
			tx, e := db.Begin()
			if e != nil {
				t.Fatal(e)
			}
			defer tx.Rollback()
			build, execution, readiness := &trackedSuccess{db: db.DB, want: tx}, &trackedSuccess{db: db.DB, want: tx}, &trackedSuccess{db: db.DB, want: tx}
			id := uuid.New()
			// Configure distinct exact IDs: mux must return them unchanged and never
			// convert advisory byte counts into a native storage charge.
			if kind == "build" {
				build.out = workerengine.SuccessAccounting{VersionID: &id, StorageObjectIDs: []uuid.UUID{*f.ArtifactID}}
			}
			execution.out = workerengine.SuccessAccounting{ResultObjectID: &id, StorageObjectIDs: []uuid.UUID{id}}
			mux, e := NewSuccessesMux(db.DB, build, execution, readiness)
			if e != nil {
				t.Fatal(e)
			}
			out, e := mux.Commit(context.Background(), tx, p, j, l, f)
			if e != nil {
				t.Fatal(e)
			}
			if build.calls+execution.calls+readiness.calls != 1 {
				t.Fatal("multiple success adapters invoked")
			}
			if kind == "build" && (build.calls != 1 || out.VersionID != &id) || kind == "execution" && (execution.calls != 1 || out.ResultObjectID != &id) || kind == "readiness" && readiness.calls != 1 {
				t.Fatal("wrong originalkind dispatcher")
			}
			if e = tx.Rollback(); e != nil {
				t.Fatal(e)
			}
			var n int
			if e = db.QueryRow(`SELECT count(*) FROM assembly_marker`).Scan(&n); e != nil || n != 0 {
				t.Fatal("adapter committed outside parent TX", n, e)
			}
		})
	}
}
func TestSuccessMuxRejectsWrongAuthorityAndMissingReadinessBeforeAdapter(t *testing.T) {
	db, _ := testutil.New(t)
	tx, e := db.Begin()
	if e != nil {
		t.Fatal(e)
	}
	defer tx.Rollback()
	target := &trackedSuccess{db: db.DB, want: tx}
	mux, e := NewSuccessesMux(db.DB, target, target, nil)
	if e != nil {
		t.Fatal(e)
	}
	cases := map[string]func(*workerengine.Peer, *workerengine.Job, *workerengine.Lease, *workerengine.Finish){"pool": func(p *workerengine.Peer, _ *workerengine.Job, _ *workerengine.Lease, _ *workerengine.Finish) {
		p.Pool = "execution"
	}, "job": func(_ *workerengine.Peer, _ *workerengine.Job, l *workerengine.Lease, _ *workerengine.Finish) {
		l.JobID = uuid.New()
	}, "resource": func(_ *workerengine.Peer, _ *workerengine.Job, l *workerengine.Lease, _ *workerengine.Finish) {
		l.ResourceID = uuid.New()
	}, "generation": func(_ *workerengine.Peer, _ *workerengine.Job, _ *workerengine.Lease, f *workerengine.Finish) {
		f.Generation++
	}, "token": func(_ *workerengine.Peer, _ *workerengine.Job, _ *workerengine.Lease, f *workerengine.Finish) {
		f.LeaseToken = "wrong"
	}, "finishkind": func(_ *workerengine.Peer, _ *workerengine.Job, _ *workerengine.Lease, f *workerengine.Finish) {
		f.Kind = "execution"
	}, "outcome": func(_ *workerengine.Peer, _ *workerengine.Job, _ *workerengine.Lease, f *workerengine.Finish) {
		f.Outcome = "failed"
	}, "parent": func(_ *workerengine.Peer, j *workerengine.Job, _ *workerengine.Lease, _ *workerengine.Finish) {
		id := uuid.New()
		j.BuildID = &id
	}, "scope": func(_ *workerengine.Peer, _ *workerengine.Job, l *workerengine.Lease, _ *workerengine.Finish) {
		l.ProjectID = uuid.New()
	}}
	for name, mutate := range cases {
		t.Run(name, func(t *testing.T) {
			p, j, l, f := muxPhysical("build")
			mutate(&p, &j, &l, &f)
			if _, e := mux.Commit(context.Background(), tx, p, j, l, f); e == nil {
				t.Fatal("invalid original authority dispatched")
			}
			if target.calls != 0 {
				t.Fatal("rejected request reached provider")
			}
		})
	}
	p, j, l, f := muxPhysical("readiness")
	if _, e := mux.Commit(context.Background(), tx, p, j, l, f); e == nil || target.calls != 0 {
		t.Fatal("unimplemented readiness accepted")
	}
	if _, e := NewSuccessesMux(db.DB, target, target, (*trackedSuccess)(nil)); e == nil {
		t.Fatal("typednil readiness accepted")
	}
	if _, e := NewSuccessesMux(db.DB, &trackedSuccess{db: &sql.DB{}}, target, nil); e == nil {
		t.Fatal("foreign DB target accepted")
	}
}

func TestSuccessMuxRejectsWrongProjectionAndPreservesCallerRollback(t *testing.T) {
	db, _ := testutil.New(t)
	if _, e := db.Exec(`CREATE TABLE assembly_marker(id uuid PRIMARY KEY,kind text NOT NULL)`); e != nil {
		t.Fatal(e)
	}
	for _, mode := range []string{"advisory-charge", "wrong-object", "cross-kind", "readiness-output", "adapter-error"} {
		t.Run(mode, func(t *testing.T) {
			kind := "build"
			if mode == "readiness-output" {
				kind = "readiness"
			}
			p, j, l, f := muxPhysical(kind)
			tx, e := db.Begin()
			if e != nil {
				t.Fatal(e)
			}
			defer tx.Rollback()
			id := uuid.New()
			target := &trackedSuccess{db: db.DB, want: tx, out: workerengine.SuccessAccounting{VersionID: &id}}
			if kind == "build" {
				target.out.StorageObjectIDs = []uuid.UUID{*f.ArtifactID}
			}
			switch mode {
			case "advisory-charge":
				target.out.NewStorageBytes = 1
			case "wrong-object":
				target.out.StorageObjectIDs = []uuid.UUID{uuid.New()}
			case "cross-kind":
				target.out.ResultObjectID = &id
			case "adapter-error":
				target.err = errors.New("owned simulated failed proof")
			}
			mux, e := NewSuccessesMux(db.DB, target, target, target)
			if e != nil {
				t.Fatal(e)
			}
			out, e := mux.Commit(context.Background(), tx, p, j, l, f)
			if e == nil || out.VersionID != nil || out.ResultObjectID != nil || len(out.StorageObjectIDs) != 0 {
				t.Fatal("unsafe success projection escaped", out, e)
			}
			if target.calls != 1 {
				t.Fatal("wrong callback count")
			}
			if e = tx.Rollback(); e != nil {
				t.Fatal(e)
			}
			var n int
			if e = db.QueryRow(`SELECT count(*) FROM assembly_marker`).Scan(&n); e != nil || n != 0 {
				t.Fatal("failed callback escaped existing TX", n, e)
			}
		})
	}
}

func TestSuccessMuxRejectsUnavailableTransactionContextAndUnknownKind(t *testing.T) {
	db, _ := testutil.New(t)
	tx, e := db.Begin()
	if e != nil {
		t.Fatal(e)
	}
	defer tx.Rollback()
	target := &trackedSuccess{db: db.DB, want: tx}
	mux, e := NewSuccessesMux(db.DB, target, target, nil)
	if e != nil {
		t.Fatal(e)
	}
	p, j, l, f := muxPhysical("build")
	if _, e = mux.Commit(context.Background(), nil, p, j, l, f); e == nil {
		t.Fatal("nil transaction accepted")
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, e = mux.Commit(ctx, tx, p, j, l, f); e == nil {
		t.Fatal("canceled context accepted")
	}
	p.Pool = "other"
	j.Kind = "other"
	l.Kind = "other"
	f.Kind = "other"
	if _, e = mux.Commit(context.Background(), tx, p, j, l, f); e == nil {
		t.Fatal("unknownkind dispatched")
	}
	if target.calls != 0 {
		t.Fatal("invalid authority reached adapter")
	}
	if _, e = NewSuccessesMux(db.DB, (*trackedSuccess)(nil), target, nil); e == nil {
		t.Fatal("typednil build accepted")
	}
	if _, e = NewSuccessesMux(db.DB, target, (*trackedSuccess)(nil), nil); e == nil {
		t.Fatal("typednil execution accepted")
	}
}

func TestSuccessMuxRejectsIncompleteOrChangedDeploymentLineage(t *testing.T) {
	db, _ := testutil.New(t)
	tx, err := db.Begin()
	if err != nil {
		t.Fatal(err)
	}
	defer tx.Rollback()
	target := &trackedSuccess{db: db.DB, want: tx}
	mux, err := NewSuccessesMux(db.DB, target, target, target)
	if err != nil {
		t.Fatal(err)
	}
	for _, kind := range []string{"execution", "readiness"} {
		for name, change := range map[string]func(*workerengine.Job, *workerengine.Lease){
			"missing-build":      func(j *workerengine.Job, _ *workerengine.Lease) { j.BuildID = nil },
			"zero-configuration": func(j *workerengine.Job, _ *workerengine.Lease) { *j.ConfigurationID = uuid.Nil },
			"missing-deployment": func(j *workerengine.Job, _ *workerengine.Lease) { j.DeploymentID = nil },
			"missing-version":    func(j *workerengine.Job, _ *workerengine.Lease) { j.VersionID = nil },
			"source":             func(_ *workerengine.Job, l *workerengine.Lease) { *l.SourceID = uuid.New() },
			"artifact":           func(_ *workerengine.Job, l *workerengine.Lease) { *l.ArtifactID = uuid.New() },
			"deadline":           func(_ *workerengine.Job, l *workerengine.Lease) { l.DeadlineAt = l.DeadlineAt.Add(time.Second) },
			"runtime":            func(j *workerengine.Job, _ *workerengine.Lease) { j.Runtime.Status = "revoked" },
		} {
			t.Run(kind+"/"+name, func(t *testing.T) {
				p, j, l, f := muxPhysical(kind)
				change(&j, &l)
				if _, err := mux.Commit(context.Background(), tx, p, j, l, f); err == nil || target.calls != 0 {
					t.Fatal("unbound deployment reached adapter")
				}
			})
		}
	}
}
