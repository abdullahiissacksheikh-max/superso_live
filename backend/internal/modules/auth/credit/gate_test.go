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
	"sync/atomic"
	"testing"
	"time"

	"github.com/google/uuid"
	"superso.io/core/internal/database"
	"superso.io/core/internal/migrations"
	authMigrations "superso.io/core/internal/modules/auth/migrations"
)

// gateDB creates an isolated schema inside the disposable ledger database.
func gateDB(t *testing.T) (*database.DB, string) {
	t.Helper()
	dsn := os.Getenv("AUTH_CREDIT_TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("AUTH_CREDIT_TEST_DATABASE_URL disposable local database required")
	}
	u, err := creditGateWorkspaceDSN(dsn)
	if err != nil {
		t.Fatal("expected disposable local database")
	}
	schema := "gate_" + strings.ReplaceAll(uuid.NewString(), "-", "")
	admin, err := database.Connect(dsn)
	if err != nil {
		t.Fatal(err)
	}
	creditGateWorkspaceServer(t, admin, strings.TrimPrefix(u.Path, "/"))
	t.Cleanup(func() { admin.Close() })
	if _, err = admin.Exec(`CREATE SCHEMA ` + schema); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _, _ = admin.Exec(`DROP SCHEMA ` + schema + ` CASCADE`) })
	q := u.Query()
	q.Set("search_path", schema+",public")
	u.RawQuery = q.Encode()
	scoped := "postgres://" + u.Path + "?" + u.RawQuery
	db, err := database.Connect(scoped)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	for _, q := range []string{
		`CREATE TABLE projects(id UUID PRIMARY KEY)`,
		`CREATE TABLE auth_integrations(id UUID PRIMARY KEY,project_id UUID,provider TEXT,type TEXT,enabled BOOLEAN)`,
		`CREATE TABLE auth_provider_configs(project_id UUID,provider TEXT,is_enabled BOOLEAN)`,
		`CREATE TABLE notification_settings(project_id UUID,sms_enabled BOOLEAN)`,
	} {
		if _, err = db.Exec(q); err != nil {
			t.Fatal(err)
		}
	}
	var apply []migrations.Migration
	for _, m := range authMigrations.All {
		switch m.Name {
		case "auth_016_sms_credit_ledger", "auth_021_sms_ledger_survives_project_deletion", "auth_023_sms_dispatch_limits":
			apply = append(apply, m)
		}
	}
	if len(apply) != 3 {
		t.Fatalf("migrations: %d", len(apply))
	}
	if err = migrations.NewRunner(db).Run(context.Background(), apply); err != nil {
		t.Fatal(err)
	}
	return db, scoped
}

func mustExec(t *testing.T, db *database.DB, q string, args ...any) {
	t.Helper()
	if _, err := db.Exec(q, args...); err != nil {
		t.Fatal(err)
	}
}

func smsProject(t *testing.T, db *database.DB) DispatchRequest {
	t.Helper()
	r := DispatchRequest{ProjectID: uuid.New(), IntegrationID: uuid.New(), Provider: "africastalking", Source: "otp_sms", Destination: "+252615000000"}
	mustExec(t, db, `INSERT INTO projects(id) VALUES($1)`, r.ProjectID)
	mustExec(t, db, `INSERT INTO auth_integrations VALUES($1,$2,'africastalking','sms',true)`, r.IntegrationID, r.ProjectID)
	return r
}

func reasonOf(err error) string {
	var b *BlockedError
	if errors.As(err, &b) && errors.Is(err, ErrDispatchBlocked) {
		return b.Reason
	}
	return ""
}

