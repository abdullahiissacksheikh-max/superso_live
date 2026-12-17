package hostworker

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"github.com/google/uuid"
	"io"
	"net/http"
	"superso.io/core/internal/modules/functions/artifact"
	"superso.io/core/internal/modules/functions/artifactclosure"
	g "superso.io/core/internal/modules/functions/guestbridge"
)

// Copy bounded guest bytes straight to encrypted quarantine. Publish no
// registration until the full stream, digest and lease have been checked.
func (a *attempt) Upload(ctx context.Context, b g.Binding, q g.QuarantineReport, r io.Reader) error {
	if b.Kind != "build" || a.artifactID != uuid.Nil || q.Size < 1 || q.Size > artifact.MaxArtifactBytes || a.CheckCurrent(ctx, b) != nil {
		return denied
	}
	// Buffer only this slot's fixed maximum. A failed or partial transfer never
	// creates a remote object; no guest path or host temporary file is used.
	buf := make([]byte, q.Size+1)
	defer clear(buf)
	n, e := io.ReadFull(r, buf)
	if e != io.ErrUnexpectedEOF || int64(n) != q.Size {
		return denied
	}
	sum := sha256.Sum256(buf[:n])
	if hex.EncodeToString(sum[:]) != q.SHA || a.CheckCurrent(ctx, b) != nil {
		return denied
	}
	req, e := http.NewRequestWithContext(ctx, "PUT", a.base+a.path("artifact"), bytes.NewReader(buf[:n]))
	if e != nil {
		return denied
	}
	setProof(req, a.proof)
	req.Header.Set("Content-Type", "application/octet-stream")
	resp, e := a.http.Do(req)
	if e != nil {
		return denied
	}
	var ack artifactclosure.Ack
	if resp.StatusCode != 200 {
		resp.Body.Close()
		return denied
	}
	if decode(resp, &ack) != nil || !ack.Accepted {
		return denied
	}
	var result artifactclosure.Artifact
	reg := artifactclosure.Register{Proof: a.proof, SHA256: q.SHA, SizeBytes: q.Size, ManifestSHA256: q.Manifest, SBOMSHA256: q.SBOM}
	if a.call(ctx, a.path("artifacts"), reg, &result, nil, "") != nil || result.ID == uuid.Nil || result.State != "quarantined" || result.SHA256 != q.SHA || result.SizeBytes != q.Size {
		return denied
	}
	a.artifactID = result.ID
	return nil
}
