package gateway

import (
	"bytes"
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"encoding/json"
	"errors"
	"github.com/google/uuid"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

// Signing actual receipts/encryption in these fixtures does NOT qualify a host,
// key policy, quota authority, backup location or public hostile-code storage.
type fixturePolicy struct {
	key      ed25519.PrivateKey
	denied   atomic.Bool
	maxBytes atomic.Int64
	ttl      time.Duration
}

func (p *fixturePolicy) Attest(_ context.Context, op string, spec ObjectSpec, host Host) (Signed, error) {
	if p.denied.Load() {
		return Signed{}, ErrDenied
	}
	ttl := p.ttl
	if ttl == 0 {
		ttl = time.Minute
	}
	cap := p.maxBytes.Load()
	if cap == 0 {
		cap = 1 << 30
	}
	now := time.Now()
	raw, _ := json.Marshal(PolicyClaim{ObjectSHA256: digest(jsonBinding(spec)), Operation: op, Host: host, EvidenceSHA256: digest([]byte("simulated fixture qualification only")), IssuedAt: now, ExpiresAt: now.Add(ttl), MaxStoredBytes: cap, MinFreeBytes: 1, MaxObjects: 1000})
	return Signed{KeyID: "fixture-policy", Payload: raw, Signature: ed25519.Sign(p.key, append([]byte("superso.functions.private-object-policy/1\x00"), raw...))}, nil
}

type fixtureKeyPolicy struct{ revoked atomic.Bool }

func (p *fixtureKeyPolicy) Allow(_ context.Context, id string, _ ObjectSpec, _ string) error {
	if p.revoked.Load() && id == "fixture-wrap" {
		return ErrDenied
	}
	return nil
}

type fixtureQuota struct {
	lastBound                              int64
	mu                                     sync.Mutex
	published, aborted, erased, reconciled int
}

func (q *fixtureQuota) Reserve(_ context.Context, s ObjectSpec, bound int64) (string, error) {
	q.mu.Lock()
	q.lastBound = bound
	q.mu.Unlock()
	return s.ID.String(), nil
}
func (q *fixtureQuota) Published(context.Context, string, ObjectSpec) error {
	q.mu.Lock()
	defer q.mu.Unlock()
	q.published++
	return nil
}
func (q *fixtureQuota) Aborted(context.Context, string, ObjectSpec) error {
	q.mu.Lock()
	defer q.mu.Unlock()
	q.aborted++
	return nil
}
func (q *fixtureQuota) Erased(context.Context, ObjectSpec) error {
	q.mu.Lock()
	defer q.mu.Unlock()
	q.erased++
	return nil
}
func (q *fixtureQuota) Reconcile(context.Context, ObjectSpec, bool) error {
	q.mu.Lock()
	defer q.mu.Unlock()
	q.reconciled++
	return nil
}

type fixture struct {
	s      *Store
	o      Options
	policy *fixturePolicy
	keys   *fixtureKeyPolicy
	quota  *fixtureQuota
}

func setup(t *testing.T) fixture {
	t.Helper()
	data := t.TempDir()
	journal := t.TempDir()
	if e := os.Chmod(data, 0700); e != nil {
		t.Fatal(e)
	}
	if e := os.Chmod(journal, 0700); e != nil {
		t.Fatal(e)
	}
	pub, priv, e := ed25519.GenerateKey(rand.Reader)
	if e != nil {
		t.Fatal(e)
	}
	jpub, jpriv, e := ed25519.GenerateKey(rand.Reader)
	if e != nil {
		t.Fatal(e)
	}
	ppub, ppriv, e := ed25519.GenerateKey(rand.Reader)
	if e != nil {
		t.Fatal(e)
	}
	keys := &fixtureKeyPolicy{}
	wrap := make([]byte, 32)
	if _, e = rand.Read(wrap); e != nil {
		t.Fatal(e)
	}
	vault, e := NewAESVault("fixture-wrap", map[string][]byte{"fixture-wrap": wrap}, keys)
	clear(wrap)
	if e != nil {
		t.Fatal(e)
	}
	signer, e := NewEdSigner("fixture-object", priv, keys)
	if e != nil {
		t.Fatal(e)
	}
	js, e := NewEdSigner("fixture-journal", jpriv, keys)
	if e != nil {
		t.Fatal(e)
	}
	policy := &fixturePolicy{key: ppriv}
	quota := &fixtureQuota{}
	o := Options{Directory: data, RevocationDirectory: journal, Policy: policy, PolicyKeys: map[string]ed25519.PublicKey{"fixture-policy": ppub}, Vault: vault, Signer: signer, SignerKeys: map[string]ed25519.PublicKey{"fixture-object": pub}, Quota: quota, JournalSigner: js, JournalKeys: map[string]ed25519.PublicKey{"fixture-journal": jpub}}
	s, e := New(o)
	if e != nil {
		t.Fatal(e)
	}
	t.Cleanup(func() { s.Close() })
	return fixture{s, o, policy, keys, quota}
}
func object(body []byte) ObjectSpec {
	return ObjectSpec{ID: uuid.New(), ProjectID: uuid.New(), Environment: "development", Kind: "source", SHA256: digest(body), SizeBytes: int64(len(body))}
}
func put(t *testing.T, f fixture, body []byte) ObjectSpec {
	t.Helper()
	spec := object(body)
	receipt, e := f.s.Put(context.Background(), spec, bytes.NewReader(body))
	if e != nil {
		t.Fatal(e)
	}
	var r ObjectReceipt
	if json.Unmarshal(receipt.Payload, &r) != nil {
		t.Fatal("invalid receipt")
	}
	return r.Object
}
func TestActualChunkedEncryptionPrivateCASAndSignedReceipt(t *testing.T) {
	f := setup(t)
	ctx := context.Background()
	body := bytes.Repeat([]byte("fixture-private-plaintext-"), 10000)
	spec := put(t, f, body)
	raw, e := os.ReadFile(filepath.Join(f.o.Directory, fileName(spec)))
	if e != nil {
		t.Fatal(e)
	}
	if bytes.Contains(raw, []byte("fixture-private-plaintext-")) {
		t.Fatal("plaintext persisted")
	}
	receipt, e := f.s.Stat(ctx, spec)
	if e != nil || verifySigned(receipt, f.o.SignerKeys, "superso.functions.private-object/1") != nil {
		t.Fatalf("actual receipt: %v", e)
	}
	reader, receipt, e := f.s.Open(ctx, spec)
	if e != nil {
		t.Fatal(e)
	}
	got, e := io.ReadAll(reader)
	reader.Close()
	if e != nil || !bytes.Equal(got, body) || verifySigned(receipt, f.o.SignerKeys, "superso.functions.private-object/1") != nil {
		t.Fatalf("roundtrip %v", e)
	}
	var wg sync.WaitGroup
	for i := 0; i < 8; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if _, e := f.s.Put(ctx, spec, bytes.NewReader(body)); e != nil {
				t.Errorf("CAS replay: %v", e)
			}
		}()
	}
	wg.Wait()
	changed := spec
	changed.SHA256 = digest([]byte("different"))
	changed.SizeBytes = 9
	changed.StorageKey = ""
	if _, e = f.s.Put(ctx, changed, bytes.NewReader([]byte("different"))); !errors.Is(e, ErrConflict) {
		t.Fatalf("overwrote immutable identity: %v", e)
	}
}
func TestDigestCapsPolicyAndQuotaFailWithoutReceipt(t *testing.T) {
	f := setup(t)
	ctx := context.Background()
	spec := object([]byte("correct"))
	if receipt, e := f.s.Put(ctx, spec, bytes.NewReader([]byte("wrong"))); e == nil || len(receipt.Payload) > 0 {
		t.Fatal("invalid digest accepted")
	}
	f.policy.denied.Store(true)
	if _, e := f.s.Put(ctx, spec, bytes.NewReader([]byte("correct"))); e == nil {
		t.Fatal("missing qualification accepted")
	}
	f.policy.denied.Store(false)
	f.policy.maxBytes.Store(1)
	if _, e := f.s.Put(ctx, spec, bytes.NewReader([]byte("correct"))); !errors.Is(e, ErrQuota) {
		t.Fatalf("physical capacity ignored: %v", e)
	}
	f.policy.maxBytes.Store(0)
	spec.Kind = "input"
	spec.SizeBytes = 256<<10 + 1
	if _, e := f.s.Put(ctx, spec, bytes.NewReader(nil)); e == nil {
		t.Fatal("input cap ignored")
	}
	o := f.o
	o.Policy = nil
	if _, e := New(o); !errors.Is(e, ErrUnavailable) {
		t.Fatal("nil gate accepted")
	}
	o = f.o
	o.Vault = nil
	if _, e := New(o); !errors.Is(e, ErrUnavailable) {
		t.Fatal("nil custody accepted")
	}
}
func TestCipherTamperingCrossTenantAADAndSymlinksDenied(t *testing.T) {
	f := setup(t)
	ctx := context.Background()
	body := []byte("fixture secret")
	spec := put(t, f, body)
	name := filepath.Join(f.o.Directory, fileName(spec))
	raw, e := os.ReadFile(name)
	if e != nil {
		t.Fatal(e)
	}
	other := spec
	other.ProjectID = uuid.New()
	other.StorageKey = ""
	other, _ = canonical(other)
	if e = os.WriteFile(filepath.Join(f.o.Directory, fileName(other)), raw, 0600); e != nil {
		t.Fatal(e)
	}
	if _, e = f.s.Stat(ctx, other); e == nil {
		t.Fatal("cross-tenant encrypted copy accepted")
	}
	raw[len(raw)-1] ^= 1
	if e = os.WriteFile(name, raw, 0600); e != nil {
		t.Fatal(e)
	}
	if reader, _, e := f.s.Open(ctx, spec); e == nil || reader != nil {
		t.Fatal("unverified ciphertext exposed a reader")
	}
	if e = os.Remove(name); e != nil {
		t.Fatal(e)
	}
	outside := filepath.Join(t.TempDir(), "outside")
	if e = os.WriteFile(outside, body, 0600); e != nil {
		t.Fatal(e)
	}
	if e = os.Symlink(outside, name); e != nil {
		t.Fatal(e)
	}
	if _, e = f.s.Stat(ctx, spec); e == nil {
		t.Fatal("followed symlink")
	}
	if e = f.s.Delete(ctx, spec); e != nil {
		t.Fatal(e)
	}
	after, e := os.ReadFile(outside)
	if e != nil || !bytes.Equal(after, body) {
		t.Fatal("erasure escaped root")
	}
}
func TestCurrentKeyRevocationStopsAlreadyOpenedReader(t *testing.T) {
	f := setup(t)
	spec := put(t, f, []byte("fixture secret"))
	reader, _, e := f.s.Open(context.Background(), spec)
	if e != nil {
		t.Fatal(e)
	}
	defer reader.Close()
	f.keys.revoked.Store(true)
	if n, e := reader.Read(make([]byte, 20)); n != 0 || e == nil {
		t.Fatal("revoked key continued plaintext resolution")
	}
}

