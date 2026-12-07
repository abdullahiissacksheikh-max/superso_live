package credit

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/google/uuid"
	"superso.io/core/internal/database"
	"superso.io/core/pkg/messaging"
)

// fakeHormuud is a local stand-in for the documented gateway. No real send.
type fakeHormuud struct {
	db    *database.DB
	mode  atomic.Value // "ok", "205", "slow"
	parts atomic.Int64
	calls atomic.Int64
	mu    sync.Mutex
	refs  []string
	held  []string // reservation state observed at request time
	extra bool     // a request carried refid or validity
}

func (f *fakeHormuud) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/api/sms/Send" {
		w.WriteHeader(http.StatusNotFound)
		return
	}
	f.calls.Add(1)
	var body map[string]any
	_ = json.NewDecoder(r.Body).Decode(&body)
	// The adapter sends no provider reference: identify the request by the
	// newest reservation, which the ledger created just before this call.
	// Valid for the sequential assertions only (concurrent sends may pick
	// another row; nothing asserts on those).
	var ref, state string
	_ = f.db.QueryRow(`SELECT request_id,state FROM auth_sms_credit_reservations ORDER BY created_at DESC, id DESC LIMIT 1`).Scan(&ref, &state)
	f.mu.Lock()
	f.refs, f.held = append(f.refs, ref), append(f.held, state)
	f.extra = f.extra || body["refid"] != nil || body["validity"] != nil
	f.mu.Unlock()
	switch f.mode.Load().(string) {
	case "205":
		_, _ = w.Write([]byte(`{"ResponseCode":"205","ResponseMessage":"Insufficient balance"}`))
	case "slow":
		time.Sleep(400 * time.Millisecond)
	default:
		_ = json.NewEncoder(w).Encode(map[string]any{"ResponseCode": "200", "Data": map[string]any{"MessageID": "m-" + ref, "Details": map[string]any{"TotalSMS": f.parts.Load()}}})
	}
}

func TestHormuudPrepaidDispatchPostgres(t *testing.T) {
	db, _ := gateDB(t)
	ctx := context.Background()
	fake := &fakeHormuud{db: db}
	fake.mode.Store("ok")
	fake.parts.Store(2)
	srv := httptest.NewServer(fake)
	defer srv.Close()
	adapter := messaging.NewHormuudAdapter("test-user", "test-pass", "TEST", 0, messaging.HormuudAuthBasic)
	adapter.BaseURL, adapter.Client = srv.URL, &http.Client{Timeout: 100 * time.Millisecond}
	sender := HormuudSender{Provider: adapter}
	store, err := NewGate(db).Ledger(make([]byte, 32))
	if err != nil {
		t.Fatal(err)
	}
	m, actor := NewManager(db), uuid.New()
	now := time.Now().UTC()
	setup := func(credits int64) uuid.UUID {
		p := smsProject(t, db).ProjectID
		acc, err := m.CreateAccount(ctx, p, actor, NewAccount{AccountRef: "hormuud", Currency: "USD", AccountSettings: AccountSettings{Enabled: true}})
		if err != nil {
			t.Fatal(err)
		}
		id := acc.Account.ID
		if _, err = m.AddPackage(ctx, p, actor, id, Package{PurchasedCredits: credits, PurchaseMinorUnits: 1500, Currency: "USD", PurchasedAt: now.Add(-time.Hour), ExpiresAt: now.Add(90 * 24 * time.Hour), SourceNote: "invoice"}); err != nil {
			t.Fatal(err)
		}
		for prefix, cost := range map[string]int64{"+252": 1, "+254": 7} {
			if _, err = m.PutTariff(ctx, p, actor, id, Tariff{DestinationPrefix: prefix, TariffVersion: "v1", CreditsPerSegment: cost, Enabled: true}); err != nil {
				t.Fatal(err)
			}
		}
		return p
	}
	reservation := func(ref string) (state string, credits int64) {
		t.Helper()
		if err := db.QueryRow(`SELECT state,credits FROM auth_sms_credit_reservations WHERE request_id=$1`, ref).Scan(&state, &credits); err != nil {
			t.Fatal(err)
		}
		return
	}
	send := func(p uuid.UUID, ref, to string) error {
		_, err := store.DispatchHormuud(ctx, p, ref, to, "Your code is 123456", sender)
		return err
	}

	// No account, no tariff: refused without contacting Hormuud.
	if err = send(smsProject(t, db).ProjectID, "no-account-01", "+252615000000"); !errors.Is(err, ErrAccountRequired) {
		t.Fatal(err)
	}
	p := setup(1000)
	if err = send(p, "no-tariff-001", "+15550000000"); !errors.Is(err, ErrNoTariff) || fake.calls.Load() != 0 {
		t.Fatalf("%v calls=%d", err, fake.calls.Load())
	}

	// Reserved before send; settled with TotalSMS 2 (estimate was 1).
	if err = send(p, "settle-part-01", "+252615000000"); err != nil {
		t.Fatal(err)
	}
	if fake.refs[0] != "settle-part-01" || fake.held[0] != "reserved" {
		t.Fatalf("reservation at send: %v %v", fake.refs, fake.held)
	}
	if fake.extra {
		t.Fatal("request carried refid or validity")
	}
	if s, c := reservation("settle-part-01"); s != "confirmed" || c != 2 {
		t.Fatalf("settlement %s %d", s, c)
	}
	if err = send(p, "settle-intl-01", "+254700000000"); err != nil {
		t.Fatal(err)
	}
	if _, c := reservation("settle-intl-01"); c != 14 {
		t.Fatalf("international 2 parts x 7: %d", c)
	}
	// Duplicate refid: one send only.
	if err = send(p, "settle-part-01", "+252615000000"); !errors.Is(err, ErrDuplicateDispatch) || fake.calls.Load() != 2 {
		t.Fatalf("duplicate: %v calls=%d", err, fake.calls.Load())
	}

	// 205: released, balance failure recorded and admin-visible.
	fake.mode.Store("205")
	err = send(p, "balance-205-01", "+252615000000")
	if !errors.Is(err, messaging.ErrHormuudInsufficientBalance) {
		t.Fatal(err)
	}
	if o, r := Classify(err); o != OutcomeFailed || r != ReasonProviderInsufficientBalance {
		t.Fatalf("classify %s %s", o, r)
	}
	if s, _ := reservation("balance-205-01"); s != "released" {
		t.Fatal(s)
	}
	var accountID uuid.UUID
	if err = db.QueryRow(`SELECT account_id FROM auth_sms_credit_reservations WHERE request_id='balance-205-01'`).Scan(&accountID); err != nil {
		t.Fatal(err)
	}
	detail, err := m.GetAccount(ctx, p, accountID)
	if err != nil || detail.LastProviderBalanceFailure == nil || detail.LastProviderBalanceFailure.Code != ReasonProviderInsufficientBalance {
		t.Fatalf("balance failure not visible: %+v %v", detail, err)
	}
	if detail.Balance.Confirmed != 16 || detail.Balance.Released != 1 {
		t.Fatalf("balance %+v", detail.Balance)
	}

	// Timeout: uncertain, held, never resent.
	fake.mode.Store("slow")
	err = send(p, "timeout-unc-01", "+252615000000")
	if !errors.Is(err, messaging.ErrHormuudUncertain) {
		t.Fatal(err)
	}
	if o, r := Classify(err); o != OutcomeUncertain || r == "" {
		t.Fatal(o)
	}
	if s, _ := reservation("timeout-unc-01"); s != "uncertain" {
		t.Fatal(s)
	}
	calls := fake.calls.Load()
	if err = send(p, "timeout-unc-01", "+252615000000"); !errors.Is(err, ErrDuplicateDispatch) || fake.calls.Load() != calls {
		t.Fatalf("resent after uncertain: %v", err)
	}

	// Concurrency: 5 credits cannot pay for more than 5 one-part messages.
	fake.mode.Store("ok")
	fake.parts.Store(1)
	small := setup(5)
	before := fake.calls.Load()
	var ok, short atomic.Int64
	var wg sync.WaitGroup
	for i := 0; i < 20; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			switch err := send(small, "concurrent-"+uuid.NewString(), "+252615000000"); {
			case err == nil:
				ok.Add(1)
			case errors.Is(err, ErrInsufficient):
				short.Add(1)
			default:
				t.Error(err)
			}
		}(i)
	}
	wg.Wait()
	if ok.Load() != 5 || short.Load() != 15 || fake.calls.Load()-before != 5 {
		t.Fatalf("overspend: ok=%d short=%d calls=%d", ok.Load(), short.Load(), fake.calls.Load()-before)
	}
}

