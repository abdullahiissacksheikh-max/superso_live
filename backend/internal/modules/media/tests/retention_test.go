package tests

import (
	"context"
	"encoding/json"
	"github.com/google/uuid"
	"os/exec"
	"path/filepath"
	"superso.io/core/internal/modules/media/engine"
	mediaService "superso.io/core/internal/modules/media/service"
	storagedto "superso.io/core/internal/modules/storage/dto"
	storageservice "superso.io/core/internal/modules/storage/service"
	"testing"
	"time"
)

func TestCaptureRetentionBoundary(t *testing.T) {
	e := getEnv(t)
	ctx := context.Background()
	a := newTenant(t, e)
	host := newUser(t, e, a, "host")
	sess := createLiveSession(t, e, a, host, nil)
	pid := mustJoin(t, e, a, sess.ID, host, nil).Participant.ID
	root := t.TempDir()
	t.Setenv("STORAGE_LOCAL_ROOT", root)
	files := storageservice.NewStorageServices(e.db)
	if _, err := files.UpsertProviderConfig(ctx, a.ProjectID, storagedto.UpsertProviderConfigRequest{Provider: "local", IsEnabled: true, IsDefault: true, Config: map[string]any{"base_path": root, "base_url": "http://unused.invalid"}}); err != nil {
		t.Fatal(err)
	}
	storage := mediaService.NewMediaStorageIntegration(files)
	e.svcs.SetRecordingStorage(storage)
	path := filepath.Join(t.TempDir(), "retention.mkv")
	if err := exec.Command("ffmpeg", "-loglevel", "error", "-f", "lavfi", "-i", "sine=frequency=700:sample_rate=48000", "-t", "1", "-c:a", "libopus", path).Run(); err != nil {
		t.Fatal(err)
	}
	type capture struct{ id, file uuid.UUID }
	makeCapture := func(old, terminal bool) capture {
		id := uuid.New()
		ref, err := storage.StoreTracks(ctx, a.ProjectID, id, []engine.RecordedTrack{{ParticipantID: pid, Kind: "audio", Source: "microphone", Path: path}})
		if err != nil {
			t.Fatal(err)
		}
		raw, err := json.Marshal(ref)
		if err != nil {
			t.Fatal(err)
		}
		// Seed history at insert. The production update trigger always stamps now.
		state := "pending"
		if terminal {
			state = "cancelled"
		}
		if _, err = e.db.Exec(`INSERT INTO live_processing_jobs(id,session_id,project_id,job_type,state,source_ref,created_at,updated_at)
 VALUES($1,$2,$3,'record_composite',$4,$5,now()-interval '2 days',CASE WHEN $6 THEN now()-interval '2 days' ELSE now() END)`, id, sess.ID, a.ProjectID, state, raw, old); err != nil {
			t.Fatal(err)
		}
		return capture{id, ref.Tracks[0].FileID}
	}
	fresh, pending, old := makeCapture(false, true), makeCapture(true, false), makeCapture(true, true)
	t.Setenv("MEDIA_RECORDING_RETENTION_DAYS", "1")
	run, cancel := context.WithCancel(ctx)
	done := make(chan struct{})
	go func() { defer close(done); e.svcs.RunCaptureRetention(run) }()
	defer func() { cancel(); <-done }()
	waitFor(t, 5*time.Second, "expired capture removed", func() bool {
		var removed bool
		return e.db.QueryRow("SELECT deleted_at IS NOT NULL FROM live_processing_jobs WHERE id=$1", old.id).Scan(&removed) == nil && removed
	})
	if _, err := files.GetFile(ctx, old.file, a.ProjectID); err == nil {
		t.Fatal("expired object retained")
	}
	for _, c := range []capture{fresh, pending} {
		if _, err := e.svcs.GetJob(ctx, c.id); err != nil {
			t.Fatal(err)
		}
		checkTone(t, markerFile(t, files, a.ProjectID, c.file), 700)
	}
	if _, err := e.svcs.CancelJob(ctx, pending.id, sess.ID, a.ProjectID); err != nil {
		t.Fatal(err)
	}
}

func TestExportRemovalInterlocks(t *testing.T) {
	e := getEnv(t)
	ctx := context.Background()
	a := newTenant(t, e)
	host := newUser(t, e, a, "host")
	sess := createLiveSession(t, e, a, host, nil)
	parent := uuid.New()
	mustExec(t, e, `INSERT INTO live_processing_jobs(id,session_id,project_id,job_type,state)
 VALUES($1,$2,$3,'record_composite','done')`, parent, sess.ID, a.ProjectID)
	children := []uuid.UUID{uuid.New(), uuid.New(), uuid.New()}
	for i, state := range []string{"pending", "claimed", "running"} {
		mustExec(t, e, `INSERT INTO live_processing_jobs(id,session_id,project_id,job_type,state,source_ref)
 VALUES($1,$2,$3,'record_individual',$4,jsonb_build_object('capture_id',$5::text))`, children[i], sess.ID, a.ProjectID, state, parent.String())
	}
	store := e.svcs.ActiveRepository()
	if err := e.svcs.DeleteJob(ctx, parent, sess.ID, a.ProjectID); err == nil {
		t.Fatal("running child must prevent parent deletion")
	}
	for i, state := range []string{"pending", "claimed", "running"} {
		j, err := store.GetJob(ctx, children[i])
		if err != nil || string(j.State) != state || j.DeletedAt != nil {
			t.Fatal("partial removal on busy", err)
		}
	}
	mustExec(t, e, "UPDATE live_processing_jobs SET state='done' WHERE id=$1", children[2])
	p, err := store.GetJob(ctx, parent)
	if err != nil {
		t.Fatal(err)
	}
	ids, busy, err := store.BeginCaptureRemoval(ctx, p)
	if err != nil || busy || len(ids) != 3 {
		t.Fatal("failed to fence children", err)
	}
	if err := store.LockExportParent(ctx, parent, sess.ID, a.ProjectID); err == nil {
		t.Fatal("new export allowed during deletion")
	}
	// Simulate a restart between deletion intent and Storage cleanup.
	t.Setenv("MEDIA_RECORDING_RETENTION_DAYS", "")
	run, cancel := context.WithCancel(ctx)
	done := make(chan struct{})
	go func() { defer close(done); e.svcs.RunCaptureRetention(run) }()
	defer func() { cancel(); <-done }()
	waitFor(t, 5*time.Second, "interrupted deletion reconciled", func() bool {
		for _, id := range append(children, parent) {
			j, err := store.GetJob(ctx, id)
			if err != nil || j.DeletedAt == nil || !j.State.IsTerminal() {
				return false
			}
		}
		return true
	})
}
