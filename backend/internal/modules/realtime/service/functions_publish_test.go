package service

import (
	"context"
	"encoding/json"
	"errors"
	"github.com/google/uuid"
	"strings"
	"superso.io/core/internal/database"
	core "superso.io/core/internal/migrations"
	admin "superso.io/core/internal/modules/admin/migrations"
	"superso.io/core/internal/modules/functions/migrations/testutil"
	project "superso.io/core/internal/modules/project/migrations"
	"superso.io/core/internal/modules/realtime/engine"
	rtm "superso.io/core/internal/modules/realtime/migrations"
	"testing"
)

func publishFixture(t *testing.T) (*database.DB, *FunctionsPublisher, uuid.UUID) {
	t.Helper()
	db, _ := testutil.New(t)
	all := append(append(append([]core.Migration{}, admin.All...), project.All...), rtm.All...)
	if e := core.NewRunner(db).Run(context.Background(), all); e != nil {
		t.Fatal(e)
	}
	var owner, pid uuid.UUID
	if e := db.QueryRow(`INSERT INTO admins(username,email,password_hash,full_name) VALUES('rt-publish','rt-publish@example.invalid','fixture','Fixture') RETURNING id`).Scan(&owner); e != nil {
		t.Fatal(e)
	}
	if e := db.QueryRow(`INSERT INTO projects(developer_id,name,slug) VALUES($1,'Realtime publish','realtime-publish') RETURNING id`, owner).Scan(&pid); e != nil {
		t.Fatal(e)
	}
	return db, &FunctionsPublisher{DB: db.DB, Hub: engine.NewHub(nil)}, pid
}
func readPublishPolicy(t *testing.T, s *FunctionsPublisher, p uuid.UUID) (FunctionsPolicy, error) {
	t.Helper()
	tx, e := s.DB.Begin()
	if e != nil {
		t.Fatal(e)
	}
	defer tx.Rollback()
	return s.ReadFunctionsPolicy(context.Background(), tx, p)
}
func TestFunctionsPublishRequiresExplicitPolicyWithoutBootstrap(t *testing.T) {
	db, s, p := publishFixture(t)
	if _, e := readPublishPolicy(t, s, p); e == nil {
		t.Fatal("missing native settings allowed")
	}
	var n int
	if e := db.QueryRow(`SELECT count(*) FROM rt_settings`).Scan(&n); e != nil || n != 0 {
		t.Fatal("missing settings auto-created", e)
	}
	if _, e := db.Exec(`INSERT INTO rt_settings(project_id,enabled,broadcast_enabled,max_message_size_kb,rate_limit_per_sec) VALUES($1,true,true,1,0)`, p); e != nil {
		t.Fatal(e)
	}
	good, e := readPublishPolicy(t, s, p)
	if e != nil || good.MaxMessageBytes != 1024 || good.RatePerSecond != 0 {
		t.Fatal(good, e)
	}
	for _, set := range []string{`enabled=false`, `broadcast_enabled=false`, `max_message_size_kb=0`, `max_message_size_kb=-1`, `rate_limit_per_sec=-1`} {
		t.Run(set, func(t *testing.T) {
			tx, e := db.Begin()
			if e != nil {
				t.Fatal(e)
			}
			defer tx.Rollback()
			if _, e = tx.Exec(`UPDATE rt_settings SET `+set+` WHERE project_id=$1`, p); e != nil {
				t.Fatal(e)
			}
			if _, e = s.ReadFunctionsPolicy(context.Background(), tx, p); e == nil {
				t.Fatal("invalid current native policy allowed")
			}
		})
	}
}
func TestFunctionsPublishKnownQueueAndSynchronousUsage(t *testing.T) {
	db, s, p := publishFixture(t)
	if _, e := db.Exec(`INSERT INTO rt_settings(project_id) VALUES($1)`, p); e != nil {
		t.Fatal(e)
	}
	policy, e := readPublishPolicy(t, s, p)
	if e != nil {
		t.Fatal(e)
	}
	got, e := s.PublishFunctions(context.Background(), policy, "updates", "changed", json.RawMessage(`null`), 4096)
	if e != nil || got != engine.BroadcastAccepted {
		t.Fatal(got, e)
	}
	var count int
	if e = db.QueryRow(`SELECT total_broadcasts FROM rt_usage_daily WHERE project_id=$1`, p).Scan(&count); e != nil || count != 1 {
		t.Fatal(count, e)
	}
	if _, e = db.Exec(`CREATE FUNCTION rt_test_usage_deny() RETURNS trigger LANGUAGE plpgsql AS $$ BEGIN RAISE EXCEPTION 'owned usage failure'; END $$;CREATE TRIGGER rt_test_usage_deny BEFORE INSERT OR UPDATE ON rt_usage_daily FOR EACH ROW EXECUTE FUNCTION rt_test_usage_deny()`); e != nil {
		t.Fatal(e)
	}
	got, e = s.PublishFunctions(context.Background(), policy, "updates", "changed", json.RawMessage(`{"owned":true}`), 4096)
	if got != engine.BroadcastAccepted || !errors.Is(e, ErrFunctionsPublishUnknown) {
		t.Fatal("accepted queue plus failed usage not unknown", got, e)
	}
}
func TestFunctionsPublishRejectsChangedPolicyAndBadShape(t *testing.T) {
	db, s, p := publishFixture(t)
	if _, e := db.Exec(`INSERT INTO rt_settings(project_id) VALUES($1)`, p); e != nil {
		t.Fatal(e)
	}
	policy, e := readPublishPolicy(t, s, p)
	if e != nil {
		t.Fatal(e)
	}
	for _, x := range []struct {
		channel, event string
		data           json.RawMessage
		max            int
	}{{"database:items", "event", json.RawMessage(`null`), 4096}, {"media.room", "event", json.RawMessage(`null`), 4096}, {" space ", "event", json.RawMessage(`null`), 4096}, {"updates", strings.Repeat("e", 101), json.RawMessage(`null`), 4096}, {"updates", "event", json.RawMessage(`1e999`), 4096}, {"updates", "event", json.RawMessage(`null`), 1}, {"updates", "event", json.RawMessage(strings.Repeat("[", 34) + `null` + strings.Repeat("]", 34)), 4096}} {
		if _, e := s.PublishFunctions(context.Background(), policy, x.channel, x.event, x.data, x.max); e == nil {
			t.Fatal("invalid native publish accepted")
		}
	}
	if _, e = db.Exec(`UPDATE rt_settings SET broadcast_enabled=false WHERE project_id=$1`, p); e != nil {
		t.Fatal(e)
	}
	if _, e = s.PublishFunctions(context.Background(), policy, "updates", "event", json.RawMessage(`null`), 4096); e == nil {
		t.Fatal("stale policy accepted")
	}
	var n int
	if e = db.QueryRow(`SELECT count(*) FROM rt_usage_daily`).Scan(&n); e != nil || n != 0 {
		t.Fatal("denied publish tracked usage", n, e)
	}
}
