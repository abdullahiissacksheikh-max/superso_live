package guestbridge

import (
	"bytes"
	"context"
	"crypto/ed25519"
	"encoding/json"
	"io"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	fnruntime "superso.io/core/internal/modules/functions/runtime"
)

func buildFixture(t *testing.T) (fixture, []byte) {
	t.Helper()
	f := setup(t)
	b := f.a.Binding
	b.Kind = "build"
	b.DeploymentID = nil
	b.ExecutionID = nil
	b.ExecutionAttemptID = nil
	b.ApplicationSHA256 = ""
	b.BuilderSHA256 = strings.Repeat("d", 64)
	source := bytes.Repeat([]byte("trusted synthetic source bytes"), 4000)
	manifest, _ := json.Marshal(fnruntime.SourceManifest{RuntimeID: b.RuntimeKey, EntryPoint: "handler.mjs", DependencyManifest: "package.json", Lockfile: "package-lock.json", Protocol: fnruntime.Protocol})
	r := fnruntime.BuildRequest{Protocol: fnruntime.Protocol, JobID: b.JobID, LeaseID: b.LeaseID, SourceID: b.SourceID, BuildID: b.BuildID, ProjectID: b.ProjectID, Environment: b.Environment, FunctionID: b.FunctionID, RuntimeID: b.RuntimeKey, Language: "javascript", SourceSHA256: sha(source), SourceManifestSHA256: sha(manifest), BuildProfileSHA256: strings.Repeat("f", 64), ImageSHA256: strings.Repeat("e", 64), AdapterSHA256: b.AdapterSHA256, DeadlineAt: b.Deadline, SourceSizeBytes: int64(len(source)), Manifest: manifest, BudgetSchema: "superso.functions.build-reservation/2", Resources: fnruntime.BuildResources{MemoryMiB: 1024, CPUMillis: 1000, PIDs: 128, TmpMiB: 64, ScratchMiB: 1024, DeadlineSeconds: 300, ArtifactBytes: 100 << 20, LogBytes: 1 << 20, StorageBytes: 101 << 20}}
	raw, _ := json.Marshal(r)
	b.RequestSHA256 = sha(raw)
	f.a = Assignment{Binding: b, Request: raw}
	f.profile.Kind = "build"
	f.profile.BuilderSHA256 = b.BuilderSHA256
	f.sign()
	return f, source
}

type dualConnector struct{ control, source ControlConn }

func (c dualConnector) Connect(context.Context, Binding) (ControlConn, error) { return c.control, nil }
func (c dualConnector) ConnectSource(context.Context, Binding) (ControlConn, error) {
	return c.source, nil
}

type sourceProvider struct{ data []byte }

func (p sourceProvider) OpenSource(context.Context, Binding, fnruntime.BuildRequest) (io.ReadCloser, error) {
	return io.NopCloser(bytes.NewReader(p.data)), nil
}

type memorySourceStager struct{ q *quarantine }

