package gateway

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"github.com/google/uuid"
	"io"
	"os"
	"path/filepath"
	"testing"
	"time"
)

// Synthetic owned payload/key/policy fixtures. No real tenant data or private
// credential is read, and no host/storage qualification is claimed.
func TestReviewEncryptedInputDoesNotExposePlaintextFingerprint(t *testing.T) {
	f := setup(t)
	body := []byte(`{"pin":"0420"}`)
	spec := object(body)
	spec.Kind = "input"
	if _, e := f.s.Put(context.Background(), spec, bytes.NewReader(body)); e != nil {
		t.Fatal(e)
	}
	raw, e := os.ReadFile(filepath.Join(f.o.Directory, fileName(spec)))
	if e != nil {
		t.Fatal(e)
	}
	if bytes.Contains(raw, []byte(spec.SHA256)) {
		t.Fatal("ciphertext exposes unkeyed plaintext fingerprint for dictionary recovery")
	}
}

type reviewRevokeOnEOF struct {
	inner io.Reader
	keys  *fixtureKeyPolicy
}

func (r reviewRevokeOnEOF) Read(b []byte) (int, error) {
	n, e := r.inner.Read(b)
	if e == io.EOF {
		r.keys.revoked.Store(true)
	}
	return n, e
}
func TestReviewRevokedWrappingKeyCannotIssueNewCustodyReceipt(t *testing.T) {
	f := setup(t)
	body := []byte("synthetic-stream")
	spec := object(body)
	receipt, e := f.s.Put(context.Background(), spec, reviewRevokeOnEOF{bytes.NewReader(body), f.keys})
	if e == nil || len(receipt.Payload) != 0 {
		t.Fatal("issued new custody receipt after wrapping-key revocation")
	}
}
func TestReviewProjectJournalRevocationCannotWaitBehindOpenedReader(t *testing.T) {
	f := setup(t)
	spec := put(t, f, []byte("synthetic-private-object"))
	reader, _, e := f.s.Open(context.Background(), spec)
	if e != nil {
		t.Fatal(e)
	}
	defer reader.Close()
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	if e = f.s.RevokeProject(ctx, spec); e != nil {
		t.Errorf("logical project revocation blocked behind live reader: %v", e)
	}
	_, e = reader.Read(make([]byte, 1))
	if !errors.Is(e, ErrErased) {
		t.Errorf("opened reader retained plaintext authority after project revocation: %v", e)
	}
}

type reviewWrongJournal struct{ inner Signer }

func (v reviewWrongJournal) Sign(ctx context.Context, purpose string, _ []byte) (Signed, error) {
	raw, _ := json.Marshal(tombstone{Version: 1, ProjectID: uuid.NewString(), Environment: "development", ObjectID: uuid.NewString(), ErasedAt: time.Now()})
	return v.inner.Sign(ctx, purpose, raw)
}
func TestReviewJournalSignerMustBindRequestedTombstoneBeforeUnlink(t *testing.T) {
	f := setup(t)
	spec := put(t, f, []byte("synthetic-private-object"))
	f.s.options.JournalSigner = reviewWrongJournal{f.o.JournalSigner}
	if e := f.s.Delete(context.Background(), spec); e == nil {
		t.Error("valid signature for wrong scope accepted as requested erasure journal")
	}
	if _, e := os.Stat(filepath.Join(f.o.Directory, fileName(spec))); e != nil {
		t.Error("wrong journal payload allowed physical unlink")
	}
}

func TestReviewRestoreCannotCompleteOverUnmanifestedExistingObjects(t *testing.T) {
	f := setup(t)
	ctx := context.Background()
	put(t, f, []byte("synthetic-unmanifested-object"))
	empty := restoreStore(t, f)
	backup := &memoryBackup{objects: map[string][]byte{}}
	signed, e := empty.Backup(ctx, backup)
	if e != nil {
		t.Fatal(e)
	}
	if _, e = f.s.Restore(ctx, signed, backup); e == nil {
		t.Fatal("restore declared complete over existing object outside signed manifest")
	}
}

// A simulated native transaction failure after callback execution must retain
// durable recovery evidence even after the irreversible filesystem effect.
type reviewCommitFailureOracle struct{ inner *fixtureReferenceOracle }

func (o reviewCommitFailureOracle) WithObjectGuard(ctx context.Context, obs ObjectObservation, cb func(context.Context, ReferenceState) error) error {
	if err := o.inner.WithObjectGuard(ctx, obs, cb); err != nil {
		return err
	}
	return ErrUnavailable
}
func TestReviewPublishedIntentSurvivesNativeCommitFailure(t *testing.T) {
	f := setup(t)
	spec := put(t, f, []byte("synthetic commit failure orphan"))
	clock := matureClock()
	oracle := &fixtureReferenceOracle{decision: ReferenceUnreferenced, holds: refCount(0), leases: refCount(0), now: clock}
	first, err := f.s.reconcilePublished(context.Background(), reviewCommitFailureOracle{oracle}, ReconcileOptions{Limit: 10}, clock)
	if err != nil || first.Removed != 1 || first.Settled != 0 || first.Unreconciled != 1 {
		t.Fatalf("failed native commit falsely completed: %+v %v", first, err)
	}
	pending, err := f.s.pendingRoot()
	if err != nil {
		t.Fatal(err)
	}
	defer pending.Close()
	if _, err = pending.Stat(identity(spec) + ".intent"); err != nil {
		t.Fatal("lost durable intent after native commit failure")
	}
	second, err := f.s.reconcilePublished(context.Background(), oracle, ReconcileOptions{Limit: 10}, clock)
	if err != nil || second.Settled != 1 || second.Removed != 0 {
		t.Fatalf("missing-file recovery did not settle: %+v %v", second, err)
	}
	if _, err = pending.Stat(identity(spec) + ".intent"); !os.IsNotExist(err) {
		t.Fatal("completed recovery retained pending intent")
	}
}
