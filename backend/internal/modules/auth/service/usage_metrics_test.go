package service

import (
	"context"
	"errors"
	"net/url"
	"os"
	"strings"
	"testing"

	"github.com/google/uuid"
	"superso.io/core/internal/database"
	"superso.io/core/internal/modules/auth/credit"
	authErrors "superso.io/core/internal/modules/auth/errors"
)

func TestUsageMetricsPostgres(t *testing.T) {
	dsn := os.Getenv("AUTH_CREDIT_USAGE_TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("AUTH_CREDIT_USAGE_TEST_DATABASE_URL disposable local database required")
	}
	u, err := url.Parse(dsn)
	if err != nil || u.Host != "" || u.Query().Get("host") != "/tmp" || !strings.HasPrefix(u.Path, "/superso_credit_usage_test_") {
		t.Fatal("expected disposable local database")
	}
	admin, err := database.Connect(dsn)
	if err != nil {
		t.Fatal(err)
	}
	defer admin.Close()
	schema := "metrics_" + strings.ReplaceAll(uuid.NewString(), "-", "")
	if _, err = admin.Exec(`CREATE SCHEMA ` + schema); err != nil {
		t.Fatal(err)
	}
	defer func() { _, _ = admin.Exec(`DROP SCHEMA ` + schema + ` CASCADE`) }()
	q := u.Query()
	q.Set("search_path", schema)
	db, err := database.Connect("postgres://" + u.Path + "?" + q.Encode())
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	p, other := uuid.New(), uuid.New()
	for _, s := range []string{
		`CREATE TABLE auth_sms_dispatch_events(project_id UUID,provider TEXT,outcome TEXT,reason TEXT NOT NULL DEFAULT '',created_at TIMESTAMPTZ DEFAULT NOW())`,
		`CREATE TABLE message_logs(project_id UUID,provider TEXT,message_type TEXT,status TEXT,created_at TIMESTAMPTZ DEFAULT NOW())`,
		`CREATE TABLE notification_logs(project_id UUID,provider TEXT,channel TEXT,status TEXT,created_at TIMESTAMPTZ DEFAULT NOW())`,
		`CREATE TABLE auth_otps(id UUID,project_id UUID,target TEXT,channel TEXT,purpose TEXT,attempts INT,used_at TIMESTAMPTZ,expires_at TIMESTAMPTZ,created_at TIMESTAMPTZ)`,
	} {
		if _, err = db.Exec(s); err != nil {
			t.Fatal(err)
		}
	}
	for _, id := range []uuid.UUID{p, other} {
		for _, o := range []string{"accepted", "blocked", "failed", "uncertain", "reserved"} {
			if _, err = db.Exec(`INSERT INTO auth_sms_dispatch_events(project_id,provider,outcome) VALUES($1,'africastalking',$2)`, id, o); err != nil {
				t.Fatal(err)
			}
		}
	}
	if _, err = db.Exec(`INSERT INTO message_logs(project_id,provider,message_type,status) VALUES($1,'resend','email','sent')`, p); err != nil {
		t.Fatal(err)
	}
	// One superseded challenge, one verified, one pending.
	for _, s := range []string{
		`INSERT INTO auth_otps VALUES(gen_random_uuid(),$1,'t','sms','phone_login',2,NOW()-INTERVAL '1 minute',NOW()+INTERVAL '5 minutes',NOW()-INTERVAL '2 minutes')`,
		`INSERT INTO auth_otps VALUES(gen_random_uuid(),$1,'t','sms','phone_login',0,NOW(),NOW()+INTERVAL '5 minutes',(SELECT used_at FROM auth_otps LIMIT 1))`,
		`INSERT INTO auth_otps VALUES(gen_random_uuid(),$1,'u','sms','phone_login',1,NULL,NOW()+INTERVAL '5 minutes',NOW()-INTERVAL '1 second')`,
	} {
		if _, err = db.Exec(s, p); err != nil {
			t.Fatal(err)
		}
	}
	ctx := context.Background()
	svc := NewUsageService(db, newProjectOwnershipChecker(templateOwnerRepo{}))
	out, err := svc.GetMetrics(ctx, p, uuid.New(), "")
	if err != nil {
		t.Fatal(err)
	}
	if len(out.Sends) != 2 || out.Sends[0].Channel != "email" || out.Sends[0].Accepted != 1 || out.Sends[1].Accepted != 1 || out.Sends[1].Blocked != 1 || out.Sends[1].Failed != 1 || out.Sends[1].Uncertain != 2 {
		t.Fatalf("sends: %+v", out.Sends)
	}
	if len(out.OTP) != 1 || out.OTP[0].Issued != 3 || out.OTP[0].Verified != 1 || out.OTP[0].Superseded != 1 || out.OTP[0].Pending != 1 || out.OTP[0].FailedAttempts != 3 {
		t.Fatalf("otp: %+v", out.OTP)
	}
	if _, err = svc.GetMetrics(ctx, p, uuid.New(), "1y"); !errors.Is(err, credit.ErrInvalid) {
		t.Fatal(err)
	}
	denied := NewUsageService(db, newProjectOwnershipChecker(deniedCreditProjectRepo{}))
	if _, err = denied.GetMetrics(ctx, p, uuid.New(), "24h"); !errors.Is(err, authErrors.ErrNotProjectOwner) {
		t.Fatalf("metrics cross-owner: %v", err)
	}
	if _, err = denied.SMSAdmin(ctx, p, uuid.New()); !errors.Is(err, authErrors.ErrNotProjectOwner) {
		t.Fatalf("admin cross-owner: %v", err)
	}
}
