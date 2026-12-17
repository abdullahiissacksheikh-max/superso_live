package hostworker

import (
	"bytes"
	"context"
	"encoding/json"
	"github.com/google/uuid"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"superso.io/core/internal/modules/functions/artifact"
	"superso.io/core/internal/modules/functions/broker"
	g "superso.io/core/internal/modules/functions/guestbridge"
	"superso.io/core/internal/modules/functions/management"
	w "superso.io/core/internal/modules/functions/workerengine"
	"superso.io/core/internal/modules/functions/workersecrets"
	"testing"
	"time"
)

func newAttempt(t *testing.T, h http.HandlerFunc) *attempt {
	t.Helper()
	server := httptest.NewTLSServer(h)
	t.Cleanup(server.Close)
	ex, at := uuid.New(), uuid.New()
	b := g.Binding{JobID: uuid.New(), LeaseID: uuid.New(), Generation: 2, Kind: "execution", ExecutionID: &ex, ExecutionAttemptID: &at, Nonce: "fixture", Deadline: time.Now().Add(time.Minute)}
	return &attempt{client: &client{http: server.Client(), base: server.URL + "/"}, job: b.JobID, binding: b, proof: w.Proof{LeaseToken: strings.Repeat("a", 32), Generation: b.Generation, LeaseID: b.LeaseID}, epoch: 7}
}
func send(w http.ResponseWriter, v any) {
	_ = json.NewEncoder(w).Encode(map[string]any{"success": true, "data": v})
}
func TestAIClientUsesWorkerClaimsOnly(t *testing.T) {
	for _, cancel := range []bool{false, true} {
		var a *attempt
		id := uuid.New()
		a = newAttempt(t, func(w http.ResponseWriter, r *http.Request) {
			switch {
			case strings.HasSuffix(r.URL.Path, "/heartbeat"):
				send(w, map[string]any{"expires_at": time.Now().Add(time.Second), "policy_epoch": 7, "cancel_requested": cancel})
			case strings.HasSuffix(r.URL.Path, "/capability"):
				send(w, broker.Capability{Token: "fixture", ExpiresAt: time.Now().Add(time.Minute), PolicyEpoch: 7})
			case r.URL.Path == "/broker/call":
				var c broker.Call
				if json.NewDecoder(r.Body).Decode(&c) != nil || c.ExecutionID != *a.binding.ExecutionID || c.AttemptID != *a.binding.ExecutionAttemptID || c.Generation != 2 || c.Service != "ai" || c.OperationID != id || r.Header.Get("Authorization") != "Bearer fixture" || cancel {
					t.Error("incorrect broker scope")
				}
				send(w, broker.Result{OperationID: id, Output: json.RawMessage("42")})
			default:
				t.Error("unexpected route")
			}
		})
		out, e := a.Invoke(context.Background(), a.binding, g.Operation{ID: id, Resource: "ai/chat", Action: "ai.chat", Input: json.RawMessage(`{"messages":[{"role":"user","content":"hello"}]}`)})
		if cancel && e == nil || !cancel && (e != nil || string(out) != "42") {
			t.Fatal(cancel, e)
		}
	}
}
func TestQuarantineRequiresExactEOFBeforeUpload(t *testing.T) {
	data := []byte("archive")
	id := uuid.New()
	a := newAttempt(t, func(w http.ResponseWriter, r *http.Request) {
		switch {
		case strings.HasSuffix(r.URL.Path, "/heartbeat"):
			send(w, map[string]any{"expires_at": time.Now().Add(time.Second), "policy_epoch": 7})
		case r.Method == "PUT":
			got, _ := io.ReadAll(r.Body)
			if !bytes.Equal(got, data) || r.Header.Get("X-Lease-Token") == "" {
				t.Error("upload")
			}
			send(w, map[string]bool{"accepted": true})
		case strings.HasSuffix(r.URL.Path, "/artifacts"):
			w.WriteHeader(http.StatusCreated)
			send(w, map[string]any{"state": "quarantined", "id": id, "sha256": artifact.Digest(data), "size_bytes": len(data)})
		default:
			t.Error("unexpected route")
		}
	})
	a.binding.Kind = "build"
	q := g.QuarantineReport{Size: int64(len(data)), SHA: artifact.Digest(data)}
	for _, bad := range []string{"archiv", "archive!", "changed"} {
		if a.Upload(context.Background(), a.binding, q, strings.NewReader(bad)) == nil {
			t.Fatal("bad upload")
		}
	}
	if a.Upload(context.Background(), a.binding, q, bytes.NewReader(data)) != nil || a.artifactID != id {
		t.Fatal("missing registration")
	}
}
func TestResolveOnlyAssigned(t *testing.T) {
	for _, test := range []string{"ok", "attempt", "version", "revoked"} {
		t.Run(test, func(t *testing.T) {
			var a *attempt
			version, dep := uuid.New(), uuid.New()
			a = newAttempt(t, func(rw http.ResponseWriter, r *http.Request) {
				b := a.binding
				switch {
				case strings.HasSuffix(r.URL.Path, "/heartbeat"):
					send(rw, map[string]any{"expires_at": time.Now().Add(time.Second), "policy_epoch": 7, "cancel_requested": test == "revoked"})
				case strings.HasSuffix(r.URL.Path, "/assignment"):
					if test == "revoked" || r.Method != "GET" || r.Header.Get("X-Lease-Token") == "" {
						t.Error("assignment authorization")
					}
					if test == "attempt" {
						u := uuid.New()
						b.ExecutionAttemptID = &u
					}
					send(rw, w.Assignment{Kind: b.Kind, JobID: b.JobID, Context: w.AssignmentContext{ExecutionID: b.ExecutionID, ExecutionAttemptID: b.ExecutionAttemptID, DeploymentID: b.DeploymentID, ProjectID: b.ProjectID, Environment: b.Environment, FunctionID: b.FunctionID}, Configuration: &management.Configuration{ProjectID: b.ProjectID, FunctionID: b.FunctionID, Environment: b.Environment, ConfigurationCreate: management.ConfigurationCreate{EnvironmentVariables: map[string]string{}, Secrets: []management.SecretBinding{{Name: "TEST", VersionID: version}}}}})
				case strings.HasSuffix(r.URL.Path, "/secrets/resolve"):
					var req map[string]any
					if test == "attempt" || test == "revoked" || r.Method != "POST" || json.NewDecoder(r.Body).Decode(&req) != nil || len(req) != 3 || req["lease_id"] != b.LeaseID.String() {
						t.Error("proof")
					}
					v := version
					if test == "version" {
						v = uuid.New()
					}
					send(rw, workersecrets.Material{Bindings: []workersecrets.Binding{{Name: "TEST", VersionID: v, Value: []byte("fixture")}}})
				default:
					t.Error("route")
				}
			})
			a.binding.ProjectID = uuid.New()
			a.binding.FunctionID = uuid.New()
			a.binding.Environment = "development"
			a.binding.DeploymentID = &dep
			a.binding.SettingsSHA256, _ = (g.Settings{Variables: map[string]string{}, Versions: map[string]uuid.UUID{"TEST": version}}).Digest()
			m, e := a.ResolveGuest(context.Background(), a.binding)
			defer m.Destroy()
			if (e == nil) != (test == "ok") || e == nil && len(m.Values["TEST"]) != 7 {
				t.Fatal("resolution", e)
			}
		})
	}
}

