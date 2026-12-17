package repository

import (
	"context"
	"encoding/json"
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
	"golang.org/x/crypto/bcrypt"
	"superso.io/core/internal/database"
	"superso.io/core/internal/migrations"
	authMigrations "superso.io/core/internal/modules/auth/migrations"
	authModel "superso.io/core/internal/modules/auth/model"
	extErrors "superso.io/core/internal/modules/extauth/errors"
	"superso.io/core/internal/modules/extauth/model"
)

func TestOTPAdmissionPostgres(t *testing.T) {
	dsn := os.Getenv("AUTH_OTP_TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("AUTH_OTP_TEST_DATABASE_URL disposable local database required")
	}
	u, err := otpAdmissionWorkspaceDSN(dsn)
	if err != nil {
		t.Fatal("expected disposable local database")
	}
	db, err := database.Connect(dsn)
	if err != nil {
		t.Fatal(err)
	}
	otpAdmissionWorkspaceServer(t, db, strings.TrimPrefix(u.Path, "/"))
	defer db.Close()
	ctx := context.Background()
	_, err = db.ExecContext(ctx, `CREATE TABLE projects(id UUID PRIMARY KEY);
CREATE TABLE auth_otps(id UUID PRIMARY KEY, project_id UUID NOT NULL REFERENCES projects(id),user_id UUID,target TEXT NOT NULL,channel TEXT NOT NULL,code_hash TEXT NOT NULL,token_hash TEXT,purpose TEXT NOT NULL,attempts INTEGER NOT NULL DEFAULT 0,expires_at TIMESTAMPTZ NOT NULL,used_at TIMESTAMPTZ,created_at TIMESTAMPTZ NOT NULL,ip TEXT,fingerprint TEXT);
CREATE TABLE auth_otp_policy(project_id UUID PRIMARY KEY REFERENCES projects(id),min_resend_interval_seconds INTEGER NOT NULL,max_per_minute INTEGER NOT NULL DEFAULT 3,max_per_hour INTEGER NOT NULL,max_per_day INTEGER NOT NULL,max_per_ip_per_hour INTEGER NOT NULL,max_per_email_per_hour INTEGER NOT NULL,max_per_phone_per_hour INTEGER NOT NULL,max_per_device_per_hour INTEGER NOT NULL)`)
	if err != nil {
		t.Fatal(err)
	}
	if err = migrations.NewRunner(db).Run(ctx, []migrations.Migration{authMigrations.All[14]}); err != nil {
		t.Fatal(err)
	}
	if err = migrations.NewRunner(db).Run(ctx, []migrations.Migration{authMigrations.All[17]}); err != nil {
		t.Fatal(err)
	}
	project := uuid.New()
	_, err = db.ExecContext(ctx, `INSERT INTO projects(id) VALUES($1)`, project)
	if err != nil {
		t.Fatal(err)
	}
	_, err = db.ExecContext(ctx, `INSERT INTO auth_otp_policy(project_id,min_resend_interval_seconds,max_per_hour,max_per_day,max_per_ip_per_hour,max_per_email_per_hour,max_per_phone_per_hour,max_per_device_per_hour) VALUES($1,60,2,2,10,2,2,10)`, project)
	if err != nil {
		t.Fatal(err)
	}
	r := NewOTPRepository(db)
	create := func(purpose model.OTPPurpose, target, ip string) (*model.AuthOTP, string, error) {
		return r.Create(ctx, project, nil, target, model.OTPChannelSMS, purpose, authModel.OTPFormatNumeric, 6, 5*time.Minute, ip, "")
	}
	var wg sync.WaitGroup
	results := make(chan error, 10)
	var first *model.AuthOTP
	var code string
	var mu sync.Mutex
	for i := 0; i < 10; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			o, c, e := create(model.OTPPurposePhoneLogin, "+252615000001", "192.0.2.1")
			if e == nil {
				mu.Lock()
				first = o
				code = c
				mu.Unlock()
			}
			results <- e
		}()
	}
	wg.Wait()
	close(results)
	allowed, blocked := 0, 0
	for e := range results {
		if e == nil {
			allowed++
		} else if ae, ok := extErrors.IsAuthError(e); ok && ae.Code == extErrors.CodeOTPCooldown {
			blocked++
		} else {
			t.Fatalf("unexpected admission result: %v", e)
		}
	}
	if allowed != 1 || blocked != 9 {
		t.Fatalf("race allowed=%d blocked=%d", allowed, blocked)
	}
	if err = bcrypt.CompareHashAndPassword([]byte(first.CodeHash), []byte(code)); err != nil {
		t.Fatal("stored OTP hash mismatch")
	}
	if first.CodeHash == code {
		t.Fatal("plaintext persisted")
	}
	// Purpose switching cannot evade cooldown. A second instance sees rows too.
	r2 := NewOTPRepository(db)
	_, _, err = r2.Create(ctx, project, nil, "+252615000001", model.OTPChannelSMS, model.OTPPurposeVerifyPhone, authModel.OTPFormatNumeric, 6, 5*time.Minute, "192.0.2.1", "")
	if ae, ok := extErrors.IsAuthError(err); !ok || ae.Code != extErrors.CodeOTPCooldown {
		t.Fatalf("purpose-switch bypass: %v", err)
	}
	// CAS protects against two verifiers consuming the same code.
	if err = r.MarkUsed(ctx, first.ID); err != nil {
		t.Fatal(err)
	}
	if err = r.MarkUsed(ctx, first.ID); !errors.Is(err, extErrors.ErrOTPNotFound) {
		t.Fatalf("replay accepted: %v", err)
	}
	if err = r.IncrementAttempts(ctx, first.ID); err != nil {
		t.Fatal(err)
	}
	var attempts int
	if err = db.QueryRowContext(ctx, `SELECT attempts FROM auth_otps WHERE id=$1`, first.ID).Scan(&attempts); err != nil || attempts != 0 {
		t.Fatalf("used code attempts changed: %d %v", attempts, err)
	}
	// Verification is serialized at the OTP row. Concurrent guesses cannot
	// exceed the attempt cap, and only one correct caller can consume a code.
	guessOTP, guessCode, err := create(model.OTPPurposePhoneLogin, "+252615000010", "192.0.2.10")
	if err != nil {
		t.Fatal(err)
	}
	var verifyWG sync.WaitGroup
	guessResults := make(chan error, 10)
	for i := 0; i < 10; i++ {
		verifyWG.Add(1)
		go func() {
			defer verifyWG.Done()
			guessResults <- r.VerifyAndConsume(ctx, guessOTP.ID, project, "wrong", 3)
		}()
	}
	verifyWG.Wait()
	close(guessResults)
	invalid, capped := 0, 0
	for result := range guessResults {
		if errors.Is(result, extErrors.ErrOTPInvalid) {
			invalid++
		} else if errors.Is(result, extErrors.ErrOTPMaxAttempts) {
			capped++
		} else {
			t.Fatalf("unexpected concurrent guess result: %v", result)
		}
	}
	if invalid != 3 || capped != 7 {
		t.Fatalf("attempt race invalid=%d capped=%d", invalid, capped)
	}
	if err = db.QueryRowContext(ctx, `SELECT attempts FROM auth_otps WHERE id=$1`, guessOTP.ID).Scan(&attempts); err != nil || attempts != 3 {
		t.Fatalf("attempt cap persisted %d: %v", attempts, err)
	}
	if err = r.VerifyAndConsume(ctx, guessOTP.ID, project, guessCode, 3); !errors.Is(err, extErrors.ErrOTPMaxAttempts) {
		t.Fatalf("correct code after cap: %v", err)
	}
	consumeOTP, consumeCode, err := create(model.OTPPurposePhoneLogin, "+252615000011", "192.0.2.11")
	if err != nil {
		t.Fatal(err)
	}
	consumeResults := make(chan error, 10)
	for i := 0; i < 10; i++ {
		verifyWG.Add(1)
		go func() {
			defer verifyWG.Done()
			consumeResults <- r.VerifyAndConsume(ctx, consumeOTP.ID, project, consumeCode, 3)
		}()
	}
	verifyWG.Wait()
	close(consumeResults)
	accepted, replayed := 0, 0
	for result := range consumeResults {
		if result == nil {
			accepted++
		} else if errors.Is(result, extErrors.ErrOTPNotFound) {
			replayed++
		} else {
			t.Fatalf("unexpected concurrent consume result: %v", result)
		}
	}
	if accepted != 1 || replayed != 9 {
		t.Fatalf("consume race accepted=%d replayed=%d", accepted, replayed)
	}
	// The email override is independent of the legacy SMS limits. A second
	// email request is denied after one send, while an SMS on this project can
	// still be admitted. No delivery adapter is used in this fixture.
	emailProject := uuid.New()
	if _, err = db.ExecContext(ctx, `INSERT INTO projects(id) VALUES($1)`, emailProject); err != nil {
		t.Fatal(err)
	}
	emailOverride := authModel.DefaultEmailOTPPolicy()
	emailOverride.MaxPerEmailPerHour = 1
	emailOverride.MinResendIntervalSeconds = 1
	encoded, _ := json.Marshal(emailOverride)
	if _, err = db.ExecContext(ctx, `INSERT INTO auth_otp_policy(project_id,min_resend_interval_seconds,max_per_hour,max_per_day,max_per_ip_per_hour,max_per_email_per_hour,max_per_phone_per_hour,max_per_device_per_hour,email_policy) VALUES($1,60,5,5,10,5,5,10,$2::jsonb)`, emailProject, string(encoded)); err != nil {
		t.Fatal(err)
	}
	firstEmail, _, err := r.Create(ctx, emailProject, nil, "a@example.test", model.OTPChannelEmail, model.OTPPurposeVerifyEmail, authModel.OTPFormatNumeric, 6, time.Minute, "192.0.2.5", "")
	if err != nil {
		t.Fatal(err)
	}
	if _, err = db.ExecContext(ctx, `UPDATE auth_otps SET created_at=created_at-interval '2 seconds' WHERE id=$1`, firstEmail.ID); err != nil {
		t.Fatal(err)
	}
	_, _, err = r.Create(ctx, emailProject, nil, "a@example.test", model.OTPChannelEmail, model.OTPPurposeChangeEmail, authModel.OTPFormatNumeric, 6, time.Minute, "192.0.2.5", "")
	if ae, ok := extErrors.IsAuthError(err); !ok || ae.Code != extErrors.CodeOTPRateLimit {
		t.Fatalf("email override not enforced: %v", err)
	}
	if _, _, err = r.Create(ctx, emailProject, nil, "+252615000099", model.OTPChannelSMS, model.OTPPurposePhoneLogin, authModel.OTPFormatNumeric, 6, time.Minute, "192.0.2.5", ""); err != nil {
		t.Fatalf("email policy changed SMS admission: %v", err)
	}
	// Fail closed on persistence failure before the caller can dispatch.
	emailOverride.ProjectDayCap = 1
	encoded, _ = json.Marshal(emailOverride)
	if _, err = db.ExecContext(ctx, `UPDATE auth_otp_policy SET email_policy=$2::jsonb WHERE project_id=$1`, emailProject, string(encoded)); err != nil {
		t.Fatal(err)
	}
	_, _, err = r.Create(ctx, emailProject, nil, "other@example.test", model.OTPChannelEmail, model.OTPPurposeVerifyEmail, authModel.OTPFormatNumeric, 6, time.Minute, "192.0.2.99", "")
	if ae, ok := extErrors.IsAuthError(err); !ok || ae.Code != extErrors.CodeOTPRateLimit {
		t.Fatalf("project quota bypass with different destination/IP: %v", err)
	}
	if err = db.Close(); err != nil {
		t.Fatal(err)
	}
	if _, _, err = create(model.OTPPurposePhoneLogin, "+252615000002", "192.0.2.2"); err == nil {
		t.Fatal("closed limiter allowed paid dispatch")
	}
}

