package managementcore

import (
	"context"
	"encoding/json"
	"strings"
	"testing"

	"github.com/google/uuid"
)

func TestPGIndexReadAndValidationUseRealAdapter(t *testing.T) {
	db, p, _, collection, _, adapter := coreFixture(t)
	id := uuid.New()
	if _, err := db.Exec(`INSERT INTO db_indexes(id,project_id,collection,name,index_type,fields,status,pg_index_name) VALUES($1,$2,'notes','legacy-title','single_field','[{"field":"title","type":"string","order":"asc"}]','ready','internal_fixture_name')`, id, p); err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer tx.Rollback()
	list, _, err := adapter.Read(ctx, tx, p, "/database/indexes", nil)
	if err != nil {
		t.Fatal(err)
	}
	page := list.(map[string]any)
	if page["project_revision"] != "0" || page["next_cursor"] != nil {
		t.Fatalf("wrong index page %+v", page)
	}
	for _, route := range []string{"/database/indexes/" + id.String(), "/database/indexes/" + id.String() + "/status"} {
		value, etag, err := adapter.Read(ctx, tx, p, route, nil)
		if err != nil {
			t.Fatal(err)
		}
		view := value.(IndexView)
		if !strings.HasSuffix(route, "/status") && etag != view.Revision {
			t.Fatal("resource ETag cannot satisfy the revision precondition")
		}
		if view.Generation != "0" || view.PhysicalVerified || view.ImplementationState != "legacy_definition" {
			t.Fatalf("legacy catalog advertised as physical %+v", view)
		}
		raw, err := json.Marshal(view)
		if err != nil {
			t.Fatal(err)
		}
		if strings.Contains(string(raw), "internal_fixture_name") || strings.Contains(string(raw), "pg_index_name") {
			t.Fatal("internal SQL name leaked")
		}
	}
	spec, _ := json.Marshal(map[string]any{"collection_id": collection, "name": "new-score", "index_type": "single_field", "fields": []any{map[string]string{"field": "score", "type": "number", "order": "ASC"}}})
	validation, err := adapter.ValidateResource(ctx, tx, p, "/database/indexes/validate", spec)
	if err != nil || !validation.Valid {
		t.Fatalf("index validation unavailable %+v %v", validation, err)
	}
	var count int
	if err = tx.QueryRowContext(ctx, `SELECT count(*) FROM db_index_jobs WHERE project_id=$1`, p).Scan(&count); err != nil || count != 0 {
		t.Fatalf("validation created jobs %d %v", count, err)
	}
}