func TestDispatchGatePostgres(t *testing.T) {
	db, dsn := gateDB(t)
	ctx := context.Background()
	gate, m, actor := NewGate(db), NewManager(db), uuid.New()
	expect := func(r DispatchRequest, want string) {
		t.Helper()
		a, err := gate.Admit(ctx, r)
		if want == "" {
			if err != nil {
				t.Fatalf("refused: %v", err)
			}
			a.Finish(ctx, OutcomeAccepted, "")
		} else if reasonOf(err) != want {
			t.Fatalf("want %s got %v", want, err)
		}
	}

	r := smsProject(t, db)
	legacy := r
	legacy.Destination = "0615000000"
	expect(legacy, "") // default caps: a national number is still admitted
	mustExec(t, db, `INSERT INTO auth_provider_configs VALUES($1,'phone',false)`, r.ProjectID)
	expect(r, BlockProviderDisabled)
	welcome := r
	welcome.Source = "welcome_sms"
	expect(welcome, "")
	mustExec(t, db, `INSERT INTO notification_settings VALUES($1,false)`, r.ProjectID)
	note := r
	note.Source = SourceNotification
	expect(note, BlockChannelDisabled)
	mustExec(t, db, `UPDATE auth_integrations SET enabled=false WHERE id=$1`, r.IntegrationID)
	expect(welcome, BlockIntegrationDisabled)
	foreign := smsProject(t, db)
	foreign.ProjectID = r.ProjectID
	expect(foreign, BlockIntegrationDisabled)

	// Destination rules and hard stop.
	r = smsProject(t, db)
	if _, err := m.PutLimits(ctx, r.ProjectID, actor, Limits{AllowedPrefixes: []string{"+252"}}); err != nil {
		t.Fatal(err)
	}
	expect(r, "")
	for _, d := range []string{"+254700000000", "0615000000", "+252615000000,+252615000001"} {
		x := r
		x.Destination = d
		expect(x, BlockDestination)
	}
	if _, err := m.PutLimits(ctx, r.ProjectID, actor, Limits{HardStop: true}); err != nil {
		t.Fatal(err)
	}
	expect(r, BlockHardStop)

	// Windows: an old send leaves the hour window but stays in the day window.
	r = smsProject(t, db)
	one, two := int64(1), int64(2)
	mustExec(t, db, `INSERT INTO auth_sms_dispatch_events(project_id,provider,source,outcome,created_at) VALUES($1,'africastalking','otp_sms','accepted',NOW()-INTERVAL '2 hours')`, r.ProjectID)
	if _, err := m.PutLimits(ctx, r.ProjectID, actor, Limits{HourCap: &one, DayCap: &two}); err != nil {
		t.Fatal(err)
	}
	expect(r, "")
	expect(r, BlockDayCap)
	if _, err := m.PutLimits(ctx, r.ProjectID, actor, Limits{HourCap: &one}); err != nil {
		t.Fatal(err)
	}
	expect(r, BlockHourCap)
	if _, err := m.PutLimits(ctx, r.ProjectID, actor, Limits{MonthCap: &two}); err != nil {
		t.Fatal(err)
	}
	expect(r, BlockMonthCap)

	// Concurrency across two independent connection pools ("instances").
	r = smsProject(t, db)
	five := int64(5)
	if _, err := m.PutLimits(ctx, r.ProjectID, actor, Limits{HourCap: &five}); err != nil {
		t.Fatal(err)
	}
	second, err := database.Connect(dsn)
	if err != nil {
		t.Fatal(err)
	}
	defer second.Close()
	gates := []*Gate{gate, NewGate(second)}
	var admitted atomic.Int64
	var wg sync.WaitGroup
	for i := 0; i < 40; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			c, cancel := context.WithTimeout(ctx, 30*time.Second)
			defer cancel()
			if _, err := gates[i%2].Admit(c, r); err == nil {
				admitted.Add(1)
			}
		}(i)
	}
	wg.Wait()
	if admitted.Load() != 5 {
		t.Fatalf("admitted %d of cap 5", admitted.Load())
	}

	// Accounting unavailable: fail closed, with or without limits.
	free := smsProject(t, db)
	mustExec(t, db, `ALTER TABLE auth_sms_dispatch_limits RENAME TO gone`)
	expect(free, BlockUnavailable)
	mustExec(t, db, `ALTER TABLE gone RENAME TO auth_sms_dispatch_limits`)
	mustExec(t, db, `ALTER TABLE auth_sms_dispatch_events RENAME TO gone_events`)
	expect(r, BlockUnavailable)
	expect(free, BlockUnavailable) // no unmetered paid sends during accounting failure
	if _, err := (*Gate)(nil).Admit(ctx, free); reasonOf(err) != BlockUnavailable {
		t.Fatalf("nil gate: %v", err)
	}
}

