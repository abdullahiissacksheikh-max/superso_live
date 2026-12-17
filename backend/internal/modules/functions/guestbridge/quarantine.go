package guestbridge

import (
	"context"
	"encoding/json"
	"io"
	"superso.io/core/internal/modules/functions/artifact"
)

const ArtifactPort uint32 = 5003

// Quarantine describes untrusted output. Only private upload, registration
// and native inspection can turn it into a verified artifact.
type QuarantineReport struct {
	State        string `json:"state"`
	SHA          string `json:"artifact_sha256"`
	Size         int64  `json:"artifact_size_bytes"`
	Manifest     string `json:"manifest_sha256"`
	ManifestSize int64  `json:"manifest_size_bytes"`
	SBOM         string `json:"sbom_sha256"`
	Provenance   string `json:"provenance_sha256"`
	Engine       string `json:"engine_policy_sha256"`
	Files        int    `json:"files"`
}
type BuildSink interface {
	Upload(context.Context, Binding, QuarantineReport, io.Reader) error
}
type artifactConnector interface {
	ConnectArtifact(context.Context, Binding) (ControlConn, error)
}

func report(raw []byte) (QuarantineReport, error) {
	var r AdapterResult
	var q QuarantineReport
	if json.Unmarshal(raw, &r) != nil || r.Error != nil || exact(r.Output, &q, "state", "artifact_sha256", "artifact_size_bytes", "manifest_sha256", "manifest_size_bytes", "sbom_sha256", "provenance_sha256", "engine_policy_sha256", "files") != nil || q.State != "quarantined" || q.Size < 1 || q.Size > artifact.MaxArtifactBytes || q.ManifestSize < 1 || q.ManifestSize > artifact.MaxManifestBytes || q.Files < 1 || q.Files > artifact.MaxEntries || !digest(q.SHA) || !digest(q.Manifest) || !digest(q.Engine) || !digest(q.Provenance) || !digest(q.SBOM) {
		return q, ErrProtocol
	}
	return q, nil
}
func (h *Host) receiveBuild(ctx context.Context, b Binding, raw []byte) error {
	var r AdapterResult
	if json.Unmarshal(raw, &r) != nil {
		return ErrProtocol
	}
	if r.Error != nil {
		return nil
	}
	q, err := report(raw)
	connector, ok := h.Connector.(artifactConnector)
	if err != nil || !ok || h.Build == nil || h.Guard.CheckCurrent(ctx, b) != nil {
		return ErrUnavailable
	}
	c, e := connector.ConnectArtifact(ctx, b)
	if e != nil || c == nil {
		return ErrUnavailable
	}
	defer c.Close()
	if c.SetDeadline(b.Deadline) != nil {
		return ErrUnavailable
	}
	stop := context.AfterFunc(ctx, func() { c.Close() })
	defer stop()
	if h.Build.Upload(ctx, b, q, c) != nil {
		return ErrUnavailable
	}
	return nil
}