type memoryBackup struct {
	objects map[string][]byte
	signed  Signed
	corrupt bool
}

func (m *memoryBackup) Put(_ context.Context, s ObjectSpec, r io.Reader) error {
	b, e := io.ReadAll(r)
	if e != nil {
		return e
	}
	m.objects[identity(s)] = b
	return nil
}
func (m *memoryBackup) Commit(_ context.Context, s Signed) error { m.signed = s; return nil }
func (m *memoryBackup) Open(_ context.Context, s ObjectSpec) (io.ReadCloser, error) {
	b := append([]byte{}, m.objects[identity(s)]...)
	if m.corrupt && len(b) > 0 {
		b[len(b)-1] ^= 1
	}
	return io.NopCloser(bytes.NewReader(b)), nil
}
func restoreStore(t *testing.T, f fixture) *Store {
	t.Helper()
	o := f.o
	o.Directory = t.TempDir()
	if e := os.Chmod(o.Directory, 0700); e != nil {
		t.Fatal(e)
	}
	s, e := New(o)
	if e != nil {
		t.Fatal(e)
	}
	t.Cleanup(func() { s.Close() })
	return s
}
func TestEncryptedBackupRestoreUsesCurrentErasureAndProjectJournal(t *testing.T) {
	f := setup(t)
	ctx := context.Background()
	spec := put(t, f, []byte("private backup payload"))
	backup := &memoryBackup{objects: map[string][]byte{}}
	signed, e := f.s.Backup(ctx, backup)
	if e != nil {
		t.Fatal(e)
	}
	for _, b := range backup.objects {
		if bytes.Contains(b, []byte("private backup payload")) {
			t.Fatal("backup plaintext")
		}
	}
	restored := restoreStore(t, f)
	result, e := restored.Restore(ctx, signed, backup)
	if e != nil || result.Restored != 1 {
		t.Fatalf("actual restore %+v %v", result, e)
	}
	reader, _, e := restored.Open(ctx, spec)
	if e != nil {
		t.Fatal(e)
	}
	got, e := io.ReadAll(reader)
	reader.Close()
	if e != nil || string(got) != "private backup payload" {
		t.Fatal("restore changed bytes")
	}
	if e = f.s.Delete(ctx, spec); e != nil {
		t.Fatal(e)
	}
	if _, e = restored.Stat(ctx, spec); !errors.Is(e, ErrErased) {
		t.Fatalf("current journal ignored by old restore %v", e)
	}
	next := restoreStore(t, f)
	result, e = next.Restore(ctx, signed, backup)
	if e != nil || result.Restored != 0 || result.SkippedRevoked != 1 {
		t.Fatalf("erased bytes resurrected %+v %v", result, e)
	}
	second := put(t, f, []byte("project-erased payload"))
	backup = &memoryBackup{objects: map[string][]byte{}}
	signed, e = f.s.Backup(ctx, backup)
	if e != nil {
		t.Fatal(e)
	}
	if e = f.s.RevokeProject(ctx, second); e != nil {
		t.Fatal(e)
	}
	next = restoreStore(t, f)
	result, e = next.Restore(ctx, signed, backup)
	if e != nil || result.SkippedRevoked != 1 {
		t.Fatalf("project resurrected %+v %v", result, e)
	}
}
func TestFailedRestoreStaysDisabledAndTamperedJournalFailsClosed(t *testing.T) {
	f := setup(t)
	ctx := context.Background()
	spec := put(t, f, []byte("fixture"))
	backup := &memoryBackup{objects: map[string][]byte{}}
	signed, e := f.s.Backup(ctx, backup)
	if e != nil {
		t.Fatal(e)
	}
	backup.corrupt = true
	target := restoreStore(t, f)
	if _, e = target.Restore(ctx, signed, backup); e == nil {
		t.Fatal("corrupt restore accepted")
	}
	if _, e = target.Stat(ctx, spec); !errors.Is(e, ErrUnavailable) {
		t.Fatalf("partial restore enabled %v", e)
	}
	backup.corrupt = false
	if _, e = target.Restore(ctx, signed, backup); e != nil {
		t.Fatal(e)
	}
	if e = f.s.Delete(ctx, spec); e != nil {
		t.Fatal(e)
	}
	if e = os.WriteFile(filepath.Join(f.o.RevocationDirectory, identity(spec)+".erased"), []byte("tampered"), 0600); e != nil {
		t.Fatal(e)
	}
	if _, e = target.Stat(ctx, spec); !errors.Is(e, ErrDenied) {
		t.Fatalf("tampered revocation ignored %v", e)
	}
}
func TestAbandonedReadLeaseReleasesPhysicalLockAtExpiry(t *testing.T) {
	f := setup(t)
	spec := put(t, f, []byte("fixture"))
	f.policy.ttl = 100 * time.Millisecond
	reader, _, e := f.s.Open(context.Background(), spec)
	if e != nil {
		t.Fatal(e)
	}
	defer reader.Close()
	time.Sleep(150 * time.Millisecond)
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	if e = f.s.Delete(ctx, spec); e != nil {
		t.Fatalf("abandoned read held lock indefinitely %v", e)
	}
	if _, e = reader.Read(make([]byte, 1)); e == nil {
		t.Fatal("expired reader still active")
	}
}
func TestEncryptedOrphanCleanupDoesNotInventQuotaSettlement(t *testing.T) {
	f := setup(t)
	ctx := context.Background()
	spec := put(t, f, []byte("fixture"))
	raw, e := os.ReadFile(filepath.Join(f.o.Directory, fileName(spec)))
	if e != nil {
		t.Fatal(e)
	}
	orphan := filepath.Join(f.o.Directory, ".tmp-"+uuid.NewString())
	if e = os.WriteFile(orphan, raw, 0600); e != nil {
		t.Fatal(e)
	}
	old := time.Now().Add(-25 * time.Hour)
	if e = os.Chtimes(orphan, old, old); e != nil {
		t.Fatal(e)
	}
	result, e := f.s.CleanupOrphans(ctx, 10)
	if e != nil || result.Removed != 1 || result.Unreconciled != 0 {
		t.Fatalf("verified cleanup %+v %v", result, e)
	}
	orphan = filepath.Join(f.o.Directory, ".tmp-"+uuid.NewString())
	if e = os.WriteFile(orphan, []byte("encrypted crash fragment"), 0600); e != nil {
		t.Fatal(e)
	}
	if e = os.Chtimes(orphan, old, old); e != nil {
		t.Fatal(e)
	}
	result, e = f.s.CleanupOrphans(ctx, 10)
	if e != nil || result.Removed != 1 || result.Unreconciled != 1 {
		t.Fatalf("unknown quota falsely settled %+v %v", result, e)
	}
}

