package repository

import (
	"context"
	"errors"
	"net/url"
	"os"
	"strings"
	"sync"
	"testing"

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
	u, err := url.Parse(dsn)
	if err != nil || u.Host != "" || u.Query().Get("host") != "/tmp" || !strings.HasPrefix(u.Path, "/superso_provider_test_") {
		t.Fatal("expected a disposable local database")
	}
	db, err := database.Connect(dsn)
	if err != nil {
		t.Fatal(err)
	}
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