// Test-only fixture boundary: never accept TCP, credentials, aliases, query
// overrides or a reused mission database. Allocation freshness is owned by the
// caller's create-without-reuse harness; the original prefix is retained.
func otpAdmissionWorkspaceDSN(raw string) (*url.URL, error) {
	u, err := url.Parse(raw)
	if err != nil {
		return nil, fmt.Errorf("invalid workspace fixture URL")
	}
	q, err := url.ParseQuery(u.RawQuery)
	if err != nil || u.Scheme != "postgres" || u.Host != "" || u.User != nil || u.Fragment != "" || !regexp.MustCompile(`^/superso_otp_test_[0-9a-f]{32}$`).MatchString(u.Path) || q.Get("host") != "/Users/abdullahi/Desktop/superso_live/.run/p10/socket" || q.Get("port") != "55510" || q.Get("user") != "postgres" || q.Get("sslmode") != "disable" {
		return nil, fmt.Errorf("expected disposable workspace fixture")
	}
	for key, values := range q {
		if len(values) != 1 || (key != "host" && key != "port" && key != "user" && key != "sslmode") {
			return nil, fmt.Errorf("invalid workspace fixture options")
		}
	}
	return u, nil
}
func otpAdmissionWorkspaceServer(t *testing.T, db *database.DB, expected string) {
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
func TestOtpAdmissionWorkspaceFixtureDSNGuard(t *testing.T) {
	valid := "postgres:///superso_otp_test_" + strings.Repeat("a", 32) + "?host=%2FUsers%2Fabdullahi%2FDesktop%2Fsuperso_live%2F.run%2Fp10%2Fsocket&port=55510&user=postgres&sslmode=disable"
	if u, err := otpAdmissionWorkspaceDSN(valid); err != nil || u == nil {
		t.Fatal("owned workspace fixture rejected")
	}
	for _, raw := range []string{
		"",
		strings.Replace(valid, "postgres:///", "postgres://localhost/", 1),
		strings.Replace(valid, "postgres:///", "postgres://postgres@/", 1),
		strings.Replace(valid, "postgres:", "postgresql:", 1),
		strings.Replace(valid, "%2FUsers%2Fabdullahi%2FDesktop%2Fsuperso_live%2F.run%2Fp10%2Fsocket", "%2Ftmp", 1),
		strings.Replace(valid, "superso_otp_test_", "not_owned_", 1),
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
		if _, err := otpAdmissionWorkspaceDSN(raw); err == nil {
			t.Fatal("unsafe fixture URL accepted")
		}
	}
}
