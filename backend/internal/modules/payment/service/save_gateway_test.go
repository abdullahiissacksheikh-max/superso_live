package paymentservice

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/google/uuid"
	paymentdto "superso.io/core/internal/modules/payment/dto"
	paymenterrors "superso.io/core/internal/modules/payment/errors"
	paymentmodel "superso.io/core/internal/modules/payment/model"
	paymentrepo "superso.io/core/internal/modules/payment/repository"
)

// gatewayRepo stores one WaafiPay gateway in memory; other methods are unused.
type gatewayRepo struct {
	paymentrepo.PaymentRepository
	gw *paymentmodel.PaymentGateway
}

func (r *gatewayRepo) GetGatewayByProject(context.Context, uuid.UUID, string) (*paymentmodel.PaymentGateway, error) {
	if r.gw == nil {
		return nil, errors.New("not found")
	}
	cp := *r.gw
	return &cp, nil
}

func (r *gatewayRepo) UpsertGateway(_ context.Context, g *paymentmodel.PaymentGateway) (*paymentmodel.PaymentGateway, error) {
	cp := *g
	r.gw = &cp
	out := *g
	return &out, nil
}

func (r *gatewayRepo) UpdateGatewayHealth(context.Context, uuid.UUID, string, string) error {
	return nil
}

func str(s string) *string { return &s }

// The dashboard form no longer has Store ID / HPP Key: saving the four Direct
// API fields must succeed and keep everything else, including the encrypted
// API key when its input is blank.
func TestSaveGatewayDirectAPIOnlyPreservesStoredSecretsAndHPP(t *testing.T) {
	repo := &gatewayRepo{}
	svc := New(repo, "test-secret-not-used-elsewhere-0123456789").(*paymentService)
	pid := uuid.New()

	// New configuration without any HPP field.
	saved, err := svc.SaveGateway(context.Background(), pid, paymentdto.SaveGatewayRequest{
		MerchantUID: "M1", APIUserID: "U1", APIKey: "direct-key", APIURL: "https://sandbox.waafipay.com/asm", Environment: "sandbox",
	})
	if err != nil {
		t.Fatal(err)
	}
	if saved.APIKeyEncrypted != "" || saved.HPPKeyEncrypted != "" {
		t.Fatal("encrypted values must not be returned")
	}
	if !repo.gw.HasAPICredentials() || repo.gw.HasHPPCredentials() {
		t.Fatalf("direct API credentials expected without HPP: %+v", repo.gw)
	}
	if repo.gw.APIKeyEncrypted == "direct-key" {
		t.Fatal("API key stored in plaintext")
	}
	gw, _ := svc.loadGateway(context.Background(), pid, true, false)
	if gw == nil {
		t.Fatal("direct API operations must not require HPP credentials")
	}
	if k, err := svc.decryptAPIKey(repo.gw); err != nil || k != "direct-key" {
		t.Fatalf("decrypt: %q %v", k, err)
	}

	// Existing HPP data (set by an older client/SDK) survives a save without HPP fields.
	if _, err := svc.SaveGateway(context.Background(), pid, paymentdto.SaveGatewayRequest{
		MerchantUID: "M1", APIUserID: "U1", StoreID: str("5002"), HPPKey: "hpp-secret", Environment: "production",
	}); err != nil {
		t.Fatal(err)
	}
	encAPI, encHPP := repo.gw.APIKeyEncrypted, repo.gw.HPPKeyEncrypted
	if _, err := svc.SaveGateway(context.Background(), pid, paymentdto.SaveGatewayRequest{
		MerchantUID: "M2", APIUserID: "U2", APIURL: "https://sandbox.waafipay.com/asm", Environment: "production",
	}); err != nil {
		t.Fatal(err)
	}
	g := repo.gw
	if g.MerchantUID != "M2" || g.APIUserID != "U2" || g.Environment != "production" {
		t.Fatalf("direct fields not updated: %+v", g)
	}
	if g.APIKeyEncrypted != encAPI || g.HPPKeyEncrypted != encHPP || g.StoreID != "5002" {
		t.Fatal("blank API key / omitted HPP fields must keep stored values")
	}

	// An explicit store_id (older clients) still updates it.
	if _, err := svc.SaveGateway(context.Background(), pid, paymentdto.SaveGatewayRequest{
		MerchantUID: "M2", APIUserID: "U2", StoreID: str("7"), Environment: "production",
	}); err != nil || repo.gw.StoreID != "7" {
		t.Fatalf("explicit store_id not applied: %v %q", err, repo.gw.StoreID)
	}
}

