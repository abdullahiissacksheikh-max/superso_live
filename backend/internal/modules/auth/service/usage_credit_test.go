package service

import (
	"context"
	"errors"
	"net/url"
	"os"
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
	u, err := url.Parse(dsn)
	if err != nil || u.Host != "" || u.Query().Get("host") != "/tmp" || !strings.HasPrefix(u.Path, "/superso_credit_usage_test_") {
		t.Fatal("expected disposable local database")
	}
	db, err := database.Connect(dsn)
	if err != nil {
		t.Fatal(err)
	}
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
