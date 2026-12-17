package service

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
	"superso.io/core/internal/migrations"
	"superso.io/core/internal/modules/auth/dto"
	authErrors "superso.io/core/internal/modules/auth/errors"
	authMigrations "superso.io/core/internal/modules/auth/migrations"
	"superso.io/core/internal/modules/auth/model"
	authRepo "superso.io/core/internal/modules/auth/repository"
	"superso.io/core/internal/modules/auth/validator"
	projectModel "superso.io/core/internal/modules/project/model"
	projectRepo "superso.io/core/internal/modules/project/repository"
	renderer "superso.io/core/pkg/template"
)

var smsDefaults = map[model.TemplateType]string{
	model.TemplateForgotPasswordSMS: "Superso: Use code {{otp}} to reset your password. This code expires in {{expiry}}. Do not share it.",
	model.TemplatePhoneChangeSMS:    "Superso: Use code {{otp}} to confirm your phone number change. Expires in {{expiry}}. If you did not request this, secure your account.",
	model.TemplateWelcomeSMS:        "Welcome to Superso, {{name}}! Your account is ready. We're glad to have you with us.",
	model.TemplateLoginAlertSMS:     "Superso security alert: A new sign-in was detected on your account. If this wasn't you, secure your account immediately.",
}

type templateOwnerRepo struct{ projectRepo.ProjectRepository }

func (templateOwnerRepo) FindByID(_ context.Context, id, developer uuid.UUID) (*projectModel.Project, error) {
	return &projectModel.Project{ID: id, DeveloperID: developer}, nil
}

type memoryTemplateRepo struct {
	rows   map[model.TemplateType]*model.AuthTemplate
	writes int
}

func (r *memoryTemplateRepo) FindByType(_ context.Context, _ uuid.UUID, tt model.TemplateType) (*model.AuthTemplate, error) {
	if row, ok := r.rows[tt]; ok {
		return row, nil
	}
	return nil, authErrors.ErrTemplateNotFound
}
func (r *memoryTemplateRepo) FindAllByProject(context.Context, uuid.UUID) ([]*model.AuthTemplate, error) {
	rows := []*model.AuthTemplate{}
	for _, row := range r.rows {
		rows = append(rows, row)
	}
	return rows, nil
}
func (r *memoryTemplateRepo) Upsert(_ context.Context, row *model.AuthTemplate) (*model.AuthTemplate, error) {
	r.writes++
	row.ID = uuid.New()
	r.rows[row.Type] = row
	return row, nil
}

func exerciseSMSTemplates(t *testing.T, repo authRepo.TemplateRepository, projectID uuid.UUID) {
	t.Helper()
	ctx := context.Background()
	owner := uuid.New()
	svc := NewTemplateService(repo, newProjectOwnershipChecker(templateOwnerRepo{}), nil)
	for tt, body := range smsDefaults {
		t.Run(string(tt), func(t *testing.T) {
			got, err := svc.GetTemplate(ctx, projectID, owner, tt)
			if err != nil {
				t.Fatal(err)
			}
			if got.Body != body || got.Enabled || got.IsCustom || got.Subject != nil {
				t.Fatal("incorrect or enabled default")
			}
			vars := map[string]string{"otp": "DEMO-CODE", "expiry": "10 minutes", "name": "Example User"}
			rendered := renderer.Render(body, vars)
			if renderer.HasUnresolved(body, vars) || strings.Contains(rendered, "{{") {
				t.Fatal("unsupported default variable")
			}
			if strings.Contains(body, "{{otp}}") && (!strings.Contains(rendered, vars["otp"]) || !strings.Contains(rendered, vars["expiry"])) {
				t.Fatal("verification code or expiry missing from rendered message")
			}
			if strings.Contains(body, "{{name}}") && !strings.Contains(rendered, vars["name"]) {
				t.Fatal("name missing from rendered message")
			}
			if errs := validator.ValidateUpsertTemplate(&dto.UpsertTemplateRequest{Body: body}, tt); errs != nil {
				t.Fatal("default fails validation")
			}
			custom := "Custom message for {{name}}"
			for _, enabled := range []bool{false, true} {
				saved, err := svc.UpsertTemplate(ctx, projectID, owner, tt, &dto.UpsertTemplateRequest{Body: custom, Enabled: enabled})
				if err != nil {
					t.Fatal(err)
				}
				reloaded, err := svc.GetTemplate(ctx, projectID, owner, tt)
				if err != nil {
					t.Fatal(err)
				}
				if saved.ID != reloaded.ID || reloaded.Body != custom || reloaded.Enabled != enabled || !reloaded.IsCustom {
					t.Fatal("custom content or toggle not persisted")
				}
				listed, err := svc.ListTemplates(ctx, projectID, owner)
				if err != nil {
					t.Fatal(err)
				}
				found := false
				for _, row := range listed {
					if row.Type == tt {
						found = true
						if row.Body != custom || row.Enabled != enabled {
							t.Fatal("list overwrote customization")
						}
					}
				}
				if !found {
					t.Fatal("saved template absent from list")
				}
			}
		})
	}
}