func TestDefaultSMSCapsPostgres(t *testing.T) {
	db, _ := gateDB(t)
	ctx := context.Background()
	r := smsProject(t, db)
	view, err := NewManager(db).GetLimits(ctx, r.ProjectID)
	if err != nil || view.Configured || *view.HourCap != 20 || *view.DayCap != 100 || *view.MonthCap != 1000 {
		t.Fatalf("defaults: %+v %v", view, err)
	}
	gate := NewGate(db)
	for i := 0; i < 20; i++ {
		a, err := gate.Admit(ctx, r)
		if err != nil {
			t.Fatalf("send %d: %v", i, err)
		}
		a.Finish(ctx, OutcomeAccepted, "")
	}
	if _, err = gate.Admit(ctx, r); reasonOf(err) != BlockHourCap {
		t.Fatalf("default hour cap: %v", err)
	}
	// A saved row is authoritative, including an explicit higher cap.
	high := int64(50)
	if _, err = NewManager(db).PutLimits(ctx, r.ProjectID, uuid.New(), Limits{HourCap: &high}); err != nil {
		t.Fatal(err)
	}
	if _, err = gate.Admit(ctx, r); err != nil {
		t.Fatalf("saved limit ignored: %v", err)
	}
}

// PLAT-02: dispatch events name the provider error class instead of "".
func TestClassifyNamesProviderReason(t *testing.T) {
	for err, want := range map[error]struct{ outcome, reason string }{
		fmt.Errorf("%w: response code \"209\"", messaging.ErrHormuudUncertain):           {OutcomeUncertain, "HORMUUD_OUTCOME_UNCERTAIN"},
		fmt.Errorf("%w: \"msg\"", messaging.ErrHormuudWrongMobile):                       {OutcomeFailed, "HORMUUD_WRONG_MOBILE_NUMBER"},
		messaging.ErrHormuudAuthFailed:                                                   {OutcomeFailed, "HORMUUD_AUTHENTICATION_FAILED"},
		fmt.Errorf("%w: token endpoint returned HTTP 503", messaging.ErrHormuudRejected): {OutcomeFailed, "HORMUUD_REJECTED"},
		errors.New("dial tcp: i/o timeout"):                                              {OutcomeUncertain, "PROVIDER_TRANSPORT_UNCERTAIN"},
		ErrNoTariff:                                                                      {OutcomeBlocked, ErrNoTariff.Error()},
	} {
		if o, r := Classify(err); o != want.outcome || r != want.reason {
			t.Fatalf("%v: got %s/%s want %+v", err, o, r, want)
		}
	}
}
