package broker

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"github.com/google/uuid"
	"strings"
	"superso.io/core/internal/database"
	core "superso.io/core/internal/migrations"
	admin "superso.io/core/internal/modules/admin/migrations"
	fnm "superso.io/core/internal/modules/functions/migrations"
	"superso.io/core/internal/modules/functions/migrations/testutil"
	"superso.io/core/internal/modules/functions/security"
	project "superso.io/core/internal/modules/project/migrations"
	"superso.io/core/internal/modules/realtime/engine"
	rtm "superso.io/core/internal/modules/realtime/migrations"
	rts "superso.io/core/internal/modules/realtime/service"
	"sync"
	"testing"
	"time"
)

// Adapter guard fixture exercises the existing OperationGuard contract only.
// Actual native service/SQL rates run; W09/claim integration remains root-owned.
type realtimeGuardFixture struct {
	known     bool
	uncertain bool
	effects   int
	cached    json.RawMessage
}

func (g *realtimeGuardFixture) Execute(_ context.Context, _ Authority, _ Request, fn func() (json.RawMessage, error)) (json.RawMessage, error) {
	if g.uncertain {
		return nil, ErrUncertain
	}
	if g.known {
		return append(json.RawMessage(nil), g.cached...), nil
	}
	g.effects++
	out, e := fn()
	if e != nil {
		g.uncertain = true
		return nil, ErrUncertain
	}
	g.known = true
	g.cached = append(json.RawMessage(nil), out...)
	return out, nil
}

type realtimeNativeFixture struct {
	*rts.FunctionsPublisher
	publishCalls int
	forced       *engine.BroadcastAcceptance
	err          error
}

