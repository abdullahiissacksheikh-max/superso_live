package tests

import (
	"context"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"

	"github.com/google/uuid"
	"superso.io/core/internal/modules/media/model"
	"superso.io/core/internal/modules/media/repository"
)

// No credentials or carrier network. Exercise the actual RunNode loop,
// authenticated HTTP contract, database claim, restart and terminal ledger.
func TestATSandboxStopAndSettlement(t *testing.T) {
	e := getEnv(t)
	a := newTenant(t, e)
	host := newUser(t, e, a, "Host")
	session := createLiveSession(t, e, a, host, nil)
	mustJoin(t, e, a, session.ID, host, nil)
	t.Setenv("MEDIA_SIP_WEBHOOK_SECRET", "synthetic-at-callback")
	t.Setenv("MEDIA_SIP_CARRIER_PROJECTS", a.ProjectID.String())
	ctx := context.Background()
	repo := e.svcs.ActiveRepository()
	seed := func() string {
		id := seedATLeg(t, e, session.ID, a.ProjectID)
		mustExec(t, e, `update live_sip_legs set metadata='{"at_account":"sandbox"}' where id=$1`, id)
		return id
	}
	id := seed()
	hangup := func(status int) {
		r := do(t, e, req{Method: "DELETE", Path: sdk("/sessions/%s/sip/legs/%s", session.ID, id), APIKey: a.WriteKey, Bearer: host.Token})
		expect(t, r, status, "")
	}
	if e.svcs.HangupSipLeg(ctx, uuid.MustParse(id), session.ID, uuid.New()) == nil {
		t.Fatal("wrong project")
	}
	hangup(409)
	hangup(409)
	var pending bool
	if err := e.db.QueryRow("select metadata?'at_stop_requested_at' AND state='dialing' from live_sip_legs where id=$1", id).Scan(&pending); err != nil || !pending {
		t.Fatal("early hangup lost", err)
	}
	ref := ringATLeg(t, e, id, "synthetic-at-callback")
	event := func(ref, state string) {
		expect(t, doForm(t, e, formReq{Method: "POST", Path: "/internal/sip/africastalking/webhook", Headers: map[string]string{"X-Sip-Secret": "synthetic-at-callback"}, Form: map[string]string{"callSessionState": state, "sessionId": ref}}), 200, "")
	}
	event(ref, "Active")
	mustExec(t, e, `update live_sip_legs set metadata=metadata||jsonb_build_object('connected_at',now()-interval '45 seconds') where id=$1`, id)
	final := seed()
	finalRef := ringATLeg(t, e, final, "synthetic-at-callback")
	event(finalRef, "Failed")
	key := make([]byte, 32)
	if _, err := rand.Read(key); err != nil {
		t.Fatal(err)
	}
	sign := func(data string) string {
		mac := hmac.New(sha256.New, key)
		mac.Write([]byte(data))
		return hex.EncodeToString(mac.Sum(nil))
	}
	var attempts, queries atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		b, err := io.ReadAll(r.Body)
		var action struct {
			Project, Session, Leg, SessionID, Operation, Attempt string
			Issued                                               int64
		}
		if err != nil || json.Unmarshal(b, &action) != nil || r.Method != "POST" || r.URL.Path != "/v1/africastalking/sandbox/control" ||
			r.Header.Get("X-Control-MAC") != sign("at-request-v1\n"+string(b)) || r.Header.Get("Idempotency-Key") != action.Leg+"/"+action.Operation ||
			action.Project != a.ProjectID.String() || action.Session != session.ID.String() || action.Attempt == "" || action.Issued <= 0 || r.Header.Get("apiKey") != "" {
			t.Error("invalid control request")
			w.WriteHeader(400)
			return
		}
		state := "Completed"
		n := int32(0)
		if action.Leg == id && action.SessionID == ref && action.Operation == "disconnect" {
			n = attempts.Add(1)
		} else if action.Leg == final && action.SessionID == finalRef && action.Operation == "reconcile" {
			queries.Add(1)
			state = "Failed"
		} else {
			t.Error("unexpected carrier scope")
			w.WriteHeader(400)
			return
		}
		reply := map[string]any{"attempt": action.Attempt, "sessionId": action.SessionID, "callSessionState": state, "currency": "KES", "amountMicros": 1500000, "billedSeconds": 46}
		switch n {
		case 1:
			w.WriteHeader(202)
			return
		case 2:
			reply["sessionId"] = finalRef
		case 3:
			reply["amountMicros"] = -1
		case 4:
			reply["attempt"] = uuid.NewString()
		}
		msg, _ := json.Marshal(reply)
		if n != 5 {
			w.Header().Set("X-Control-MAC", sign("at-response-v1\n"+string(b)+"\n"+string(msg)))
		}
		_, _ = w.Write(msg)
	}))
	defer server.Close()
	t.Setenv("MEDIA_AT_SANDBOX_CONTROL_PORT", fmt.Sprint(server.Listener.Addr().(*net.TCPAddr).Port))
	t.Setenv("MEDIA_AT_SANDBOX_CONTROL_HMAC", hex.EncodeToString(key))
	// Restart after each unconfirmed attempt, advancing only the retry
	// timestamp in the isolated database. No worker may acknowledge failure.
	for i := int32(1); i <= 6; i++ {
		mustExec(t, e, `update live_sip_legs set metadata=metadata-'at_retry_at' where id=$1`, id)
		_, stop := inboundNode(t, e)
		_, stop2 := inboundNode(t, e)
		func() {
			defer stop()
			defer stop2()
			waitFor(t, 5*time.Second, "relay request", func() bool { return attempts.Load() >= i && queries.Load() >= 1 })
			waitFor(t, 5*time.Second, "carrier exchange recorded", func() bool {
				var complete bool
				return e.db.QueryRow(`select not metadata?'at_attempt' AND (metadata?'at_settlement' OR metadata?'at_unconfirmed_at')
 AND (select metadata?'at_settlement' from live_sip_legs where id=$2) from live_sip_legs where id=$1`, id, final).Scan(&complete) == nil && complete
			})
			if i == 6 {
				waitFor(t, 5*time.Second, "terminal settlement", func() bool {
					var count int
					return e.db.QueryRow("select count(*) from live_sip_legs where id in ($1,$2) and metadata?'at_settlement'", id, final).Scan(&count) == nil && count == 2
				})
			}
		}()
		if attempts.Load() != i || queries.Load() != 1 {
			t.Fatal("overlapping claims or duplicate charge")
		}
		var settled bool
		if err := e.db.QueryRow(`select metadata?'at_settlement' from live_sip_legs where id=$1`, id).Scan(&settled); err != nil || settled != (i == 6) {
			t.Fatal("invalid settlement", i, err)
		}
		if i < 6 {
			hangup(409)
		}
	}
	hangup(204)
	event(ref, "Failed")
	event(ref, "Completed")
	event(finalRef, "Active")
	for leg, want := range map[string]model.SipLegState{id: model.SipLegStateEnded, final: model.SipLegStateFailed} {
		got, err := repo.GetSipLeg(ctx, uuid.MustParse(leg))
		if err != nil || got.State != want {
			t.Fatal("terminal state changed", err)
		}
		var correct bool
		if err = e.db.QueryRow(`select (metadata->>'connected_ms')::bigint >= $2 AND metadata?'terminal_at' AND
   metadata->'at_settlement' @> '{"currency":"KES","amount_micros":1500000,"billed_seconds":46}'::jsonb from live_sip_legs where id=$1`, leg, map[bool]int{true: 45000}[leg == id]).Scan(&correct); err != nil || !correct {
			t.Fatal("incorrect durable accounting", err)
		}
	}
}

