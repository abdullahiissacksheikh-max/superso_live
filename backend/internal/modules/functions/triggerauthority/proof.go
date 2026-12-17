// Package triggerauthority validates durable native schedule admission metadata.
// It grants no owner/application identity and activates no execution consumer.
package triggerauthority

import (
	"bytes"
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"reflect"
	"regexp"
	"time"

	"github.com/google/uuid"
	"superso.io/core/internal/modules/functions/buildplane"
	fnruntime "superso.io/core/internal/modules/functions/runtime"
)

const Schema = "superso.functions.trigger-admission/1"
const MaxProofBytes = 8 << 10

var ErrUnavailable = errors.New("functions trigger authority unavailable")
var digestRE = regexp.MustCompile(`^[0-9a-f]{64}$`)
var integerRE = regexp.MustCompile(`^(0|[1-9][0-9]*)$`)
var timeRE = regexp.MustCompile(`^[0-9]{4}-[0-9]{2}-[0-9]{2}T[0-9]{2}:[0-9]{2}:[0-9]{2}(\.[0-9]{1,6})?Z$`)
var keyRE = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._-]{0,127}$`)

// Proof contains only immutable metadata. MAC is an identity tag, never key bytes.
type Proof struct {
	Schema                string    `json:"schema"`
	ProjectID             uuid.UUID `json:"project_id"`
	Environment           string    `json:"environment"`
	FunctionID            uuid.UUID `json:"function_id"`
	DeliveryID            uuid.UUID `json:"delivery_id"`
	TriggerID             uuid.UUID `json:"trigger_id"`
	EventID               uuid.UUID `json:"event_id"`
	TriggerRevision       int64     `json:"trigger_revision"`
	TriggerSnapshotSHA256 string    `json:"trigger_snapshot_sha256"`
	PayloadSHA256         string    `json:"payload_sha256"`
	ScheduleSHA256        string    `json:"schedule_sha256"`
	ExecutionID           uuid.UUID `json:"execution_id"`
	DeploymentID          uuid.UUID `json:"deployment_id"`
	ConfigurationID       uuid.UUID `json:"configuration_id"`
	InputObjectID         uuid.UUID `json:"input_object_id"`
	PolicyEpoch           int64     `json:"policy_epoch"`
	AdmittedAt            time.Time `json:"admitted_at"`
	DeadlineAt            time.Time `json:"deadline_at"`
	InputSHA256           string    `json:"input_sha256"`
	InputBytes            int       `json:"input_bytes"`
	InputMAC              string    `json:"input_mac"`
	InputMACKeyID         string    `json:"input_mac_key_id"`
	InputBindingSHA256    string    `json:"input_binding_sha256"`
	AnchorSHA256          string    `json:"anchor_sha256"`
}

func (Proof) String() string                        { return "trigger-admission-proof(REDACTED)" }
func (Proof) GoString() string                      { return "trigger-admission-proof(REDACTED)" }
func Hash(b []byte) string                          { h := sha256.Sum256(b); return hex.EncodeToString(h[:]) }
func BindingHash(spec buildplane.ObjectSpec) string { b, _ := json.Marshal(spec); return Hash(b) }
func missing(v any) bool {
	if v == nil {
		return true
	}
	r := reflect.ValueOf(v)
	switch r.Kind() {
	case reflect.Pointer, reflect.Interface, reflect.Map, reflect.Func, reflect.Slice, reflect.Chan:
		return r.IsNil()
	}
	return false
}
func Decode(raw []byte) (Proof, error) {
	var p Proof
	if fnruntime.ValidateJSON(raw, MaxProofBytes) != nil {
		return p, ErrUnavailable
	}
	var fields map[string]json.RawMessage
	if json.Unmarshal(raw, &fields) != nil || len(fields) != 24 {
		return p, ErrUnavailable
	}
	required := []string{"schema", "project_id", "environment", "function_id", "delivery_id", "trigger_id", "event_id", "trigger_revision", "trigger_snapshot_sha256", "payload_sha256", "schedule_sha256", "execution_id", "deployment_id", "configuration_id", "input_object_id", "policy_epoch", "admitted_at", "deadline_at", "input_sha256", "input_bytes", "input_mac", "input_mac_key_id", "input_binding_sha256", "anchor_sha256"}
	for _, key := range required {
		if fields[key] == nil || bytes.Equal(bytes.TrimSpace(fields[key]), []byte("null")) {
			return p, ErrUnavailable
		}
	}
	for _, key := range []string{"project_id", "function_id", "delivery_id", "trigger_id", "event_id", "execution_id", "deployment_id", "configuration_id", "input_object_id"} {
		var spelling string
		if json.Unmarshal(fields[key], &spelling) != nil {
			return p, ErrUnavailable
		}
		id, err := uuid.Parse(spelling)
		if err != nil || id == uuid.Nil || id.String() != spelling {
			return p, ErrUnavailable
		}
	}
	for _, key := range []string{"trigger_revision", "policy_epoch", "input_bytes"} {
		if !integerRE.Match(bytes.TrimSpace(fields[key])) {
			return p, ErrUnavailable
		}
	}
	for _, key := range []string{"admitted_at", "deadline_at"} {
		var spelling string
		if json.Unmarshal(fields[key], &spelling) != nil || !timeRE.MatchString(spelling) {
			return p, ErrUnavailable
		}
	}

	d := json.NewDecoder(bytes.NewReader(raw))
	d.DisallowUnknownFields()
	if d.Decode(&p) != nil {
		return Proof{}, ErrUnavailable
	}
	var extra any
	if d.Decode(&extra) != io.EOF {
		return Proof{}, ErrUnavailable
	}
	if p.Schema != Schema || p.Environment != "development" && p.Environment != "production" || p.TriggerRevision < 1 || p.PolicyEpoch < 0 || p.InputBytes < 1 || p.InputBytes > 256<<10 || !keyRE.MatchString(p.InputMACKeyID) {
		return Proof{}, ErrUnavailable
	}
	for _, id := range []uuid.UUID{p.ProjectID, p.FunctionID, p.DeliveryID, p.TriggerID, p.EventID, p.ExecutionID, p.DeploymentID, p.ConfigurationID, p.InputObjectID} {
		if id == uuid.Nil {
			return Proof{}, ErrUnavailable
		}
	}
	for _, h := range []string{p.TriggerSnapshotSHA256, p.PayloadSHA256, p.InputSHA256, p.InputMAC, p.InputBindingSHA256, p.ScheduleSHA256, p.AnchorSHA256} {
		if !digestRE.MatchString(h) {
			return Proof{}, ErrUnavailable
		}
	}
	if p.AdmittedAt.Year() < 1970 || p.AdmittedAt.Year() > 9999 || !p.DeadlineAt.After(p.AdmittedAt) || p.DeadlineAt.Year() > 9999 {
		return Proof{}, ErrUnavailable
	}
	return p, nil
}

// Anchor uses the SAME database-native bytea helper as the immutable SQL guard.
// PostgreSQL text cannot contain NUL; SQL concatenates one zero BYTE instead.
func Anchor(ctx context.Context, tx *sql.Tx, p Proof) (Proof, error) {
	if tx == nil {
		return Proof{}, ErrUnavailable
	}
	p.Schema = Schema
	p.AnchorSHA256 = ""
	b, e := json.Marshal(p)
	if e != nil || len(b) > MaxProofBytes {
		return Proof{}, ErrUnavailable
	}
	if tx.QueryRowContext(ctx, `SELECT functions_impl011_anchor($1::jsonb)`, string(b)).Scan(&p.AnchorSHA256) != nil {
		return Proof{}, ErrUnavailable
	}
	return p, nil
}
