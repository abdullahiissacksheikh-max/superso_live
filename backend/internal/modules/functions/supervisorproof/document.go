package supervisorproof

import (
	"context"
	"database/sql"
	"encoding/hex"
	"time"

	"github.com/google/uuid"
	"superso.io/core/internal/modules/functions/execution"
	w "superso.io/core/internal/modules/functions/workerengine"
)

func (p *Policy) documentEnabled(tx *sql.Tx) bool {
	return p != nil && p.DocumentEvents && p.DB != nil && tx != nil && p.Proof != nil && (p.Stage == "development" || p.Stage == "staging" || p.Stage == "production")
}

// QualifyDocument requires distinct operator decisions for a specific
// committed event's admission and for its exact physical execution graph.
// The issuer receives only a purpose and digest, never raw document content.
func (p *Policy) QualifyDocument(ctx context.Context, tx *sql.Tx, h execution.DocumentProof, d execution.DeploymentAuthority, execute bool) error {
	if !p.documentEnabled(tx) || h.Schema != "document.created/1" || h.Environment != "development" || h.FunctionID != d.FunctionID || h.DeploymentID != d.DeploymentID || h.ConfigurationID != d.ConfigurationID || h.PolicyEpoch != d.PolicyEpoch || h.PolicyEpoch < 0 || h.TriggerRevision < 1 || h.KeyID == "" || h.InputBytes < 1 || h.InputBytes > 1024 || h.OccurredAt.IsZero() || !h.Deadline.After(h.OccurredAt) || !h.Deadline.After(time.Now()) || !h.Deadline.Equal(d.DeadlineAt) {
		return w.ErrUnavailable
	}
	for _, id := range []uuid.UUID{h.ProjectID, h.FunctionID, h.TriggerID, h.DeliveryID, h.EventID, h.ResourceID, h.DeploymentID, h.ConfigurationID} {
		if id == uuid.Nil {
			return w.ErrUnavailable
		}
	}
	for _, digest := range []string{h.PayloadSHA, h.SnapshotSHA, h.InputSHA} {
		raw, err := hex.DecodeString(digest)
		if err != nil || len(raw) != 32 || hex.EncodeToString(raw) != digest {
			return w.ErrUnavailable
		}
	}
	purpose := "document-admit"
	deadline := h.Deadline
	if execute {
		purpose = "document-execute"
		if h.Binding == "" || h.MAC == "" || h.ExecutionID == uuid.Nil || h.JobID == uuid.Nil || h.ReservationID == uuid.Nil || h.ObjectID == uuid.Nil {
			return w.ErrUnavailable
		}
	} else {
		// The producer has already committed its event and delivery IDs. The
		// execution graph does not yet exist outside the admission transaction.
		h.ExecutionID, h.JobID, h.ReservationID, h.ObjectID = uuid.Nil, uuid.Nil, uuid.Nil, uuid.Nil
		h.MAC, h.Binding = "", ""
		h.Deadline, d.DeadlineAt = time.Time{}, time.Time{}
	}
	var through time.Time
	if p.Proof.read(ctx, purpose, []any{h, d}, &through) != nil || through.Before(deadline) || !deadline.After(time.Now()) {
		return w.ErrUnavailable
	}
	return nil
}
