package supervisorproof

import (
	"context"
	"superso.io/core/internal/modules/functions/buildplane"
	"superso.io/core/internal/modules/functions/custody"
	g "superso.io/core/internal/modules/functions/gateway"
)

// DataPlane has no erasure or maintenance authority. Physical reservations must
// be independently durable before the quota issuer signs the permit. Native
// logical charges continue to use the original transaction.
type DataPlane struct{ Proof *Authority }

func current(ctx context.Context) (string, g.ObjectSpec, error) {
	if ctx == nil || ctx.Err() != nil {
		return "", g.ObjectSpec{}, g.ErrDenied
	}
	tx, op, s := buildplane.CurrentSource(ctx)
	if a, ok := custody.CurrentAccess(ctx); ok {
		if tx != nil {
			return "", s, g.ErrDenied
		}
		tx, op, s = a.Transaction, a.Operation, a.Object
	}
	if tx == nil || op != "open" && op != "put" && op != "stat" {
		return "", s, g.ErrDenied
	}
	var check int
	if tx.QueryRowContext(ctx, "SELECT 1").Scan(&check) != nil || check != 1 {
		return "", s, g.ErrDenied
	}
	if s.StorageKey == "" {
		s.StorageKey = "private/" + s.ProjectID.String() + "/" + s.Environment + "/" + s.Kind + "/" + s.SHA256 + "/" + s.ID.String()
	}
	return op, s, nil
}
func (d DataPlane) Attest(ctx context.Context, op string, s g.ObjectSpec, h g.Host) (out g.Signed, err error) {
	which, b, e := current(ctx)
	if e != nil || op != which || s != b {
		return out, g.ErrDenied
	}
	err = d.Proof.read(ctx, "gateway", []any{op, s, h}, &out)
	return
}
func (d DataPlane) Allow(ctx context.Context, id string, s g.ObjectSpec, purpose string) error {
	op, b, e := current(ctx)
	if e != nil || s != (g.ObjectSpec{}) && s != b {
		return g.ErrDenied
	}
	return d.Proof.allow(ctx, "gateway-key", []any{op, b, id, purpose})
}
func (d DataPlane) Reserve(ctx context.Context, s g.ObjectSpec, n int64) (string, error) {
	op, b, e := current(ctx)
	if e != nil || op != "put" || s != b || n < s.SizeBytes || n > s.SizeBytes+(2<<20) || d.Proof.allow(ctx, "physical-reserved", []any{s, n}) != nil {
		return "", g.ErrQuota
	}
	return digest(s)
}
func (d DataPlane) finish(ctx context.Context, id string, s g.ObjectSpec, which string) error {
	op, b, e := current(ctx)
	expected, err := digest(s)
	if e != nil || op != "put" || s != b || err != nil || id != expected {
		return g.ErrDenied
	}
	return d.Proof.allow(ctx, which, []any{id, s})
}
func (d DataPlane) Published(ctx context.Context, id string, s g.ObjectSpec) error {
	return d.finish(ctx, id, s, "physical-published")
}
func (d DataPlane) Aborted(ctx context.Context, id string, s g.ObjectSpec) error {
	return d.finish(ctx, id, s, "physical-aborted")
}
func (DataPlane) Erased(context.Context, g.ObjectSpec) error          { return g.ErrDenied }
func (DataPlane) Reconcile(context.Context, g.ObjectSpec, bool) error { return g.ErrDenied }
