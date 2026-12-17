package supervisorproof

import (
	"context"
	"database/sql"

	w "superso.io/core/internal/modules/functions/workerengine"
	"superso.io/core/internal/modules/functions/workerlogs"
)

// LauncherLogs uses the same token-free physical claim as Stop and Verify.
// A valid measured stop may explicitly lack a verified stream. Only the
// existing custody verifier can match the signed summary to durable bytes.
type LauncherLogs struct {
	DB        *sql.DB
	Authority *Authority
	Custody   workerlogs.FlushCustody
}
type launcherReceipt struct {
	authority *Authority
	scope     Physical
}
type LauncherDrain struct {
	NeedsRedaction bool
	Chunks         []workerlogs.FlushChunk
}

func (v *LauncherLogs) VerifyFlush(ctx context.Context, tx *sql.Tx, p w.Peer, j w.Job, l w.Lease, f w.Finish) (bool, error) {
	if v == nil || v.Authority == nil || v.Authority.socket == "" {
		return false, w.ErrUnavailable
	}
	b, e := physical(p, j, l)
	if e != nil {
		return false, e
	}
	verifier := workerlogs.FlushVerifier{DB: v.DB, Receipts: &launcherReceipt{v.Authority, b}, Custody: v.Custody}
	return verifier.VerifyFlush(ctx, tx, p, j, l, f)
}

func (r *launcherReceipt) VerifiedFlush(ctx context.Context, tx *sql.Tx, b workerlogs.FlushBinding) (workerlogs.FlushReceipt, bool, error) {
	var d LauncherDrain
	if r == nil || tx == nil || r.authority.read(ctx, "launcher-eof", r.scope, &d) != nil {
		return workerlogs.FlushReceipt{}, false, w.ErrUnavailable
	}
	// A configured non-empty stream requires both the witnessed EOF and
	// a separately authenticated summary from the redaction authority.
	if d.NeedsRedaction {
		if b.Kind != "execution" || d.Chunks != nil {
			return workerlogs.FlushReceipt{}, false, w.ErrUnavailable
		}
		return r.authority.VerifiedFlush(ctx, tx, b)
	}
	return workerlogs.FlushReceipt{Binding: b, Chunks: d.Chunks}, d.Chunks != nil, nil
}