func TestDelayedOldDeletionCannotEraseNewContentIncarnation(t *testing.T) {
	f := setup(t)
	ctx := context.Background()
	body := []byte("identical retained content")
	old := put(t, f, body)
	if e := f.s.Delete(ctx, old); e != nil {
		t.Fatal(e)
	}
	next := old
	next.ID = uuid.New()
	next.StorageKey = ""
	signed, e := f.s.Put(ctx, next, bytes.NewReader(body))
	if e != nil {
		t.Fatal(e)
	}
	var r ObjectReceipt
	if json.Unmarshal(signed.Payload, &r) != nil {
		t.Fatal("invalid receipt")
	}
	next = r.Object
	if e = f.s.Delete(ctx, old); e != nil {
		t.Fatal(e)
	}
	reader, _, e := f.s.Open(ctx, next)
	if e != nil {
		t.Fatalf("old deletion removed new object ID %v", e)
	}
	got, e := io.ReadAll(reader)
	reader.Close()
	if e != nil || !bytes.Equal(got, body) {
		t.Fatalf("new incarnation changed %v", e)
	}
	if _, e = f.s.Stat(ctx, old); !errors.Is(e, ErrErased) {
		t.Fatalf("old identity resurrected %v", e)
	}
	if old.StorageKey == next.StorageKey || fileName(old) == fileName(next) {
		t.Fatal("incarnations shared private key")
	}
}
func TestTypedNilGatesAndChangedDirectoryPermissionsFailClosed(t *testing.T) {
	f := setup(t)
	o := f.o
	var p *fixturePolicy
	o.Policy = p
	if _, e := New(o); !errors.Is(e, ErrUnavailable) {
		t.Fatalf("typed nil policy accepted %v", e)
	}
	spec := put(t, f, []byte("fixture"))
	if e := os.Chmod(f.o.Directory, 0750); e != nil {
		t.Fatal(e)
	}
	defer os.Chmod(f.o.Directory, 0700)
	if _, e := f.s.Stat(context.Background(), spec); !errors.Is(e, ErrDenied) {
		t.Fatalf("changed privacy mode accepted %v", e)
	}
}