func TestSMSDefaultsAndCustomization(t *testing.T) {
	repo := &memoryTemplateRepo{rows: map[model.TemplateType]*model.AuthTemplate{}}
	svc := NewTemplateService(repo, newProjectOwnershipChecker(templateOwnerRepo{}), nil)
	rows, err := svc.ListTemplates(context.Background(), uuid.New(), uuid.New())
	if err != nil {
		t.Fatal(err)
	}
	for _, row := range rows {
		if expected, ok := smsDefaults[row.Type]; ok && (row.Body != expected || row.Enabled) {
			t.Fatal("list default differs from get")
		}
	}
	if repo.writes != 0 {
		t.Fatal("reading defaults must not write records")
	}
	exerciseSMSTemplates(t, repo, uuid.New())
	// The existing working OTP SMS copy must remain unchanged.
	if defaultTemplateBody(model.TemplateOTPSMS) != "Your verification code is {{otp}}. Expires in {{expiry}}. Do not share." {
		t.Fatal("OTP copy changed")
	}
}

// Uses only an explicitly named disposable local database, never application data.
func TestSMSTemplatePersistencePostgres(t *testing.T) {
	dsn := os.Getenv("AUTH_TEMPLATE_TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("AUTH_TEMPLATE_TEST_DATABASE_URL disposable local database required")
	}
	u, err := authTemplateWorkspaceDSN(dsn)
	if err != nil {
		t.Fatal("expected a disposable local database")
	}
	db, err := database.Connect(dsn)
	if err != nil {
		t.Fatal(err)
	}
	authTemplateWorkspaceServer(t, db, strings.TrimPrefix(u.Path, "/"))
	defer db.Close()
	// Minimal parent fixture; template tables and constraints use the real migrations.
	if _, err = db.Exec("CREATE TABLE projects (id UUID PRIMARY KEY)"); err != nil {
		t.Fatal(err)
	}
	selected := append([]migrations.Migration{}, authMigrations.All[:4]...)
	selected = append(selected, authMigrations.All[10])
	if err = migrations.NewRunner(db).Run(context.Background(), selected); err != nil {
		t.Fatal(err)
	}
	projectID := uuid.New()
	if _, err = db.Exec("INSERT INTO projects(id) VALUES ($1)", projectID); err != nil {
		t.Fatal(err)
	}
	exerciseSMSTemplates(t, authRepo.NewTemplateRepository(db), projectID)
}

// Test-only fixture boundary: never accept TCP, credentials, aliases, query
// overrides or a reused mission database. Allocation freshness is owned by the
// caller's create-without-reuse harness; the original prefix is retained.
func authTemplateWorkspaceDSN(raw string) (*url.URL, error) {
	u, err := url.Parse(raw)
	if err != nil {
		return nil, fmt.Errorf("invalid workspace fixture URL")
	}
	q, err := url.ParseQuery(u.RawQuery)
	if err != nil || u.Scheme != "postgres" || u.Host != "" || u.User != nil || u.Fragment != "" || !regexp.MustCompile(`^/superso_template_test_[0-9a-f]{32}$`).MatchString(u.Path) || q.Get("host") != "/Users/abdullahi/Desktop/superso_live/.run/p10/socket" || q.Get("port") != "55510" || q.Get("user") != "postgres" || q.Get("sslmode") != "disable" {
		return nil, fmt.Errorf("expected disposable workspace fixture")
	}
	for key, values := range q {
		if len(values) != 1 || (key != "host" && key != "port" && key != "user" && key != "sslmode") {
			return nil, fmt.Errorf("invalid workspace fixture options")
		}
	}
	return u, nil
}
func authTemplateWorkspaceServer(t *testing.T, db *database.DB, expected string) {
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
func TestAuthTemplateWorkspaceFixtureDSNGuard(t *testing.T) {
	valid := "postgres:///superso_template_test_" + strings.Repeat("a", 32) + "?host=%2FUsers%2Fabdullahi%2FDesktop%2Fsuperso_live%2F.run%2Fp10%2Fsocket&port=55510&user=postgres&sslmode=disable"
	if u, err := authTemplateWorkspaceDSN(valid); err != nil || u == nil {
		t.Fatal("owned workspace fixture rejected")
	}
	for _, raw := range []string{
		"",
		strings.Replace(valid, "postgres:///", "postgres://localhost/", 1),
		strings.Replace(valid, "postgres:///", "postgres://postgres@/", 1),
		strings.Replace(valid, "postgres:", "postgresql:", 1),
		strings.Replace(valid, "%2FUsers%2Fabdullahi%2FDesktop%2Fsuperso_live%2F.run%2Fp10%2Fsocket", "%2Ftmp", 1),
		strings.Replace(valid, "superso_template_test_", "not_owned_", 1),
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
		if _, err := authTemplateWorkspaceDSN(raw); err == nil {
			t.Fatal("unsafe fixture URL accepted")
		}
	}
}
