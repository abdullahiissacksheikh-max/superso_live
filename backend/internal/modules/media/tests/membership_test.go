package tests

import (
	"context"
	"crypto/ecdh"
	"crypto/ed25519"
	"crypto/rand"
	"crypto/x509"
	"encoding/base64"
	"strings"
	"testing"

	"github.com/google/uuid"
	"superso.io/core/internal/modules/media/engine"
	"superso.io/core/internal/modules/media/service"
)

func TestSignedMediaMembership(t *testing.T) {
	ctx := context.Background()
	e := getEnv(t)
	tenant := newTenant(t, e)
	host := newUser(t, e, tenant, "owner")
	sess := createLiveSession(t, e, tenant, host, nil)
	pid := mustJoin(t, e, tenant, sess.ID, host, nil).Participant.ID
	pub, err := base64.RawURLEncoding.DecodeString(memberFixture(t))
	if err != nil {
		t.Fatal(err)
	}
	svc, err := service.NewMediaServices(e.db, testJWTSecret, engine.NetworkConfig{LoopbackOnly: true})
	if err != nil {
		t.Fatal(err)
	}
	if err := svc.ConfigureNode(ctx); err != nil {
		t.Fatal(err)
	}
	makeKey := func() string {
		key, err := ecdh.P256().GenerateKey(rand.Reader)
		if err != nil {
			t.Fatal(err)
		}
		der, err := x509.MarshalPKIXPublicKey(key.PublicKey())
		if err != nil {
			t.Fatal(err)
		}
		return base64.RawURLEncoding.EncodeToString(der)
	}
	announce := func(epoch int, value string, ok bool) {
		_, err := svc.AnnounceE2EEKey(ctx, tenant.ProjectID, sess.ID, pid, epoch, value, "p-256")
		if (err == nil) != ok {
			t.Fatalf("epoch %d unexpected outcome %v", epoch, err)
		}
	}
	first, second := makeKey(), makeKey()
	announce(1, "AAAA", false)
	announce(1, first, true)
	announce(1, first, true)
	announce(1, second, false)
	announce(2, second, true)
	announce(1, first, false)
	keys, err := svc.ListE2EEKeys(ctx, sess.ID)
	if err != nil || len(keys) != 2 {
		t.Fatal("announcement list")
	}
	proofs, err := svc.MemberProofs(ctx, tenant.ProjectID, sess.ID, keys)
	if err != nil || len(proofs) != 1 {
		t.Fatal("latest active epoch required")
	}
	parts := strings.Split(proofs[keys[1].ID], ".")
	if len(parts) != 3 || parts[0] != "superso-media-member-v1" {
		t.Fatal("missing signed latest key")
	}
	sig, err := base64.RawURLEncoding.DecodeString(parts[2])
	if err != nil || !ed25519.Verify(pub, []byte(parts[0]+"."+parts[1]), sig) {
		t.Fatal("invalid signature")
	}
	if p, err := svc.MemberProofs(ctx, uuid.New(), sess.ID, keys); err != nil || len(p) != 0 {
		t.Fatal("wrong tenant")
	}
	if _, err = e.db.ExecContext(ctx, "UPDATE live_participants SET status='left' WHERE id=$1", pid); err != nil {
		t.Fatal(err)
	}
	if p, err := svc.MemberProofs(ctx, tenant.ProjectID, sess.ID, keys); err != nil || len(p) != 0 {
		t.Fatal("renewed departed membership")
	}
	announce(3, first, false)
}