type crashReader struct{ sent bool }

func (r *crashReader) Read(p []byte) (int, error) {
	if r.sent {
		select {}
	}
	r.sent = true
	b := bytes.Repeat([]byte("trusted-crash-plaintext"), 4096)
	return copy(p, b), nil
}

// The killed process is our freshly spawned trusted Go test helper only. It is
// never a platform/other-session process and never executes tenant source.
func TestActualProcessCrashLeavesEncryptedUnpublishedOrphan(t *testing.T) {
	if os.Getenv("SFN_GATEWAY_CRASH_HELPER") == "1" {
		f := setup(t)
		o := f.o
		o.Directory = os.Getenv("SFN_GATEWAY_TEST_DATA")
		o.RevocationDirectory = os.Getenv("SFN_GATEWAY_TEST_JOURNAL")
		s, e := New(o)
		if e != nil {
			t.Fatal(e)
		}
		defer s.Close()
		spec := object(bytes.Repeat([]byte("x"), 2*chunkBytes))
		_, _ = s.Put(context.Background(), spec, &crashReader{})
		t.Fatal("crash fixture unexpectedly returned")
	}
	f := setup(t)
	binary, e := os.Executable()
	if e != nil {
		t.Fatal(e)
	}
	cmd := exec.Command(binary, "-test.run=^TestActualProcessCrashLeavesEncryptedUnpublishedOrphan$")
	cmd.Env = []string{"SFN_GATEWAY_CRASH_HELPER=1", "SFN_GATEWAY_TEST_DATA=" + f.o.Directory, "SFN_GATEWAY_TEST_JOURNAL=" + f.o.RevocationDirectory, "TMPDIR=" + t.TempDir()}
	cmd.Stdout = io.Discard
	cmd.Stderr = io.Discard
	if e = cmd.Start(); e != nil {
		t.Fatal(e)
	}
	killed := false
	defer func() {
		if !killed {
			cmd.Process.Kill()
			cmd.Wait()
		}
	}()
	var orphan string
	deadline := time.Now().Add(5 * time.Second)
	for time.Now().Before(deadline) {
		entries, e := os.ReadDir(f.o.Directory)
		if e != nil {
			t.Fatal(e)
		}
		for _, entry := range entries {
			info, e := entry.Info()
			if e != nil {
				t.Fatal(e)
			}
			if strings.HasPrefix(entry.Name(), ".tmp-") && info.Size() > int64(chunkBytes) {
				orphan = filepath.Join(f.o.Directory, entry.Name())
			}
		}
		if orphan != "" {
			break
		}
		time.Sleep(10 * time.Millisecond)
	}
	if orphan == "" {
		t.Fatal("helper did not write its encrypted quarantine")
	}
	if e = cmd.Process.Kill(); e != nil {
		t.Fatal(e)
	}
	_ = cmd.Wait()
	killed = true
	raw, e := os.ReadFile(orphan)
	if e != nil {
		t.Fatal(e)
	}
	if bytes.Contains(raw, []byte("trusted-crash-plaintext")) {
		t.Fatal("crash persisted plaintext")
	}
	entries, e := os.ReadDir(f.o.Directory)
	if e != nil {
		t.Fatal(e)
	}
	for _, entry := range entries {
		if strings.HasSuffix(entry.Name(), ".object") {
			t.Fatal("crash published unverified object")
		}
	}
	old := time.Now().Add(-25 * time.Hour)
	if e = os.Chtimes(orphan, old, old); e != nil {
		t.Fatal(e)
	}
	result, e := f.s.CleanupOrphans(context.Background(), 10)
	if e != nil || result.Removed != 1 || result.Unreconciled != 1 {
		t.Fatalf("crashed unknown key/hold falsely reconciled %+v %v", result, e)
	}
}