// Health never reports success merely because fields are filled, never
// sends a financial request, and never calls a non-WaafiPay URL. A local
// test server stands in for WaafiPay (validateURL is relaxed only for it).
func TestGatewayHealthClassification(t *testing.T) {
	var gotServices []string
	var mode string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodGet {
			if mode == "redirect" {
				http.Redirect(w, r, "http://169.254.169.254/latest", http.StatusFound)
				return
			}
			w.WriteHeader(http.StatusMethodNotAllowed) // like a POST-only API
			return
		}
		var env struct {
			ServiceName string `json:"serviceName"`
		}
		_ = json.NewDecoder(r.Body).Decode(&env)
		gotServices = append(gotServices, env.ServiceName)
		code := map[string]string{"verified": "2001", "notfound": "2006", "rejected": "5301", "other": "5001"}[mode]
		_, _ = w.Write([]byte(`{"responseCode":"` + code + `","responseMsg":"RCS_X"}`))
	}))
	defer srv.Close()
	closed := httptest.NewServer(http.NotFoundHandler())
	closedURL := closed.URL
	closed.Close()

	newSvc := func() (*paymentService, *gatewayRepo, uuid.UUID) {
		repo := &gatewayRepo{}
		svc := New(repo, "test-secret-not-used-elsewhere-0123456789").(*paymentService)
		return svc, repo, uuid.New()
	}
	check := func(t *testing.T, svc *paymentService, pid uuid.UUID, wantStatus, wantMsgPrefix string) {
		t.Helper()
		gw, err := svc.CheckGatewayHealth(context.Background(), pid)
		if err != nil {
			t.Fatal(err)
		}
		if gw.HealthStatus != wantStatus || !strings.HasPrefix(gw.HealthMessage, wantMsgPrefix) {
			t.Fatalf("health %q %q, want %q %q…", gw.HealthStatus, gw.HealthMessage, wantStatus, wantMsgPrefix)
		}
		if strings.Contains(gw.HealthMessage, "direct-key") || strings.Contains(gw.HealthMessage, "hpp-secret") {
			t.Fatal("credential leaked into health message")
		}
	}

	t.Run("direct API only, reachable: unknown, never healthy", func(t *testing.T) {
		svc, _, pid := newSvc()
		svc.validateURL = func(string) error { return nil }
		mode = ""
		gotServices = nil
		if _, err := svc.SaveGateway(context.Background(), pid, paymentdto.SaveGatewayRequest{MerchantUID: "M", APIUserID: "U", APIKey: "direct-key", APIURL: srv.URL, Environment: "sandbox"}); err != nil {
			t.Fatal(err)
		}
		check(t, svc, pid, paymentmodel.HealthUnknown, "WaafiPay is reachable, but the credentials are not verified")
		if len(gotServices) != 0 {
			t.Fatalf("probe must not POST any WaafiPay service, sent %v", gotServices)
		}
	})
	t.Run("direct API only, unreachable", func(t *testing.T) {
		svc, _, pid := newSvc()
		svc.validateURL = func(string) error { return nil }
		_, _ = svc.SaveGateway(context.Background(), pid, paymentdto.SaveGatewayRequest{MerchantUID: "M", APIUserID: "U", APIKey: "direct-key", APIURL: closedURL, Environment: "sandbox"})
		check(t, svc, pid, paymentmodel.HealthUnhealthy, "WaafiPay is unreachable: the connection was refused.")
	})
	t.Run("redirect is not followed", func(t *testing.T) {
		svc, _, pid := newSvc()
		svc.validateURL = func(string) error { return nil }
		mode = "redirect"
		_, _ = svc.SaveGateway(context.Background(), pid, paymentdto.SaveGatewayRequest{MerchantUID: "M", APIUserID: "U", APIKey: "direct-key", APIURL: srv.URL, Environment: "sandbox"})
		check(t, svc, pid, paymentmodel.HealthUnknown, "WaafiPay is reachable") // 302 answered locally, metadata host never contacted
		mode = ""
	})
	t.Run("not configured", func(t *testing.T) {
		svc, repo, pid := newSvc()
		repo.gw = &paymentmodel.PaymentGateway{ProjectID: pid, Gateway: "waafipay", Status: "active", MerchantUID: "M"}
		check(t, svc, pid, paymentmodel.HealthUnhealthy, "Not configured")
	})
	t.Run("stored non-WaafiPay URL is reported, never called", func(t *testing.T) {
		svc, repo, pid := newSvc()
		_, _ = svc.SaveGateway(context.Background(), pid, paymentdto.SaveGatewayRequest{MerchantUID: "M", APIUserID: "U", APIKey: "direct-key", Environment: "sandbox"})
		repo.gw.APIURL = srv.URL // legacy row saved before validation
		gotServices = nil
		check(t, svc, pid, paymentmodel.HealthUnhealthy, "Invalid API URL")
		if _, err := svc.loadGateway(context.Background(), pid, true, false); !errors.Is(err, paymenterrors.ErrInvalidAPIURL) {
			t.Fatalf("payment operations must refuse the URL, got %v", err)
		}
		if len(gotServices) != 0 {
			t.Fatal("invalid URL was contacted")
		}
	})
	for _, tc := range []struct{ mode, status, msg string }{
		{"verified", paymentmodel.HealthUnknown, "HPP credentials verified with WaafiPay. The Direct API key is not verified"},
		{"notfound", paymentmodel.HealthUnknown, "HPP credentials verified with WaafiPay. The Direct API key is not verified"},
		{"rejected", paymentmodel.HealthUnhealthy, "WaafiPay rejected the credentials"},
		{"other", paymentmodel.HealthUnhealthy, "WaafiPay returned an error: RCS_X"},
	} {
		t.Run("HPP lookup "+tc.mode, func(t *testing.T) {
			svc, _, pid := newSvc()
			svc.validateURL = func(string) error { return nil }
			mode = tc.mode
			gotServices = nil
			_, _ = svc.SaveGateway(context.Background(), pid, paymentdto.SaveGatewayRequest{MerchantUID: "M", APIUserID: "U", APIKey: "direct-key", StoreID: str("5002"), HPPKey: "hpp-secret", APIURL: srv.URL, Environment: "sandbox"})
			check(t, svc, pid, tc.status, tc.msg)
			if len(gotServices) != 1 || gotServices[0] != "HPP_GETTRANINFO" {
				t.Fatalf("only the read-only lookup may be sent, got %v", gotServices)
			}
		})
	}
}

