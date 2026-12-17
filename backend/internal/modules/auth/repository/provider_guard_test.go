package repository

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
	authErrors "superso.io/core/internal/modules/auth/errors"
	authMigrations "superso.io/core/internal/modules/auth/migrations"
	"superso.io/core/internal/modules/auth/model"
)

// The database must be a disposable local fixture. This tests the actual row
// lock across two connections, which a memory repository cannot establish.
func TestConcurrentLastLoginMethodGuard(t *testing.T) {
	dsn := os.Getenv("AUTH_PROVIDER_TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("AUTH_PROVIDER_TEST_DATABASE_URL disposable local database required")
	}
	u, err := authProviderWorkspaceDSN(dsn)
	if err != nil {
		t.Fatal("expected a disposable local database")
	}
	db, err := database.Connect(dsn)
	if err != nil {
		t.Fatal(err)
	}
	authProviderWorkspaceServer(t, db, strings.TrimPrefix(u.Path, "/"))
	defer db.Close()
	ctx := context.Background()
	if _, err := db.ExecContext(ctx, `CREATE TABLE projects (id UUID PRIMARY KEY)`); err != nil {
		t.Fatal(err)
	}
	if err := migrations.NewRunner(db).Run(ctx, authMigrations.All[:2]); err != nil {
		t.Fatal(err)
	}
	projectID := uuid.New()
	if _, err := db.ExecContext(ctx, `INSERT INTO projects(id) VALUES($1)`, projectID); err != nil {
		t.Fatal(err)
	}
	repo := NewProviderRepository(db)
	for _, p := range []model.ProviderType{model.ProviderEmail, model.ProviderPhone} {
		if _, err := repo.UpsertGuarded(ctx, &model.AuthProviderConfig{ProjectID: projectID, Provider: p, IsEnabled: true, Config: model.ProviderConfigMap{"allow_login": true}}, false); err != nil {
			t.Fatal(err)
		}
	}
	start := make(chan struct{})
	results := make(chan error, 2)
	var wg sync.WaitGroup
	for _, p := range []model.ProviderType{model.ProviderEmail, model.ProviderPhone} {
		wg.Add(1)
		go func(p model.ProviderType) {
			defer wg.Done()
			<-start
			_, err := repo.UpsertGuarded(ctx, &model.AuthProviderConfig{ProjectID: projectID, Provider: p, IsEnabled: false, Config: model.ProviderConfigMap{}}, false)
			results <- err
		}(p)
	}
	close(start)
	wg.Wait()
	close(results)
	allowed, rejected := 0, 0
	for err := range results {
		switch {
		case err == nil:
			allowed++
		case errors.Is(err, authErrors.ErrLastLoginMethod):
			rejected++
		default:
			t.Fatalf("unexpected update result: %v", err)
		}
	}
	if allowed != 1 || rejected != 1 {
		t.Fatalf("expected one allowed and one rejected, got %d/%d", allowed, rejected)
	}
	rows, err := repo.FindAllByProject(ctx, projectID)
	if err != nil {
		t.Fatal(err)
	}
	enabled := 0
	for _, p := range rows {
		if p.IsEnabled {
			enabled++
		}
	}
	if enabled != 1 {
		t.Fatalf("expected one enabled method, got %d", enabled)
	}
}

// Test-only fixture boundary: never accept TCP, credentials, aliases, query
// overrides or a reused mission database. Allocation freshness is owned by the
// caller's create-without-reuse harness; the original prefix is retained.
func authProviderWorkspaceDSN(raw string) (*url.URL, error) {
	u, err := url.Parse(raw)
	if err != nil {
		return nil, fmt.Errorf("invalid workspace fixture URL")
	}
	q, err := url.ParseQuery(u.RawQuery)
	if err != nil || u.Scheme != "postgres" || u.Host != "" || u.User != nil || u.Fragment != "" || !regexp.MustCompile(`^/superso_provider_test_[0-9a-f]{32}$`).MatchString(u.Path) || q.Get("host") != "/Users/abdullahi/Desktop/superso_live/.run/p10/socket" || q.Get("port") != "55510" || q.Get("user") != "postgres" || q.Get("sslmode") != "disable" {
		return nil, fmt.Errorf("expected disposable workspace fixture")
	}
	for key, values := range q {
		if len(values) != 1 || (key != "host" && key != "port" && key != "user" && key != "sslmode") {
			return nil, fmt.Errorf("invalid workspace fixture options")
		}
	}
	return u, nil
}
func authProviderWorkspaceServer(t *testing.T, db *database.DB, expected string) {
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
func TestAuthProviderWorkspaceFixtureDSNGuard(t *testing.T) {
	valid := "postgres:///superso_provider_test_" + strings.Repeat("a", 32) + "?host=%2FUsers%2Fabdullahi%2FDesktop%2Fsuperso_live%2F.run%2Fp10%2Fsocket&port=55510&user=postgres&sslmode=disable"
	if u, err := authProviderWorkspaceDSN(valid); err != nil || u == nil {
		t.Fatal("owned workspace fixture rejected")
	}
	for _, raw := range []string{
		"",
		strings.Replace(valid, "postgres:///", "postgres://localhost/", 1),
		strings.Replace(valid, "postgres:///", "postgres://postgres@/", 1),
		strings.Replace(valid, "postgres:", "postgresql:", 1),
		strings.Replace(valid, "%2FUsers%2Fabdullahi%2FDesktop%2Fsuperso_live%2F.run%2Fp10%2Fsocket", "%2Ftmp", 1),
		strings.Replace(valid, "superso_provider_test_", "not_owned_", 1),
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
		if _, err := authProviderWorkspaceDSN(raw); err == nil {
			t.Fatal("unsafe fixture URL accepted")
		}
	}
}
