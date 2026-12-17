package tests

import (
	"bytes"
	"context"
	"encoding/json"
	"github.com/google/uuid"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"testing"
	"time"
)

func TestMediaHTTPClients(t *testing.T) {
	if os.Getenv("MEDIA_TEST_CLIENTS") != "1" {
		t.Skip("use local/qualify-final-media.py after building the SDK tests")
	}
	e := getEnv(t)
	root, err := filepath.Abs("../../../../..")
	if err != nil {
		t.Fatal(err)
	}
	for _, item := range []struct{ app, dir, script string }{{"node", "supersosdk", "tests/interop/media-http.cjs"}, {"dart", "superso_flutter_sdk", "tool/media_http.dart"}} {
		t.Run(item.app, func(t *testing.T) {
			a := newTenant(t, e)
			host := newUser(t, e, a, "host")
			session := createLiveSession(t, e, a, host, nil)
			j := mustJoin(t, e, a, session.ID, host, nil)
			key := insertKey(t, e, a, `["read","write"]`)
			raw, err := json.Marshal(map[string]string{"key": key, "base": e.base + "/v1", "session": session.ID.String(), "project": a.ProjectID.String(), "pid": j.Participant.ID.String(), "proof": j.Token, "user": host.Token, "foreign": uuid.NewString()})
			if err != nil {
				t.Fatal(err)
			}
			ctx, cancel := context.WithTimeout(context.Background(), 40*time.Second)
			defer cancel()
			cmd := exec.CommandContext(ctx, item.app, item.script)
			cmd.Dir = filepath.Join(root, item.dir)
			cmd.Env = []string{"PATH=" + os.Getenv("PATH"), "HOME=" + t.TempDir(), "DART_SUPPRESS_ANALYTICS=true"}
			cmd.Stdin = bytes.NewReader(raw)
			out, err := cmd.Output()
			if err != nil || string(out) != "ok" {
				step, _ := strconv.Atoi(string(out))
				t.Fatalf("%s loopback contract failed at step %d", item.app, step)
			}
		})
	}
}
