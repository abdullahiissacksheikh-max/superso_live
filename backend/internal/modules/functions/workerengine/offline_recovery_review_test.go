package workerengine_test

import (
	"context"
	"strings"
	"superso.io/core/internal/modules/functions/workerengine"
	"testing"
)

// Deliberately accepts arbitrarily large plaintext: the native boundary must
// enforce its own envelope contract before invoking an injected implementation.
type recoveryUnboundedCipher struct{ calls int }

func (c *recoveryUnboundedCipher) Fingerprint(context.Context, string, []byte) (string, error) {
	return strings.Repeat("a", 64), nil
}

func (c *recoveryUnboundedCipher) Seal(context.Context, workerengine.ClaimBinding, []byte) (string, []byte, error) {
	c.calls++
	return "review-key", []byte("synthetic sealed envelope"), nil
}
func (c *recoveryUnboundedCipher) Open(context.Context, string, workerengine.ClaimBinding, []byte) ([]byte, error) {
	return nil, workerengine.ErrUnavailable
}

func TestOfflineRecoveryOversizedNativeEnvelopeRollsBackBeforeCipher(t *testing.T) {
	f := setup(t)
	if _, e := f.db.Exec(`UPDATE functions_workers SET capabilities=jsonb_build_object('review_padding',$2::text) WHERE id=$1`, f.peer.ID, strings.Repeat("x", 20<<10)); e != nil {
		t.Fatal(e)
	}
	var before, after string
	const snapshot = `SELECT jsonb_build_object('budget',r.budget,'held',q.reserved_storage_bytes,'build',b.state,'job',j.state,'generation',j.generation,'attempts',j.attempt_count,'leases',(SELECT count(*) FROM functions_job_leases))::text FROM functions_reservations r JOIN functions_builds b ON b.id=r.build_id JOIN functions_jobs j ON j.build_id=b.id JOIN functions_quotas q ON q.project_id=b.project_id WHERE b.id=$1`
	if e := f.db.QueryRow(snapshot, f.build).Scan(&before); e != nil {
		t.Fatal(e)
	}
	cipher := &recoveryUnboundedCipher{}
	f.store.Cipher = cipher
	l, e := f.store.Claim(context.Background(), f.peer, request())
	if e == nil || l != nil || cipher.calls != 0 {
		t.Fatalf("oversized native envelope escaped boundary: lease=%v error=%v cipherCalls=%d", l, e, cipher.calls)
	}
	if e = f.db.QueryRow(snapshot, f.build).Scan(&after); e != nil {
		t.Fatal(e)
	}
	if before != after {
		t.Fatal("oversized denied claim changed native state or accounting")
	}
}
