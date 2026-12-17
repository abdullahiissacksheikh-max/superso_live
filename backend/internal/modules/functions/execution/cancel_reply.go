package execution

import (
	"bytes"
	"encoding/json"
	"regexp"
	"time"

	"github.com/google/uuid"
	fnruntime "superso.io/core/internal/modules/functions/runtime"
)

var cachedErrorCode = regexp.MustCompile(`^[A-Z][A-Z0-9_]{0,63}$`)

// Restored/legacy JSONB is data, not proof that a typed cancellation completed.
// JSONB may reorder fields, so validate exact shape and values rather than bytes.
func cancelReply(raw []byte, p Principal, current Execution, id uuid.UUID, now time.Time) (Execution, error) {
	var out Execution
	if fnruntime.ValidateJSON(raw, 16<<10) != nil {
		return out, ErrUnavailable
	}
	var fields map[string]json.RawMessage
	if json.Unmarshal(raw, &fields) != nil {
		return out, ErrUnavailable
	}
	required := []string{"id", "project_id", "environment", "created_at", "function_id", "deployment_id", "state", "attempt_count", "deadline_at", "cancel_requested", "logs_incomplete"}
	allowed := map[string]bool{"error_code": true}
	for _, name := range required {
		allowed[name] = true
	}
	for name := range fields {
		if !allowed[name] {
			return out, ErrUnavailable
		}
	}
	if len(fields) != len(required) && len(fields) != len(required)+1 {
		return out, ErrUnavailable
	}
	for _, name := range required {
		if fields[name] == nil || bytes.Equal(bytes.TrimSpace(fields[name]), []byte("null")) {
			return out, ErrUnavailable
		}
	}
	d := json.NewDecoder(bytes.NewReader(raw))
	d.DisallowUnknownFields()
	if d.Decode(&out) != nil {
		return Execution{}, ErrUnavailable
	}
	if out.ID != id || out.ProjectID != p.ProjectID || out.Environment != p.Environment || out.FunctionID != current.FunctionID || out.DeploymentID != current.DeploymentID || out.FunctionID == uuid.Nil || out.DeploymentID == uuid.Nil || out.CreatedAt.IsZero() || out.CreatedAt.After(now) || !out.CreatedAt.Equal(current.CreatedAt) || out.DeadlineAt.IsZero() || !out.DeadlineAt.Equal(current.DeadlineAt) || out.AttemptCount < 0 || out.AttemptCount > 3 {
		return Execution{}, ErrUnavailable
	}
	switch out.State {
	case "queued", "leased", "running", "retry_wait":
		if !out.CancelRequested {
			return Execution{}, ErrUnavailable
		}
	case "succeeded", "failed", "timed_out", "canceled", "dead_letter":
	default:
		return Execution{}, ErrUnavailable
	}
	if out.ErrorCode != nil && !cachedErrorCode.MatchString(*out.ErrorCode) {
		return Execution{}, ErrUnavailable
	}
	if v, ok := fields["error_code"]; ok && bytes.Equal(bytes.TrimSpace(v), []byte("null")) {
		return Execution{}, ErrUnavailable
	}
	return out, nil
}
