// Package gateway implements private encrypted durable object custody. No public
// HTTP route, tenant handler or unqualified receipt issuer is installed here.
package gateway

import (
	"context"
	"crypto/ed25519"
	"encoding/json"
	"errors"
	"io"
	"superso.io/core/internal/modules/functions/buildplane"
	"time"
)

var ErrDenied = errors.New("private object authorization denied")
var ErrUnavailable = errors.New("qualified private object custody unavailable")
var ErrIntegrity = errors.New("private object integrity invalid")
var ErrConflict = errors.New("immutable private object conflict")
var ErrErased = errors.New("private object erased")
var ErrQuota = errors.New("private object storage capacity unavailable")

type ObjectSpec = buildplane.ObjectSpec
type Signed = buildplane.Signed
type ObjectReceipt = buildplane.ObjectReceipt

const Protocol = "superso.functions.envelope-aes256gcm/1"
const chunkBytes = 64 << 10

// Host is measured from opened directory descriptors, not caller-provided paths.
// Independent qualification must cover OS, mounts, process UID, private writers,
// disk/backup/key custody and current revocation journal protection.
type Host struct {
	OS          string `json:"os"`
	Arch        string `json:"arch"`
	DataRoot    string `json:"data_root"`
	JournalRoot string `json:"journal_root"`
}
type PolicyClaim struct {
	ObjectSHA256   string    `json:"object_sha256"`
	Operation      string    `json:"operation"`
	Host           Host      `json:"host"`
	EvidenceSHA256 string    `json:"evidence_sha256"`
	IssuedAt       time.Time `json:"issued_at"`
	ExpiresAt      time.Time `json:"expires_at"`
	MaxStoredBytes int64     `json:"max_stored_bytes"`
	MinFreeBytes   int64     `json:"min_free_bytes"`
	MaxObjects     int       `json:"max_objects"`
}

// Attestor must derive caller identity from native verified authority/private
// mTLS, verify current actor/job/lease/policy and external host qualification.
// ObjectSpec is not authentication. No permissive/default attestor is provided.
type Attestor interface {
	Attest(context.Context, string, ObjectSpec, Host) (Signed, error)
}
type WrappedKey struct {
	KeyID      string `json:"key_id"`
	Nonce      []byte `json:"nonce"`
	Ciphertext []byte `json:"ciphertext"`
}
type Vault interface {
	Wrap(context.Context, ObjectSpec, []byte) (WrappedKey, error)
	Unwrap(context.Context, ObjectSpec, WrappedKey) ([]byte, error)
	Check(context.Context, ObjectSpec, string) error
	SealMetadata(context.Context, string, []byte) (WrappedKey, error)
	OpenMetadata(context.Context, string, WrappedKey) ([]byte, error)
}

// KeyPolicy is current independent key custody/revocation policy, never a JWT or
// engineering credential source. Checks must remain available for recovery.
type KeyPolicy interface {
	Allow(context.Context, string, ObjectSpec, string) error
}
type Signer interface {
	Sign(context.Context, string, []byte) (Signed, error)
}

// Quota validates scoped physical custody/orphan holds bound to existing native
// intent; publication is NOT a tenant charge. Logical per-object charge/release
// remains in the existing same-SQL-transaction accounting ledger. An adapter must
// not reacquire a caller-held project lock through another database connection.
// Reserve/Published/Aborted/Erased/Reconcile must be idempotent by immutable ID.
type Quota interface {
	Reserve(context.Context, ObjectSpec, int64) (string, error)
	Published(context.Context, string, ObjectSpec) error
	Aborted(context.Context, string, ObjectSpec) error
	Erased(context.Context, ObjectSpec) error
	Reconcile(context.Context, ObjectSpec, bool) error
}
type Options struct {
	SignerKeys                     map[string]ed25519.PublicKey
	Directory, RevocationDirectory string
	Policy                         Attestor
	PolicyKeys                     map[string]ed25519.PublicKey
	Vault                          Vault
	Signer                         Signer
	Quota                          Quota
	JournalSigner                  Signer
	JournalKeys                    map[string]ed25519.PublicKey
}
type protectedHeader struct {
	Binding  string     `json:"binding"`
	Metadata WrappedKey `json:"metadata"`
}
type protectedBackup struct {
	Protocol string     `json:"protocol"`
	ID       string     `json:"id"`
	Metadata WrappedKey `json:"metadata"`
}
type manifest struct {
	Version     int        `json:"version"`
	Object      ObjectSpec `json:"object"`
	Wrapped     WrappedKey `json:"wrapped"`
	NoncePrefix []byte     `json:"nonce_prefix"`
	CreatedAt   time.Time  `json:"created_at"`
}
type tombstone struct {
	Version     int       `json:"version"`
	ObjectID    string    `json:"object_id"`
	ProjectID   string    `json:"project_id"`
	Environment string    `json:"environment"`
	ErasedAt    time.Time `json:"erased_at"`
}
type BackupManifest struct {
	Version     int          `json:"version"`
	Objects     []ObjectSpec `json:"objects"`
	JournalRoot string       `json:"journal_root"`
	CreatedAt   time.Time    `json:"created_at"`
}

// BackupSink receives encrypted bytes only. Final manifest must be separately
// protected, and restored bytes remain inaccessible until current policy/journal
// reconciliation. No approved backup location/custody is selected by this code.
type BackupSink interface {
	Put(context.Context, ObjectSpec, io.Reader) error
	Commit(context.Context, Signed) error
}

// jsonBinding is canonical authenticated metadata, not a public wire format.
func jsonBinding(spec ObjectSpec) []byte { b, _ := json.Marshal(spec); return b }

type BackupSource interface {
	Open(context.Context, ObjectSpec) (io.ReadCloser, error)
}
type RestoreResult struct{ Restored, SkippedRevoked int }
