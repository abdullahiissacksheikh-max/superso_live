package custody

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/google/uuid"
	"superso.io/core/internal/modules/functions/accounting"
	"superso.io/core/internal/modules/functions/broker"
	"superso.io/core/internal/modules/functions/buildplane"
)

// These tests run the creating paths under the committed-only observer rule
// (fixturePolicy.committedOnly): a custody stat/open of an object whose row is
// not yet committed is refused, as the production observer does without the
// staging-only in-flight relaxation. New objects must therefore be verified
// from the signed put receipt and the ledger, never read back in their own
// transaction; committed objects are still opened and verified.

func TestNewInputIsNotOpenedInItsCreatingTransaction(t *testing.T) {
	f := setup(t)
	f.policy.committedOnly.Store(f.s.DB)
	ctx := context.Background()
	body := []byte(`{"n":1,"private":"committed-only-input"}`)
	tx, err := f.s.DB.BeginTx(ctx, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer tx.Rollback()
	a, err := f.publish(t, tx, body)
	if err != nil || a.NewBytes != int64(len(body)) {
		t.Fatal("new input publish under committed-only observer", a.NewBytes, err, f.policy.refused.Load())
	}
	if n := f.policy.refused.Load(); n != 0 {
		t.Fatal("new input was opened before commit", n)
	}
	// The simulated observer really refuses the previous read-back path.
	if _, err = f.s.VerifyInputAtKey(ctx, tx, f.scope, a.ObjectID, a.Fingerprint.KeyID); err == nil || f.policy.refused.Load() == 0 {
		t.Fatal("simulated observer did not refuse an uncommitted open", err)
	}
	if err = tx.Commit(); err != nil {
		t.Fatal(err)
	}
	tx, err = f.s.DB.BeginTx(ctx, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer tx.Rollback()
	before := f.policy.refused.Load()
	v, err := f.s.VerifyInputAtKey(ctx, tx, f.scope, a.ObjectID, a.Fingerprint.KeyID)
	if err != nil || v.RequestFingerprint != a.Fingerprint.MAC || v.PlaintextBytes != len(body) {
		t.Fatal("committed input read", err)
	}
	again, err := f.publish(t, tx, body)
	if err != nil || again.ObjectID != a.ObjectID || again.NewBytes != 0 || f.policy.refused.Load() != before {
		t.Fatal("committed dedup must still open and verify", err)
	}
}

func TestNewInputRejectsLedgerMismatchWithoutOpen(t *testing.T) {
	f := setup(t)
	ctx := context.Background()
	body := []byte(`{"ledger":"mismatch"}`)
	tx, err := f.s.DB.BeginTx(ctx, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer tx.Rollback()
	a, err := f.publish(t, tx, body)
	if err != nil {
		t.Fatal(err)
	}
	sc := accounting.Scope{ProjectID: f.scope.Principal.ProjectID, Environment: f.scope.Principal.Environment}
	c, err := (accounting.Ledger{}).Inspect(ctx, tx, sc, a.ObjectID)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = f.s.verifyNewInput(ctx, tx, f.scope, c.Object, a.Fingerprint.KeyID, body); err != nil {
		t.Fatal("exact new object", err)
	}
	other := []byte(`{"ledger":"different"}`)
	if _, err = f.s.verifyNewInput(ctx, tx, f.scope, c.Object, a.Fingerprint.KeyID, other); err == nil {
		t.Fatal("different bytes accepted")
	}
	wrong := c.Object
	wrong.ID = uuid.New()
	if _, err = f.s.verifyNewInput(ctx, tx, f.scope, wrong, a.Fingerprint.KeyID, body); err == nil {
		t.Fatal("unknown object accepted")
	}
	f.mac.denied.Store(true)
	if _, err = f.s.verifyNewInput(ctx, tx, f.scope, c.Object, a.Fingerprint.KeyID, body); err == nil {
		t.Fatal("current MAC policy not rechecked")
	}
}

func TestNewResultIsNotOpenedInItsCreatingTransaction(t *testing.T) {
	f := setupResult(t)
	f.policy.committedOnly.Store(f.s.DB)
	f.claim(t)
	raw := `{"private":"committed-only-result","integer":9007199254740993}`
	f.complete(t, raw)
	if n := f.policy.refused.Load(); n != 0 {
		t.Fatal("new result was opened before commit", n)
	}
	out, err := f.read()
	want, _ := canonical([]byte(raw))
	if err != nil || out.State != "succeeded" || string(out.Output) != string(want) {
		t.Fatal("committed result read", out.State, err)
	}
	if n := f.policy.refused.Load(); n != 0 {
		t.Fatal("committed result refused", n)
	}
}

func TestNewBrokerResultIsNotOpenedInItsCreatingTransaction(t *testing.T) {
	f := setupBrokerCipher(t)
	f.base.policy.committedOnly.Store(f.base.s.DB)
	raw := json.RawMessage(`{"safe":"committed-only-broker","integer":9007199254740993}`)
	if err := f.withCurrent(t, func(ctx context.Context, tx *sql.Tx, s broker.Scope) error {
		_, err := f.store.PublishBrokerResult(ctx, tx, s, raw)
		return err
	}); err != nil {
		t.Fatal("broker publish under committed-only observer", err)
	}
	if n := f.base.policy.refused.Load(); n != 0 {
		t.Fatal("new broker result was opened before commit", n)
	}
	if err := f.withCurrent(t, func(ctx context.Context, tx *sql.Tx, s broker.Scope) error {
		b, err := f.store.ReadBrokerResult(ctx, tx, s)
		defer clear(b)
		want, _ := canonical(raw)
		if err == nil && string(b) != string(want) {
			t.Error("committed broker projection changed")
		}
		return err
	}); err != nil {
		t.Fatal("committed broker read", err)
	}
}

// DB-free: a fresh verifier refuses any size/digest mismatch before it touches
// the transaction or custody.
func TestFreshBrokerVerifierRejectsMismatchBeforeCustody(t *testing.T) {
	sc := accounting.Scope{ProjectID: uuid.New(), Environment: "development"}
	sha := strings.Repeat("a", 64)
	id := uuid.New()
	obj := accounting.Object{ID: id, Kind: "result", SHA256: sha, StorageKey: resultStorageKey(sc, sha, id), SizeBytes: 10, State: "verified"}
	op := accounting.BrokerOperation{Scope: sc}
	base := brokerResultVerifier{store: &BrokerResults{}, scope: broker.Scope{Operation: op, MaxResponseBytes: 4096}, wantSHA: sha, fresh: true, wantBytes: 10}
	for name, mutate := range map[string]func(*brokerResultVerifier, *accounting.Object){
		"size":      func(_ *brokerResultVerifier, o *accounting.Object) { o.SizeBytes = 11 },
		"digest":    func(v *brokerResultVerifier, _ *accounting.Object) { v.wantSHA = strings.Repeat("b", 64) },
		"no digest": func(v *brokerResultVerifier, _ *accounting.Object) { v.wantSHA = "" },
		"limit":     func(v *brokerResultVerifier, o *accounting.Object) { v.wantBytes, o.SizeBytes = 5000, 5000 },
		"empty":     func(v *brokerResultVerifier, o *accounting.Object) { v.wantBytes, o.SizeBytes = 0, 0 },
	} {
		v, o := base, obj
		mutate(&v, &o)
		if err := v.VerifyBrokerResponse(context.Background(), nil, op, o); !errors.Is(err, ErrUnavailable) {
			t.Fatal(name, err)
		}
	}
	// Matching facts still require current broker authority (absent here).
	if err := base.VerifyBrokerResponse(context.Background(), nil, op, obj); !errors.Is(err, ErrUnavailable) {
		t.Fatal("fresh verifier skipped current authority", err)
	}
}

func TestNewTriggerInputIsNotOpenedInItsCreatingTransaction(t *testing.T) {
	f := setupTrigger(t, `{"value":9007199254740993,"secret":"committed-only-trigger"}`)
	f.base.policy.committedOnly.Store(f.base.s.DB)
	ok, err := f.tick()
	if err != nil || !ok {
		t.Fatal("native tick under committed-only observer", ok, err)
	}
	if n := f.base.policy.refused.Load(); n != 0 {
		t.Fatal("new trigger input was opened before commit", n)
	}
	var count int
	if err = f.base.s.DB.QueryRow(`SELECT count(*) FROM functions_executions e JOIN functions_objects o ON o.id=e.input_object_id WHERE o.kind='input'`).Scan(&count); err != nil || count != 1 {
		t.Fatal("admitted execution with committed input", count, err)
	}
	if ok, err = f.tick(); err != nil || ok {
		t.Fatal("occurrence replay", ok, err)
	}
}

// garbageAfterPutGateway models a receipt-signing gateway that persists
// garbage: the inner Put stores real ciphertext and returns its VALID signed
// receipt, then every object file it created is overwritten. Creation can no
// longer prove persistence (no read-back in the creating transaction); the
// first committed read must detect it and fail closed without plaintext.
type garbageAfterPutGateway struct {
	buildplane.Gateway
	root      string
	corrupted *atomic.Int64
}

func objectFiles(root string) map[string]bool {
	out := map[string]bool{}
	filepath.Walk(root, func(p string, i os.FileInfo, e error) error {
		if e == nil && strings.HasSuffix(p, ".object") {
			out[p] = true
		}
		return nil
	})
	return out
}
func (g garbageAfterPutGateway) Put(ctx context.Context, s buildplane.ObjectSpec, r io.Reader) (buildplane.Signed, error) {
	before := objectFiles(g.root)
	receipt, err := g.Gateway.Put(ctx, s, r)
	if err != nil {
		return receipt, err
	}
	for p := range objectFiles(g.root) {
		if before[p] {
			continue
		}
		if os.Chmod(p, 0600) != nil || os.WriteFile(p, []byte("receipt-signing gateway stored garbage"), 0600) != nil {
			return buildplane.Signed{}, ErrUnavailable
		}
		g.corrupted.Add(1)
	}
	return receipt, nil
}

func TestNewResultGarbageAfterValidReceiptIsRefusedAtFirstCommittedRead(t *testing.T) {
	f := setupResult(t)
	f.claim(t)
	clean := f.results.Objects
	var corrupted atomic.Int64
	o := *clean
	o.Gateway = garbageAfterPutGateway{Gateway: o.Gateway, root: f.root, corrupted: &corrupted}
	f.results.Objects = &o
	raw := `{"private":"deferred-detection-result"}`
	f.complete(t, raw) // accepted: valid receipt, no creation-time read-back
	if corrupted.Load() != 1 {
		t.Fatal("fixture did not corrupt exactly the new result", corrupted.Load())
	}
	f.results.Objects = clean
	out, err := f.read()
	if err == nil || len(out.Output) != 0 {
		t.Fatal("garbage result returned at committed read", out.State, err)
	}
}

func TestNewInputGarbageAfterValidReceiptIsRefusedAtFirstCommittedRead(t *testing.T) {
	f := setup(t)
	ctx := context.Background()
	clean := f.s.Objects
	var corrupted atomic.Int64
	o := *clean
	o.Gateway = garbageAfterPutGateway{Gateway: o.Gateway, root: f.root, corrupted: &corrupted}
	f.s.Objects = &o
	body := []byte(`{"private":"deferred-detection-input"}`)
	tx, err := f.s.DB.BeginTx(ctx, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer tx.Rollback()
	a, err := f.publish(t, tx, body)
	if err != nil || a.NewBytes != int64(len(body)) || corrupted.Load() != 1 {
		t.Fatal("creation with a valid receipt", err, corrupted.Load())
	}
	if err = tx.Commit(); err != nil {
		t.Fatal(err)
	}
	f.s.Objects = clean
	tx, err = f.s.DB.BeginTx(ctx, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer tx.Rollback()
	if v, err := f.s.VerifyInputAtKey(ctx, tx, f.scope, a.ObjectID, a.Fingerprint.KeyID); err == nil || v.PlaintextBytes != 0 {
		t.Fatal("garbage input verified at committed read", err)
	}
	tx.Rollback()
	tx, err = f.s.DB.BeginTx(ctx, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer tx.Rollback()
	if _, err = f.publish(t, tx, body); err == nil {
		t.Fatal("dedup reuse of a garbage committed input accepted")
	}
}