func TestPhysicalProjectErasureJournalCoversEveryEnvironmentSnapshot(t *testing.T) {
	f := setup(t)
	ctx := context.Background()
	dev := put(t, f, []byte("development payload"))
	old := object([]byte("old snapshot payload"))
	old.ProjectID = dev.ProjectID
	old.Environment = "production"
	signed, e := f.s.Put(ctx, old, bytes.NewReader([]byte("old snapshot payload")))
	if e != nil {
		t.Fatal(e)
	}
	var r ObjectReceipt
	json.Unmarshal(signed.Payload, &r)
	old = r.Object
	if e = f.s.RevokeProject(ctx, dev); e != nil {
		t.Fatal(e)
	}
	for _, spec := range []ObjectSpec{dev, old} {
		if _, e = f.s.Stat(ctx, spec); !errors.Is(e, ErrErased) {
			t.Fatalf("project erased snapshot resurrected %s %v", spec.Environment, e)
		}
	}
	f.policy.denied.Store(true)
	if _, e = f.s.Stat(ctx, dev); !errors.Is(e, ErrUnavailable) {
		t.Fatalf("erasure lookup preceded native authorization %v", e)
	}
}

func TestProtectedMetadataAndBackupHideLowEntropyFingerprintAndTinyLength(t *testing.T) {
	f := setup(t)
	ctx := context.Background()
	sizes := []int64{}
	specs := []ObjectSpec{}
	for _, body := range [][]byte{[]byte("true"), []byte("false")} {
		spec := object(body)
		spec.Kind = "input"
		signed, e := f.s.Put(ctx, spec, bytes.NewReader(body))
		if e != nil {
			t.Fatal(e)
		}
		var receipt ObjectReceipt
		if json.Unmarshal(signed.Payload, &receipt) != nil || receipt.Object.SHA256 != spec.SHA256 {
			t.Fatal("authorized Core receipt contract changed")
		}
		spec = receipt.Object
		specs = append(specs, spec)
		raw, e := os.ReadFile(filepath.Join(f.o.Directory, fileName(spec)))
		if e != nil {
			t.Fatal(e)
		}
		sizes = append(sizes, int64(len(raw)))
		if bytes.Contains(raw, []byte(spec.SHA256)) || bytes.Contains(raw, []byte(spec.StorageKey)) {
			t.Fatal("persistent header leaked candidate fingerprint")
		}
		f.quota.mu.Lock()
		bound := f.quota.lastBound
		f.quota.mu.Unlock()
		if bound < int64(len(raw)) || bound <= spec.SizeBytes {
			t.Fatal("physical reservation omitted encryption/padding overhead")
		}
	}
	if sizes[0] != sizes[1] {
		t.Fatal("tiny boolean length revealed plaintext")
	}
	backup := &memoryBackup{objects: map[string][]byte{}}
	signed, e := f.s.Backup(ctx, backup)
	if e != nil {
		t.Fatal(e)
	}
	for _, spec := range specs {
		if bytes.Contains(signed.Payload, []byte(spec.SHA256)) || bytes.Contains(signed.Payload, []byte(spec.StorageKey)) {
			t.Fatal("backup manifest leaked plaintext fingerprint")
		}
	}
	target := restoreStore(t, f)
	if result, e := target.Restore(ctx, signed, backup); e != nil || result.Restored != 2 {
		t.Fatalf("protected manifest restore: %+v %v", result, e)
	}
	for _, spec := range specs {
		if e = f.s.Delete(ctx, spec); e != nil {
			t.Fatal(e)
		}
	}
	for _, root := range []string{f.o.Directory, f.o.RevocationDirectory} {
		entries, e := os.ReadDir(root)
		if e != nil {
			t.Fatal(e)
		}
		for _, entry := range entries {
			raw, e := os.ReadFile(filepath.Join(root, entry.Name()))
			if e != nil {
				t.Fatal(e)
			}
			for _, spec := range specs {
				if bytes.Contains(raw, []byte(spec.SHA256)) {
					t.Fatal("persistent control/journal metadata leaked candidate fingerprint")
				}
			}
		}
	}
}
func TestObjectRevocationCommitsWhilePhysicalErasureWaitsForReader(t *testing.T) {
	f := setup(t)
	ctx := context.Background()
	spec := put(t, f, []byte("fixture"))
	reader, _, e := f.s.Open(ctx, spec)
	if e != nil {
		t.Fatal(e)
	}
	deadline, cancel := context.WithTimeout(ctx, 30*time.Millisecond)
	defer cancel()
	if e = f.s.Delete(deadline, spec); !errors.Is(e, context.DeadlineExceeded) {
		t.Fatalf("physical erasure falsely completed %+v", e)
	}
	if _, e = reader.Read(make([]byte, 1)); !errors.Is(e, ErrErased) {
		t.Fatalf("object revocation waited behind data lock %v", e)
	}
	if _, e = os.Stat(filepath.Join(f.o.Directory, fileName(spec))); e != nil {
		t.Fatal("fixture did not preserve pending physical erasure")
	}
	reader.Close()
	if e = f.s.Delete(ctx, spec); e != nil {
		t.Fatal(e)
	}
}