func TestEmptySettingsStillRequireRelease(t *testing.T) {
	for _, allow := range []bool{true, false} {
		var a *attempt
		dep := uuid.New()
		a = newAttempt(t, func(rw http.ResponseWriter, r *http.Request) {
			b := a.binding
			switch {
			case strings.HasSuffix(r.URL.Path, "/heartbeat"):
				send(rw, map[string]any{"expires_at": time.Now().Add(time.Second), "policy_epoch": 7})
			case strings.HasSuffix(r.URL.Path, "/assignment"):
				send(rw, w.Assignment{Kind: b.Kind, JobID: b.JobID, Context: w.AssignmentContext{ExecutionID: b.ExecutionID, ExecutionAttemptID: b.ExecutionAttemptID, DeploymentID: b.DeploymentID, ProjectID: b.ProjectID, FunctionID: b.FunctionID, Environment: b.Environment}, Configuration: &management.Configuration{ProjectID: b.ProjectID, FunctionID: b.FunctionID, Environment: b.Environment, ConfigurationCreate: management.ConfigurationCreate{EnvironmentVariables: map[string]string{}}}})
			case strings.HasSuffix(r.URL.Path, "/secrets/resolve"):
				if !allow {
					rw.WriteHeader(403)
					return
				}
				send(rw, workersecrets.Material{Bindings: []workersecrets.Binding{}})
			default:
				t.Error("route")
			}
		})
		a.binding.ProjectID = uuid.New()
		a.binding.FunctionID = uuid.New()
		a.binding.Environment = "development"
		a.binding.DeploymentID = &dep
		a.binding.SettingsSHA256, _ = (g.Settings{Variables: map[string]string{}, Versions: map[string]uuid.UUID{}}).Digest()
		m, e := a.ResolveGuest(context.Background(), a.binding)
		m.Destroy()
		if (e == nil) != allow {
			t.Fatal("empty settings release", e)
		}
	}
}
