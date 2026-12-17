// Package guestbridge transports the existing runtime protocol across a private
// physical-VM boundary. It never qualifies a host or accepts guest worker authority.
package guestbridge

import (
	"bytes"
	"crypto/ed25519"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"
	runtime "superso.io/core/internal/modules/functions/runtime"
)

var ErrProtocol = errors.New("invalid private guest exchange")
var ErrUnavailable = errors.New("qualified guest bridge unavailable")
var ErrStopped = errors.New("sandbox teardown not proven")

const Port uint32 = 5000
const SourcePort uint32 = 5001
const MaxLogs = 1 << 20
const MaxLogChunk = 64 << 10
const assignmentDomain = "superso.functions.guest-assignment/1\x00"

type Binding struct {
	SettingsSHA256     string     `json:"settings_sha256,omitempty"`
	BuilderSHA256      string     `json:"builder_sha256,omitempty"`
	JobID              uuid.UUID  `json:"job_id"`
	LeaseID            uuid.UUID  `json:"lease_id"`
	SourceID           uuid.UUID  `json:"source_id"`
	BuildID            uuid.UUID  `json:"build_id"`
	Generation         int64      `json:"generation"`
	Nonce              string     `json:"nonce"`
	Kind               string     `json:"kind"`
	ProjectID          uuid.UUID  `json:"project_id"`
	Environment        string     `json:"environment"`
	FunctionID         uuid.UUID  `json:"function_id"`
	DeploymentID       *uuid.UUID `json:"deployment_id,omitempty"`
	ExecutionID        *uuid.UUID `json:"execution_id,omitempty"`
	ExecutionAttemptID *uuid.UUID `json:"execution_attempt_id,omitempty"`
	RuntimeKey         string     `json:"runtime_key"`
	ImageSHA256        string     `json:"image_sha256"`
	AdapterSHA256      string     `json:"adapter_sha256"`
	ApplicationSHA256  string     `json:"application_sha256,omitempty"`
	RequestSHA256      string     `json:"request_sha256"`
	Deadline           time.Time  `json:"deadline_at"`
}
type Assignment struct {
	Binding Binding         `json:"binding"`
	Request json.RawMessage `json:"request"`
}

// BuilderEnvelope keeps the exact fd3 request unchanged. Only the build
// assignment may carry the separate signed policy on fd5.
type BuilderEnvelope struct {
	Assignment
	Policy json.RawMessage `json:"build_policy,omitempty"`
}
type SignedAssignment struct {
	KeyID     string          `json:"key_id"`
	Payload   json.RawMessage `json:"payload"`
	Signature []byte          `json:"signature"`
}
type AdapterRequest struct {
	Protocol           string          `json:"protocol"`
	ExecutionID        uuid.UUID       `json:"execution_id"`
	ExecutionAttemptID uuid.UUID       `json:"execution_attempt_id"`
	LeaseID            uuid.UUID       `json:"lease_id"`
	Attempt            int             `json:"attempt"`
	Deadline           time.Time       `json:"deadline_at"`
	Input              json.RawMessage `json:"input"`
	Context            RequestContext  `json:"context"`
}
type RequestContext struct {
	ProjectID    uuid.UUID  `json:"project_id"`
	Environment  string     `json:"environment"`
	FunctionID   uuid.UUID  `json:"function_id"`
	DeploymentID uuid.UUID  `json:"deployment_id"`
	SubjectID    *uuid.UUID `json:"subject_id,omitempty"`
}
type Frame struct {
	Type     string          `json:"type"`
	LeaseID  uuid.UUID       `json:"lease_id"`
	Nonce    string          `json:"nonce"`
	Sequence uint64          `json:"sequence"`
	Stream   string          `json:"stream,omitempty"`
	Data     []byte          `json:"data,omitempty"`
	Result   json.RawMessage `json:"result,omitempty"`
}
type AdapterError struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}
type AdapterResult struct {
	Protocol string          `json:"protocol"`
	Output   json.RawMessage `json:"output,omitempty"`
	Error    *AdapterError   `json:"error,omitempty"`
}

