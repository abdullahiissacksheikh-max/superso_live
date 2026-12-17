// Offline canonical-wire test only. The signing key never leaves memory.
package main

import (
	"crypto/ed25519"
	"encoding/json"
	"os"
	"strings"
	"time"

	"github.com/google/uuid"
	obs "superso.io/core/internal/modules/functions/hostobservation"
	w "superso.io/core/internal/modules/functions/workerengine"
)

func main() {
	if run() != nil {
		os.Exit(1)
	}
}

func run() error {
	dir, e := os.MkdirTemp("", "synthetic-stop-")
	if e != nil {
		return e
	}
	defer os.RemoveAll(dir)
	root, e := os.OpenRoot(dir)
	if e != nil {
		return e
	}
	defer root.Close()
	key, priv, e := ed25519.GenerateKey(nil)
	if e != nil {
		return e
	}
	defer clear(priv)
	project, fn, app, ex, attempt := uuid.New(), uuid.New(), uuid.New(), uuid.New(), uuid.New()
	now := time.Now().Unix()
	s := obs.Stop{
		VMID: uuid.NewString(), ImageSHA256: strings.Repeat("a", 64), ApplicationSHA256: strings.Repeat("b", 64),
		SourceID: uuid.New(), Stage: "staging", Certificate: strings.Repeat("c", 64), Pool: "execution", Runtime: "node-v1",
		Binding: strings.Repeat("d", 64), Deployment: uuid.New(), ProjectID: project, FunctionID: fn, JobID: uuid.New(),
		LeaseID: uuid.New(), BuildID: uuid.New(), ApplicationDeployment: &app, ExecutionID: &ex, AttemptID: &attempt,
		Generation: 1, Issued: now, Expires: now + 120,
		Measurements: w.Measurements{Allocation: w.Allocation{MemoryMiB: 256, CPUMillis: 500, MaxDurationMS: 30000},
			DurationMS: 40, CPUMS: 10, PeakMemoryBytes: 4096, ColdStartMS: 4},
	}
	if e := obs.Publish(root, priv, s); e != nil {
		return e
	}
	packet, e := root.ReadFile("launcher-stop-" + s.Binding + ".json")
	if e != nil {
		return e
	}
	return json.NewEncoder(os.Stdout).Encode(map[string]any{
		"observation": json.RawMessage(packet),
		"deployment":  map[string]any{"declaredStage": s.Stage, "project": project, "fn": fn, "source": s.SourceID, "build": s.BuildID, "artifactSHA256": s.ApplicationSHA256, "deployment": app},
		"receipt":     map[string]any{"declaredStage": s.Stage, "execution": ex, "output": map[string]any{"ids": []uuid.UUID{project, fn, app, ex}, "digest": strings.Repeat("e", 64)}},
		"expected":    map[string]any{"stage": s.Stage, "runtime": s.Runtime, "authorityDeployment": s.Deployment, "certificateSHA256": s.Certificate, "physicalSHA256": s.Binding, "job": s.JobID, "lease": s.LeaseID, "attempt": attempt, "generation": 1, "imageSHA256": s.ImageSHA256, "launcherPublicKey": key},
	})
}
