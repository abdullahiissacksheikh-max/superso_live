package guestbridge

import "context"

// LogInputFinalizer optionally flushes a trusted capture sink after the single
// verified result and peer EOF. It is NOT physical drain/stop or lossless proof.
// Failure must clear retained plaintext; Abort must be safe after finalization.
type LogInputFinalizer interface {
	FinishGuestInput(context.Context, Binding) error
	Abort()
}

// Callbacks receive detached optional identities, never aliases into the trusted
// launch binding. Finalizers are trusted platform code, not tenant adapters.
func detachedLogBinding(b Binding) Binding {
	if b.DeploymentID != nil {
		v := *b.DeploymentID
		b.DeploymentID = &v
	}
	if b.ExecutionID != nil {
		v := *b.ExecutionID
		b.ExecutionID = &v
	}
	if b.ExecutionAttemptID != nil {
		v := *b.ExecutionAttemptID
		b.ExecutionAttemptID = &v
	}
	return b
}
