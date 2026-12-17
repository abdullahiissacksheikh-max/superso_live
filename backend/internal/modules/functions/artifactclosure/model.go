// Package artifactclosure verifies private build output under original native
// lease authority. It never executes an archive, compiler, handler or guest.
package artifactclosure

import (
	"bytes"
	"context"
	"crypto/ed25519"
	"database/sql"
	"errors"
	"io"
	"time"

	"github.com/google/uuid"
	"superso.io/core/internal/modules/functions/accounting"
	"superso.io/core/internal/modules/functions/artifact"
	"superso.io/core/internal/modules/functions/buildplane"
	"superso.io/core/internal/modules/functions/workerengine"
)

var ErrInvalid = workerengine.ErrInvalid
var ErrConflict = workerengine.ErrConflict
var ErrUnavailable = workerengine.ErrUnavailable
var ErrQuota = workerengine.ErrQuota
var ErrTooLarge = errors.New("artifact exceeds encoded byte limit")
var ErrValidation = errors.New("artifact validation failed")

// Scope is constructed only inside the native authenticated callback. Token
// fields are cleared before publication/scanning/signing; none are persisted.
type Scope struct {
	Peer  workerengine.Peer
	Job   workerengine.Job
	Lease workerengine.Lease
}
type Register struct {
	workerengine.Proof
	SHA256         string `json:"sha256"`
	SizeBytes      int64  `json:"size_bytes"`
	ManifestSHA256 string `json:"manifest_sha256"`
	SBOMSHA256     string `json:"sbom_sha256"`
}
type Artifact struct {
	ID        uuid.UUID `json:"id"`
	SHA256    string    `json:"sha256"`
	SizeBytes int64     `json:"size_bytes"`
	State     string    `json:"state"`
}
type Ack struct {
	Accepted bool `json:"accepted"`
}
type Service interface {
	Upload(context.Context, workerengine.Peer, uuid.UUID, workerengine.Proof, io.Reader) (Ack, error)
	Register(context.Context, workerengine.Peer, uuid.UUID, Register) (Artifact, error)
}
type Publisher interface {
	Database() *sql.DB
	PublishArtifact(context.Context, *sql.Tx, Scope, []byte) (accounting.Object, error)
	ReadArtifact(context.Context, *sql.Tx, Scope, accounting.Object) ([]byte, buildplane.Signed, error)
	ReadSource(context.Context, *sql.Tx, Scope) ([]byte, error)
}

// Inspection contains only verified metadata and bytes. A scanner must apply a
// qualified current malware/dependency/license policy; parsing is not a scan.
type Inspection struct {
	Manifest         []byte
	Parsed           artifact.Manifest
	SBOM, Provenance []byte
	files            map[string][]byte
}

// OpenFile exposes a bounded read-only view. Scanners receive no mutable slice
// of payload bytes and no host path, avoiding a second100MiB buffer copy.
func (i Inspection) OpenFile(name string) (io.ReadCloser, error) {
	b, ok := i.files[name]
	if !ok {
		return nil, ErrInvalid
	}
	return io.NopCloser(bytes.NewReader(b)), nil
}

type ScanReceipt struct {
	Schema                                                                                                    string
	ProjectID, BuildID, JobID, LeaseID, ArtifactID                                                            uuid.UUID
	Generation, PolicyEpoch                                                                                   int64
	ArtifactSHA256, ManifestSHA256, SBOMSHA256, ProvenanceSHA256, ProfileSHA256, PolicySHA256, EvidenceSHA256 string
	IssuedAt, ExpiresAt                                                                                       time.Time
}
type Scanner interface {
	Database() *sql.DB
	Scan(context.Context, *sql.Tx, Scope, accounting.Object, Inspection) (buildplane.Signed, error)
}

// Sealer has a dedicated qualified signing identity, never an embedded key or
// guest credential. It must verify current scan policy and original authority.
type Sealer interface {
	Database() *sql.DB
	Seal(context.Context, *sql.Tx, Scope, accounting.Object, Inspection, buildplane.Signed, buildplane.Signed) (buildplane.ArtifactCandidate, error)
}

type Store struct {
	DB               *sql.DB
	Engine           *workerengine.Store
	Publisher        Publisher
	Scanner          Scanner
	Sealer           Sealer
	ScanKeys         map[string]ed25519.PublicKey
	ScanPolicySHA256 string
	Buildplane       *buildplane.Store
	Transfers        TransferBudget
}

// Transfers must be the SAME bounded native custody.TransferBudget instance
// shared by W06/W07 downloads and W05/W08 verification/uploads. Nil denies.
type TransferBudget interface {
	Acquire(context.Context) (func(), error)
}