func TestGatewayHealthHPPOnlyVerified(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`{"responseCode":"2006","responseMsg":"not found"}`))
	}))
	defer srv.Close()
	repo := &gatewayRepo{}
	svc := New(repo, "test-secret-not-used-elsewhere-0123456789").(*paymentService)
	svc.validateURL = func(string) error { return nil }
	pid := uuid.New()
	if _, err := svc.SaveGateway(context.Background(), pid, paymentdto.SaveGatewayRequest{MerchantUID: "M", StoreID: str("5002"), HPPKey: "hpp-secret", APIURL: srv.URL, Environment: "sandbox"}); err != nil {
		t.Fatal(err)
	}
	gw, err := svc.CheckGatewayHealth(context.Background(), pid)
	if err != nil || gw.HealthStatus != paymentmodel.HealthHealthy || gw.HealthMessage != "Credentials verified with WaafiPay." {
		t.Fatalf("HPP-only verification: %v %q %q", err, gw.HealthStatus, gw.HealthMessage)
	}
}

func TestSaveGatewayRejectsNonWaafiPayURLs(t *testing.T) {
	repo := &gatewayRepo{}
	svc := New(repo, "test-secret-not-used-elsewhere-0123456789").(*paymentService)
	for _, u := range []string{
		"http://api.waafipay.net/asm", "https://api.waafipay.net.evil.com/asm", "https://evilwaafipay.net/asm",
		"https://169.254.169.254/latest", "https://localhost/asm", "https://user:pw@api.waafipay.net/asm",
		"https://api.waafipay.net:8443/asm", "ftp://api.waafipay.net", "https://example.invalid/asm",
		"https://evil.waafipay.net/asm", "https://api.waafipay.com/asm",
	} {
		_, err := svc.SaveGateway(context.Background(), uuid.New(), paymentdto.SaveGatewayRequest{MerchantUID: "M", APIUserID: "U", APIKey: "k", APIURL: u, Environment: "sandbox"})
		if !errors.Is(err, paymenterrors.ErrInvalidAPIURL) {
			t.Errorf("%s accepted (err %v)", u, err)
		}
	}
	for _, u := range []string{"", "https://api.waafipay.net/asm", "https://sandbox.waafipay.com/asm", "https://API.WaafiPay.net:443/asm"} {
		if _, err := svc.SaveGateway(context.Background(), uuid.New(), paymentdto.SaveGatewayRequest{MerchantUID: "M", APIUserID: "U", APIKey: "k", APIURL: u, Environment: "sandbox"}); err != nil {
			t.Errorf("%q rejected: %v", u, err)
		}
	}
}

// The handler decodes JSON into SaveGatewayRequest: an absent, null or blank
// store_id must all keep the stored value; a non-blank one replaces it.
func TestSaveGatewayStoreIDJSONForms(t *testing.T) {
	repo := &gatewayRepo{}
	svc := New(repo, "test-secret-not-used-elsewhere-0123456789").(*paymentService)
	pid := uuid.New()
	save := func(body string) {
		t.Helper()
		var req paymentdto.SaveGatewayRequest
		if err := json.Unmarshal([]byte(body), &req); err != nil {
			t.Fatal(err)
		}
		if _, err := svc.SaveGateway(context.Background(), pid, req); err != nil {
			t.Fatal(err)
		}
	}
	save(`{"merchant_uid":"M","api_user_id":"U","api_key":"k","store_id":"5002","hpp_key":"h","environment":"sandbox"}`)
	for _, body := range []string{
		`{"merchant_uid":"M","api_user_id":"U","environment":"sandbox"}`,
		`{"merchant_uid":"M","api_user_id":"U","store_id":null,"environment":"sandbox"}`,
		`{"merchant_uid":"M","api_user_id":"U","store_id":"  ","environment":"sandbox"}`,
	} {
		save(body)
		if repo.gw.StoreID != "5002" || !repo.gw.HasHPPCredentials() || !repo.gw.HasAPICredentials() {
			t.Fatalf("%s: stored HPP/API values not kept: store_id=%q", body, repo.gw.StoreID)
		}
	}
	save(`{"merchant_uid":"M","api_user_id":"U","store_id":"9","environment":"sandbox"}`)
	if repo.gw.StoreID != "9" {
		t.Fatalf("explicit store_id not applied: %q", repo.gw.StoreID)
	}
}
