package managementcore

import (
	"context"
	"net/url"
	"testing"
	"time"

	"github.com/google/uuid"
	"superso.io/core/internal/authz"
	"superso.io/core/internal/management"
)

func TestPGWouldDenyEvidenceScopePaginationAndCoverage(t *testing.T) {
	db, p, owner, _, _, adapter := coreFixture(t)
	adapter.Cursor = management.New(db, adapter, nil)
	other := uuid.New()
	if _, err := db.Exec(`INSERT INTO projects(id,developer_id) VALUES($1,$2)`, other, owner); err != nil {
		t.Fatal(err)
	}
	for _, row := range []struct {
		project uuid.UUID
		policy  string
		count   int
	}{{p, "storage.write", 2}, {p, "ai.chat", 3}, {other, "storage.write", 99}} {
		if _, err := db.Exec(`INSERT INTO project_policy_would_deny(project_id,policy,day,count) VALUES($1,$2,(NOW() AT TIME ZONE 'UTC')::date,$3)`, row.project, row.policy, row.count); err != nil {
			t.Fatal(err)
		}
	}
	read := func(project uuid.UUID, route string, query url.Values) (any, string, error) {
		tx, err := db.BeginTx(context.Background(), nil)
		if err != nil {
			t.Fatal(err)
		}
		defer tx.Rollback()
		return adapter.Read(context.Background(), tx, project, route, query)
	}
	result, etag, err := read(p, "/security/would-deny", url.Values{"limit": {"1"}})
	if err != nil {
		t.Fatal(err)
	}
	page := result.(map[string]any)
	if page["project_revision"] != "0" {
		t.Fatalf("missing string project revision: %+v", page)
	}
	items := page["items"].([]authz.WouldDenyBucket)
	if len(items) != 1 || items[0].Policy != "ai.chat" || items[0].Count != 3 || items[0].Day != time.Now().UTC().Format("2006-01-02") {
		t.Fatalf("unexpected first bucket %+v", items)
	}
	cursor := page["next_cursor"].(string)
	next, nextETag, err := read(p, "/security/would-deny", url.Values{"limit": {"1"}, "cursor": {cursor}})
	if err != nil || nextETag == etag {
		t.Fatalf("next page %v", err)
	}
	if got := next.(map[string]any)["items"].([]authz.WouldDenyBucket); len(got) != 1 || got[0].Count != 2 {
		t.Fatalf("foreign counter leaked %+v", got)
	}
	if _, _, err = read(other, "/security/would-deny", url.Values{"cursor": {cursor}}); err == nil {
		t.Fatal("cross-project cursor accepted")
	}
	if _, err = db.Exec(`UPDATE project_policy_would_deny SET count=count+1 WHERE project_id=$1`, p); err != nil {
		t.Fatal(err)
	}
	if _, _, err = read(p, "/security/would-deny", url.Values{"cursor": {cursor}, "limit": {"1"}}); err == nil {
		t.Fatal("stale evidence cursor accepted")
	}
	for _, query := range []url.Values{{"limit": {"101"}}, {"from": {"2000-01-01"}}, {"service": {"invented"}}, {"policy": {"invented"}}, {"to": {"2999-01-01"}}, {"service": {"ai", "storage"}}} {
		if _, _, err = read(p, "/security/would-deny", query); err == nil {
			t.Fatalf("invalid filter accepted %v", query)
		}
	}
	empty, _, err := read(p, "/security/would-deny/summary", url.Values{"service": {"notifications"}})
	if err != nil {
		t.Fatal(err)
	}
	summary := empty.(map[string]any)
	coverage := summary["coverage"].(map[string]any)
	if coverage["best_effort"] != true || coverage["request_logs"] != false || len(coverage["tested_flows"].([]string)) != 0 || len(summary["totals"].([]authz.WouldDenyCount)) != 0 {
		t.Fatalf("coverage fabricated: %+v", summary)
	}
}
