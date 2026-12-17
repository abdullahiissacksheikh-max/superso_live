package workerapi

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"superso.io/core/internal/modules/functions/management"
	fnruntime "superso.io/core/internal/modules/functions/runtime"
	"superso.io/core/internal/modules/functions/workerengine"
	"superso.io/core/pkg/response"
)

// All individual fields are schema-valid. Escapable resource text makes their
// actual encoded aggregate larger than naive character/field-count estimates.
func responseBoundaryAssignment(t *testing.T) workerengine.Assignment {
	t.Helper()
	c := management.ConfigurationCreate{EnvironmentVariables: map[string]string{}, Secrets: []management.SecretBinding{}, Grants: []management.Grant{}, Limits: management.ResourceLimits{MemoryMiB: 256, CPUMillis: 500, DeadlineSeconds: 30, TmpMiB: 64}, InvocationPolicy: management.InvocationPolicy{Mode: "authenticated", AllowedKeyIDs: []uuid.UUID{}, MaxPerMinute: 60}, RetryPolicy: management.RetryPolicy{Mode: "none", MaxAttempts: 1, SideEffects: "none"}}
	for n := 0; n < 50; n++ {
		c.EnvironmentVariables[fmt.Sprintf("E%02d", n)] = strings.Repeat("x", 640)
	}
	env, _ := json.Marshal(c.EnvironmentVariables)
	c.EnvironmentVariables["E00"] += strings.Repeat("x", 32768-len(env))
	for _, service := range []string{"database", "realtime"} {
		g := management.Grant{Service: service, Mode: "service", MaxCalls: 1, Limits: management.GrantLimits{MaxBytes: 1024}, Resources: []string{}}
		if service == "database" {
			g.Actions = []string{"database.document.get"}
			for n := 0; n < 20; n++ {
				g.Resources = append(g.Resources, "database/collections/items/documents/"+strings.Repeat("<", 120)+fmt.Sprintf("%02d", n))
			}
		} else {
			g.Actions = []string{"realtime.channel.publish"}
			for n := 0; n < 20; n++ {
				g.Resources = append(g.Resources, "realtime/channels/"+strings.Repeat("<", 170)+fmt.Sprintf("%02d", n))
			}
		}
		c.Grants = append(c.Grants, g)
	}
	raw, _ := json.Marshal(c)
	if _, err := management.DecodeConfiguration(raw); err != nil {
		t.Fatal("valid field-bound fixture", err)
	}
	project, function, deployment, execution, attempt := uuid.New(), uuid.New(), uuid.New(), uuid.New(), uuid.New()
	return workerengine.Assignment{JobID: uuid.New(), Kind: "execution", Runtime: workerengine.Runtime{ID: "native-response-fixture", Language: "javascript", ToolchainVersion: "fixture", ImageDigest: strings.Repeat("a", 64), AdapterDigest: strings.Repeat("b", 64), OS: "linux", Arch: "amd64", Protocol: fnruntime.Protocol, Status: "qualified", Capabilities: json.RawMessage("[]"), Family: "node"}, Configuration: &management.Configuration{ID: uuid.New(), ProjectID: project, Environment: "development", CreatedAt: time.Unix(1, 0).UTC(), FunctionID: function, Revision: 1, ConfigurationCreate: c}, Input: json.RawMessage(`"private_assignment_frame_marker"`), Context: workerengine.AssignmentContext{ProjectID: project, Environment: "development", FunctionID: function, DeploymentID: &deployment, ExecutionID: &execution, ExecutionAttemptID: &attempt}, ManifestSHA256: strings.Repeat("c", 64)}
}
func TestAssignmentHTTPEnvelopeExactLimitAndOneByteOverflow(t *testing.T) {
	out := responseBoundaryAssignment(t)
	initial, _ := json.Marshal(response.Response{Success: true, Message: "Worker operation accepted", Data: out})
	padding := fnruntime.MaxFrameBytes - len(initial) - 1
	if padding < 0 {
		t.Fatal("baseline frame too large")
	}
	out.Input, _ = json.Marshal("private_assignment_frame_marker" + strings.Repeat("p", padding))
	if len(out.Input) > fnruntime.MaxValueBytes {
		t.Fatal("individual input fixture exceeded cap")
	}
	recorder := httptest.NewRecorder()
	if err := workerData(recorder, out); err != nil || recorder.Code != 200 || recorder.Body.Len() != fnruntime.MaxFrameBytes {
		t.Fatal("exact-boundary response", recorder.Code, recorder.Body.Len(), err)
	}
	out.Input, _ = json.Marshal("private_assignment_frame_marker" + strings.Repeat("p", padding+1))
	if len(out.Input) > fnruntime.MaxValueBytes {
		t.Fatal("overage must still be a valid individual input")
	}
	over := httptest.NewRecorder()
	if err := workerData(over, out); !errors.Is(err, workerengine.ErrUnavailable) || over.Code != 503 || bytes.Contains(over.Body.Bytes(), []byte("private_assignment_frame_marker")) || bytes.Contains(over.Body.Bytes(), []byte("configuration")) {
		t.Fatal("overflow serialized plaintext/success", over.Code, err)
	}
	var body map[string]json.RawMessage
	if json.Unmarshal(over.Body.Bytes(), &body) != nil || body["data"] != nil || !bytes.Equal(body["success"], []byte("false")) {
		t.Fatal("overflow envelope invalid")
	}
}
func TestWorkerJSONEncodingFailureNeverWritesPartialPrivateData(t *testing.T) {
	recorder := httptest.NewRecorder()
	err := workerData(recorder, map[string]any{"private": "private_assignment_frame_marker", "invalid": math.NaN()})
	if !errors.Is(err, workerengine.ErrUnavailable) || recorder.Code != 503 || bytes.Contains(recorder.Body.Bytes(), []byte("private_assignment_frame_marker")) || bytes.Contains(recorder.Body.Bytes(), []byte("NaN")) {
		t.Fatal("encoding error leaked payload/details", recorder.Code, err)
	}
}
func TestBoundedWorkerJSONKeepsExistingAckAndClaimEnvelope(t *testing.T) {
	for _, value := range []any{workerengine.Ack{Accepted: true}, workerengine.Lease{JobID: uuid.New(), LeaseID: uuid.New(), Kind: "build", ProjectID: uuid.New(), Environment: "development", FunctionID: uuid.New(), ResourceID: uuid.New(), Generation: 1, LeaseToken: "SYNTHETIC_PRIVATE_LEASE_FIXTURE", ExpiresAt: time.Unix(3, 0).UTC(), DeadlineAt: time.Unix(4, 0).UTC()}} {
		want, _ := json.Marshal(response.Response{Success: true, Message: "Worker operation accepted", Data: value})
		want = append(want, '\n')
		recorder := httptest.NewRecorder()
		if err := workerData(recorder, value); err != nil || recorder.Code != 200 || !bytes.Equal(recorder.Body.Bytes(), want) {
			t.Fatal("ordinary JSON compatibility", recorder.Code, err)
		}
	}
}