func (s memorySourceStager) Begin(context.Context, fnruntime.BuildRequest) (sourceStage, error) {
	return s.q, nil
}
func TestBuildBoundaryTransfersTrustedBytesOnlyToMemoryStaging(t *testing.T) {
	f, data := buildFixture(t)
	hc, gc := pair(t)
	hs, gs := pair(t)
	h, stop := hostFixture(f, hc)
	h.Connector = dualConnector{hc, hs}
	h.Source = sourceProvider{data}
	q := &quarantine{}
	done := make(chan error, 1)
	go func() {
		defer gc.Close()
		done <- serve(context.Background(), gc, f.profile, fakeRunner(func(ctx context.Context, a Assignment, _, _ io.Writer) ([]byte, error) {
			if e := receiveBuildSource(ctx, gs, a, f.profile.assignmentKeys(), memorySourceStager{q}); e != nil {
				return nil, e
			}
			return []byte(`{"protocol":"superso.functions/1","error":{"code":"USER_ERROR","message":"Synthetic builder intentionally unavailable."}}`), nil
		}))
	}()
	out, e := h.Run(context.Background(), f.s)
	if e != nil || !bytes.Contains(out, []byte(`"error"`)) {
		t.Fatalf("build boundary %s %v", out, e)
	}
	if e = <-done; e != nil || !q.sealed || q.aborted || !bytes.Equal(q.Bytes(), data) || stop.n != 1 {
		t.Fatal("source/stop boundary", e)
	}
	if f.a.Binding.ImageSHA256 == strings.Repeat("e", 64) {
		t.Fatal("fixture failed to distinguish build and target execution images")
	}
}
func TestBuildSourceRejectsCorruptionLengthAndTrailingBytes(t *testing.T) {
	for _, mode := range []string{"hash", "short", "trailing", "wrong-lease", "wrong-request", "cancel"} {
		t.Run(mode, func(t *testing.T) {
			f, data := buildFixture(t)
			hc, gc := pair(t)
			q := &quarantine{}
			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()
			go func() {
				defer gc.Close()
				s := f.s
				payload := data
				if mode == "wrong-lease" || mode == "wrong-request" {
					changed := f
					if mode == "wrong-lease" {
						changed.a.Binding.LeaseID = uuid.New()
						var r fnruntime.BuildRequest
						_ = json.Unmarshal(changed.a.Request, &r)
						r.LeaseID = changed.a.Binding.LeaseID
						changed.a.Request, _ = json.Marshal(r)
					} else {
						var r fnruntime.BuildRequest
						_ = json.Unmarshal(changed.a.Request, &r)
						r.BuildProfileSHA256 = strings.Repeat("3", 64)
						changed.a.Request, _ = json.Marshal(r)
					}
					changed.a.Binding.RequestSHA256 = sha(changed.a.Request)
					changed.sign()
					s = changed.s
				}
				_ = writeJSON(gc, s)
				switch mode {
				case "hash":
					payload = append([]byte(nil), data...)
					payload[0] ^= 1
				case "short":
					payload = data[:1]
				}
				_, _ = gc.Write(payload)
				if mode == "trailing" {
					_, _ = gc.Write([]byte{1})
				}
				if mode == "cancel" {
					cancel()
				}
				_ = gc.CloseWrite()
			}()
			e := receiveBuildSource(ctx, hc, f.a, map[string]ed25519.PublicKey{"fixture": f.pub}, memorySourceStager{q})
			if e == nil || q.sealed {
				t.Fatal("bad source accepted", mode, e)
			}
			if mode == "hash" || mode == "short" || mode == "trailing" {
				if !q.aborted {
					t.Fatal("bad stage retained without abort")
				}
			}
		})
	}
}
func TestBuildBindingAndBootNeverUseInvocationFallback(t *testing.T) {
	f, _ := buildFixture(t)
	if _, e := verifyAssignment(f.s, map[string]ed25519.PublicKey{"fixture": f.pub}, time.Now()); e != nil {
		t.Fatal("different target/build images rejected", e)
	}
	path, args, e := fixedCommand(f.profile)
	if e != nil || path != "/superso/builder" || len(args) != 0 {
		t.Fatal("build fallback", path, args, e)
	}
	bad := f.profile
	bad.BuilderSHA256 = ""
	if _, _, e = fixedCommand(bad); e == nil {
		t.Fatal("builder digest missing accepted")
	}
	if validateModeResult("build", []byte(`{"protocol":"superso.functions/1","output":{"compiled":true}}`)) == nil {
		t.Fatal("compiler success fabricated artifact readiness")
	}
	for _, mode := range []string{"application", "target-adapter", "execution", "source-size"} {
		t.Run(mode, func(t *testing.T) {
			f, _ := buildFixture(t)
			switch mode {
			case "application":
				f.a.Binding.ApplicationSHA256 = strings.Repeat("1", 64)
			case "execution":
				v := uuid.New()
				f.a.Binding.ExecutionID = &v
			case "target-adapter", "source-size":
				var r fnruntime.BuildRequest
				_ = json.Unmarshal(f.a.Request, &r)
				if mode == "target-adapter" {
					r.AdapterSHA256 = strings.Repeat("2", 64)
				} else {
					r.SourceSizeBytes = 10<<20 + 1
				}
				f.a.Request, _ = json.Marshal(r)
				f.a.Binding.RequestSHA256 = sha(f.a.Request)
			}
			f.sign()
			if _, e := verifyAssignment(f.s, map[string]ed25519.PublicKey{"fixture": f.pub}, time.Now()); e == nil {
				t.Fatal("wrong build binding accepted")
			}
		})
	}
}