type emptyJournalSigner struct{}

func (emptyJournalSigner) Sign(context.Context, string, []byte) (Signed, error) { return Signed{}, nil }
func TestEmptyJournalSignerCannotDestroyObject(t *testing.T) {
	f := setup(t)
	spec := put(t, f, []byte("fixture"))
	f.s.options.JournalSigner = emptyJournalSigner{}
	if e := f.s.Delete(context.Background(), spec); e == nil {
		t.Fatal("empty signer accepted")
	}
	if _, e := os.Stat(filepath.Join(f.o.Directory, fileName(spec))); e != nil {
		t.Fatal("bad signer removed encrypted bytes")
	}
}
func TestMetadataKeyRotationRetainsOldObjectBackupAndJournalVerification(t *testing.T) {
	f := setup(t)
	ctx := context.Background()
	old := put(t, f, []byte("fixture"))
	backup := &memoryBackup{objects: map[string][]byte{}}
	snapshot, e := f.s.Backup(ctx, backup)
	if e != nil {
		t.Fatal(e)
	}
	if e = f.s.Delete(ctx, old); e != nil {
		t.Fatal(e)
	}
	oldVault := f.o.Vault.(*AESVault)
	fresh := make([]byte, 32)
	if _, e = rand.Read(fresh); e != nil {
		t.Fatal(e)
	}
	vault, e := NewAESVault("fixture-next", map[string][]byte{"fixture-wrap": oldVault.keys["fixture-wrap"], "fixture-next": fresh}, f.keys)
	clear(fresh)
	if e != nil {
		t.Fatal(e)
	}
	o := f.o
	o.Vault = vault
	jpub, jpriv, e := ed25519.GenerateKey(rand.Reader)
	if e != nil {
		t.Fatal(e)
	}
	journalSigner, e := NewEdSigner("fixture-journal-next", jpriv, f.keys)
	if e != nil {
		t.Fatal(e)
	}
	o.JournalSigner = journalSigner
	o.JournalKeys = cloneKeys(f.o.JournalKeys)
	o.JournalKeys["fixture-journal-next"] = jpub
	o.Directory = t.TempDir()
	os.Chmod(o.Directory, 0700)
	s, e := New(o)
	if e != nil {
		t.Fatal(e)
	}
	defer s.Close()
	result, e := s.Restore(ctx, snapshot, backup)
	if e != nil || result.SkippedRevoked != 1 {
		t.Fatalf("old snapshot/journal key lost through rotation: %+v %v", result, e)
	}
	current := object([]byte("new key payload"))
	if _, e = s.Put(ctx, current, bytes.NewReader([]byte("new key payload"))); e != nil {
		t.Fatal(e)
	}
	onlyNew, e := NewAESVault("fixture-next", map[string][]byte{"fixture-next": vault.keys["fixture-next"]}, f.keys)
	if e != nil {
		t.Fatal(e)
	}
	o.Vault = onlyNew
	withoutOld, e := New(o)
	if e != nil {
		t.Fatal(e)
	}
	defer withoutOld.Close()
	if _, e = withoutOld.Restore(ctx, snapshot, backup); e == nil {
		t.Fatal("missing retained metadata key fell back to plaintext restore")
	}
}