func TestCreditManagementIsolationPostgres(t *testing.T) {
	db, _ := gateDB(t)
	ctx := context.Background()
	m, actor := NewManager(db), uuid.New()
	a, b := smsProject(t, db).ProjectID, smsProject(t, db).ProjectID
	created, err := m.CreateAccount(ctx, a, actor, NewAccount{AccountRef: "main", Currency: "USD", AccountSettings: AccountSettings{Enabled: true}})
	if err != nil {
		t.Fatal(err)
	}
	id := created.Account.ID
	if created.Account.AccountRef != "main" || created.SendReady {
		t.Fatalf("created: %+v", created)
	}
	if _, err = m.CreateAccount(ctx, a, actor, NewAccount{AccountRef: "main", Currency: "USD"}); !errors.Is(err, ErrAccountExists) {
		t.Fatal(err)
	}
	if _, err = m.CreateAccount(ctx, b, actor, NewAccount{AccountRef: "main", Currency: "USD"}); err != nil {
		t.Fatalf("reference leaked across projects: %v", err)
	}
	now := time.Now().UTC()
	pack := Package{PurchasedCredits: 1000, PurchaseMinorUnits: 1500, Currency: "USD", PurchasedAt: now.Add(-time.Hour), ExpiresAt: now.Add(90 * 24 * time.Hour), SourceNote: "invoice-1"}
	tariff := Tariff{DestinationPrefix: "+252", TariffVersion: "v1", CreditsPerSegment: 1, Enabled: true}
	rec := Reconciliation{ProviderConfirmedBalance: 990, ObservedAt: now, SourceNote: "portal"}
	denied := func(project uuid.UUID, account uuid.UUID) {
		t.Helper()
		for i, err := range []error{
			second(m.GetAccount(ctx, project, account)),
			second(m.UpdateAccount(ctx, project, actor, account, AccountSettings{})),
			second(m.AddPackage(ctx, project, actor, account, pack)),
			second(m.PutTariff(ctx, project, actor, account, tariff)),
			second(m.Reconcile(ctx, project, actor, account, rec)),
		} {
			if !errors.Is(err, ErrAccountNotFound) {
				t.Fatalf("operation %d crossed projects: %v", i, err)
			}
		}
	}
	denied(b, id)
	if list, err := m.ListAccounts(ctx, b); err != nil || len(list) != 1 || list[0].ID == id {
		t.Fatalf("list leak: %+v %v", list, err)
	}
	if _, err = m.AddPackage(ctx, a, actor, id, pack); err != nil {
		t.Fatal(err)
	}
	if _, err = m.AddPackage(ctx, a, actor, id, pack); !errors.Is(err, ErrDuplicatePackage) {
		t.Fatal(err)
	}
	if _, err = m.PutTariff(ctx, a, actor, id, tariff); err != nil {
		t.Fatal(err)
	}
	tariff.TariffVersion, tariff.CreditsPerSegment = "v2", 2
	if _, err = m.PutTariff(ctx, a, actor, id, tariff); err != nil {
		t.Fatal(err)
	}
	detail, err := m.Reconcile(ctx, a, actor, id, rec)
	if err != nil {
		t.Fatal(err)
	}
	enabled := 0
	for _, x := range detail.Tariffs {
		if x.Enabled {
			enabled++
		}
	}
	if detail.Balance.Available != 1000 || *detail.Balance.ProviderConfirmedBalance != 990 || enabled != 1 || len(detail.Packages) != 1 {
		t.Fatalf("detail: %+v", detail)
	}
	var audits int
	if err = db.QueryRow(`SELECT COUNT(*) FROM auth_sms_audit WHERE project_id=$1`, a).Scan(&audits); err != nil || audits != 5 {
		t.Fatalf("audits %d %v", audits, err)
	}
	// Shared or platform-provisioned accounts are never manageable.
	mustExec(t, db, `INSERT INTO auth_sms_credit_project_limits(account_id,project_id,enabled) VALUES($1,$2,true)`, id, b)
	denied(a, id)
	denied(b, id)
	legacy := uuid.New()
	mustExec(t, db, `INSERT INTO auth_sms_credit_accounts(id,provider,account_ref) VALUES($1,'hormuud','legacy')`, legacy)
	mustExec(t, db, `INSERT INTO auth_sms_credit_project_limits(account_id,project_id,enabled) VALUES($1,$2,true)`, legacy, a)
	denied(a, legacy)
}

func second[T any](_ T, err error) error { return err }

// Test-only fixture boundary: never accept TCP, credentials, aliases, query
// overrides or a reused mission database. Allocation freshness is owned by the
// caller's create-without-reuse harness; the original prefix is retained.
func creditGateWorkspaceDSN(raw string) (*url.URL, error) {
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
func creditGateWorkspaceServer(t *testing.T, db *database.DB, expected string) {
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
func TestCreditGateWorkspaceFixtureDSNGuard(t *testing.T) {
	valid := "postgres:///superso_credit_test_" + strings.Repeat("a", 32) + "?host=%2FUsers%2Fabdullahi%2FDesktop%2Fsuperso_live%2F.run%2Fp10%2Fsocket&port=55510&user=postgres&sslmode=disable"
	if u, err := creditGateWorkspaceDSN(valid); err != nil || u == nil {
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
		if _, err := creditGateWorkspaceDSN(raw); err == nil {
			t.Fatal("unsafe fixture URL accepted")
		}
	}
}
