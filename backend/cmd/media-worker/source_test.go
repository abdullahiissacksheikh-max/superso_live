package main

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/google/uuid"
)

func TestConfineSource(t *testing.T) {
	root, outside := t.TempDir(), t.TempDir()
	project, other := uuid.New(), uuid.New()
	for _, id := range []uuid.UUID{project, other} {
		if err := os.Mkdir(filepath.Join(root, id.String()), 0o700); err != nil {
			t.Fatal(err)
		}
	}
	dir := filepath.Join(root, project.String())
	inside, secret := filepath.Join(dir, "in.mp4"), filepath.Join(outside, "secret")
	neighbour := filepath.Join(root, other.String(), "theirs.mp4")
	if err := os.WriteFile(neighbour, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	for _, p := range []string{inside, secret} {
		if err := os.WriteFile(p, nil, 0o600); err != nil {
			t.Fatal(err)
		}
	}
	link := filepath.Join(dir, "link")
	if err := os.Symlink(secret, link); err != nil {
		t.Fatal(err)
	}
	t.Setenv("MEDIA_WORKER_SOURCE_ROOT", "")
	if _, err := confineSource(project, inside); err == nil {
		t.Error("accepted a source without a configured root")
	}
	t.Setenv("MEDIA_WORKER_SOURCE_ROOT", root)
	if _, err := confineSource(project, inside); err != nil {
		t.Errorf("refused a file inside the root: %v", err)
	}
	for _, p := range []string{secret, link, neighbour, dir + "/../" + other.String() + "/theirs.mp4", "/etc/passwd"} {
		if _, err := confineSource(project, p); err == nil {
			t.Errorf("accepted %s", p)
		}
	}
}
