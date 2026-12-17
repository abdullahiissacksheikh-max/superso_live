package credit

import (
	"context"
	"fmt"
	"net/url"
	"os"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"superso.io/core/internal/database"
	authMigrations "superso.io/core/internal/modules/auth/migrations"
)

// Disposable local PostgreSQL only.
func TestLedgerSurvivesProjectDeletionPostgres(t *testing.T) {
	dsn := os.Getenv("AUTH_LEDGER_TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("AUTH_LEDGER_TEST_DATABASE_URL disposable local database required")
	}
	u, err := creditLedgerWorkspaceDSN(dsn)
	if err != nil {
		t.Fatal("expected disposable local database")
	}
	db, err := database.Connect(dsn)
	if err != nil {
		t.Fatal(err)
	}
	creditLedgerWorkspaceServer(t, db, strings.TrimPrefix(u.Path, "/"))
	defer db.Close()
	ctx := context.Background()
	exec := func(q string, args ...any) {
		t.Helper()
		if _, err := db.ExecContext(ctx, q, args...); err != nil {
			t.Fatal(err)
		}
	}
	exec(`CREATE TABLE projects(id UUID PRIMARY KEY)`)
	for _, m := range authMigrations.All {
		if m.Name == "auth_016_sms_credit_ledger" || m.Name == "auth_021_sms_ledger_survives_project_deletion" {
			exec(m.SQL)
		}
	}
	project, account, pkg, reservation := uuid.New(), uuid.New(), uuid.New(), uuid.New()
	exec(`INSERT INTO projects(id) VALUES($1)`, project)
	exec(`INSERT INTO auth_sms_credit_accounts(id,provider,account_ref) VALUES($1,'hormuud','retention')`, account)
	exec(`INSERT INTO auth_sms_credit_packages(id,account_id,purchased_credits,purchase_minor_units,currency,purchased_at,expires_at)
		VALUES($1,$2,1000,1500,'USD',NOW(),NOW()+INTERVAL '90 days')`, pkg, account)
	insert := `INSERT INTO auth_sms_credit_reservations(id,account_id,project_id,package_id,request_id,destination_digest,tariff_version,segments,credits,state)
		VALUES($1,$2,$3,$4,$5,decode(repeat('00',32),'hex'),'v1',1,7,'confirmed')`
	exec(insert, reservation, account, project, pkg, "retention-0001")
	exec(`DELETE FROM projects WHERE id=$1`, project)
	var kept uuid.UUID
	var credits int
	if err := db.QueryRowContext(ctx, `SELECT project_id,credits FROM auth_sms_credit_reservations WHERE id=$1`, reservation).Scan(&kept, &credits); err != nil || kept != project || credits != 7 {
		t.Fatalf("ledger row not preserved: %v %v %v", kept, credits, err)
	}
	if _, err := db.ExecContext(ctx, insert, uuid.New(), account, project, pkg, "retention-0002"); err == nil {
		t.Fatal("reservation accepted for a deleted project")
	}
}

// Test-only fixture boundary: never accept TCP, credentials, aliases, query
// overrides or a reused mission database. Allocation freshness is owned by the
// caller's create-without-reuse harness; the original prefix is retained.
func creditLedgerWorkspaceDSN(raw string) (*url.URL, error) {
	u, err := url.Parse(raw)
	if err != nil {
		return nil, fmt.Errorf("invalid workspace fixture URL")
	}
	q, err := url.ParseQuery(u.RawQuery)
	if err != nil || u.Scheme != "postgres" || u.Host != "" || u.User != nil || u.Fragment != "" || !regexp.MustCompile(`^/superso_ledger_test_[0-9a-f]{32}$`).MatchString(u.Path) || q.Get("host") != "/Users/abdullahi/Desktop/superso_live/.run/p10/socket" || q.Get("port") != "55510" || q.Get("user") != "postgres" || q.Get("sslmode") != "disable" {
		return nil, fmt.Errorf("expected disposable workspace fixture")
	}
	for key, values := range q {
		if len(values) != 1 || (key != "host" && key != "port" && key != "user" && key != "sslmode") {
			return nil, fmt.Errorf("invalid workspace fixture options")
		}
	}
	return u, nil
}
func creditLedgerWorkspaceServer(t *testing.T, db *database.DB, expected string) {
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
func TestCreditLedgerWorkspaceFixtureDSNGuard(t *testing.T) {
	valid := "postgres:///superso_ledger_test_" + strings.Repeat("a", 32) + "?host=%2FUsers%2Fabdullahi%2FDesktop%2Fsuperso_live%2F.run%2Fp10%2Fsocket&port=55510&user=postgres&sslmode=disable"
	if u, err := creditLedgerWorkspaceDSN(valid); err != nil || u == nil {
		t.Fatal("owned workspace fixture rejected")
	}
	for _, raw := range []string{
		"",
		strings.Replace(valid, "postgres:///", "postgres://localhost/", 1),
		strings.Replace(valid, "postgres:///", "postgres://postgres@/", 1),
		strings.Replace(valid, "postgres:", "postgresql:", 1),
		strings.Replace(valid, "%2FUsers%2Fabdullahi%2FDesktop%2Fsuperso_live%2F.run%2Fp10%2Fsocket", "%2Ftmp", 1),
		strings.Replace(valid, "superso_ledger_test_", "not_owned_", 1),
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
		if _, err := creditLedgerWorkspaceDSN(raw); err == nil {
			t.Fatal("unsafe fixture URL accepted")
		}
	}
}
