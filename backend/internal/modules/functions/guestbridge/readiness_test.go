package guestbridge

import (
	"context"
	"crypto/ed25519"
	"encoding/json"
	"io"
	"testing"
	"time"

	"github.com/google/uuid"
	fnruntime "superso.io/core/internal/modules/functions/runtime"
)

func readinessFixture(t *testing.T) fixture {
	t.Helper()
	f := setup(t)
	b := f.a.Binding
	b.Kind = "readiness"
	b.ExecutionID = nil
	b.ExecutionAttemptID = nil
	r := fnruntime.ReadinessRequest{Protocol: fnruntime.Protocol, JobID: b.JobID, LeaseID: b.LeaseID, DeadlineAt: b.Deadline, Input: json.RawMessage("null"), Context: fnruntime.ReadinessContext{ProjectID: b.ProjectID, Environment: b.Environment, FunctionID: b.FunctionID, DeploymentID: *b.DeploymentID}}
	raw, _ := json.Marshal(r)
	b.RequestSHA256 = sha(raw)
	f.a = Assignment{Binding: b, Request: raw}
	f.profile.Kind = "readiness"
	f.sign()
	return f
}
func TestReadinessPrivateBridgeUsesRealPhysicalIDsWithoutExecutingAdapter(t *testing.T) {
	f := readinessFixture(t)
	hc, gc := pair(t)
	h, s := hostFixture(f, hc)
	called := false
	done := make(chan error, 1)
	go func() {
		defer gc.Close()
		done <- serve(context.Background(), gc, f.profile, fakeRunner(func(_ context.Context, a Assignment, logs, stderr io.Writer) ([]byte, error) {
			called = true
			r, e := fnruntime.DecodeReadinessRequest(a.Request, time.Now())
			if e != nil || r.JobID != f.a.Binding.JobID || r.LeaseID != f.a.Binding.LeaseID || a.Binding.ExecutionID != nil || a.Binding.ExecutionAttemptID != nil {
				return nil, ErrProtocol
			}
			if _, e = logs.Write([]byte("synthetic import probe")); e != nil {
				return nil, e
			}
			return fnruntime.ReadinessResult(), nil
		}))
	}()
	out, e := h.Run(context.Background(), f.s)
	if e != nil || fnruntime.ValidateReadinessResult(out) != nil {
		t.Fatalf("probe exchange %s %v", out, e)
	}
	if e = <-done; e != nil || !called || s.n != 1 {
		t.Fatalf("probe/teardown %v", e)
	}
}
func TestReadinessSignedBootModeCannotBeOverriddenByAssignment(t *testing.T) {
	f := readinessFixture(t)
	hc, gc := pair(t)
	h, s := hostFixture(f, hc)
	f.profile.Kind = "execution"
	called := false
	done := make(chan error, 1)
	go func() {
		defer gc.Close()
		done <- serve(context.Background(), gc, f.profile, fakeRunner(func(context.Context, Assignment, io.Writer, io.Writer) ([]byte, error) {
			called = true
			return fnruntime.ReadinessResult(), nil
		}))
	}()
	if out, e := h.Run(context.Background(), f.s); e == nil || out != nil {
		t.Fatal("wrong boot mode accepted")
	}
	if e := <-done; e == nil || called || s.n != 1 {
		t.Fatal("runner reached under mismatched trusted boot mode", e)
	}
}
func TestReadinessRequestRejectsIdentityAuthorityAndCallerModeInjection(t *testing.T) {
	for _, mode := range []string{"execution-id", "attempt", "subject", "secret", "grant", "input", "job", "lease", "tenant", "deployment", "deadline", "argv", "explicit-null-execution-binding"} {
		t.Run(mode, func(t *testing.T) {
			f := readinessFixture(t)
			var r map[string]json.RawMessage
			_ = json.Unmarshal(f.a.Request, &r)
			id, _ := json.Marshal(uuid.NewString())
			switch mode {
			case "execution-id":
				r["execution_id"] = id
			case "attempt":
				r["attempt"] = json.RawMessage("1")
			case "subject":
				var ctx map[string]json.RawMessage
				_ = json.Unmarshal(r["context"], &ctx)
				ctx["subject_id"] = id
				r["context"], _ = json.Marshal(ctx)
			case "secret":
				r["secrets"] = json.RawMessage(`{"FORBIDDEN":"synthetic"}`)
			case "grant":
				r["grants"] = json.RawMessage(`[{"service":"database"}]`)
			case "input":
				r["input"] = json.RawMessage(`{"execute":"handler"}`)
			case "job":
				r["job_id"] = id
			case "lease":
				r["lease_id"] = id
			case "tenant", "deployment":
				var ctx map[string]json.RawMessage
				_ = json.Unmarshal(r["context"], &ctx)
				key := "project_id"
				if mode == "deployment" {
					key = "deployment_id"
				}
				ctx[key] = id
				r["context"], _ = json.Marshal(ctx)
			case "deadline":
				r["deadline_at"], _ = json.Marshal(f.a.Binding.Deadline.Add(time.Second))
			case "argv":
				r["argv"] = json.RawMessage(`["--execution"]`)
			}
			f.a.Request, _ = json.Marshal(r)
			f.a.Binding.RequestSHA256 = sha(f.a.Request)
			f.sign()
			if mode == "explicit-null-execution-binding" {
				var outer map[string]json.RawMessage
				_ = json.Unmarshal(f.s.Payload, &outer)
				var b map[string]json.RawMessage
				_ = json.Unmarshal(outer["binding"], &b)
				b["execution_id"] = json.RawMessage("null")
				outer["binding"], _ = json.Marshal(b)
				f.s.Payload, _ = json.Marshal(outer)
				f.s.Signature = ed25519.Sign(f.key, append([]byte(assignmentDomain), f.s.Payload...))
			}
			if _, e := verifyAssignment(f.s, map[string]ed25519.PublicKey{"fixture": f.pub}, time.Now()); e == nil {
				t.Fatal("probe accepted forbidden identity/authority/mode", mode)
			}
		})
	}
}
func TestReadinessResultCannotBecomeHandlerOutput(t *testing.T) {
	for _, raw := range []string{`{"protocol":"superso.functions/1","output":null}`, `{"protocol":"superso.functions/1","output":{"ready":false}}`, `{"protocol":"superso.functions/1","output":{"ready":true,"data":"forged"}}`} {
		if validateModeResult("readiness", []byte(raw)) == nil {
			t.Fatal("handler output treated as readiness", raw)
		}
	}
	if validateModeResult("readiness", []byte(`{"protocol":"superso.functions/1","error":{"code":"PROTOCOL_ERROR","message":"Import probe failed."}}`)) != nil {
		t.Fatal("safe failed probe rejected")
	}
}
func TestTrustedFixedAdapterArguments(t *testing.T) {
	args, e := fixedAdapterArguments("execution")
	if e != nil || len(args) != 0 {
		t.Fatal(args, e)
	}
	args, e = fixedAdapterArguments("readiness")
	if e != nil || len(args) != 1 || args[0] != "--readiness" {
		t.Fatal(args, e)
	}
	if _, e = fixedAdapterArguments("build"); e == nil {
		t.Fatal("build fell back to invocation adapter")
	}
	if _, e = fixedAdapterArguments("--readiness"); e == nil {
		t.Fatal("caller selected argv")
	}
}