func TestRestoreRejectsWorkingRootOverlayWithoutChangingWorkingState(t *testing.T) {
	f := setup(t)
	ctx := context.Background()
	spec := put(t, f, []byte("working payload"))
	empty := restoreStore(t, f)
	backup := &memoryBackup{objects: map[string][]byte{}}
	snapshot, e := empty.Backup(ctx, backup)
	if e != nil {
		t.Fatal(e)
	}
	if _, e = f.s.Restore(ctx, snapshot, backup); !errors.Is(e, ErrConflict) {
		t.Fatalf("unmanifested overlay allowed %v", e)
	}
	sameBackup := &memoryBackup{objects: map[string][]byte{}}
	sameSnapshot, e := f.s.Backup(ctx, sameBackup)
	if e != nil {
		t.Fatal(e)
	}
	if _, e = f.s.Restore(ctx, sameSnapshot, sameBackup); !errors.Is(e, ErrConflict) {
		t.Fatalf("same-manifest data without resume fence accepted %v", e)
	}
	if _, e = os.Stat(filepath.Join(f.o.Directory, ".restore-incomplete")); !os.IsNotExist(e) {
		t.Fatal("rejected overlay disabled working root")
	}
	reader, _, e := f.s.Open(ctx, spec)
	if e != nil {
		t.Fatal(e)
	}
	got, e := io.ReadAll(reader)
	reader.Close()
	if e != nil || string(got) != "working payload" {
		t.Fatal("rejected restore changed prior object")
	}
}
func TestResumeRejectsUnmanifestedPublishedObjectAndRemainsDisabled(t *testing.T) {
	f := setup(t)
	ctx := context.Background()
	put(t, f, []byte("snapshot payload"))
	backup := &memoryBackup{objects: map[string][]byte{}}
	snapshot, e := f.s.Backup(ctx, backup)
	if e != nil {
		t.Fatal(e)
	}
	target := restoreStore(t, f)
	unexpected := object([]byte("unexpected payload"))
	if _, e = target.Put(ctx, unexpected, bytes.NewReader([]byte("unexpected payload"))); e != nil {
		t.Fatal(e)
	}
	if e = durableFile(target.data, ".restore-incomplete", []byte(digest(snapshot.Payload))); e != nil {
		t.Fatal(e)
	}
	if _, e = target.Restore(ctx, snapshot, backup); !errors.Is(e, ErrConflict) {
		t.Fatalf("unmanifested resume object allowed %v", e)
	}
	if _, e = target.Stat(ctx, unexpected); !errors.Is(e, ErrUnavailable) {
		t.Fatal("rejected resume enabled unexpected object")
	}
}

