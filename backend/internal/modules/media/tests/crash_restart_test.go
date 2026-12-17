package tests

import (
	"bytes"
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"

	"github.com/google/uuid"
	"superso.io/core/internal/modules/media/model"
	"superso.io/core/internal/modules/media/service"
)

// The coordinator lives outside both Media processes. Only the private spool,
// Storage Engine volume and PostgreSQL survive the kill. No client keys or
// application state are passed from the dead process to its replacement.
func runCaptureRestart(t *testing.T) {
	root, work := t.TempDir(), t.TempDir()
	if err := os.Chmod(root, 0700); err != nil {
		t.Fatal(err)
	}
	t.Setenv("MEDIA_CAPTURE_ROOT", root)
	t.Setenv("STORAGE_LOCAL_ROOT", work)
	t.Setenv("MEDIA_NODE_ID", "restart")
	t.Setenv("MEDIA_NODE_REGION", "r-"+uuid.NewString()[:12])
	t.Setenv("MEDIA_NODE_CAPACITY", "1")
	t.Setenv("MEDIA_NODE_ROUTES", "")
	ctx, cancel := context.WithTimeout(context.Background(), 100*time.Second)
	defer cancel()
	command := func(phase string) *exec.Cmd {
		cmd := exec.CommandContext(ctx, os.Args[0], "-test.v", "-test.run=^"+t.Name()+"$")
		cmd.Env = append(os.Environ(), "MEDIA_CAPTURE_TEST_CHILD="+phase)
		return cmd
	}
	live := command("1")
	live.Env = append(live.Env, "GORACE=halt_on_error=1")
	if err := live.Start(); err != nil {
		t.Fatal(err)
	}
	done := make(chan error, 1)
	go func() { done <- live.Wait() }()
	tick := time.NewTicker(100 * time.Millisecond)
	defer tick.Stop()
	for {
		select {
		case err := <-done:
			t.Fatalf("publisher exited before crash checkpoint: %v", err)
		case <-tick.C:
		}
		if _, err := os.Stat(filepath.Join(work, "kill-ready")); err == nil {
			break
		}
	}
	if err := live.Process.Kill(); err != nil {
		t.Fatal(err)
	}
	if err := <-done; err == nil || live.ProcessState.Success() {
		t.Fatal("publisher survived termination")
	}
	t.Log("terminated original process with durable active breakout media")
	restart := command("restart")
	if out, err := restart.CombinedOutput(); err != nil || !bytes.Contains(out, []byte("--- PASS: "+t.Name()+" (")) {
		t.Fatalf("fresh process recovery failed: %v (%d private diagnostic bytes)", err, len(out))
	}
	t.Log("new process recovered partial audio, reclaimed expired placement and delivered WebRTC packets")
}

func verifySuccessorRoom(t *testing.T, e *env, sess *model.LiveSession, pid uuid.UUID) {
	ctx := context.Background()
	var before int
	if err := e.db.QueryRow("SELECT count(*) FROM live_tracks WHERE session_id=$1 AND ended_at IS NULL", sess.ID).Scan(&before); err != nil || before < 1 {
		t.Fatal("no stale track to reconcile", err)
	}
	var predecessor uuid.UUID
	if err := e.db.QueryRow("SELECT node_id FROM live_placements WHERE session_id=$1 AND epoch=1", sess.ID).Scan(&predecessor); err != nil {
		t.Fatal(err)
	}
	waitFor(t, 25*time.Second, "natural expiry of old lease", func() bool {
		p, err := e.svcs.EnsurePlacement(ctx, sess.ID)
		if err != nil {
			t.Fatal(err)
		}
		return p.Epoch == 2 && p.Node.ID != predecessor
	})
	old, err := e.svcs.ParticipantInSession(ctx, sess.ID, pid)
	if err != nil || old.UserID == nil || old.Status != model.ParticipantStatusLeft {
		t.Fatal("old stay still live", err)
	}
	var open int
	if err := e.db.QueryRow("SELECT count(*) FROM live_tracks WHERE session_id=$1 AND ended_at IS NULL", sess.ID).Scan(&open); err != nil || open != 0 {
		t.Fatal("old track still active", err)
	}
	a := &tenant{ProjectID: sess.ProjectID}
	if err := e.db.QueryRow("SELECT developer_id FROM projects WHERE id=$1", a.ProjectID).Scan(&a.AdminID); err != nil {
		t.Fatal(err)
	}
	a.ReadKey = insertKey(t, e, a, `["read"]`)
	a.WriteKey = insertKey(t, e, a, `["write"]`)
	rejoined, err := e.svcs.Join(ctx, a.ProjectID, sess, service.JoinInput{UserID: old.UserID})
	if err != nil || rejoined.Participant.ID != pid {
		t.Fatal("failed to readmit original host", err)
	}
	watcher := mustJoin(t, e, a, sess.ID, newUser(t, e, a, "Observer"), nil)
	sub := dialSignal(t, e, a, sess.ID, "subscriber", watcher.Token)
	defer sub.close()
	pub := publish(t, dialSignal(t, e, a, sess.ID, "publisher", rejoined.Token), [][3]string{{"after-restart", "camera", "camera"}})
	defer func() { pub.halt(); pub.close() }()
	waitFor(t, 12*time.Second, "post-restart delivery", func() bool { return sub.count("after-restart") > 5 })
}
