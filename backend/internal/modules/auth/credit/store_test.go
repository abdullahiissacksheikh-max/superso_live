package credit

import (
	"context"
	"errors"
	"fmt"
	"net/url"
	"os"
	"regexp"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"
	"superso.io/core/internal/database"
	"superso.io/core/internal/migrations"
	authMigrations "superso.io/core/internal/modules/auth/migrations"
)

func TestInvalidInputFailsClosed(t *testing.T) {
	if _, err := NewStore(nil, make([]byte, 32), nil); !errors.Is(err, ErrInvalid) {
		t.Fatal(err)
	}
	if _, err := NewStore(&database.DB{}, []byte("short"), nil); !errors.Is(err, ErrInvalid) {
		t.Fatal(err)
	}
}

// Integration test uses only a caller-created disposable local PostgreSQL DB.
func TestPrepaidLedgerPostgres(t *testing.T) {
	dsn := os.Getenv("AUTH_CREDIT_TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("AUTH_CREDIT_TEST_DATABASE_URL disposable local database required")
	}
	u, err := creditStoreWorkspaceDSN(dsn)
	if err != nil {
		t.Fatal("expected disposable local database")
	}
	db, err := database.Connect(dsn)
	if err != nil {
		t.Fatal(err)
	}
	creditStoreWorkspaceServer(t, db, strings.TrimPrefix(u.Path, "/"))
	defer db.Close()
	ctx := context.Background()
	if _, err = db.ExecContext(ctx, `CREATE TABLE projects(id UUID PRIMARY KEY)`); err != nil {
		t.Fatal(err)
	}
	if err = migrations.NewRunner(db).Run(ctx, []migrations.Migration{authMigrations.All[15]}); err != nil {
		t.Fatal(err)
	}
	account, projectA, projectB := uuid.New(), uuid.New(), uuid.New()
	for _, p := range []uuid.UUID{projectA, projectB} {
		if _, err = db.ExecContext(ctx, `INSERT INTO projects(id) VALUES($1)`, p); err != nil {
			t.Fatal(err)
		}
	}
	now := time.Date(2026, 12, 3, 12, 0, 0, 0, time.UTC)
	_, err = db.ExecContext(ctx, `INSERT INTO auth_sms_credit_accounts(id,provider,account_ref,enabled,hour_cap,day_cap,month_cap) VALUES($1,'hormuud','local-test',true,1000,1000,1000)`, account)
	if err != nil {
		t.Fatal(err)
	}
	for _, p := range []uuid.UUID{projectA, projectB} {
		_, err = db.ExecContext(ctx, `INSERT INTO auth_sms_credit_project_limits(account_id,project_id,enabled,day_cap) VALUES($1,$2,true,1000)`, account, p)
		if err != nil {
			t.Fatal(err)
		}
	}
	_, err = db.ExecContext(ctx, `INSERT INTO auth_sms_credit_packages(account_id,purchased_credits,purchase_minor_units,currency,purchased_at,expires_at) VALUES($1,1000,1500,'USD',$2,$3)`, account, now.Add(-time.Hour), now.Add(90*24*time.Hour))
	if err != nil {
		t.Fatal(err)
	}
	_, err = db.ExecContext(ctx, `INSERT INTO auth_sms_credit_tariffs(account_id,destination_prefix,network_tag,tariff_version,credits_per_segment,enabled) VALUES($1,'+252','','approved-local-test',1,true),($1,'+44','','approved-local-test',7,true)`, account)
	if err != nil {
		t.Fatal(err)
	}
	clock := func() time.Time { return now }
	s, err := NewStore(db, []byte("0123456789abcdef0123456789abcdef"), clock)
	if err != nil {
		t.Fatal(err)
	}
	base := Request{AccountID: account, ProjectID: projectA, RequestID: "test-request-0001", Destination: "+252615000000", Segments: 1}
	r, err := s.Reserve(ctx, base)
	if err != nil {
		t.Fatal(err)
	}
	if r.Credits != 1 || r.State != "reserved" || !r.Fresh {
		t.Fatal(r)
	}
	dup, err := s.Reserve(ctx, base)
	if err != nil || dup.ID != r.ID || dup.Fresh {
		t.Fatalf("idempotency: %v %v", dup, err)
	}
	changed := base
	changed.Destination = "+252615000001"
	if _, err = s.Reserve(ctx, changed); !errors.Is(err, ErrConflict) {
		t.Fatalf("request collision: %v", err)
	}
	intl := base
	intl.RequestID = "test-request-0002"
	intl.Destination = "+447000000000"
	r2, err := s.Reserve(ctx, intl)
	if err != nil || r2.Credits != 7 {
		t.Fatalf("7-credit tariff: %v %v", r2, err)
	}
	if err = s.Finalize(ctx, account, intl.RequestID, "uncertain", ""); err != nil {
		t.Fatal(err)
	}
	if err = s.Finalize(ctx, account, intl.RequestID, "confirmed", "provider-confirmed-local"); err != nil {
		t.Fatal(err)
	}
	if err = s.Finalize(ctx, account, intl.RequestID, "released", ""); !errors.Is(err, ErrConflict) {
		t.Fatalf("confirmed spend released: %v", err)
	}
	if err = s.Finalize(ctx, account, base.RequestID, "released", ""); err != nil {
		t.Fatal(err)
	}
	if err = s.Finalize(ctx, account, base.RequestID, "released", ""); err != nil {
		t.Fatal(err)
	}
	snap, err := s.Snapshot(ctx, account)
	if err != nil {
		t.Fatal(err)
	}
	if snap.Purchased != 1000 || snap.Confirmed != 7 || snap.Released != 1 || snap.Available != 993 {
		t.Fatalf("snapshot: %+v", snap)
	}
	if _, err = s.Reserve(ctx, Request{AccountID: account, ProjectID: projectA, RequestID: "test-request-0003", Destination: "+18005550123", Segments: 1}); !errors.Is(err, ErrNoTariff) {
		t.Fatalf("unknown tariff: %v", err)
	}
	// Account cap is shared by both projects and is serialized under row lock.
	if _, err = db.ExecContext(ctx, `UPDATE auth_sms_credit_accounts SET day_cap=8 WHERE id=$1`, account); err != nil {
		t.Fatal(err)
	}
	var wg sync.WaitGroup
	results := make(chan error, 2)
	for i, p := range []uuid.UUID{projectA, projectB} {
		wg.Add(1)
		go func(i int, p uuid.UUID) {
			defer wg.Done()
			req := Request{AccountID: account, ProjectID: p, RequestID: "concurrent-" + string(rune('a'+i)) + "-0001", Destination: "+252615000010", Segments: 1}
			_, e := s.Reserve(ctx, req)
			results <- e
		}(i, p)
	}
	wg.Wait()
	close(results)
	accepted, limited := 0, 0
	for e := range results {
		if e == nil {
			accepted++
		} else if errors.Is(e, ErrLimit) {
			limited++
		} else {
			t.Fatalf("concurrency: %v", e)
		}
	}
	if accepted != 1 || limited != 1 {
		t.Fatalf("account cap race: accepted=%d limited=%d", accepted, limited)
	}
	if _, err = db.ExecContext(ctx, `UPDATE auth_sms_credit_accounts SET day_cap=1000 WHERE id=$1`, account); err != nil {
		t.Fatal(err)
	}
	// Restart-safe: a new Store sees the same persisted holds.
	restarted, _ := NewStore(db, []byte("0123456789abcdef0123456789abcdef"), clock)
	after, err := restarted.Snapshot(ctx, account)
	if err != nil || after.Available != 992 {
		t.Fatalf("restart: %+v %v", after, err)
	}
	if _, err = db.ExecContext(ctx, `UPDATE auth_sms_credit_packages SET expires_at=$1 WHERE account_id=$2`, now.Add(-time.Minute), account); err != nil {
		t.Fatal(err)
	}
	if _, err = s.Reserve(ctx, Request{AccountID: account, ProjectID: projectB, RequestID: "expired-0001", Destination: "+252615000099", Segments: 1}); !errors.Is(err, ErrInsufficient) {
		t.Fatalf("expiry: %v", err)
	}
	if ok, err := s.Dispatchable(ctx, r2.ID); err != nil || ok {
		t.Fatalf("expired dispatch: %v %v", ok, err)
	}
	// An isolated 1,000-credit package admits exactly 142 seven-credit sends.
	// The six remaining credits cannot fund a 143rd send. No provider is called.
	capacityAccount := uuid.New()
	_, err = db.ExecContext(ctx, `INSERT INTO auth_sms_credit_accounts(id,provider,account_ref,enabled) VALUES($1,'hormuud','capacity-fixture',true)`, capacityAccount)
	if err != nil {
		t.Fatal(err)
	}
	_, err = db.ExecContext(ctx, `INSERT INTO auth_sms_credit_project_limits(account_id,project_id,enabled) VALUES($1,$2,true)`, capacityAccount, projectA)
	if err != nil {
		t.Fatal(err)
	}
	_, err = db.ExecContext(ctx, `INSERT INTO auth_sms_credit_packages(account_id,purchased_credits,purchase_minor_units,currency,purchased_at,expires_at) VALUES($1,1000,1500,'USD',$2,$3)`, capacityAccount, now.Add(-time.Hour), now.Add(90*24*time.Hour))
	if err != nil {
		t.Fatal(err)
	}
	_, err = db.ExecContext(ctx, `INSERT INTO auth_sms_credit_tariffs(account_id,destination_prefix,tariff_version,credits_per_segment,enabled) VALUES($1,'+44','approved-local-test',7,true)`, capacityAccount)
	if err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 142; i++ {
		_, err = s.Reserve(ctx, Request{AccountID: capacityAccount, ProjectID: projectA, RequestID: fmt.Sprintf("capacity-%04d", i), Destination: "+447000000000", Segments: 1})
		if err != nil {
			t.Fatalf("seven-credit reservation %d: %v", i, err)
		}
	}
	remaining, err := s.Snapshot(ctx, capacityAccount)
	if err != nil || remaining.Available != 6 || remaining.Reserved != 994 {
		t.Fatalf("capacity: %+v %v", remaining, err)
	}
	_, err = s.Reserve(ctx, Request{AccountID: capacityAccount, ProjectID: projectA, RequestID: "capacity-0142", Destination: "+447000000000", Segments: 1})
	if !errors.Is(err, ErrInsufficient) {
		t.Fatalf("143rd seven-credit send: %v", err)
	}
	// The reservation-aware delivery path is exercised only with a local mock.
	// Real Hormuud adapters do not implement BillingAwareSender.
	dispatchAccount := uuid.New()
	if _, err = db.ExecContext(ctx, `INSERT INTO auth_sms_credit_accounts(id,provider,account_ref,enabled) VALUES($1,'hormuud','dispatch-fixture',true)`, dispatchAccount); err != nil {
		t.Fatal(err)
	}
	if _, err = db.ExecContext(ctx, `INSERT INTO auth_sms_credit_project_limits(account_id,project_id,enabled) VALUES($1,$2,true)`, dispatchAccount, projectA); err != nil {
		t.Fatal(err)
	}
	if _, err = db.ExecContext(ctx, `INSERT INTO auth_sms_credit_packages(account_id,purchased_credits,purchase_minor_units,currency,purchased_at,expires_at) VALUES($1,100,150,'USD',$2,$3)`, dispatchAccount, now.Add(-time.Hour), now.Add(90*24*time.Hour)); err != nil {
		t.Fatal(err)
	}
	if _, err = db.ExecContext(ctx, `INSERT INTO auth_sms_credit_tariffs(account_id,destination_prefix,tariff_version,credits_per_segment,enabled) VALUES($1,'+252','approved-dispatch-fixture',1,true)`, dispatchAccount); err != nil {
		t.Fatal(err)
	}
	request := func(id string) Request {
		return Request{AccountID: dispatchAccount, ProjectID: projectA, RequestID: id, Destination: "+252615000009", Segments: 1}
	}
	mock := &mockBillingSender{result: DeliveryResult{Class: DeliveryConfirmedBillable, ProviderRef: "mock-confirmed"}}
	dispatcher := Dispatcher{Store: s, Sender: mock}
	noTariff := request("dispatch-no-tariff-000")
	noTariff.Destination = "+18005550123"
	if _, err = dispatcher.Dispatch(ctx, noTariff, "mock body"); !errors.Is(err, ErrNoTariff) || mock.calls != 0 {
		t.Fatalf("no tariff reached provider: %v calls=%d", err, mock.calls)
	}
	wrongProject := request("dispatch-other-project")
	wrongProject.ProjectID = uuid.New()
	if _, err = dispatcher.Dispatch(ctx, wrongProject, "mock body"); !errors.Is(err, ErrNotReady) || mock.calls != 0 {
		t.Fatalf("unapproved project reached provider: %v calls=%d", err, mock.calls)
	}
	confirmed, err := dispatcher.Dispatch(ctx, request("dispatch-confirmed-001"), "mock body")
	if err != nil || confirmed == nil || mock.calls != 1 {
		t.Fatalf("reserved mock send: %+v %v calls=%d", confirmed, err, mock.calls)
	}
	if _, err = dispatcher.Dispatch(ctx, request("dispatch-confirmed-001"), "mock body"); !errors.Is(err, ErrDuplicateDispatch) || mock.calls != 1 {
		t.Fatalf("duplicate paid send: %v calls=%d", err, mock.calls)
	}
	mock.result, mock.err = DeliveryResult{Class: DeliveryUnknown}, errors.New("mock network timeout")
	if _, err = dispatcher.Dispatch(ctx, request("dispatch-unknown-002"), "mock body"); err == nil || mock.calls != 2 {
		t.Fatalf("timeout not held: %v calls=%d", err, mock.calls)
	}
	if _, err = dispatcher.Dispatch(ctx, request("dispatch-unknown-002"), "mock body"); !errors.Is(err, ErrDuplicateDispatch) || mock.calls != 2 {
		t.Fatalf("timeout retried: %v calls=%d", err, mock.calls)
	}
	mock.result, mock.err = DeliveryResult{Class: DeliveryDefinitiveNonBillable}, errors.New("mock definitive rejection")
	if _, err = dispatcher.Dispatch(ctx, request("dispatch-rejected-003"), "mock body"); err == nil || mock.calls != 3 {
		t.Fatalf("definitive failure: %v calls=%d", err, mock.calls)
	}
	unsent, err := (Dispatcher{Store: s}).Dispatch(ctx, request("dispatch-unsent-004"), "mock body")
	if !errors.Is(err, ErrNotReady) || unsent == nil || mock.calls != 3 {
		t.Fatalf("nil sender bypass: %v calls=%d", err, mock.calls)
	}
	crashReq := request("dispatch-crash-005")
	if _, err = s.Reserve(ctx, crashReq); err != nil {
		t.Fatal(err)
	}
	if _, err = dispatcher.Dispatch(ctx, crashReq, "mock body"); !errors.Is(err, ErrDuplicateDispatch) || mock.calls != 3 {
		t.Fatalf("crash retry sent: %v calls=%d", err, mock.calls)
	}
	var confirmedCount, uncertainCount, releasedCount int
	if err = db.QueryRowContext(ctx, `SELECT count(*) FILTER (WHERE state='confirmed'),count(*) FILTER (WHERE state='uncertain'),count(*) FILTER (WHERE state='released') FROM auth_sms_credit_reservations WHERE account_id=$1`, dispatchAccount).Scan(&confirmedCount, &uncertainCount, &releasedCount); err != nil {
		t.Fatal(err)
	}
	if confirmedCount != 1 || uncertainCount != 2 || releasedCount != 2 {
		t.Fatalf("mock accounting confirmed=%d uncertain=%d released=%d", confirmedCount, uncertainCount, releasedCount)
	}
}