func (f *realtimeNativeFixture) PublishFunctions(ctx context.Context, p rts.FunctionsPolicy, ch, event string, data json.RawMessage, cap int) (engine.BroadcastAcceptance, error) {
	f.publishCalls++
	if f.forced != nil {
		return *f.forced, f.err
	}
	return f.FunctionsPublisher.PublishFunctions(ctx, p, ch, event, data, cap)
}
func realtimeFixture(t *testing.T) (*database.DB, *realtimeNativeFixture, Realtime, Authority, Request) {
	t.Helper()
	db, _ := testutil.New(t)
	all := append(append(append(append([]core.Migration{}, admin.All...), project.All...), fnm.All...), rtm.All...)
	if e := core.NewRunner(db).Run(context.Background(), all); e != nil {
		t.Fatal(e)
	}
	var owner, pid uuid.UUID
	if e := db.QueryRow(`INSERT INTO admins(username,email,password_hash,full_name) VALUES('broker-rt','broker-rt@example.invalid','fixture','Fixture') RETURNING id`).Scan(&owner); e != nil {
		t.Fatal(e)
	}
	if e := db.QueryRow(`INSERT INTO projects(developer_id,name,slug) VALUES($1,'Broker RT','broker-rt') RETURNING id`, owner).Scan(&pid); e != nil {
		t.Fatal(e)
	}
	if _, e := db.Exec(`INSERT INTO rt_settings(project_id) VALUES($1)`, pid); e != nil {
		t.Fatal(e)
	}
	pub := &realtimeNativeFixture{FunctionsPublisher: &rts.FunctionsPublisher{DB: db.DB, Hub: engine.NewHub(nil)}}
	grant := security.Grant{Service: "realtime", Actions: []string{"realtime.channel.publish"}, Resources: []string{"realtime/channels/updates"}, Mode: "service", MaxCalls: 100}
	a := Authority{ProjectID: pid, Mode: "service", Layers: [][]security.Grant{{grant}, {grant}, {grant}, {grant}}}
	r := Request{OperationID: uuid.New(), Action: "realtime.channel.publish", Resource: "realtime/channels/updates", Input: json.RawMessage(`{"event":"changed","data":null}`)}
	return db, pub, Realtime{Publisher: pub, Guard: &realtimeGuardFixture{}, MaxBytes: 4096, MaxPerSecond: 10}, a, r
}
func rateCount(t *testing.T, db *sql.DB, p uuid.UUID) int {
	t.Helper()
	var count int
	if e := db.QueryRow(`SELECT coalesce(sum(jsonb_array_length(response_metadata->'admissions')),0) FROM functions_idempotency WHERE project_id=$1 AND operation=$2`, p, realtimeRateOperation).Scan(&count); e != nil {
		t.Fatal(e)
	}
	return count
}
func TestRealtimeKnownNativeQueueReceiptReplayNeverRepublishes(t *testing.T) {
	db, pub, s, a, r := realtimeFixture(t)
	ctx := context.Background()
	for i := 0; i < 2; i++ {
		out, e := s.Call(ctx, a, r)
		if e != nil || string(out) != `{"accepted":true}` {
			t.Fatal(string(out), e)
		}
	}
	if pub.publishCalls != 1 || rateCount(t, db.DB, a.ProjectID) != 1 {
		t.Fatal("known replay re-enqueued or reserved again")
	}
	var n int
	if e := db.QueryRow(`SELECT total_broadcasts FROM rt_usage_daily WHERE project_id=$1`, a.ProjectID).Scan(&n); e != nil || n != 1 {
		t.Fatal("native accepted queue usage", n, e)
	}
}
func TestRealtimeExactShapeModeGrantAndPositiveCaps(t *testing.T) {
	db, pub, s, a, r := realtimeFixture(t)
	for _, input := range []string{`null`, `[]`, `{"event":"x"}`, `{"event":"x","data":null,"channel":"bad"}`, `{"event":"x","event":"y","data":null}`, `{"event":"x","data":1e999}`, `{"event":"","data":null}`, `{"event":"` + strings.Repeat("x", 101) + `","data":null}`, `{"event":"x","data":null} {}`} {
		copy := r
		copy.Input = json.RawMessage(input)
		if _, e := s.Call(context.Background(), a, copy); e == nil {
			t.Fatal("invalid input accepted")
		}
	}
	for _, resource := range []string{"realtime/channels/database:items", "realtime/channels/media.room", "realtime/channels/%64atabase:items", "realtime/channels/space%20channel", "realtime/channels/%252fhidden", "realtime/channels/other"} {
		copy := r
		copy.Resource = resource
		if _, e := s.Call(context.Background(), a, copy); e == nil {
			t.Fatal("reserved/ambiguous/ungranted channel accepted", resource)
		}
	}
	caller := a
	caller.Mode = "caller"
	if _, e := s.Call(context.Background(), caller, r); e == nil {
		t.Fatal("caller-mode realtime accepted")
	}
	for _, cap := range []int{0, -1, 1001} {
		copy := s
		copy.MaxPerSecond = cap
		if _, e := copy.Call(context.Background(), a, r); e == nil {
			t.Fatal("unbounded operator rate")
		}
	}
	for _, cap := range []int{0, -1, 64<<10 + 1} {
		copy := s
		copy.MaxBytes = cap
		if _, e := copy.Call(context.Background(), a, r); e == nil {
			t.Fatal("unbounded message cap")
		}
	}
	if pub.publishCalls != 0 || rateCount(t, db.DB, a.ProjectID) != 0 {
		t.Fatal("denied preflight reached native queue/rate")
	}
}
func TestRealtimeNativeRateAndOperatorRateRemainPositiveAndConcurrent(t *testing.T) {
	for _, native := range []int{0, 1} {
		t.Run(string(rune('0'+native)), func(t *testing.T) {
			db, _, s, a, _ := realtimeFixture(t)
			s.MaxPerSecond = 3
			if _, e := db.Exec(`UPDATE rt_settings SET rate_limit_per_sec=$2 WHERE project_id=$1`, a.ProjectID, native); e != nil {
				t.Fatal(e)
			}
			const attempts = 8
			start := time.Now()
			var wg sync.WaitGroup
			var mu sync.Mutex
			ok := 0
			var unexpected error
			for i := 0; i < attempts; i++ {
				wg.Add(1)
				go func() {
					defer wg.Done()
					_, e := s.reserveRate(context.Background(), a.ProjectID)
					mu.Lock()
					defer mu.Unlock()
					if e == nil {
						ok++
					} else if !errors.Is(e, ErrRealtimeRate) {
						unexpected = e
					}
				}()
			}
			wg.Wait()
			if time.Since(start) >= time.Second {
				t.Fatal("owned concurrency fixture exceeded one rate window")
			}
			want := 3
			if native == 1 {
				want = 1
			}
			if ok != want || unexpected != nil || rateCount(t, db.DB, a.ProjectID) != want {
				t.Fatal("concurrent cap", ok, want, unexpected)
			}
			var exact bool
			if e := db.QueryRow(`SELECT count(*)=1 AND bool_and(function_id IS NULL AND response_status IS NULL AND actor_hash=$3 AND key=$4 AND expires_at>clock_timestamp()) FROM functions_idempotency WHERE project_id=$1 AND operation=$2`, a.ProjectID, realtimeRateOperation, realtimeRateActor, realtimeRateKey).Scan(&exact); e != nil || !exact {
				t.Fatal("not fixed bounded internal rate accounting", exact, e)
			}
		})
	}
}
func TestRealtimeFullCanceledAndUnknownNeverRefundOrRepublish(t *testing.T) {
	for _, status := range []engine.BroadcastAcceptance{engine.BroadcastFull, engine.BroadcastCanceled, engine.BroadcastAccepted} {
		t.Run(string(rune('0'+status)), func(t *testing.T) {
			db, pub, s, a, r := realtimeFixture(t)
			pub.forced = &status
			pub.err = rts.ErrFunctionsPublishUnknown
			for i := 0; i < 2; i++ {
				if out, e := s.Call(context.Background(), a, r); e == nil || len(out) != 0 {
					t.Fatal("unknown/full publish acknowledged")
				}
			}
			if pub.publishCalls != 1 || rateCount(t, db.DB, a.ProjectID) != 1 {
				t.Fatal("uncertain operation refunded or blindly retried")
			}
		})
	}
}
func TestRealtimePolicyReadUsesCallerTXAndMissingSettingsDeny(t *testing.T) {
	db, _, s, a, r := realtimeFixture(t)
	tx, e := db.Begin()
	if e != nil {
		t.Fatal(e)
	}
	if _, e = tx.Exec(`UPDATE rt_settings SET enabled=false WHERE project_id=$1`, a.ProjectID); e != nil {
		t.Fatal(e)
	}
	if _, e = s.Check(context.Background(), tx, a, r); e == nil {
		t.Fatal("caller TX native policy ignored")
	}
	tx.Rollback()
	if _, e = db.Exec(`DELETE FROM rt_settings WHERE project_id=$1`, a.ProjectID); e != nil {
		t.Fatal(e)
	}
	if _, e = s.Call(context.Background(), a, r); e == nil {
		t.Fatal("missing policy bootstrapped")
	}
	var n int
	if e = db.QueryRow(`SELECT count(*) FROM rt_settings`).Scan(&n); e != nil || n != 0 || rateCount(t, db.DB, a.ProjectID) != 0 {
		t.Fatal("missing policy wrote defaults or rate", e)
	}
}
func TestRealtimeRateMalformedClockTTLAndProjectIsolation(t *testing.T) {
	db, _, s, a, _ := realtimeFixture(t)
	if _, e := s.reserveRate(context.Background(), a.ProjectID); e != nil {
		t.Fatal(e)
	}
	var original []byte
	var expiry time.Time
	if e := db.QueryRow(`SELECT response_metadata,expires_at FROM functions_idempotency WHERE project_id=$1 AND operation=$2`, a.ProjectID, realtimeRateOperation).Scan(&original, &expiry); e != nil {
		t.Fatal(e)
	}
	for _, set := range []string{`response_metadata=jsonb_set(response_metadata,'{schema}','"unknown"')`, `response_metadata=jsonb_set(response_metadata,'{admissions}',jsonb_build_array((extract(epoch FROM clock_timestamp())*1000000)::bigint+10000000))`, `expires_at=clock_timestamp()-interval '1 hour'`, `response_status=200`, `request_hash=repeat('f',64)`} {
		t.Run(set, func(t *testing.T) {
			if _, e := db.Exec(`UPDATE functions_idempotency SET `+set+` WHERE project_id=$1 AND operation=$2`, a.ProjectID, realtimeRateOperation); e != nil {
				t.Fatal(e)
			}
			if _, e := s.reserveRate(context.Background(), a.ProjectID); e == nil {
				t.Fatal("malformed rate manufactured capacity")
			}
			if _, e := db.Exec(`UPDATE functions_idempotency SET response_metadata=$3,expires_at=$4,response_status=NULL,request_hash=$5 WHERE project_id=$1 AND operation=$2`, a.ProjectID, realtimeRateOperation, original, expiry, realtimeRateRequest); e != nil {
				t.Fatal(e)
			}
		})
	}
	var other uuid.UUID
	if e := db.QueryRow(`INSERT INTO projects(developer_id,name,slug) SELECT developer_id,'Other RT','other-rt' FROM projects WHERE id=$1 RETURNING id`, a.ProjectID).Scan(&other); e != nil {
		t.Fatal(e)
	}
	if _, e := db.Exec(`INSERT INTO rt_settings(project_id) VALUES($1)`, other); e != nil {
		t.Fatal(e)
	}
	if _, e := s.reserveRate(context.Background(), other); e != nil {
		t.Fatal("another project shared bucket", e)
	}
	if rateCount(t, db.DB, a.ProjectID) != 1 || rateCount(t, db.DB, other) != 1 {
		t.Fatal("cross-project rate drift")
	}
}

