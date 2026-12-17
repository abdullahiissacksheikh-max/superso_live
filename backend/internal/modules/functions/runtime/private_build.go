package runtime

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"time"

	"github.com/google/uuid"
)

// BuildRequest is private trusted guest control, not an invocation frame. Source
// bytes arrive on a separately authenticated bounded stream. All paths/commands
// are fixed image-owned policy; neither archive nor frame can select executable,
// shell arguments, registries, host mount paths or signing credentials.
type BuildResources struct {
	MemoryMiB       int   `json:"memory_mib"`
	CPUMillis       int   `json:"cpu_millis"`
	PIDs            int   `json:"pids"`
	TmpMiB          int   `json:"tmp_mib"`
	ScratchMiB      int   `json:"scratch_mib"`
	DeadlineSeconds int   `json:"deadline_seconds"`
	ArtifactBytes   int64 `json:"artifact_bytes"`
	LogBytes        int64 `json:"log_bytes"`
	StorageBytes    int64 `json:"storage_bytes"`
}
type BuildRequest struct {
	Protocol             string          `json:"protocol"`
	JobID                uuid.UUID       `json:"job_id"`
	LeaseID              uuid.UUID       `json:"lease_id"`
	SourceID             uuid.UUID       `json:"source_id"`
	BuildID              uuid.UUID       `json:"build_id"`
	ProjectID            uuid.UUID       `json:"project_id"`
	Environment          string          `json:"environment"`
	FunctionID           uuid.UUID       `json:"function_id"`
	RuntimeID            string          `json:"runtime_id"`
	Language             string          `json:"language"`
	SourceSHA256         string          `json:"source_sha256"`
	SourceManifestSHA256 string          `json:"source_manifest_sha256"`
	BuildProfileSHA256   string          `json:"build_profile_sha256"`
	ImageSHA256          string          `json:"image_sha256"`
	AdapterSHA256        string          `json:"adapter_sha256"`
	DeadlineAt           time.Time       `json:"deadline_at"`
	SourceSizeBytes      int64           `json:"source_size_bytes"`
	Manifest             json.RawMessage `json:"manifest"`
	BudgetSchema         string          `json:"budget_schema"`
	Resources            BuildResources  `json:"resources"`
}

func privateDigest(s string) bool {
	b, e := hex.DecodeString(s)
	return e == nil && len(b) == 32 && hex.EncodeToString(b) == s
}
func DecodeBuildRequest(raw []byte, now time.Time) (BuildRequest, error) {
	var r BuildRequest
	if exactPrivate(raw, &r, "protocol", "job_id", "lease_id", "source_id", "build_id", "project_id", "environment", "function_id", "runtime_id", "language", "source_sha256", "source_manifest_sha256", "build_profile_sha256", "image_sha256", "adapter_sha256", "deadline_at", "source_size_bytes", "manifest", "budget_schema", "resources") != nil {
		return r, ErrProtocol
	}
	var m map[string]json.RawMessage
	_ = json.Unmarshal(raw, &m)
	if exactPrivate(m["resources"], &r.Resources, "memory_mib", "cpu_millis", "pids", "tmp_mib", "scratch_mib", "deadline_seconds", "artifact_bytes", "log_bytes", "storage_bytes") != nil {
		return r, ErrProtocol
	}
	for _, id := range []uuid.UUID{r.JobID, r.LeaseID, r.SourceID, r.BuildID, r.ProjectID, r.FunctionID} {
		if id == uuid.Nil {
			return r, ErrProtocol
		}
	}
	for _, d := range []string{r.SourceSHA256, r.SourceManifestSHA256, r.BuildProfileSHA256, r.ImageSHA256, r.AdapterSHA256} {
		if !privateDigest(d) {
			return r, ErrProtocol
		}
	}
	if r.Protocol != Protocol || (r.Environment != "development" && r.Environment != "production") || r.SourceSizeBytes <= 0 || r.SourceSizeBytes > 10<<20 || !r.DeadlineAt.After(now) || r.DeadlineAt.Sub(now) > 300*time.Second {
		return r, ErrProtocol
	}
	manifest, e := ValidateManifest(r.Manifest, r.Language, r.RuntimeID)
	if e != nil {
		return r, ErrProtocol
	}
	canonical, _ := json.Marshal(manifest)
	hash := sha256.Sum256(canonical)
	if hex.EncodeToString(hash[:]) != r.SourceManifestSHA256 {
		return r, ErrProtocol
	}
	v := r.Resources
	if v.MemoryMiB != 1024 || v.CPUMillis != 1000 || v.PIDs != 128 || v.TmpMiB != 64 || v.ScratchMiB != 1024 || v.DeadlineSeconds != 300 || v.ArtifactBytes != 100<<20 || v.LogBytes != 1<<20 {
		return r, ErrProtocol
	}
	total := int64(101 << 20)
	if r.BudgetSchema == "superso.functions.build-reservation/1" {
		total = 100 << 20
	} else if r.BudgetSchema != "superso.functions.build-reservation/2" && r.BudgetSchema != "superso.functions.build-reservation/3" {
		return r, ErrProtocol
	}
	if v.StorageBytes != total {
		return r, ErrProtocol
	}
	// Native current-authority guard must compare BuildProfileSHA256 against the
	// original admitted buildplane profile/budget. Shape/digest syntax is not an
	// attestation, and the guest cannot qualify its own image or build success.
	return r, nil
}
