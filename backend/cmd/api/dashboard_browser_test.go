package main

import (
	"bytes"
	"context"
	"encoding/json"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"

	"superso.io/core/internal/modules/database/handler"
)

// Exercise the real React intent and approval components against the composite
// dashboard routes. Synthetic owner token travels only on the child pipe.
func TestDisposableDashboardBrowser(t *testing.T) {
	if os.Getenv("SUPERSO_DASHBOARD_BROWSER") != "1" {
		t.Skip("requires Chromium and local disposable PG harness")
	}
	if os.Getenv("MGMT_CORE_TEST_DSN") == "" {
		t.Fatal("explicit browser fixture requires disposable PostgreSQL")
	}
	for _, scenario := range []string{"apply", "stale", "cancel"} {
		t.Run(scenario, func(t *testing.T) { exerciseDashboardPlan(t, scenario) })
	}
}

func exerciseDashboardPlan(t *testing.T, scenario string) {
	// Hold only the cancellation case until the HTTP acknowledgement so
	// cancellation of queued work is deterministic even on a fast host.
	resume := filepath.Join(t.TempDir(), "cancel-ack")
	f := newCompositeManagementFixture(t)
	token := f.grant(t, []string{"configuration.read", "configuration.plan", "configuration.apply", "collections.read", "collections.write", "rules.read", "indexes.read", "operations.read"})
	f.runPlan(t, token, "0", map[string]any{"commands": []any{map[string]any{"method": "POST", "route": "/database/collections", "expected_revision": "0", "spec": map[string]any{"path": "intent_items"}}}})
	f.app.Get("/api/v1/projects/:projectId/database/collections", handler.NewCollectionHandler(f.services.Collection).ListCollections)
	ln, e := net.Listen("tcp4", "127.0.0.1:5176")
	if e != nil {
		t.Fatal(e)
	}
	go func() { _ = f.app.Listener(ln) }()
	defer f.app.Shutdown()
	ctx, cancel := context.WithTimeout(context.Background(), 90*time.Second)
	defer cancel()
	done := make(chan error, 1)
	go func() {
		tick := time.NewTicker(time.Millisecond * 150)
		defer tick.Stop()
		for {
			select {
			case <-ctx.Done():
				done <- nil
				return
			case <-tick.C:
				if scenario == "cancel" {
					if _, err := os.Stat(resume); os.IsNotExist(err) {
						continue
					} else if err != nil {
						done <- err
						return
					}
				}
				if _, err := f.coordinator.RunOnce(ctx); err != nil && ctx.Err() == nil {
					done <- err
					return
				}
			}
		}
	}()
	cmd := exec.CommandContext(ctx, "node", "../../../frontend/tests/management/browser.mjs")
	data, _ := json.Marshal([]string{f.project.String(), f.dashboardJWT, scenario, resume})
	cmd.Stdin = bytes.NewReader(data)
	out, e := cmd.CombinedOutput()
	cancel()
	if err := <-done; err != nil {
		t.Fatal(err)
	}
	if e != nil {
		t.Fatalf("dashboard browser: %v %s", e, out)
	}
	var count int
	expected := 1
	if scenario == "cancel" {
		expected = 0
	}
	if e = f.db.QueryRow("SELECT count(*) FROM db_indexes WHERE project_id=$1 AND state='ready' AND physical_verified", f.project).Scan(&count); e != nil || count != expected {
		t.Fatal("physical verification", e, count)
	}
}
