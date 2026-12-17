// Package workerconfig checks inert, disabled worker-plan metadata. It does not
// load references, qualify hosts, or authorize activation.
package workerconfig

const (
	MaxBytes = 64 * 1024
	Disabled = "DISABLED_CHECK_ONLY"
)

// Plan is an opaque checked declaration. Its zero value is not checked. No
// resource-loading or execution operation is provided.
type Plan struct {
	checked                         bool
	stage, pool, workerID, uid, gid string
	runtimeKeys                     []string
}

func (p Plan) Checked() bool              { return p.checked }
func (p Plan) Stage() string              { return p.stage }
func (p Plan) Pool() string               { return p.pool }
func (p Plan) WorkerID() string           { return p.workerID }
func (p Plan) GuestIDs() (string, string) { return p.uid, p.gid }
func (p Plan) RuntimeKeys() []string      { return append([]string(nil), p.runtimeKeys...) }

// Diagnostic renderings intentionally omit all supplied metadata.
func (p Plan) String() string               { return "workerconfig.Plan(disabled metadata)" }
func (p Plan) GoString() string             { return p.String() }
func (p Plan) MarshalJSON() ([]byte, error) { return []byte(`{"status":"DISABLED_CHECK_ONLY"}`), nil }

// Error never retains input, field values, references, or decoder diagnostics.
type Error struct{ reason string }

func (e *Error) Error() string    { return "workerconfig: " + e.reason }
func invalid(reason string) error { return &Error{reason: reason} }
