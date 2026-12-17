package buildplane

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"testing"

	"github.com/google/uuid"
)

// Synthetic gateway/policy fixtures prove SQL/metadata boundaries only.
func TestReviewHistoricalQuotaLabelPreservesProjectBudget(t *testing.T) {
	f := setup(t)
	if _, err := f.s.DB.Exec(`INSERT INTO functions_quotas(project_id,environment,revision,max_concurrency,max_queue,max_storage_bytes,storage_bytes,reserved_storage_bytes,policy) VALUES($1,'production',1,2,100,1073741824,17,19,'{}')`, f.p.ProjectID); err != nil {
		t.Fatal(err)
	}
	source, err := f.s.UploadSource(context.Background(), f.p, f.function, uuid.New(), f.manifest, f.archive, digest(f.archive))
	if err != nil {
		t.Fatal("historical quota label stranded current valid project work", err)
	}
	var stored, reserved int64
	if err = f.s.DB.QueryRow(`SELECT storage_bytes,reserved_storage_bytes FROM functions_quotas WHERE project_id=$1`, f.p.ProjectID).Scan(&stored, &reserved); err != nil {
		t.Fatal(err)
	}
	if stored != 17+source.SizeBytes || reserved != 19 {
		t.Fatal("project-wide historical budget was reset", stored, reserved)
	}
}

func TestReviewDurableDeleteFenceSurvivesActiveProjectMetadata(t *testing.T) {
	f := setup(t)
	if _, err := f.s.DB.Exec(`INSERT INTO functions_operations(project_id,environment,kind,resource_id,state) VALUES($1,'development','internal_project_delete',$1,'draining')`, f.p.ProjectID); err != nil {
		t.Fatal(err)
	}
	_, err := f.s.UploadSource(context.Background(), f.p, f.function, uuid.New(), f.manifest, f.archive, digest(f.archive))
	if !errors.Is(err, ErrConflict) {
		t.Fatal("durably deleting project accepted upload", err)
	}
	if f.g.puts != 0 {
		t.Fatal("fenced project reached custody gateway")
	}
}

func TestReviewManifestRejectsCaseAlias(t *testing.T) {
	f := setup(t)
	b, _ := json.Marshal(f.manifest)
	b = []byte(strings.TrimSuffix(string(b), "}") + `,"Protocol":"superso.functions/1"}`)
	if _, err := decodeManifest(b); !errors.Is(err, ErrInvalid) {
		t.Fatal("additional case alias accepted", err)
	}
}