func digest(s string) bool {
	b, e := hex.DecodeString(s)
	return e == nil && len(b) == 32 && hex.EncodeToString(b) == s
}
func (b Binding) validate(now time.Time) error {
	if b.JobID == uuid.Nil || b.LeaseID == uuid.Nil || b.Generation < 1 || b.ProjectID == uuid.Nil || b.FunctionID == uuid.Nil || b.SourceID == uuid.Nil || b.BuildID == uuid.Nil || !digest(b.Nonce) || !digest(b.ImageSHA256) || !digest(b.AdapterSHA256) || !digest(b.RequestSHA256) || b.RuntimeKey == "" || len(b.RuntimeKey) > 80 || (b.Environment != "development" && b.Environment != "production") || !b.Deadline.After(now) || b.Deadline.Sub(now) > 5*time.Minute {
		return ErrProtocol
	}
	if b.SettingsSHA256 != "" && (b.Kind != "execution" || !digest(b.SettingsSHA256)) {
		return ErrProtocol
	}
	switch b.Kind {
	case "build":
		if b.DeploymentID != nil || b.ExecutionID != nil || b.ExecutionAttemptID != nil || b.ApplicationSHA256 != "" || !digest(b.BuilderSHA256) {
			return ErrProtocol
		}
	case "execution", "readiness":
		if b.DeploymentID == nil || *b.DeploymentID == uuid.Nil || !digest(b.ApplicationSHA256) || b.BuilderSHA256 != "" || b.Deadline.Sub(now) > 60*time.Second {
			return ErrProtocol
		}
		if b.Kind == "execution" && (b.ExecutionID == nil || *b.ExecutionID == uuid.Nil || b.ExecutionAttemptID == nil || *b.ExecutionAttemptID == uuid.Nil) {
			return ErrProtocol
		}
		if b.Kind == "readiness" && (b.ExecutionID != nil || b.ExecutionAttemptID != nil) {
			return ErrProtocol
		}
	default:
		return ErrUnavailable
	}

	return nil
}
func exact(raw []byte, v any, keys ...string) error {
	if runtime.ValidateJSON(raw, runtime.MaxFrameBytes) != nil {
		return ErrProtocol
	}
	var m map[string]json.RawMessage
	if json.Unmarshal(raw, &m) != nil || m == nil {
		return ErrProtocol
	}
	for k := range m {
		ok := false
		for _, a := range keys {
			if a == k {
				ok = true
				break
			}
		}
		if !ok {
			return ErrProtocol
		}
	}
	d := json.NewDecoder(bytes.NewReader(raw))
	d.DisallowUnknownFields()
	if d.Decode(v) != nil {
		return ErrProtocol
	}
	return nil
}
func verifyAssignment(s SignedAssignment, keys map[string]ed25519.PublicKey, now time.Time) (Assignment, error) {
	var a Assignment
	key := keys[s.KeyID]
	if len(s.Payload) > 300<<10 || len(key) != ed25519.PublicKeySize || !ed25519.Verify(key, append([]byte(assignmentDomain), s.Payload...), s.Signature) {
		return a, ErrProtocol
	}
	var wire BuilderEnvelope
	if exact(s.Payload, &wire, "binding", "request", "build_policy") != nil {
		return a, ErrProtocol
	}
	a = wire.Assignment
	if len(wire.Policy) != 0 && (a.Binding.Kind != "build" || len(wire.Policy) > 48<<10 || wire.Policy[0] != '{') {
		return a, ErrProtocol
	}
	var bound Binding
	// The original binding object must reject unknown/case-alias fields too.
	var outer map[string]json.RawMessage
	_ = json.Unmarshal(s.Payload, &outer)
	if exact(outer["binding"], &bound, "settings_sha256", "job_id", "lease_id", "source_id", "build_id", "generation", "nonce", "kind", "project_id", "environment", "function_id", "deployment_id", "execution_id", "execution_attempt_id", "runtime_key", "image_sha256", "adapter_sha256", "application_sha256", "builder_sha256", "request_sha256", "deadline_at") != nil {
		return a, ErrProtocol
	}
	if e := a.Binding.validate(now); e != nil {
		return a, e
	}
	if sha(a.Request) != a.Binding.RequestSHA256 {
		return a, ErrProtocol
	}
	if a.Binding.Kind == "build" {
		var fields map[string]json.RawMessage
		_ = json.Unmarshal(outer["binding"], &fields)
		if fields["execution_id"] != nil || fields["execution_attempt_id"] != nil || fields["deployment_id"] != nil || fields["application_sha256"] != nil {
			return a, ErrProtocol
		}
		r, e := runtime.DecodeBuildRequest(a.Request, now)
		if e != nil || r.JobID != a.Binding.JobID || r.LeaseID != a.Binding.LeaseID || r.SourceID != a.Binding.SourceID || r.BuildID != a.Binding.BuildID || r.ProjectID != a.Binding.ProjectID || r.Environment != a.Binding.Environment || r.FunctionID != a.Binding.FunctionID || r.RuntimeID != a.Binding.RuntimeKey || r.AdapterSHA256 != a.Binding.AdapterSHA256 || !r.DeadlineAt.Equal(a.Binding.Deadline) {
			return a, ErrProtocol
		}
		// r.ImageSHA256 is the TARGET runtime. Binding.ImageSHA256 is the BUILD root.
		// CurrentLeaseGuard must verify both against original admission/host policy.
		return a, nil
	}
	if a.Binding.Kind == "readiness" {
		var fields map[string]json.RawMessage
		_ = json.Unmarshal(outer["binding"], &fields)
		if fields["execution_id"] != nil || fields["execution_attempt_id"] != nil {
			return a, ErrProtocol
		}
		r, e := runtime.DecodeReadinessRequest(a.Request, now)
		if e != nil || r.JobID != a.Binding.JobID || r.LeaseID != a.Binding.LeaseID || !r.DeadlineAt.Equal(a.Binding.Deadline) || r.Context.ProjectID != a.Binding.ProjectID || r.Context.Environment != a.Binding.Environment || r.Context.FunctionID != a.Binding.FunctionID || r.Context.DeploymentID != *a.Binding.DeploymentID {
			return a, ErrProtocol
		}
		return a, nil
	}
	var r AdapterRequest
	if exact(a.Request, &r, "protocol", "execution_id", "execution_attempt_id", "lease_id", "attempt", "deadline_at", "input", "context") != nil || r.Protocol != runtime.Protocol || r.ExecutionID != *a.Binding.ExecutionID || r.ExecutionAttemptID != *a.Binding.ExecutionAttemptID || r.LeaseID != a.Binding.LeaseID || r.Attempt < 1 || r.Attempt > 3 || !r.Deadline.Equal(a.Binding.Deadline) || runtime.ValidateJSON(r.Input, runtime.MaxValueBytes) != nil {
		return a, ErrProtocol
	}
	var fields map[string]json.RawMessage
	_ = json.Unmarshal(a.Request, &fields)
	var c RequestContext
	if exact(fields["context"], &c, "project_id", "environment", "function_id", "deployment_id", "subject_id") != nil || c.ProjectID != a.Binding.ProjectID || c.Environment != a.Binding.Environment || c.FunctionID != a.Binding.FunctionID || c.DeploymentID != *a.Binding.DeploymentID || (c.SubjectID != nil && *c.SubjectID == uuid.Nil) {
		return a, ErrProtocol
	}
	return a, nil
}
func validateResult(raw []byte) error {
	var r AdapterResult
	if exact(raw, &r, "protocol", "output", "error") != nil || r.Protocol != runtime.Protocol || (len(r.Output) == 0) == (r.Error == nil) {
		return ErrProtocol
	}
	if r.Error != nil {
		var m map[string]json.RawMessage
		_ = json.Unmarshal(raw, &m)
		var e AdapterError
		var fields map[string]json.RawMessage
		if json.Unmarshal(m["error"], &fields) != nil || len(fields) != 2 || fields["code"] == nil || fields["message"] == nil || bytes.Equal(bytes.TrimSpace(fields["message"]), []byte("null")) {
			return ErrProtocol
		}
		if exact(m["error"], &e, "code", "message") != nil || len(e.Message) > 256 {
			return ErrProtocol
		}
		switch e.Code {
		case "USER_ERROR", "PROTOCOL_ERROR", "TIMEOUT", "OUTPUT_TOO_LARGE":
		default:
			return ErrProtocol
		}
	} else if runtime.ValidateJSON(r.Output, runtime.MaxValueBytes) != nil {
		return ErrProtocol
	}
	return nil
}
func readOne(r io.Reader) ([]byte, error) {
	var h [4]byte
	if _, e := io.ReadFull(r, h[:]); e != nil {
		return nil, ErrProtocol
	}
	n := binary.BigEndian.Uint32(h[:])
	if n == 0 || n > runtime.MaxFrameBytes {
		return nil, ErrProtocol
	}
	b := make([]byte, n)
	if _, e := io.ReadFull(r, b); e != nil || runtime.ValidateJSON(b, runtime.MaxFrameBytes) != nil {
		return nil, ErrProtocol
	}
	return b, nil
}
func writeJSON(w io.Writer, v any) error {
	b, e := json.Marshal(v)
	if e != nil {
		return ErrProtocol
	}
	return runtime.WriteFrame(w, b)
}
func sha(b []byte) string { h := sha256.Sum256(b); return hex.EncodeToString(h[:]) }