func TestATSettlementFences(t *testing.T) {
	e := getEnv(t)
	a := newTenant(t, e)
	session := createLiveSession(t, e, a, newUser(t, e, a, "Host"), nil)
	repo := e.svcs.ActiveRepository()
	ctx := context.Background()
	id := uuid.MustParse(seedATLeg(t, e, session.ID, a.ProjectID))
	ref := uuid.NewString()
	if err := repo.SetSipLegCarrierRef(ctx, id, ref); err != nil {
		t.Fatal(err)
	}
	// Legacy calls are not assumed to belong to the sandbox. Only an explicit
	// sandbox marker, unique reference and authorized scope can be claimed.
	mustExec(t, e, "update live_sip_legs set created_at=now()-interval '2 hours' where id=$1", id)
	deny := func(project uuid.UUID) {
		t.Helper()
		if _, err := repo.ClaimATControl(ctx, project, uuid.New()); !errors.Is(err, repository.ErrNotFound) {
			t.Fatal("unexpected control claim", err)
		}
	}
	deny(a.ProjectID)
	mustExec(t, e, `update live_sip_legs set metadata='{"at_account":"sandbox"}' where id=$1`, id)
	deny(uuid.New())
	old := uuid.New()
	leg, err := repo.ClaimATControl(ctx, a.ProjectID, old)
	if err != nil || leg.ID != id {
		t.Fatal("age limit did not trigger disconnect", err)
	}
	deny(a.ProjectID)
	mustExec(t, e, `update live_sip_legs set metadata=metadata||jsonb_build_object('at_retry_at',now()-interval '1 second') where id=$1`, id)
	unmatched := func(attempt uuid.UUID) {
		t.Helper()
		changed, err := repo.SettleAT(ctx, leg, attempt, model.SipLegStateEnded, "KES", 1, 1)
		if changed || !errors.Is(err, repository.ErrNotFound) {
			t.Fatal("invalid control receipt accepted", err)
		}
	}
	unmatched(old)
	if err = repo.DeferATControl(ctx, id, old); !errors.Is(err, repository.ErrNotFound) {
		t.Fatal("expired retry accepted", err)
	}
	now := uuid.New()
	if _, err = repo.ClaimATControl(ctx, a.ProjectID, now); err != nil {
		t.Fatal(err)
	}
	unmatched(old)
	if row, err := repo.GetSipLeg(ctx, id); err != nil || row.State != model.SipLegStateDialing {
		t.Fatal("stale receipt changed state", err)
	}
	if _, err = repo.UpdateSipLegState(ctx, id, model.SipLegStateFailed, &ref); err != nil {
		t.Fatal(err)
	}
	unmatched(now)
	if changed, err := repo.SettleAT(ctx, leg, now, model.SipLegStateFailed, "KES", 0, 0); err != nil || changed {
		t.Fatal("matching failed receipt", err)
	}
	unmatched(now)
	deny(a.ProjectID)
	unbound := uuid.MustParse(seedATLeg(t, e, session.ID, a.ProjectID))
	if _, err = repo.UpdateSipLegState(ctx, unbound, model.SipLegStateFailed, nil); err != nil {
		t.Fatal(err)
	}
	if e.svcs.HangupSipLeg(ctx, unbound, session.ID, a.ProjectID) == nil {
		t.Fatal("unbound dial reported confirmed teardown")
	}
	if row, err := repo.GetSipLeg(ctx, id); err != nil || row.State != model.SipLegStateFailed {
		t.Fatal("conflicting terminal receipt", err)
	}
}
