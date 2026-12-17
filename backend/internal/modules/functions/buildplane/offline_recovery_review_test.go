package buildplane

import (
	"bytes"
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"encoding/json"
	"github.com/google/uuid"
	"testing"
)

// SQL JSONB may reorder the enclosing object but must preserve the original
// signed byte payload and retain independent trust-key verification.
func TestOfflineRecoveryOriginalSignatureBytesSurviveNativeJSONB(t *testing.T) {
	f := setup(t)
	source := f.validated(t)
	b, e := f.s.CreateBuild(context.Background(), f.p, f.function, source.ID, uuid.New())
	if e != nil {
		t.Fatal(e)
	}
	var raw []byte
	if e = f.s.DB.QueryRow(`SELECT budget FROM functions_reservations WHERE build_id=$1`, b.ID).Scan(&raw); e != nil {
		t.Fatal(e)
	}
	budget, e := parseBuildBudget(raw)
	if e != nil {
		t.Fatal(e)
	}
	original := bytes.Clone(budget.Offline.Payload)
	if _, e = f.s.DB.Exec(`UPDATE functions_reservations SET budget=budget||'{}'::jsonb WHERE build_id=$1`, b.ID); e != nil {
		t.Fatal(e)
	}
	tx, e := f.s.DB.Begin()
	if e != nil {
		t.Fatal(e)
	}
	defer tx.Rollback()
	p, _, e := RecordedProfile(context.Background(), tx, b.ID, f.s.PolicyKeys)
	if e != nil || !bytes.Equal(original, p.Receipt.Payload) {
		t.Fatal("native JSONB changed signed bytes", e)
	}
	pub, _, e := ed25519.GenerateKey(rand.Reader)
	if e != nil {
		t.Fatal(e)
	}
	encoded, e := json.Marshal(p.Receipt)
	if e != nil {
		t.Fatal(e)
	}
	if _, e = ParseRecordedBuildProfile(encoded, map[string]ed25519.PublicKey{p.Receipt.KeyID: pub}); e == nil {
		t.Fatal("same key ID with foreign signing key accepted")
	}
}