type failSecondBackupSource struct {
	inner *memoryBackup
	calls int
}

func (s *failSecondBackupSource) Open(ctx context.Context, spec ObjectSpec) (io.ReadCloser, error) {
	s.calls++
	if s.calls == 2 {
		return nil, io.ErrUnexpectedEOF
	}
	return s.inner.Open(ctx, spec)
}
func TestExactSnapshotFenceResumesAlreadyVerifiedSubset(t *testing.T) {
	f := setup(t)
	ctx := context.Background()
	first := put(t, f, []byte("first"))
	second := put(t, f, []byte("second"))
	backup := &memoryBackup{objects: map[string][]byte{}}
	snapshot, e := f.s.Backup(ctx, backup)
	if e != nil {
		t.Fatal(e)
	}
	target := restoreStore(t, f)
	partial, e := target.Restore(ctx, snapshot, &failSecondBackupSource{inner: backup})
	if e == nil || partial.Restored != 1 {
		t.Fatalf("did not create genuine interrupted subset %+v %v", partial, e)
	}
	if _, e = target.Stat(ctx, first); !errors.Is(e, ErrUnavailable) {
		t.Fatal("partial restore was operational")
	}
	result, e := target.Restore(ctx, snapshot, backup)
	if e != nil || result.Restored != 2 {
		t.Fatalf("exact fenced snapshot resume denied %+v %v", result, e)
	}
	for _, spec := range []ObjectSpec{first, second} {
		reader, _, e := target.Open(ctx, spec)
		if e != nil {
			t.Fatal(e)
		}
		if _, e = io.Copy(io.Discard, reader); e != nil {
			t.Fatal(e)
		}
		reader.Close()
	}
}