type mockBillingSender struct {
	result DeliveryResult
	err    error
	calls  int
}

func (m *mockBillingSender) Send(_ context.Context, _, _, _ string) (DeliveryResult, error) {
	m.calls++
	return m.result, m.err
}

// Test-only fixture boundary: never accept TCP, credentials, aliases, query
// overrides or a reused mission database. Allocation freshness is owned by the
// caller's create-without-reuse harness; the original prefix is retained.
func creditStoreWorkspaceDSN(raw string) (*url.URL, error) {
	u, err := url.Parse(raw)
	if err != nil {
		return nil, fmt.Errorf("invalid workspace fixture URL")
	}
	q, err := url.ParseQuery(u.RawQuery)
	if err != nil || u.Scheme != "postgres" || u.Host != "" || u.User != nil || u.Fragment != "" || !regexp.MustCompile(`^/superso_credit_test_[0-9a-f]{32}$`).MatchString(u.Path) || q.Get("host") != "/Users/abdullahi/Desktop/superso_live/.run/p10/socket" || q.Get("port") != "55510" || q.Get("user") != "postgres" || q.Get("sslmode") != "disable" {
		return nil, fmt.Errorf("expected disposable workspace fixture")
	}
	for key, values := range q {
		if len(values) != 1 || (key != "host" && key != "port" && key != "user" && key != "sslmode") {
			return nil, fmt.Errorf("invalid workspace fixture options")
		}
	}
	return u, nil
}
func creditStoreWorkspaceServer(t *testing.T, db *database.DB, expected string) {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	var name, user, port, sockets string
	var unix bool
	err := db.QueryRowContext(ctx, `SELECT current_database(),current_user,inet_server_addr() IS NULL,current_setting('port'),current_setting('unix_socket_directories')`).Scan(&name, &user, &unix, &port, &sockets)
	if err != nil || name != expected || user != "postgres" || !unix || port != "55510" || sockets != "/Users/abdullahi/Desktop/superso_live/.run/p10/socket" {
		db.Close()
		t.Fatal("refusing unqualified workspace fixture server")
	}
}
func TestCreditStoreWorkspaceFixtureDSNGuard(t *testing.T) {
	valid := "postgres:///superso_credit_test_" + strings.Repeat("a", 32) + "?host=%2FUsers%2Fabdullahi%2FDesktop%2Fsuperso_live%2F.run%2Fp10%2Fsocket&port=55510&user=postgres&sslmode=disable"
	if u, err := creditStoreWorkspaceDSN(valid); err != nil || u == nil {
		t.Fatal("owned workspace fixture rejected")
	}
	for _, raw := range []string{
		"",
		strings.Replace(valid, "postgres:///", "postgres://localhost/", 1),
		strings.Replace(valid, "postgres:///", "postgres://postgres@/", 1),
		strings.Replace(valid, "postgres:", "postgresql:", 1),
		strings.Replace(valid, "%2FUsers%2Fabdullahi%2FDesktop%2Fsuperso_live%2F.run%2Fp10%2Fsocket", "%2Ftmp", 1),
		strings.Replace(valid, "superso_credit_test_", "not_owned_", 1),
		strings.Replace(valid, strings.Repeat("a", 32), strings.Repeat("a", 31), 1),
		strings.Replace(valid, strings.Repeat("a", 32), strings.Repeat("A", 32), 1),
		strings.Replace(valid, "&port=55510", "", 1),
		strings.Replace(valid, "port=55510", "port=5432", 1),
		strings.Replace(valid, "user=postgres", "user=other", 1),
		strings.Replace(valid, "sslmode=disable", "sslmode=require", 1),
		valid + "&host=%2Ftmp",
		valid + "&user=postgres",
		valid + "&search_path=public",
		valid + "#fragment",
		valid + "&bad=%ZZ",
		valid + "&bad=x;y",
	} {
		if _, err := creditStoreWorkspaceDSN(raw); err == nil {
			t.Fatal("unsafe fixture URL accepted")
		}
	}
}
