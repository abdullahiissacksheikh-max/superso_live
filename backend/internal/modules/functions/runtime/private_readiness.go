package runtime

// Private readiness uses the existing framed superso.functions/1 protocol, but
// never invents an application execution or calls a handler. Mode comes from the
// signed guest boot/assignment and fixed --readiness argv, not from user input.
import (
	"bytes"
	"encoding/json"
	"time"

	"github.com/google/uuid"
)

type ReadinessContext struct {
	ProjectID    uuid.UUID `json:"project_id"`
	Environment  string    `json:"environment"`
	FunctionID   uuid.UUID `json:"function_id"`
	DeploymentID uuid.UUID `json:"deployment_id"`
}
type ReadinessRequest struct {
	Protocol   string           `json:"protocol"`
	JobID      uuid.UUID        `json:"job_id"`
	LeaseID    uuid.UUID        `json:"lease_id"`
	DeadlineAt time.Time        `json:"deadline_at"`
	Input      json.RawMessage  `json:"input"`
	Context    ReadinessContext `json:"context"`
}

func exactPrivate(raw []byte, out any, required ...string) error {
	if ValidateJSON(raw, MaxFrameBytes) != nil {
		return ErrProtocol
	}
	var m map[string]json.RawMessage
	if json.Unmarshal(raw, &m) != nil || m == nil || len(m) != len(required) {
		return ErrProtocol
	}
	for _, k := range required {
		v, ok := m[k]
		if !ok || bytes.Equal(bytes.TrimSpace(v), []byte("null")) && k != "input" {
			return ErrProtocol
		}
	}
	d := json.NewDecoder(bytes.NewReader(raw))
	d.DisallowUnknownFields()
	if d.Decode(out) != nil {
		return ErrProtocol
	}
	return nil
}
func DecodeReadinessRequest(raw []byte, now time.Time) (ReadinessRequest, error) {
	var r ReadinessRequest
	if exactPrivate(raw, &r, "protocol", "job_id", "lease_id", "deadline_at", "input", "context") != nil {
		return r, ErrProtocol
	}
	var m map[string]json.RawMessage
	_ = json.Unmarshal(raw, &m)
	if exactPrivate(m["context"], &r.Context, "project_id", "environment", "function_id", "deployment_id") != nil || r.Protocol != Protocol || r.JobID == uuid.Nil || r.LeaseID == uuid.Nil || !r.DeadlineAt.After(now) || r.DeadlineAt.Sub(now) > 60*time.Second || !bytes.Equal(bytes.TrimSpace(r.Input), []byte("null")) || r.Context.ProjectID == uuid.Nil || r.Context.FunctionID == uuid.Nil || r.Context.DeploymentID == uuid.Nil || (r.Context.Environment != "development" && r.Context.Environment != "production") {
		return r, ErrProtocol
	}
	return r, nil
}

// ReadinessResult is only an adapter/import acknowledgment, never a successful
// application execution, artifact signature, host qualification or worker proof.
func ReadinessResult() []byte {
	return []byte(`{"protocol":"superso.functions/1","output":{"ready":true}}`)
}
func ValidateReadinessResult(raw []byte) error {
	var r struct {
		Protocol string `json:"protocol"`
		Output   struct {
			Ready bool `json:"ready"`
		} `json:"output"`
	}
	if exactPrivate(raw, &r, "protocol", "output") != nil || r.Protocol != Protocol || !r.Output.Ready {
		return ErrProtocol
	}
	var m map[string]json.RawMessage
	_ = json.Unmarshal(raw, &m)
	return exactPrivate(m["output"], &r.Output, "ready")
}
