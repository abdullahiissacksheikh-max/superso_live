package tests

// ARCH-13: tenant isolation of the dashboard API. Before the fix, several
// module routers under /api/v1/projects/:projectId only checked that a
// dashboard session existed: developer B could read and change developer
// A's payment gateway, database, Stripe and AI settings.

import (
	"context"
	"net"
	"net/http"
	"testing"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"superso.io/core/internal/middleware"
	aiRepository "superso.io/core/internal/modules/ai/repository"
	aiRoutes "superso.io/core/internal/modules/ai/routes"
	aiService "superso.io/core/internal/modules/ai/service"
	dbRoutes "superso.io/core/internal/modules/database/routes"
	dbService "superso.io/core/internal/modules/database/service"
	paymentdto "superso.io/core/internal/modules/payment/dto"
	paymentrepo "superso.io/core/internal/modules/payment/repository"
	paymentRoutes "superso.io/core/internal/modules/payment/routes"
	paymentservice "superso.io/core/internal/modules/payment/service"
	projectRepository "superso.io/core/internal/modules/project/repository"
	stripeRepository "superso.io/core/internal/modules/stripe/repository"
	stripeRoutes "superso.io/core/internal/modules/stripe/routes"
	stripeService "superso.io/core/internal/modules/stripe/service"
)

func TestARCH13DashboardTenantIsolation(t *testing.T) {
	e := getEnv(t)
	a, b := newTenant(t, e), newTenant(t, e)
	pay := paymentservice.NewWithURLValidator(paymentrepo.New(e.db), testSecret, func(string) error { return nil })
	if _, err := pay.SaveGateway(context.Background(), a.ProjectID, paymentdto.SaveGatewayRequest{MerchantUID: "MA", APIUserID: "U", APIKey: "k", APIURL: "https://x.test", Environment: "sandbox"}); err != nil {
		t.Fatal(err)
	}
	pRepo := projectRepository.NewProjectRepository(e.db)
	app := fiber.New(fiber.Config{DisableStartupMessage: true})
	api := app.Group("/api/v1")
	// Same mounting as cmd/api/main.go.
	api.Use("/projects/:projectId", middleware.JWTProtected(testSecret), middleware.ProjectOwner(func(ctx context.Context, pid, developerID uuid.UUID) error {
		// FindByID refuses a project of another developer.
		_, err := pRepo.FindByID(ctx, pid, developerID)
		return err
	}))
	dbs := dbService.NewDatabaseServices(e.db)
	paymentRoutes.RegisterPaymentAdminRoutes(api, pay, testSecret)
	dbRoutes.RegisterDatabaseRoutes(api, dbs, testSecret)
	stripeRoutes.RegisterStripeAdminRoutes(api, stripeService.New(stripeRepository.New(e.db), testSecret), testSecret)
	aiRoutes.RegisterAIAdminRoutes(api, aiService.New(aiRepository.New(e.db), testSecret), testSecret)
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	go func() { _ = app.Listener(ln) }()
	defer app.Shutdown()
	se := &env{db: e.db, base: "http://" + ln.Addr().String(), client: e.client}
	hA := map[string]string{"Authorization": "Bearer " + a.AdminJWT}
	hB := map[string]string{"Authorization": "Bearer " + b.AdminJWT}
	paths := []string{"/payment/gateway", "/payment/transactions", "/database/rules", "/database/collections", "/stripe/gateway", "/ai/providers"}
	for _, p := range paths {
		url := "/api/v1/projects/" + a.ProjectID.String() + p
		if r := call(t, se, http.MethodGet, url, nil, hB); r.Status != http.StatusNotFound {
			t.Errorf("developer B GET A%s: want 404, got %d %.120s", p, r.Status, r.Raw)
		}
		if r := call(t, se, http.MethodGet, url, nil, hA); r.Status == http.StatusNotFound && r.errCode() == "PROJECT_NOT_FOUND" || r.Status == http.StatusUnauthorized {
			t.Errorf("owner GET %s refused: %d %.120s", p, r.Status, r.Raw)
		}
	}
	// Writes are refused too, and change nothing.
	r := call(t, se, http.MethodPost, "/api/v1/projects/"+a.ProjectID.String()+"/payment/gateway", map[string]interface{}{"merchant_uid": "EVIL", "api_user_id": "x", "api_key": "x", "api_url": "https://evil.test", "environment": "sandbox"}, hB)
	if r.Status != http.StatusNotFound {
		t.Errorf("developer B saves A's gateway: %d", r.Status)
	}
	gw, _ := pay.GetGateway(context.Background(), a.ProjectID)
	if gw == nil || gw.MerchantUID != "MA" {
		t.Errorf("A's gateway changed: %+v", gw)
	}
	// Review finding: routing is case-insensitive, so a mixed-case prefix with
	// a trailing "/projects/<own id>" must not make the guard check the
	// caller's own project while the handler serves the victim's.
	dbs.Collection.Create(context.Background(), a.ProjectID, "victim", "victim", nil)
	for _, m := range []string{http.MethodGet, http.MethodDelete} {
		p := "/api/v1/PROJECTS/" + a.ProjectID.String() + "/database/collections/x/projects/" + b.ProjectID.String()
		if r := call(t, se, m, p, nil, hB); r.Status != http.StatusNotFound || r.errCode() != "PROJECT_NOT_FOUND" {
			t.Errorf("mixed-case bypass %s: want 404 PROJECT_NOT_FOUND, got %d %.120s", m, r.Status, r.Raw)
		}
	}
	// Unknown project and no session.
	if r := call(t, se, http.MethodGet, "/api/v1/projects/"+uuid.NewString()+"/payment/gateway", nil, hA); r.Status != http.StatusNotFound {
		t.Errorf("unknown project: %d", r.Status)
	}
	if r := call(t, se, http.MethodGet, "/api/v1/projects/"+a.ProjectID.String()+"/payment/gateway", nil, nil); r.Status != http.StatusUnauthorized {
		t.Errorf("no session: %d", r.Status)
	}
}
