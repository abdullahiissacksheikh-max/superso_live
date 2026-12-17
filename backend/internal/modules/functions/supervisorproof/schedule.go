package supervisorproof

import (
	"context"
	"database/sql"
	"github.com/google/uuid"
	"time"

	"superso.io/core/internal/modules/functions/execution"
	"superso.io/core/internal/modules/functions/httpingress"
	"superso.io/core/internal/modules/functions/triggerauthority"
	"superso.io/core/internal/modules/functions/triggers"
	w "superso.io/core/internal/modules/functions/workerengine"
)

// Trigger-specific approvals are separate from ordinary application invocation,
// wrapping key, and physical execution proofs.
func (p *Policy) Check(ctx context.Context, tx *sql.Tx, t triggers.Trigger, s *triggers.Schedule, e *triggers.Event) error {
	if t.Type == "event" {
		if !p.documentEnabled(tx) || s != nil || !triggers.ValidDocumentTrigger(t, e) {
			return w.ErrUnavailable
		}
		t.CreatedAt = t.CreatedAt.UTC()
		var approved bool
		if p.Proof.read(ctx, "document-qualify", []any{t, e}, &approved) != nil {
			return triggers.ErrUnavailable
		}
		if !approved {
			return w.ErrDenied
		}
		return nil
	}
	if p == nil || tx == nil || s == nil || t.Type != "schedule" || !t.Enabled || s.TriggerID != t.ID || s.ProjectID != t.ProjectID || s.Environment != t.Environment || e != nil && e.Type != "schedule.tick" {
		return w.ErrUnavailable
	}
	return p.Proof.allow(ctx, "schedule-qualify", []any{t, s, e})
}
func (p *Policy) AllowTriggerInputMAC(ctx context.Context, tx *sql.Tx, i execution.TriggerIdentity, key string) error {
	if p == nil || tx == nil || key == "" || i.Request.ScheduledAt.IsZero() {
		return w.ErrUnavailable
	}
	deadline := i.DeadlineAt
	i.DeadlineAt = time.Time{}
	var through time.Time
	if deadline.IsZero() || p.Proof.read(ctx, "schedule-mac", []any{i, key}, &through) != nil || through.Before(deadline) || !through.After(time.Now()) {
		return w.ErrUnavailable
	}
	return nil
}
func (p *Policy) QualifyTrigger(ctx context.Context, tx *sql.Tx, i execution.TriggerIdentity, d execution.DeploymentAuthority) error {
	var through time.Time
	if p == nil || tx == nil || i.Request.ScheduledAt.IsZero() || i.DeadlineAt.IsZero() || !i.DeadlineAt.Equal(d.DeadlineAt) || i.DeploymentID != d.DeploymentID || i.ConfigurationID != d.ConfigurationID || i.PolicyEpoch != d.PolicyEpoch {
		return w.ErrUnavailable
	}
	deadline := i.DeadlineAt
	i.DeadlineAt = time.Time{}
	d.DeadlineAt = time.Time{}
	if p.Proof.read(ctx, "schedule-admit", []any{i, d}, &through) != nil || through.Before(deadline) || !through.After(time.Now()) {
		return w.ErrUnavailable
	}
	return nil
}
func (p *Policy) CheckTriggerExecution(ctx context.Context, tx *sql.Tx, proof triggerauthority.Proof) error {
	if p == nil || tx == nil || proof.Schema != triggerauthority.Schema {
		return w.ErrUnavailable
	}
	return p.Proof.allow(ctx, "schedule-execute", proof)
}
func (p *Policy) AllowHTTPSecretUse(ctx context.Context, tx *sql.Tx, s httpingress.SecretScope) error {
	if p == nil || tx == nil || s.KeyID == "" {
		return w.ErrUnavailable
	}
	return p.Proof.allow(ctx, "http-secret", s)
}
func (p *Policy) RetainedHTTPWrappingKey(ctx context.Context, tx *sql.Tx, s httpingress.SecretScope) ([]byte, error) {
	if p.AllowHTTPSecretUse(ctx, tx, s) != nil {
		return nil, w.ErrUnavailable
	}
	return p.Retained(ctx, s.KeyID)
}

// QualifyHTTP requires a separate signed disposition per graph and replay mode.
// No raw request or MAC key crosses the authority socket.
func (p *Policy) QualifyHTTP(ctx context.Context, tx *sql.Tx, h execution.HTTPProof, a execution.DeploymentAuthority, replay bool) error {
	if p == nil || tx == nil || h.Schema != "signed_http/1" || h.DeploymentID != a.DeploymentID || h.ConfigurationID != a.ConfigurationID || h.Scope.FunctionPolicyEpoch != a.PolicyEpoch || !h.Deadline.Equal(a.DeadlineAt) {
		return w.ErrUnavailable
	}
	// The issuer authorizes the exact signed event, canonical input identity,
	// key purpose and current deployment. SQL and the input MAC additionally
	// bind the transaction-generated graph and object identities.
	deadline := h.Deadline
	if deadline.IsZero() {
		return w.ErrUnavailable
	}
	h.MAC, h.Binding = "", ""
	h.DeliveryID, h.ExecutionID, h.JobID, h.ReservationID, h.ObjectID = uuid.Nil, uuid.Nil, uuid.Nil, uuid.Nil, uuid.Nil
	h.Deadline, a.DeadlineAt = time.Time{}, time.Time{}
	var through time.Time
	if p.Proof.read(ctx, "http-admit", []any{h, a, replay}, &through) != nil || through.Before(deadline) || !through.After(time.Now()) {
		return w.ErrUnavailable
	}
	return nil
}