// readConnectAck consumes only the bounded Firecracker hybrid handshake line,
// never buffering into the following guest JSON frame.
func readConnectAck(r io.Reader) error {
	line := make([]byte, 0, 14)
	for len(line) < 14 {
		var one [1]byte
		if _, e := io.ReadFull(r, one[:]); e != nil {
			return ErrProtocol
		}
		line = append(line, one[0])
		if one[0] == '\n' {
			s := string(line)
			if !strings.HasPrefix(s, "OK ") {
				return ErrProtocol
			}
			port := strings.TrimSuffix(s[3:], "\n")
			n, e := strconv.ParseUint(port, 10, 32)
			if e != nil || n == 0 || n == 0xffffffff || strconv.FormatUint(n, 10) != port {
				return ErrProtocol
			}
			return nil
		}
	}
	return ErrProtocol
}

// AssignmentSigningMessage provides the exact domain-separated message to a
// dedicated protected signer; private keys must never enter the guest envelope.
func AssignmentSigningMessage(payload []byte) ([]byte, error) {
	if len(payload) > 300<<10 || runtime.ValidateJSON(payload, 300<<10) != nil {
		return nil, ErrProtocol
	}
	return append([]byte(assignmentDomain), payload...), nil
}

func validateModeResult(kind string, raw []byte) error {
	if validateResult(raw) != nil {
		return ErrProtocol
	}
	switch kind {
	case "execution":
		return nil
	case "build":
		var r AdapterResult
		if json.Unmarshal(raw, &r) == nil && r.Error == nil {
			_, err := report(raw)
			return err
		}
		if r.Error == nil {
			return ErrUnavailable
		}
		// Successful build bytes need separate artifact/provenance transfer and
		// trusted verification; a compiler/result frame cannot qualify them.
		return nil
	case "readiness":
		var r AdapterResult
		if json.Unmarshal(raw, &r) != nil {
			return ErrProtocol
		}
		if r.Error != nil {
			return nil
		}
		if runtime.ValidateReadinessResult(raw) != nil {
			return ErrProtocol
		}
		return nil
	default:
		return ErrUnavailable
	}
}

// Only the signed boot/assignment mode selects these fixed image-owned args.
// No argument array or path is accepted from the caller or request frame.
func fixedAdapterArguments(kind string) ([]string, error) {
	switch kind {
	case "execution":
		return nil, nil
	case "readiness":
		return []string{"--readiness"}, nil
	default:
		return nil, ErrUnavailable
	}
}

func fixedCommand(p BootProfile) (string, []string, error) {
	if p.Kind == "build" {
		if !digest(p.BuilderSHA256) {
			return "", nil, ErrUnavailable
		}
		return "/superso/builder", nil, nil
	}
	args, e := fixedAdapterArguments(p.Kind)
	if e != nil {
		return "", nil, e
	}
	return "/superso/adapter", args, nil
}
