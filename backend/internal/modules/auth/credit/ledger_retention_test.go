package credit

import (
	"context"
	"net/url"
	"os"
	"strings"
	"testing"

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
	u, err := url.Parse(dsn)
	if err != nil || u.Host != "" || u.Query().Get("host") != "/tmp" || !strings.HasPrefix(u.Path, "/superso_ledger_test_") {
		t.Fatal("expected disposable local database")
	}
	db, err := database.Connect(dsn)
	if err != nil {
		t.Fatal(err)
	}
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
