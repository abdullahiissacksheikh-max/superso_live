package service

import (
	"context"
	"errors"
	"fmt"
	"net/url"
	"os"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"superso.io/core/internal/database"
	"superso.io/core/internal/migrations"
	authErrors "superso.io/core/internal/modules/auth/errors"
	authMigrations "superso.io/core/internal/modules/auth/migrations"
	projectModel "superso.io/core/internal/modules/project/model"
	projectRepo "superso.io/core/internal/modules/project/repository"
)

type deniedCreditProjectRepo struct{ projectRepo.ProjectRepository }

func (deniedCreditProjectRepo) FindByID(_ context.Context, id, developer uuid.UUID) (*projectModel.Project, error) {
	return &projectModel.Project{ID: id, DeveloperID: uuid.New()}, nil
}

func TestProjectCreditUsagePostgres(t *testing.T) {
	dsn := os.Getenv("AUTH_CREDIT_USAGE_TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("AUTH_CREDIT_USAGE_TEST_DATABASE_URL disposable local database required")
	}
	u, err := authUsageCreditWorkspaceDSN(dsn)
	if err != nil {
		t.Fatal("expected disposable local database")
	}
	db, err := database.Connect(dsn)
	if err != nil {
		t.Fatal(err)
	}
	authUsageCreditWorkspaceServer(t, db, strings.TrimPrefix(u.Path, "/"))
	defer db.Close()
	ctx := context.Background()
	if _, err = db.ExecContext(ctx, `CREATE TABLE projects(id UUID PRIMARY KEY)`); err != nil {
		t.Fatal(err)
	}
	if err = migrations.NewRunner(db).Run(ctx, []migrations.Migration{authMigrations.All[15]}); err != nil {
		t.Fatal(err)
	}
	owner, a, b, account, pack := uuid.New(), uuid.New(), uuid.New(), uuid.New(), uuid.New()
	for _, p := range []uuid.UUID{a, b} {
		if _, err = db.ExecContext(ctx, `INSERT INTO projects(id) VALUES($1)`, p); err != nil {
			t.Fatal(err)
		}
	}
	svc := NewUsageService(db, newProjectOwnershipChecker(templateOwnerRepo{}))
	empty, err := svc.GetCreditUsage(ctx, a, owner)
	if err != nil || empty.Configured || len(empty.Accounts) != 0 || empty.SendReady {
		t.Fatalf("unconfigured: %+v %v", empty, err)
	}
	_, err = db.ExecContext(ctx, `INSERT INTO auth_sms_credit_accounts(id,provider,account_ref,enabled) VALUES($1,'hormuud','shared-fixture',true)`, account)
	if err != nil {
		t.Fatal(err)
	}
	for _, p := range []uuid.UUID{a, b} {
		if _, err = db.ExecContext(ctx, `INSERT INTO auth_sms_credit_project_limits(account_id,project_id,enabled,day_cap) VALUES($1,$2,true,100)`, account, p); err != nil {
			t.Fatal(err)
		}
	}
	now := time.Now().UTC()
	_, err = db.ExecContext(ctx, `INSERT INTO auth_sms_credit_packages(id,account_id,purchased_credits,purchase_minor_units,currency,purchased_at,expires_at) VALUES($1,$2,1000,1500,'USD',$3,$4)`, pack, account, now.Add(-time.Hour), now.Add(24*time.Hour))
	if err != nil {
		t.Fatal(err)
	}
	_, err = db.ExecContext(ctx, `INSERT INTO auth_sms_credit_reservations(account_id,project_id,package_id,request_id,destination_digest,tariff_version,segments,credits,state,created_at) VALUES($1,$2,$3,'fixture-request-0001',decode(repeat('ab',32),'hex'),'v1',1,7,'confirmed',$4)`, account, a, pack, now)
	if err != nil {
		t.Fatal(err)
	}
	usageA, err := svc.GetCreditUsage(ctx, a, owner)
	if err != nil || !usageA.Configured || len(usageA.Accounts) != 1 || usageA.Accounts[0].ProjectConfirmedCredits != 7 || !usageA.Accounts[0].SharedAccount || usageA.Accounts[0].ProjectDailyUsedCredits != 7 || usageA.SendReady {
		t.Fatalf("owner A usage: %+v %v", usageA, err)
	}
	usageB, err := svc.GetCreditUsage(ctx, b, owner)
	if err != nil || !usageB.Configured || len(usageB.Accounts) != 1 || usageB.Accounts[0].ProjectConfirmedCredits != 0 || usageB.Accounts[0].ProjectDailyUsedCredits != 0 {
		t.Fatalf("cross-project leak: %+v %v", usageB, err)
	}
	denied := NewUsageService(db, newProjectOwnershipChecker(deniedCreditProjectRepo{}))
	if _, err = denied.GetCreditUsage(ctx, a, owner); !errors.Is(err, authErrors.ErrNotProjectOwner) {
		t.Fatalf("nonowner admitted: %v", err)
	}
}

// Test-only fixture boundary: never accept TCP, credentials, aliases, query
// overrides or a reused mission database. Allocation freshness is owned by the
// caller's create-without-reuse harness; the original prefix is retained.
func authUsageCreditWorkspaceDSN(raw string) (*url.URL, error) {
	u, err := url.Parse(raw)
	if err != nil {
		return nil, fmt.Errorf("invalid workspace fixture URL")
	}
	q, err := url.ParseQuery(u.RawQuery)
	if err != nil || u.Scheme != "postgres" || u.Host != "" || u.User != nil || u.Fragment != "" || !regexp.MustCompile(`^/superso_credit_usage_test_[0-9a-f]{32}$`).MatchString(u.Path) || q.Get("host") != "/Users/abdullahi/Desktop/superso_live/.run/p10/socket" || q.Get("port") != "55510" || q.Get("user") != "postgres" || q.Get("sslmode") != "disable" {
		return nil, fmt.Errorf("expected disposable workspace fixture")
	}
	for key, values := range q {
		if len(values) != 1 || (key != "host" && key != "port" && key != "user" && key != "sslmode") {
			return nil, fmt.Errorf("invalid workspace fixture options")
		}
	}
	return u, nil
}
func authUsageCreditWorkspaceServer(t *testing.T, db *database.DB, expected string) {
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
func TestAuthUsageCreditWorkspaceFixtureDSNGuard(t *testing.T) {
	valid := "postgres:///superso_credit_usage_test_" + strings.Repeat("a", 32) + "?host=%2FUsers%2Fabdullahi%2FDesktop%2Fsuperso_live%2F.run%2Fp10%2Fsocket&port=55510&user=postgres&sslmode=disable"
	if u, err := authUsageCreditWorkspaceDSN(valid); err != nil || u == nil {
		t.Fatal("owned workspace fixture rejected")
	}
	for _, raw := range []string{
		"",
		strings.Replace(valid, "postgres:///", "postgres://localhost/", 1),
		strings.Replace(valid, "postgres:///", "postgres://postgres@/", 1),
		strings.Replace(valid, "postgres:", "postgresql:", 1),
		strings.Replace(valid, "%2FUsers%2Fabdullahi%2FDesktop%2Fsuperso_live%2F.run%2Fp10%2Fsocket", "%2Ftmp", 1),
		strings.Replace(valid, "superso_credit_usage_test_", "not_owned_", 1),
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
		if _, err := authUsageCreditWorkspaceDSN(raw); err == nil {
			t.Fatal("unsafe fixture URL accepted")
		}
	}
}