func TestRealtimeRateReductionAndExpiredWindowDoNotResetLiveAdmissions(t *testing.T) {
	db, _, s, a, _ := realtimeFixture(t)
	for i := 0; i < 3; i++ {
		if _, e := s.reserveRate(context.Background(), a.ProjectID); e != nil {
			t.Fatal(e)
		}
	}
	if _, e := db.Exec(`UPDATE rt_settings SET rate_limit_per_sec=2 WHERE project_id=$1`, a.ProjectID); e != nil {
		t.Fatal(e)
	}
	if _, e := s.reserveRate(context.Background(), a.ProjectID); !errors.Is(e, ErrRealtimeRate) {
		t.Fatal("policy reduction erased live rate history", e)
	}
	var now time.Time
	if e := db.QueryRow(`SELECT clock_timestamp()`).Scan(&now); e != nil {
		t.Fatal(e)
	}
	old := now.UnixMicro() - 2000000
	state, _ := json.Marshal(realtimeWindow{Schema: realtimeRateSchema, Limit: 10, Admissions: []int64{old}})
	if _, e := db.Exec(`UPDATE functions_idempotency SET response_metadata=$3,expires_at=$4 WHERE project_id=$1 AND operation=$2`, a.ProjectID, realtimeRateOperation, state, time.UnixMicro(old+1000000)); e != nil {
		t.Fatal(e)
	}
	if _, e := s.reserveRate(context.Background(), a.ProjectID); e != nil {
		t.Fatal("expired native window did not prune", e)
	}
	if rateCount(t, db.DB, a.ProjectID) != 1 {
		t.Fatal("window accounting not bounded")
	}
	// Internal platform rate state follows the current project label and never
	// produces a second per-label allowance or a fabricated function resource.
	if _, e := db.Exec(`UPDATE projects SET environment='production' WHERE id=$1`, a.ProjectID); e != nil {
		t.Fatal(e)
	}
	if _, e := s.reserveRate(context.Background(), a.ProjectID); e != nil {
		t.Fatal(e)
	}
	var exact bool
	if e := db.QueryRow(`SELECT count(*)=1 AND bool_and(environment='production') FROM functions_idempotency WHERE project_id=$1 AND operation=$2`, a.ProjectID, realtimeRateOperation).Scan(&exact); e != nil || !exact {
		t.Fatal("project label created another rate row", e)
	}
}
func TestRealtimeNativeMessageCeilingIsStricterThanOperatorCap(t *testing.T) {
	db, pub, s, a, r := realtimeFixture(t)
	if _, e := db.Exec(`UPDATE rt_settings SET max_message_size_kb=1 WHERE project_id=$1`, a.ProjectID); e != nil {
		t.Fatal(e)
	}
	r.Input = json.RawMessage(`{"event":"x","data":"` + strings.Repeat("x", 1100) + `"}`)
	if _, e := s.Call(context.Background(), a, r); e == nil || pub.publishCalls != 0 || rateCount(t, db.DB, a.ProjectID) != 0 {
		t.Fatal("native size cap bypassed by larger Functions cap", e)
	}
}
