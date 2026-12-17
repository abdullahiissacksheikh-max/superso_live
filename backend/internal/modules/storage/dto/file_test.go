package storagedto

import (
	"encoding/json"
	storagemodel "superso.io/core/internal/modules/storage/model"
	"testing"
)

func TestFileWireShapes(t *testing.T) {
	for _, raw := range []string{"", "null", "[]", "broken", "  {\"ok\":true}"} {
		data, err := json.Marshal(FileToResponse(&storagemodel.File{Metadata: []byte(raw)}))
		if err != nil {
			t.Fatal(err)
		}
		var file struct {
			Tags     []string
			Metadata map[string]bool
		}
		if err = json.Unmarshal(data, &file); err != nil || file.Tags == nil || file.Metadata == nil || file.Metadata["ok"] != (raw == "  {\"ok\":true}") {
			t.Fatalf("file wire contract %q: %v", raw, err)
		}
	}
}
