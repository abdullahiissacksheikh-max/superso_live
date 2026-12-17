package tests

// ARCH-07 (workstream B): payment safety. These tests mount the real SDK
// payment and Stripe routes on the disposable test database and point the
// WaafiPay gateway at a local fake provider, so no real payment is made.
// They cover the merchant-side scope gate, local original validation, the
// refund ceiling (also under concurrency), commit/cancel exclusivity,
// idempotency, unknown outcomes, read ownership, masking, rate limits,
// HPP callback hosts, trusted order amounts and signed Stripe webhooks.

import (
	"bufio"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"math/rand"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"github.com/stripe/stripe-go/v85/webhook"

	apiKeyRepository "superso.io/core/internal/modules/apikey/repository"
	dbService "superso.io/core/internal/modules/database/service"
	paymentdto "superso.io/core/internal/modules/payment/dto"
	paymenthandler "superso.io/core/internal/modules/payment/handler"
	"superso.io/core/internal/modules/payment/orderresolver"
	paymentrepo "superso.io/core/internal/modules/payment/repository"
	paymentAdminRoutes "superso.io/core/internal/modules/payment/routes"
	paymentRoutes "superso.io/core/internal/modules/payment/sdk/routes"
	paymentservice "superso.io/core/internal/modules/payment/service"
	stripeRepository "superso.io/core/internal/modules/stripe/repository"
	stripeRoutes "superso.io/core/internal/modules/stripe/sdk/routes"
	stripeService "superso.io/core/internal/modules/stripe/service"
	"superso.io/core/pkg/crypto"
)

// ── Fake WaafiPay ─────────────────────────────────────────────────────────────

type fakeCall struct {
	Service  string
	Merchant string
	Amount   string
}

// Synthetic provider records are bound to requests received by this server.
// They are not a statement about any real provider's lookup capability.
type fakeOriginal struct {
	Reference, Transaction, Amount, Currency, State string
}

type fakeWaafi struct {
	srv       *httptest.Server
	mu        sync.Mutex
	calls     []fakeCall
	seq       int64
	originals map[string]fakeOriginal // merchant/reference, never shared across merchants
	// override, keyed by merchant UID + "/" + service name.
	hooks map[string]func(w http.ResponseWriter, params map[string]interface{}) bool
}

func newFakeWaafi() *fakeWaafi {
	f := &fakeWaafi{hooks: map[string]func(http.ResponseWriter, map[string]interface{}) bool{}, originals: map[string]fakeOriginal{}}
	f.srv = httptest.NewServer(http.HandlerFunc(f.serve))
	return f
}

func (f *fakeWaafi) serve(w http.ResponseWriter, r *http.Request) {
	var env struct {
		ServiceName   string                 `json:"serviceName"`
		ServiceParams map[string]interface{} `json:"serviceParams"`
	}
	b, _ := io.ReadAll(r.Body)
	_ = json.Unmarshal(b, &env)
	merchant, _ := env.ServiceParams["merchantUid"].(string)
	amount := ""
	if ti, ok := env.ServiceParams["transactionInfo"].(map[string]interface{}); ok {
		amount, _ = ti["amount"].(string)
	}
	if a, ok := env.ServiceParams["amount"].(string); ok && amount == "" {
		amount = a
	}
	f.mu.Lock()
	f.calls = append(f.calls, fakeCall{Service: env.ServiceName, Merchant: merchant, Amount: amount})
	if env.ServiceName == "API_PURCHASE" || env.ServiceName == "API_PREAUTHORIZE" || env.ServiceName == "HPP_PURCHASE" {
		ti, _ := env.ServiceParams["transactionInfo"].(map[string]interface{})
		reference, _ := ti["referenceId"].(string)
		currency, _ := ti["currency"].(string)
		f.seq++
		f.originals[merchant+"/"+reference] = fakeOriginal{Reference: reference, Transaction: fmt.Sprintf("TX%06d", f.seq), Amount: amount, Currency: currency, State: "PENDING"}
	}
	hook := f.hooks[merchant+"/"+env.ServiceName]
	f.mu.Unlock()
	if hook != nil && hook(w, env.ServiceParams) {
		return
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	switch env.ServiceName {
	case "API_PURCHASE", "API_PREAUTHORIZE", "HPP_PURCHASE", "HPP_GETTRANINFO",
		"API_REVERSAL", "API_PREAUTHORIZE_COMMIT", "API_PREAUTHORIZE_CANCEL", "HPP_REFUNDPURCHASE":
	default:
		writeWaafi(w, "5000", "unsupported synthetic service", map[string]interface{}{})
		return
	}
	original, found := f.findOriginalLocked(merchant, env.ServiceParams)
	if !found {
		// An unsupported/unbound lookup cannot manufacture payment evidence.
		writeWaafi(w, "5000", "synthetic original not found", map[string]interface{}{})
		return
	}
	if env.ServiceName == "HPP_PURCHASE" {
		writeWaafi(w, "2001", "RCS_SUCCESS", map[string]interface{}{"hppUrl": "https://hpp.example.test/pay/" + original.Transaction, "orderId": "ORD-" + original.Transaction})
		return // Creating a page leaves the original pending.
	}
	if env.ServiceName == "API_PURCHASE" || env.ServiceName == "API_PREAUTHORIZE" {
		original.State = "APPROVED"
		f.originals[merchant+"/"+original.Reference] = original
	}
	params := original.evidence()
	if env.ServiceName != "API_PURCHASE" && env.ServiceName != "API_PREAUTHORIZE" && env.ServiceName != "HPP_GETTRANINFO" {
		// Child operations have their own ID; their reference remains bound to
		// the original. Refund evidence uses the actual requested child amount.
		f.seq++
		params["transactionId"] = fmt.Sprintf("CHILD%06d", f.seq)
		params["state"] = "APPROVED"
		if amount != "" {
			params["amount"] = amount
		}
	}
	writeWaafi(w, "2001", "RCS_SUCCESS", params)
}

func (o fakeOriginal) evidence() map[string]interface{} {
	return map[string]interface{}{"referenceId": o.Reference, "transactionId": o.Transaction, "amount": o.Amount, "currency": o.Currency, "state": o.State}
}

// Caller holds mu. Both supplied identifiers must describe this merchant's
// stored record; a lookup must not blindly echo its caller's identifiers.
func (f *fakeWaafi) findOriginalLocked(merchant string, params map[string]interface{}) (fakeOriginal, bool) {
	reference, _ := params["referenceId"].(string)
	transaction, _ := params["transactionId"].(string)
	if ti, ok := params["transactionInfo"].(map[string]interface{}); ok {
		reference, _ = ti["referenceId"].(string)
	}
	for key, original := range f.originals {
		if key != merchant+"/"+original.Reference || (reference == "" && transaction == "") {
			continue
		}
		if (reference == "" || reference == original.Reference) && (transaction == "" || transaction == original.Transaction) {
			return original, true
		}
	}
	return fakeOriginal{}, false
}

// Explicit fixture settlement changes only an original already received by
// the fake. Missing records are a fixture error, not fabricated success.
func (f *fakeWaafi) settle(t *testing.T, merchant, reference, state string) map[string]interface{} {
	t.Helper()
	evidence, ok := f.settleOriginal(merchant, reference, state)
	if !ok {
		t.Fatal("invalid synthetic settlement or missing request-bound original")
	}
	return evidence
}

// HTTP handlers use the boolean result, never testing.Fatal from a server
// goroutine, so a broken fixture returns a bounded failing HTTP response.
func (f *fakeWaafi) settleOriginal(merchant, reference, state string) (map[string]interface{}, bool) {
	f.mu.Lock()
	defer f.mu.Unlock()
	original, ok := f.originals[merchant+"/"+reference]
	if !ok || (state != "APPROVED" && state != "PENDING" && state != "DECLINED") {
		return nil, false
	}
	original.State = state
	f.originals[merchant+"/"+reference] = original
	return original.evidence(), true
}

func writeWaafi(w http.ResponseWriter, code, msg string, params map[string]interface{}) {
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]interface{}{
		"schemaVersion": "1.0", "responseCode": code, "errorCode": "", "responseMsg": msg, "params": params,
	})
}

func (f *fakeWaafi) hook(merchant, service string, h func(http.ResponseWriter, map[string]interface{}) bool) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if h == nil {
		delete(f.hooks, merchant+"/"+service)
		return
	}
	f.hooks[merchant+"/"+service] = h
}

// count returns provider calls for a merchant (all services when service is "").
func (f *fakeWaafi) count(merchant, service string) int {
	f.mu.Lock()
	defer f.mu.Unlock()
	n := 0
	for _, c := range f.calls {
		if c.Merchant == merchant && (service == "" || c.Service == service) {
			n++
		}
	}
	return n
}

func (f *fakeWaafi) amounts(merchant, service string) []string {
	f.mu.Lock()
	defer f.mu.Unlock()
	var out []string
	for _, c := range f.calls {
		if c.Merchant == merchant && c.Service == service {
			out = append(out, c.Amount)
		}
	}
	return out
}

// ── Environment ───────────────────────────────────────────────────────────────

type payEnv struct {
	*env
	fake *fakeWaafi
	pay  paymentservice.PaymentService
}

var (
	payOnce sync.Once
	payVal  *payEnv
	payErr  error
)

func getPayEnv(t *testing.T) *payEnv {
	t.Helper()
	base := getEnv(t)
	ensureAuthz(t, base)
	payOnce.Do(func() {
		db := base.db
		akRepo := apiKeyRepository.NewAPIKeyRepository(db)
		pay := paymentservice.NewWithURLValidator(paymentrepo.New(db), testSecret, func(string) error { return nil })
		stripeSvc := stripeService.New(stripeRepository.New(db), testSecret)
		paymenthandler.SetOrderResolver(orderresolver.New(dbService.NewDatabaseServices(db)))
		app := fiber.New(fiber.Config{DisableStartupMessage: true})
		paymentRoutes.RegisterPaymentSDKRoutes(app, pay, akRepo, stripeSvc, testSecret)
		paymentAdminRoutes.RegisterPaymentAdminRoutes(app.Group("/api/v1"), pay, testSecret)
		stripeRoutes.RegisterStripeSDKRoutes(app, stripeSvc, akRepo, testSecret)
		ln, err := net.Listen("tcp", "127.0.0.1:0")
		if err != nil {
			payErr = err
			return
		}
		go func() { _ = app.Listener(ln) }()
		payVal = &payEnv{
			env:  &env{db: db, base: "http://" + ln.Addr().String(), client: &http.Client{Timeout: 30 * time.Second}},
			fake: newFakeWaafi(),
			pay:  pay,
		}
	})
	if payErr != nil {
		t.Fatalf("payment environment: %v", payErr)
	}
	return payVal
}

type payTenant struct {
	*tenant
	merchant     string
	TrustedKey   string // read+write+delete+payments:server
	UsersAdmin   string // read+write+delete+users:admin
	userA, userB *user
	tokA, tokB   string
}

func addKey(t *testing.T, e *env, tn *tenant, perms string) string {
	t.Helper()
	plain := "sk_test_" + strings.ReplaceAll(uuid.NewString(), "-", "")
	sum := sha256.Sum256([]byte(plain))
	mustExec(t, e, `INSERT INTO api_keys (project_id, name, created_by, key_prefix, key_hash, permissions)
		VALUES ($1,'k2',$2,$3,$4,$5::jsonb)`, tn.ProjectID, tn.AdminID, plain[:12], hex.EncodeToString(sum[:]), perms)
	return plain
}

func newPayTenant(t *testing.T, p *payEnv) *payTenant {
	t.Helper()
	base := getEnv(t) // the auth routes (login) live on the base app
	tn := newTenant(t, base)
	pt := &payTenant{tenant: tn, merchant: "M" + tn.ProjectID.String()[:8]}
	pt.TrustedKey = addKey(t, base, tn, `["read","write","delete","payments:server"]`)
	pt.UsersAdmin = addKey(t, base, tn, `["read","write","delete","users:admin"]`)
	pt.userA, pt.userB = newUser(t, base, tn), newUser(t, base, tn)
	pt.tokA, pt.tokB = login(t, base, tn, pt.userA).Access, login(t, base, tn, pt.userB).Access
	if _, err := p.pay.SaveGateway(t.Context(), tn.ProjectID, paymentdto.SaveGatewayRequest{
		MerchantUID: pt.merchant, APIUserID: "U1", APIKey: "fake-api-key", APIURL: p.fake.srv.URL,
		StoreID: str("1001"), HPPKey: "fake-hpp-key", Environment: "sandbox", Currency: "USD",
	}); err != nil {
		t.Fatalf("save gateway: %v", err)
	}
	if err := p.pay.UpdateGatewayStatus(t.Context(), tn.ProjectID, paymentdto.UpdateGatewayStatusRequest{Status: "active"}); err != nil {
		t.Fatalf("activate gateway: %v", err)
	}
	return pt
}

func str(s string) *string { return &s }

func hdr(key, token string, extra ...string) map[string]string {
	m := map[string]string{"X-API-Key": key}
	if token != "" {
		m["Authorization"] = "Bearer " + token
	}
	for i := 0; i+1 < len(extra); i += 2 {
		m[extra[i]] = extra[i+1]
	}
	return m
}

func phone() string { return fmt.Sprintf("2526%08d", rand.Intn(100000000)) }

func ref() string { return "ref-" + uuid.NewString()[:12] }

func (p *payEnv) purchase(t *testing.T, pt *payTenant, amount float64, token string, extra ...string) resp {
	t.Helper()
	return call(t, p.env, http.MethodPost, "/v1/payment/purchase",
		map[string]interface{}{"phone": phone(), "amount": amount, "reference_id": ref(), "currency": "USD"},
		hdr(pt.Key, token, extra...))
}

func dataStr(r resp, k string) string {
	s, _ := r.data()[k].(string)
	return s
}

func txStatus(t *testing.T, e *env, projectID uuid.UUID, where string, args ...interface{}) string {
	t.Helper()
	var s string
	if err := e.db.QueryRow(`SELECT status FROM payment_transactions WHERE project_id = $1 AND `+where, append([]interface{}{projectID}, args...)...).Scan(&s); err != nil {
		t.Fatalf("tx status: %v", err)
	}
	return s
}

// ── Tests ─────────────────────────────────────────────────────────────────────

// Merchant-side mutations need payments:server; neither an ordinary key nor
// a users:admin key satisfies it, and the provider is never called.
func TestARCH07MerchantOperationsRequirePaymentServerScope(t *testing.T) {
	p := getPayEnv(t)
	pt := newPayTenant(t, p)
	body := map[string]interface{}{"transaction_id": "TX-unknown", "amount": 1, "reference_id": "r"}
	for _, key := range []string{pt.Key, pt.UsersAdmin} {
		for _, path := range []string{"/v1/payment/refund", "/v1/payment/reversal", "/v1/payment/commit", "/v1/payment/cancel",
			"/v1/stripe/refund", "/v1/stripe/payment-intents/pi_x/capture", "/v1/stripe/payment-intents/pi_x/cancel"} {
			r := call(t, p.env, http.MethodPost, path, body, hdr(key, pt.tokA))
			if r.Status != http.StatusForbidden || r.errCode() != "TRUSTED_KEY_REQUIRED" {
				t.Errorf("%s: want 403 TRUSTED_KEY_REQUIRED, got %d %s", path, r.Status, r.Raw)
			}
		}
	}
	if n := p.fake.count(pt.merchant, ""); n != 0 {
		t.Errorf("provider called %d times", n)
	}
}

// A refund/reversal/commit/cancel of a transaction that this project never
// recorded is refused locally (404) without calling the provider.
func TestARCH07UnknownOriginalRefusedLocally(t *testing.T) {
	p := getPayEnv(t)
	pt := newPayTenant(t, p)
	before := p.fake.count(pt.merchant, "")
	for _, path := range []string{"/v1/payment/refund", "/v1/payment/reversal", "/v1/payment/commit", "/v1/payment/cancel"} {
		r := call(t, p.env, http.MethodPost, path, map[string]interface{}{"transaction_id": "TX-never-recorded", "amount": 1}, hdr(pt.TrustedKey, ""))
		if r.Status != http.StatusNotFound {
			t.Errorf("%s: want 404, got %d %s", path, r.Status, r.Raw)
		}
	}
	// Stripe: no local PaymentIntent → 404 before any Stripe call.
	for _, path := range []string{"/v1/stripe/payment-intents/pi_never/capture", "/v1/stripe/payment-intents/pi_never/cancel"} {
		if r := call(t, p.env, http.MethodPost, path, map[string]interface{}{}, hdr(pt.TrustedKey, "")); r.Status != http.StatusNotFound {
			t.Errorf("%s: want 404, got %d %s", path, r.Status, r.Raw)
		}
	}
	if r := call(t, p.env, http.MethodPost, "/v1/stripe/refund", map[string]interface{}{"stripe_payment_intent_id": "pi_never"}, hdr(pt.TrustedKey, "")); r.Status != http.StatusNotFound {
		t.Errorf("stripe refund: want 404, got %d %s", r.Status, r.Raw)
	}
	if n := p.fake.count(pt.merchant, "") - before; n != 0 {
		t.Errorf("provider called %d times", n)
	}
}

// Partial refunds never exceed the original, sequentially or concurrently,
// and a reversal after a partial refund is refused.
func TestARCH07RefundCeiling(t *testing.T) {
	p := getPayEnv(t)
	pt := newPayTenant(t, p)
	r := p.purchase(t, pt, 10, "")
	if r.Status != 200 || dataStr(r, "status") != "approved" {
		t.Fatalf("purchase: %d %s", r.Status, r.Raw)
	}
	tx := dataStr(r, "transaction_id")
	refund := func(amount float64) resp {
		return call(t, p.env, http.MethodPost, "/v1/payment/refund", map[string]interface{}{"transaction_id": tx, "amount": amount}, hdr(pt.TrustedKey, ""))
	}
	if r := refund(4); r.Status != 200 {
		t.Fatalf("refund 4: %d %s", r.Status, r.Raw)
	}
	if r := refund(4); r.Status != 200 {
		t.Fatalf("second refund 4: %d %s", r.Status, r.Raw)
	}
	calls := p.fake.count(pt.merchant, "HPP_REFUNDPURCHASE")
	if r := refund(4); r.Status != http.StatusUnprocessableEntity || r.errCode() != "REFUND_EXCEEDS_ORIGINAL" {
		t.Errorf("refund over ceiling: want 422 REFUND_EXCEEDS_ORIGINAL, got %d %s", r.Status, r.Raw)
	}
	if r := refund(2); r.Status != 200 {
		t.Errorf("refund of the exact remainder: %d %s", r.Status, r.Raw)
	}
	if r := call(t, p.env, http.MethodPost, "/v1/payment/reversal", map[string]interface{}{"transaction_id": tx}, hdr(pt.TrustedKey, "")); r.Status != http.StatusUnprocessableEntity {
		t.Errorf("reversal after full refund: want 422, got %d %s", r.Status, r.Raw)
	}
	if got := p.fake.count(pt.merchant, "HPP_REFUNDPURCHASE") - calls; got != 1 {
		t.Errorf("refused refunds reached the provider: %d calls", got)
	}

	// Concurrency: 8 parallel refunds of 3 against 10 → at most 3 succeed.
	r = p.purchase(t, pt, 10, "")
	tx = dataStr(r, "transaction_id")
	var ok int32
	var wg sync.WaitGroup
	for i := 0; i < 8; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			res := call(t, p.env, http.MethodPost, "/v1/payment/refund", map[string]interface{}{"transaction_id": tx, "amount": 3}, hdr(pt.TrustedKey, ""))
			if res.Status == 200 {
				atomic.AddInt32(&ok, 1)
			}
		}()
	}
	wg.Wait()
	if ok != 3 {
		t.Errorf("concurrent refunds: %d succeeded, want exactly 3", ok)
	}
	var sum float64
	if err := p.db.QueryRow(`SELECT COALESCE(sum(c.amount),0) FROM payment_transactions c JOIN payment_transactions o ON c.parent_transaction_id = o.id
		WHERE o.project_id = $1 AND o.transaction_id = $2 AND c.status = 'approved'`, pt.ProjectID, tx).Scan(&sum); err != nil {
		t.Fatal(err)
	}
	if sum > 10 {
		t.Errorf("refunded %.2f of 10", sum)
	}
}

// A hold is committed or cancelled once; never both.
func TestARCH07CommitCancelExclusive(t *testing.T) {
	p := getPayEnv(t)
	pt := newPayTenant(t, p)
	r := call(t, p.env, http.MethodPost, "/v1/payment/preauthorize",
		map[string]interface{}{"phone": phone(), "amount": 5, "reference_id": ref()}, hdr(pt.Key, ""))
	if r.Status != 200 {
		t.Fatalf("preauthorize: %d %s", r.Status, r.Raw)
	}
	hold := dataStr(r, "transaction_id")
	// Commit is only valid on a preauthorization, not a purchase.
	pr := p.purchase(t, pt, 5, "")
	if r := call(t, p.env, http.MethodPost, "/v1/payment/commit", map[string]interface{}{"transaction_id": dataStr(pr, "transaction_id")}, hdr(pt.TrustedKey, "")); r.Status != http.StatusNotFound {
		t.Errorf("commit of a purchase: want 404, got %d %s", r.Status, r.Raw)
	}
	if r := call(t, p.env, http.MethodPost, "/v1/payment/commit", map[string]interface{}{"transaction_id": hold}, hdr(pt.TrustedKey, "")); r.Status != 200 {
		t.Fatalf("commit: %d %s", r.Status, r.Raw)
	}
	for _, path := range []string{"/v1/payment/cancel", "/v1/payment/commit"} {
		r := call(t, p.env, http.MethodPost, path, map[string]interface{}{"transaction_id": hold}, hdr(pt.TrustedKey, ""))
		if r.Status != http.StatusConflict || r.errCode() != "INVALID_TRANSACTION_STATE" {
			t.Errorf("%s after commit: want 409 INVALID_TRANSACTION_STATE, got %d %s", path, r.Status, r.Raw)
		}
	}
	if n := p.fake.count(pt.merchant, "API_PREAUTHORIZE_COMMIT") + p.fake.count(pt.merchant, "API_PREAUTHORIZE_CANCEL"); n != 1 {
		t.Errorf("provider commit/cancel calls: %d, want 1", n)
	}
}

// A repeated request with the same Idempotency-Key (or the same merchant
// reference) returns the stored result without charging again; a request
// still in flight answers 409 IN_PROGRESS; a declined attempt releases it.
func TestARCH07Idempotency(t *testing.T) {
	p := getPayEnv(t)
	pt := newPayTenant(t, p)
	body := map[string]interface{}{"phone": phone(), "amount": 3, "reference_id": ref()}
	key := "idem-" + uuid.NewString()
	first := call(t, p.env, http.MethodPost, "/v1/payment/purchase", body, hdr(pt.Key, "", "Idempotency-Key", key))
	if first.Status != 200 {
		t.Fatalf("purchase: %d %s", first.Status, first.Raw)
	}
	again := call(t, p.env, http.MethodPost, "/v1/payment/purchase", body, hdr(pt.Key, "", "Idempotency-Key", key))
	if again.Status != 200 || again.data()["idempotent_replay"] != true || dataStr(again, "transaction_id") != dataStr(first, "transaction_id") {
		t.Errorf("replay: %d %s", again.Status, again.Raw)
	}
	// Same reference without a header is the same purchase.
	if r := call(t, p.env, http.MethodPost, "/v1/payment/purchase", body, hdr(pt.Key, "")); r.data()["idempotent_replay"] != true {
		t.Errorf("same reference replay: %d %s", r.Status, r.Raw)
	}
	if n := p.fake.count(pt.merchant, "API_PURCHASE"); n != 1 {
		t.Errorf("provider charged %d times, want 1", n)
	}
	// Another caller, or a different amount, reusing the reference learns
	// nothing about the stored payment.
	if r := call(t, p.env, http.MethodPost, "/v1/payment/purchase", body, hdr(pt.Key, pt.tokB)); r.Status != http.StatusConflict || r.errCode() != "IDEMPOTENCY_KEY_REUSED" || strings.Contains(r.Raw, dataStr(first, "transaction_id")) {
		t.Errorf("other user reusing a reference: want 409 IDEMPOTENCY_KEY_REUSED without data, got %d %s", r.Status, r.Raw)
	}
	other := map[string]interface{}{"phone": body["phone"], "amount": 500, "reference_id": body["reference_id"]}
	if r := call(t, p.env, http.MethodPost, "/v1/payment/purchase", other, hdr(pt.Key, "")); r.Status != http.StatusConflict || r.errCode() != "IDEMPOTENCY_KEY_REUSED" {
		t.Errorf("different amount reusing a reference: want 409, got %d %s", r.Status, r.Raw)
	}

	// Child idempotency: a retried refund with the same key is replayed.
	rk := "refund-" + uuid.NewString()
	rb := map[string]interface{}{"transaction_id": dataStr(first, "transaction_id"), "amount": 1}
	r1 := call(t, p.env, http.MethodPost, "/v1/payment/refund", rb, hdr(pt.TrustedKey, "", "Idempotency-Key", rk))
	r2 := call(t, p.env, http.MethodPost, "/v1/payment/refund", rb, hdr(pt.TrustedKey, "", "Idempotency-Key", rk))
	if r1.Status != 200 || r2.Status != 200 || r2.data()["idempotent_replay"] != true {
		t.Errorf("refund replay: %d %s / %d %s", r1.Status, r1.Raw, r2.Status, r2.Raw)
	}
	if n := p.fake.count(pt.merchant, "HPP_REFUNDPURCHASE"); n != 1 {
		t.Errorf("refund sent %d times, want 1", n)
	}
	if r := call(t, p.env, http.MethodPost, "/v1/payment/refund", map[string]interface{}{"transaction_id": rb["transaction_id"], "amount": 2}, hdr(pt.TrustedKey, "", "Idempotency-Key", rk)); r.Status != http.StatusConflict || r.errCode() != "IDEMPOTENCY_KEY_REUSED" {
		t.Errorf("refund key reused for another amount: want 409, got %d %s", r.Status, r.Raw)
	}

	// In flight: the provider blocks until released.
	release := make(chan struct{})
	entered := make(chan struct{}, 1)
	p.fake.hook(pt.merchant, "API_PURCHASE", func(w http.ResponseWriter, params map[string]interface{}) bool {
		entered <- struct{}{}
		<-release
		ti := params["transactionInfo"].(map[string]interface{})
		evidence, ok := p.fake.settleOriginal(pt.merchant, ti["referenceId"].(string), "APPROVED")
		if !ok {
			http.Error(w, "invalid synthetic settlement", http.StatusInternalServerError)
			return true
		}
		writeWaafi(w, "2001", "RCS_SUCCESS", evidence)
		return true
	})
	body2 := map[string]interface{}{"phone": phone(), "amount": 2, "reference_id": ref()}
	done := make(chan resp, 1)
	go func() { done <- call(t, p.env, http.MethodPost, "/v1/payment/purchase", body2, hdr(pt.Key, "")) }()
	<-entered
	if r := call(t, p.env, http.MethodPost, "/v1/payment/purchase", body2, hdr(pt.Key, "")); r.Status != http.StatusConflict || r.errCode() != "IN_PROGRESS" {
		t.Errorf("concurrent duplicate: want 409 IN_PROGRESS, got %d %s", r.Status, r.Raw)
	}
	close(release)
	if r := <-done; r.Status != 200 {
		t.Errorf("slow purchase: %d %s", r.Status, r.Raw)
	}

	// Declined → the same reference may be retried and reaches the provider.
	p.fake.hook(pt.merchant, "API_PURCHASE", func(w http.ResponseWriter, params map[string]interface{}) bool {
		ti := params["transactionInfo"].(map[string]interface{})
		if _, ok := p.fake.settleOriginal(pt.merchant, ti["referenceId"].(string), "DECLINED"); !ok {
			http.Error(w, "invalid synthetic decline", http.StatusInternalServerError)
			return true
		}
		writeWaafi(w, "5009", "declined", map[string]interface{}{})
		return true
	})
	body3 := map[string]interface{}{"phone": phone(), "amount": 2, "reference_id": ref()}
	if r := call(t, p.env, http.MethodPost, "/v1/payment/purchase", body3, hdr(pt.Key, "")); r.Status != http.StatusPaymentRequired {
		t.Errorf("declined: want 402, got %d %s", r.Status, r.Raw)
	}
	p.fake.hook(pt.merchant, "API_PURCHASE", nil)
	if r := call(t, p.env, http.MethodPost, "/v1/payment/purchase", body3, hdr(pt.Key, "")); r.Status != 200 || r.data()["idempotent_replay"] == true {
		t.Errorf("retry after decline: %d %s", r.Status, r.Raw)
	}
}

// A success envelope cannot release the reservation without complete matching
// direct-payment evidence. These responses intentionally violate the fake's
// trusted request-bound record, rather than weakening production validation.
func TestARCH07IncompleteProviderEvidenceKeepsReservation(t *testing.T) {
	p := getPayEnv(t)
	for _, tc := range []struct {
		name   string
		mutate func(map[string]interface{})
	}{
		{"missing reference", func(e map[string]interface{}) { delete(e, "referenceId") }},
		{"foreign reference", func(e map[string]interface{}) { e["referenceId"] = "foreign-reference" }},
		{"missing amount", func(e map[string]interface{}) { delete(e, "amount") }},
		{"wrong amount", func(e map[string]interface{}) { e["amount"] = "999.00" }},
		{"missing transaction", func(e map[string]interface{}) { delete(e, "transactionId") }},
		{"contradictory currency", func(e map[string]interface{}) { e["currency"] = "EUR" }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			pt := newPayTenant(t, p)
			reference := ref()
			incomplete := func(w http.ResponseWriter, _ map[string]interface{}) bool {
				evidence, ok := p.fake.settleOriginal(pt.merchant, reference, "APPROVED")
				if !ok {
					http.Error(w, "invalid synthetic settlement", http.StatusInternalServerError)
					return true
				}
				tc.mutate(evidence)
				writeWaafi(w, "2001", "RCS_SUCCESS", evidence)
				return true
			}
			p.fake.hook(pt.merchant, "API_PURCHASE", incomplete)
			p.fake.hook(pt.merchant, "HPP_GETTRANINFO", incomplete)
			defer p.fake.hook(pt.merchant, "API_PURCHASE", nil)
			defer p.fake.hook(pt.merchant, "HPP_GETTRANINFO", nil)
			body := map[string]interface{}{"phone": phone(), "amount": 4, "reference_id": reference}
			first := call(t, p.env, http.MethodPost, "/v1/payment/purchase", body, hdr(pt.Key, ""))
			if first.Status != 200 || dataStr(first, "status") != "unknown" {
				t.Fatalf("incomplete evidence: status %d outcome %s", first.Status, dataStr(first, "status"))
			}
			if status := txStatus(t, p.env, pt.ProjectID, "reference_id = $2 AND operation = 'purchase'", reference); status != "unknown" {
				t.Fatalf("incomplete evidence persisted outcome %s", status)
			}
			// Exercise reconciliation of an old synthetic reservation without
			// waiting or changing the real grace/clock/charge limiter. This does
			// not prove the live 15-second boundary.
			mustExec(t, p.env, `UPDATE payment_transactions SET created_at = NOW() - INTERVAL '1 minute' WHERE project_id = $1 AND reference_id = $2`, pt.ProjectID, reference)
			if replay := call(t, p.env, http.MethodPost, "/v1/payment/purchase", body, hdr(pt.Key, "")); replay.Status != http.StatusConflict || replay.errCode() != "IN_PROGRESS" {
				t.Errorf("unresolved reservation released: status %d code %s", replay.Status, replay.errCode())
			}
			if n := p.fake.count(pt.merchant, "API_PURCHASE"); n != 1 {
				t.Errorf("incomplete evidence caused %d charge attempts, want 1", n)
			}
			// The provider really has an approved record. Once the lookup
			// exposes its complete matching evidence, reconciliation must
			// resolve it without charging again.
			p.fake.hook(pt.merchant, "HPP_GETTRANINFO", nil)
			stored := p.fake.settle(t, pt.merchant, reference, "APPROVED")
			resolved := call(t, p.env, http.MethodPost, "/v1/payment/purchase", body, hdr(pt.Key, ""))
			if resolved.Status != 200 || dataStr(resolved, "status") != "approved" || resolved.data()["idempotent_replay"] != true || dataStr(resolved, "transaction_id") != stored["transactionId"] {
				t.Errorf("complete matching lookup failed to resolve replay: status %d outcome %s", resolved.Status, dataStr(resolved, "status"))
			}
			if n := p.fake.count(pt.merchant, "API_PURCHASE"); n != 1 {
				t.Errorf("matching lookup caused %d charge attempts, want 1", n)
			}
		})
	}
}

// A transport failure leaves an unknown outcome: the row is "timeout", the
// same purchase answers 409 until a status lookup reports an explicit state.
func TestARCH07UnknownOutcome(t *testing.T) {
	p := getPayEnv(t)
	pt := newPayTenant(t, p)
	p.fake.hook(pt.merchant, "API_PURCHASE", func(w http.ResponseWriter, _ map[string]interface{}) bool {
		hj, _ := w.(http.Hijacker)
		conn, _, _ := hj.Hijack()
		_ = conn.Close()
		return true
	})
	reference := ref()
	body := map[string]interface{}{"phone": phone(), "amount": 4, "reference_id": reference}
	if r := call(t, p.env, http.MethodPost, "/v1/payment/purchase", body, hdr(pt.Key, "")); r.Status != http.StatusBadGateway {
		t.Fatalf("transport failure: want 502, got %d %s", r.Status, r.Raw)
	}
	if s := txStatus(t, p.env, pt.ProjectID, "reference_id = $2 AND operation = 'purchase'", reference); s != "timeout" {
		t.Fatalf("row status %q, want timeout", s)
	}
	p.fake.hook(pt.merchant, "API_PURCHASE", nil)
	charges := p.fake.count(pt.merchant, "API_PURCHASE")
	if r := call(t, p.env, http.MethodPost, "/v1/payment/purchase", body, hdr(pt.Key, "")); r.Status != http.StatusConflict || r.errCode() != "IN_PROGRESS" {
		t.Errorf("retry while unknown: want 409 IN_PROGRESS, got %d %s", r.Status, r.Raw)
	}
	// Past the grace period, a lookup that proves only that the lookup worked
	// does not resolve the outcome.
	mustExec(t, p.env, `UPDATE payment_transactions SET created_at = NOW() - INTERVAL '1 minute' WHERE project_id = $1 AND reference_id = $2`, pt.ProjectID, reference)
	p.fake.hook(pt.merchant, "HPP_GETTRANINFO", func(w http.ResponseWriter, _ map[string]interface{}) bool {
		writeWaafi(w, "2001", "RCS_SUCCESS", map[string]interface{}{})
		return true
	})
	if r := call(t, p.env, http.MethodPost, "/v1/payment/purchase", body, hdr(pt.Key, "")); r.Status != http.StatusConflict {
		t.Errorf("lookup without state: want 409, got %d %s", r.Status, r.Raw)
	}
	// Complete matching evidence resolves it: the stored result is replayed.
	settled := p.fake.settle(t, pt.merchant, reference, "APPROVED")
	p.fake.hook(pt.merchant, "HPP_GETTRANINFO", func(w http.ResponseWriter, _ map[string]interface{}) bool {
		writeWaafi(w, "2001", "RCS_SUCCESS", settled)
		return true
	})
	r := call(t, p.env, http.MethodPost, "/v1/payment/purchase", body, hdr(pt.Key, ""))
	if r.Status != 200 || r.data()["idempotent_replay"] != true || dataStr(r, "transaction_id") != settled["transactionId"] {
		t.Errorf("reconciled replay: %d %s", r.Status, r.Raw)
	}
	if n := p.fake.count(pt.merchant, "API_PURCHASE") - charges; n != 0 {
		t.Errorf("unknown outcome charged again: %d", n)
	}
	p.fake.hook(pt.merchant, "HPP_GETTRANINFO", nil)

	// A reference retried after a decline: a lookup by reference may describe
	// the declined first attempt, so it must not release the unknown second.
	ref2 := ref()
	body2 := map[string]interface{}{"phone": phone(), "amount": 4, "reference_id": ref2}
	p.fake.hook(pt.merchant, "API_PURCHASE", func(w http.ResponseWriter, params map[string]interface{}) bool {
		ti := params["transactionInfo"].(map[string]interface{})
		if _, ok := p.fake.settleOriginal(pt.merchant, ti["referenceId"].(string), "DECLINED"); !ok {
			http.Error(w, "invalid synthetic decline", http.StatusInternalServerError)
			return true
		}
		writeWaafi(w, "5009", "declined", map[string]interface{}{})
		return true
	})
	call(t, p.env, http.MethodPost, "/v1/payment/purchase", body2, hdr(pt.Key, ""))
	p.fake.hook(pt.merchant, "API_PURCHASE", func(w http.ResponseWriter, _ map[string]interface{}) bool {
		hj, _ := w.(http.Hijacker)
		conn, _, _ := hj.Hijack()
		_ = conn.Close()
		return true
	})
	call(t, p.env, http.MethodPost, "/v1/payment/purchase", body2, hdr(pt.Key, ""))
	p.fake.hook(pt.merchant, "API_PURCHASE", nil)
	mustExec(t, p.env, `UPDATE payment_transactions SET created_at = NOW() - INTERVAL '1 minute' WHERE project_id = $1 AND reference_id = $2`, pt.ProjectID, ref2)
	p.fake.hook(pt.merchant, "HPP_GETTRANINFO", func(w http.ResponseWriter, _ map[string]interface{}) bool {
		writeWaafi(w, "2001", "RCS_SUCCESS", map[string]interface{}{"state": "DECLINED"})
		return true
	})
	charges = p.fake.count(pt.merchant, "API_PURCHASE")
	if r := call(t, p.env, http.MethodPost, "/v1/payment/purchase", body2, hdr(pt.Key, "")); r.Status != http.StatusConflict {
		t.Errorf("ambiguous lookup released an unknown attempt: %d %s", r.Status, r.Raw)
	}
	if n := p.fake.count(pt.merchant, "API_PURCHASE") - charges; n != 0 {
		t.Errorf("second charge after an ambiguous lookup: %d", n)
	}
	p.fake.hook(pt.merchant, "HPP_GETTRANINFO", nil)
}

// Reads are scoped to the caller; non-trusted responses carry no provider
// raw data and a masked phone number.
func TestARCH07ReadOwnershipAndMasking(t *testing.T) {
	p := getPayEnv(t)
	pt := newPayTenant(t, p)
	byA := p.purchase(t, pt, 1, pt.tokA)
	byKey := p.purchase(t, pt, 1, "")
	if byA.Status != 200 || byKey.Status != 200 {
		t.Fatalf("purchases: %s / %s", byA.Raw, byKey.Raw)
	}
	idOf := func(reference string) string {
		var id string
		if err := p.db.QueryRow(`SELECT id FROM payment_transactions WHERE project_id = $1 AND reference_id = $2 AND operation = 'purchase'`, pt.ProjectID, reference).Scan(&id); err != nil {
			t.Fatal(err)
		}
		return id
	}
	aID, keyID := idOf(dataStr(byA, "reference_id")), idOf(dataStr(byKey, "reference_id"))
	var owner string
	_ = p.db.QueryRow(`SELECT COALESCE(user_id,'') FROM payment_transactions WHERE id = $1`, aID).Scan(&owner)
	if owner != pt.userA.ID.String() {
		t.Errorf("purchase owner %q, want user A", owner)
	}
	for _, tc := range []struct {
		label, key, token, id string
		want                  int
	}{
		{"A reads own", pt.Key, pt.tokA, aID, 200},
		{"B reads A's", pt.Key, pt.tokB, aID, 404},
		{"key-only reads A's (transition ended: refused)", pt.Key, "", aID, 404},
		{"A reads an unowned purchase", pt.Key, pt.tokA, keyID, 200},
		{"key-only reads key-only purchase", pt.Key, "", keyID, 200},
		{"trusted reads A's", pt.TrustedKey, "", aID, 200},
	} {
		r := call(t, p.env, http.MethodGet, "/v1/payment/transaction/"+tc.id, nil, hdr(tc.key, tc.token))
		if r.Status != tc.want {
			t.Errorf("%s: want %d, got %d %s", tc.label, tc.want, r.Status, r.Raw)
			continue
		}
		if r.Status != 200 {
			continue
		}
		ph, _ := r.data()["phone"].(string)
		_, hasRaw := r.data()["raw_response"]
		if tc.key == pt.TrustedKey {
			if strings.Contains(ph, "*") {
				t.Errorf("%s: trusted read masked the phone", tc.label)
			}
		} else if !strings.HasPrefix(ph, "*") || (hasRaw && r.data()["raw_response"] != nil) {
			t.Errorf("%s: unmasked phone or raw data for a non-trusted caller: %s", tc.label, r.Raw)
		}
	}
	// Key-only status lookup of a user's payment is refused too.
	if r := call(t, p.env, http.MethodGet, "/v1/payment/status?reference_id="+dataStr(byA, "reference_id"), nil, hdr(pt.Key, "")); r.Status != http.StatusNotFound {
		t.Errorf("key-only status of a user's payment: want 404, got %d %s", r.Status, r.Raw)
	}
	// A signed-in user allowed by payments.merchant reads any payment.
	mustExec(t, p.env, `INSERT INTO project_policies(project_id,name,expression) VALUES($1,'payments.merchant','"auth"'::jsonb) ON CONFLICT (project_id,name) DO UPDATE SET expression=EXCLUDED.expression`, pt.ProjectID)
	if r := call(t, p.env, http.MethodGet, "/v1/payment/transaction/"+aID, nil, hdr(pt.Key, pt.tokB)); r.Status != 200 {
		t.Errorf("merchant-policy user reads A's payment: %d %s", r.Status, r.Raw)
	}
	mustExec(t, p.env, `DELETE FROM project_policies WHERE project_id=$1 AND name='payments.merchant'`, pt.ProjectID)
	before := p.fake.count(pt.merchant, "HPP_GETTRANINFO")
	if r := call(t, p.env, http.MethodGet, "/v1/payment/status?reference_id="+dataStr(byA, "reference_id"), nil, hdr(pt.Key, pt.tokB)); r.Status != http.StatusNotFound {
		t.Errorf("B status of A's purchase: want 404, got %d %s", r.Status, r.Raw)
	}
	if r := call(t, p.env, http.MethodGet, "/v1/payment/status?reference_id=never-recorded", nil, hdr(pt.Key, "")); r.Status != http.StatusNotFound {
		t.Errorf("status of an unrecorded reference: want 404, got %d %s", r.Status, r.Raw)
	}
	if n := p.fake.count(pt.merchant, "HPP_GETTRANINFO") - before; n != 0 {
		t.Errorf("refused status lookups reached the provider: %d", n)
	}
	if r := call(t, p.env, http.MethodGet, "/v1/payment/status?reference_id="+dataStr(byA, "reference_id"), nil, hdr(pt.Key, pt.tokA)); r.Status != 200 || r.data()["raw"] != nil {
		t.Errorf("A status of own purchase: %d %s", r.Status, r.Raw)
	}
	// B's own transaction id plus A's reference: only B's row reaches the provider.
	byB := p.purchase(t, pt, 1, pt.tokB)
	var seen []string
	p.fake.hook(pt.merchant, "HPP_GETTRANINFO", func(w http.ResponseWriter, params map[string]interface{}) bool {
		r, _ := params["referenceId"].(string)
		seen = append(seen, r)
		writeWaafi(w, "2001", "RCS_SUCCESS", map[string]interface{}{})
		return true
	})
	call(t, p.env, http.MethodGet, "/v1/payment/status?transaction_id="+dataStr(byB, "transaction_id")+"&reference_id="+dataStr(byA, "reference_id"), nil, hdr(pt.Key, pt.tokB))
	p.fake.hook(pt.merchant, "HPP_GETTRANINFO", nil)
	for _, r := range seen {
		if r == dataStr(byA, "reference_id") {
			t.Errorf("A's reference was sent to the provider on B's status call")
		}
	}
	// An invalid or expired token is ignored on payment routes (0.5.x SDKs
	// attach the stored token automatically); the purchase is unowned.
	bad := p.purchase(t, pt, 1, "not-a-valid-token")
	if bad.Status != 200 {
		t.Errorf("purchase with an invalid token: %d %s", bad.Status, bad.Raw)
	}
}

// Wallet prompts are bounded per destination phone.
func TestARCH07ChargeRateLimitPerPhone(t *testing.T) {
	p := getPayEnv(t)
	pt := newPayTenant(t, p)
	ph := phone()
	variants := []string{ph, "+" + ph, ph[:3] + " " + ph[3:], ph, "+" + ph, ph}
	var last resp
	for i := 0; i < 6; i++ {
		last = call(t, p.env, http.MethodPost, "/v1/payment/purchase", map[string]interface{}{"phone": variants[i], "amount": 1, "reference_id": ref()}, hdr(pt.Key, ""))
	}
	if last.Status != http.StatusTooManyRequests || last.errCode() != "RATE_LIMITED" {
		t.Errorf("6th prompt to one phone: want 429 RATE_LIMITED, got %d %s", last.Status, last.Raw)
	}
	if n := p.fake.count(pt.merchant, "API_PURCHASE"); n != 5 {
		t.Errorf("provider prompts: %d, want 5", n)
	}
}

// HPP callback URLs: https only and, when configured, an allowlisted host.
func TestARCH07HPPCallbackHosts(t *testing.T) {
	p := getPayEnv(t)
	pt := newPayTenant(t, p)
	hpp := func(success string) resp {
		return call(t, p.env, http.MethodPost, "/v1/payment/hpp/purchase", map[string]interface{}{
			"amount": 2, "reference_id": ref(), "success_callback_url": success, "failure_callback_url": success,
		}, hdr(pt.Key, ""))
	}
	if r := hpp("http://shop.example.test/ok"); r.Status != http.StatusUnprocessableEntity || r.errCode() != "CALLBACK_HOST_NOT_ALLOWED" {
		t.Errorf("http callback: want 422, got %d %s", r.Status, r.Raw)
	}
	if r := hpp("https://anything.example.test/ok"); r.Status != 200 {
		t.Errorf("https callback without an allowlist (transition): %d %s", r.Status, r.Raw)
	}
	mustExec(t, p.env, `UPDATE payment_gateways SET callback_hosts = ARRAY['shop.example.test','*.cdn.example.test'] WHERE project_id = $1`, pt.ProjectID)
	if r := hpp("https://evil.example.test/ok"); r.Status != http.StatusUnprocessableEntity {
		t.Errorf("unlisted host: want 422, got %d %s", r.Status, r.Raw)
	}
	for _, u := range []string{"https://shop.example.test/ok", "https://a.cdn.example.test/ok"} {
		if r := hpp(u); r.Status != 200 {
			t.Errorf("%s: %d %s", u, r.Status, r.Raw)
		}
	}
}

// A created HPP session is recorded as pending (not a payment): a retry
// returns the same page; it cannot be refunded until a lookup reports it paid.
func TestARCH07HPPSessionIsPendingUntilPaid(t *testing.T) {
	p := getPayEnv(t)
	pt := newPayTenant(t, p)
	reference := ref()
	body := map[string]interface{}{"amount": 3, "reference_id": reference, "success_callback_url": "https://shop.example.test/ok"}
	first := call(t, p.env, http.MethodPost, "/v1/payment/hpp/purchase", body, hdr(pt.Key, ""))
	if first.Status != 200 || dataStr(first, "hpp_url") == "" {
		t.Fatalf("hpp: %d %s", first.Status, first.Raw)
	}
	if s := txStatus(t, p.env, pt.ProjectID, "reference_id = $2", reference); s != "pending" {
		t.Errorf("HPP row status %q, want pending", s)
	}
	again := call(t, p.env, http.MethodPost, "/v1/payment/hpp/purchase", body, hdr(pt.Key, ""))
	if again.Status != 200 || dataStr(again, "hpp_url") != dataStr(first, "hpp_url") || again.data()["idempotent_replay"] != true {
		t.Errorf("HPP retry: %d %s", again.Status, again.Raw)
	}
	refund := func() resp {
		return call(t, p.env, http.MethodPost, "/v1/payment/refund", map[string]interface{}{"reference_id": reference, "amount": 1}, hdr(pt.TrustedKey, ""))
	}
	p.fake.hook(pt.merchant, "HPP_GETTRANINFO", func(w http.ResponseWriter, _ map[string]interface{}) bool {
		writeWaafi(w, "2001", "RCS_SUCCESS", map[string]interface{}{})
		return true
	})
	if r := refund(); r.Status != http.StatusConflict || r.errCode() != "INVALID_TRANSACTION_STATE" {
		t.Errorf("refund of an unpaid session: want 409, got %d %s", r.Status, r.Raw)
	}
	paid := p.fake.settle(t, pt.merchant, reference, "APPROVED")
	p.fake.hook(pt.merchant, "HPP_GETTRANINFO", func(w http.ResponseWriter, _ map[string]interface{}) bool {
		writeWaafi(w, "2001", "RCS_SUCCESS", paid)
		return true
	})
	if r := refund(); r.Status != 200 {
		t.Errorf("refund once paid: %d %s", r.Status, r.Raw)
	}
	p.fake.hook(pt.merchant, "HPP_GETTRANINFO", nil)
	if n := p.fake.count(pt.merchant, "HPP_REFUNDPURCHASE"); n != 1 {
		t.Errorf("refund calls %d, want 1", n)
	}
}

// Trusted amounts: an order document in a write-protected collection sets
// the charged amount; client amounts are ignored; unprotected collections,
// other users' orders and paid orders are refused.
func TestARCH07OrderAmountFromProtectedDocument(t *testing.T) {
	p := getPayEnv(t)
	pt := newPayTenant(t, p)
	base := getEnv(t)
	setRules := func(collection, rules string) {
		mustExec(t, base, `INSERT INTO db_rules(project_id,collection,rules,version,is_deployed) VALUES($1,$2,$3::jsonb,1,TRUE)
			ON CONFLICT (project_id,collection) DO UPDATE SET rules=EXCLUDED.rules, version=db_rules.version+1, is_deployed=TRUE`, pt.ProjectID, collection, rules)
	}
	seed := func(collection, docID string, data map[string]interface{}) {
		setRules(collection, `{"read":"public","write":"public"}`)
		_ = call(t, base, http.MethodPost, "/v1/database/collections", map[string]interface{}{"name": collection}, hdr(pt.Key, ""))
		setRules(collection, `{"read":"public","write":"public"}`)
		if r := call(t, base, http.MethodPost, "/v1/database/collections/"+collection+"/documents", map[string]interface{}{"doc_id": docID, "data": data}, hdr(pt.Key, "")); r.Status != 201 {
			t.Fatalf("seed %s/%s: %d %s", collection, docID, r.Status, r.Raw)
		}
	}
	seed("orders", "o1", map[string]interface{}{"amount": 7.5, "currency": "usd", "user_id": pt.userA.ID.String()})
	seed("orders", "paid", map[string]interface{}{"amount": 3, "paid": true})
	seed("open_orders", "o2", map[string]interface{}{"amount": 1})
	setRules("orders", `{"read":"auth","write":false}`)
	setRules("open_orders", `{"read":"auth","write":"auth"}`)

	buy := func(collection, doc, token string) resp {
		return call(t, p.env, http.MethodPost, "/v1/payment/purchase", map[string]interface{}{
			"phone": phone(), "amount": 0.01, "reference_id": ref(), "order": map[string]string{"collection": collection, "doc_id": doc},
		}, hdr(pt.Key, token))
	}
	r := buy("orders", "o1", pt.tokA)
	if r.Status != 200 {
		t.Fatalf("order purchase: %d %s", r.Status, r.Raw)
	}
	if got := p.fake.amounts(pt.merchant, "API_PURCHASE"); len(got) != 1 || got[0] != "7.50" {
		t.Errorf("charged amounts %v, want [7.50] from the order", got)
	}
	for _, tc := range []struct{ label, collection, doc, token string }{
		{"other user's order", "orders", "o1", pt.tokB},
		{"anonymous caller of a user's order", "orders", "o1", ""},
		{"paid order", "orders", "paid", pt.tokA},
		{"unprotected collection", "open_orders", "o2", pt.tokA},
		{"missing document", "orders", "nope", pt.tokA},
	} {
		if r := buy(tc.collection, tc.doc, tc.token); r.Status != http.StatusUnprocessableEntity || r.errCode() != "ORDER_NOT_PAYABLE" {
			t.Errorf("%s: want 422 ORDER_NOT_PAYABLE, got %d %s", tc.label, r.Status, r.Raw)
		}
	}
	if n := p.fake.count(pt.merchant, "API_PURCHASE"); n != 1 {
		t.Errorf("refused orders reached the provider: %d calls", n)
	}
}

// Stripe webhooks: signature verified with the project's stored secret;
// replays are harmless; a final PaymentIntent is never moved back.
func TestARCH07StripeWebhook(t *testing.T) {
	p := getPayEnv(t)
	pt := newPayTenant(t, p)
	url := "/v1/stripe/webhook/" + pt.ProjectID.String()
	post := func(payload []byte, sig string) resp {
		req, _ := http.NewRequest(http.MethodPost, p.base+url, strings.NewReader(string(payload)))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Stripe-Signature", sig)
		res, err := p.client.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		defer res.Body.Close()
		b, _ := io.ReadAll(bufio.NewReader(res.Body))
		out := resp{Status: res.StatusCode, Raw: string(b)}
		_ = json.Unmarshal(b, &out.Body)
		return out
	}
	event := func(id, status string) []byte {
		b, _ := json.Marshal(map[string]interface{}{
			"id": id, "object": "event", "type": "payment_intent." + status, "created": time.Now().Unix(), "api_version": "2025-01-27.acacia",
			"data": map[string]interface{}{"object": map[string]interface{}{"id": "pi_test_1", "object": "payment_intent", "status": status}},
		})
		return b
	}
	if r := post(event("evt_0", "succeeded"), "t=1,v1=bad"); r.Status != http.StatusNotFound {
		t.Errorf("webhook without configuration: want 404, got %d %s", r.Status, r.Raw)
	}
	secret := "whsec_test_" + uuid.NewString()
	enc, err := crypto.Encrypt(crypto.DeriveKey(testSecret), secret)
	if err != nil {
		t.Fatal(err)
	}
	mustExec(t, p.env, `INSERT INTO stripe_gateways (project_id, status, environment, restricted_key_encrypted, publishable_key, webhook_secret_encrypted, api_version, currency)
		VALUES ($1,'active','sandbox','','pk_test_x',$2,'2025-01-27.acacia','usd')`, pt.ProjectID, enc)
	mustExec(t, p.env, `INSERT INTO stripe_payment_intents (project_id, stripe_pi_id, stripe_customer_id, order_id, amount_minor, currency, status, capture_method, client_secret, description, metadata)
		VALUES ($1,'pi_test_1','','o1',500,'usd','requires_payment_method','automatic','','', '{}'::jsonb)`, pt.ProjectID)
	piStatus := func() string {
		var s string
		_ = p.db.QueryRow(`SELECT status FROM stripe_payment_intents WHERE project_id = $1 AND stripe_pi_id = 'pi_test_1'`, pt.ProjectID).Scan(&s)
		return s
	}
	sign := func(payload []byte) string {
		return webhook.GenerateTestSignedPayload(&webhook.UnsignedPayload{Payload: payload, Secret: secret, Timestamp: time.Now()}).Header
	}

	ok := event("evt_1", "succeeded")
	if r := post(ok, "t=1,v1=deadbeef"); r.Status != http.StatusBadRequest || r.errCode() != "INVALID_SIGNATURE" {
		t.Errorf("bad signature: want 400 INVALID_SIGNATURE, got %d %s", r.Status, r.Raw)
	}
	wrong := webhook.GenerateTestSignedPayload(&webhook.UnsignedPayload{Payload: ok, Secret: "whsec_other", Timestamp: time.Now()}).Header
	if r := post(ok, wrong); r.Status != http.StatusBadRequest {
		t.Errorf("another secret: want 400, got %d %s", r.Status, r.Raw)
	}
	if piStatus() != "requires_payment_method" {
		t.Fatal("rejected webhook changed the PaymentIntent")
	}
	if r := post(ok, sign(ok)); r.Status != 200 {
		t.Fatalf("valid webhook: %d %s", r.Status, r.Raw)
	}
	if s := piStatus(); s != "succeeded" {
		t.Errorf("status %q, want succeeded", s)
	}
	if r := post(ok, sign(ok)); r.Status != 200 {
		t.Errorf("replay: %d %s", r.Status, r.Raw)
	}
	late := event("evt_2", "processing")
	if r := post(late, sign(late)); r.Status != 200 {
		t.Errorf("late event: %d %s", r.Status, r.Raw)
	}
	if s := piStatus(); s != "succeeded" {
		t.Errorf("late event moved a final PaymentIntent to %q", s)
	}
	// Out of order on a non-final PaymentIntent: the older event is ignored.
	mustExec(t, p.env, `INSERT INTO stripe_payment_intents (project_id, stripe_pi_id, stripe_customer_id, order_id, amount_minor, currency, status, capture_method, client_secret, description, metadata)
		VALUES ($1,'pi_test_2','','o2',500,'usd','requires_payment_method','automatic','','', '{}'::jsonb)`, pt.ProjectID)
	ev := func(id, status string, created int64) []byte {
		b, _ := json.Marshal(map[string]interface{}{"id": id, "object": "event", "type": "payment_intent." + status, "created": created, "livemode": false,
			"data": map[string]interface{}{"object": map[string]interface{}{"id": "pi_test_2", "object": "payment_intent", "status": status}}})
		return b
	}
	newer, older := ev("evt_new", "processing", time.Now().Unix()), ev("evt_old", "requires_action", time.Now().Unix()-100)
	post(newer, sign(newer))
	post(older, sign(older))
	var st2 string
	_ = p.db.QueryRow(`SELECT status FROM stripe_payment_intents WHERE project_id = $1 AND stripe_pi_id = 'pi_test_2'`, pt.ProjectID).Scan(&st2)
	if st2 != "processing" {
		t.Errorf("older event applied: status %q", st2)
	}
	live := ev("evt_live", "succeeded", time.Now().Unix()+10)
	live = []byte(strings.Replace(string(live), `"livemode":false`, `"livemode":true`, 1))
	post(live, sign(live))
	_ = p.db.QueryRow(`SELECT status FROM stripe_payment_intents WHERE project_id = $1 AND stripe_pi_id = 'pi_test_2'`, pt.ProjectID).Scan(&st2)
	if st2 != "processing" {
		t.Errorf("live-mode event applied to a sandbox gateway: status %q", st2)
	}
	var n int
	_ = p.db.QueryRow(`SELECT count(*) FROM stripe_webhook_events WHERE project_id = $1 AND stripe_event_id IN ('evt_1','evt_2')`, pt.ProjectID).Scan(&n)
	if n != 2 {
		t.Errorf("recorded webhook events: %d, want 2", n)
	}
}

// The owner API manages the HPP callback host allowlist (ARCH-09).
func TestARCH07CallbackHostsOwnerAPI(t *testing.T) {
	p := getPayEnv(t)
	pt := newPayTenant(t, p)
	url := "/api/v1/projects/" + pt.ProjectID.String() + "/payment/gateway/callback-hosts"
	owner := map[string]string{"Authorization": "Bearer " + pt.AdminJWT}
	if r := call(t, p.env, http.MethodPut, url, map[string]interface{}{"hosts": []string{"https://evil.test/x"}}, owner); r.Status != 422 || r.errCode() != "INVALID_CALLBACK_HOST" {
		t.Errorf("invalid host: %d %s", r.Status, r.Raw)
	}
	if r := call(t, p.env, http.MethodPut, url, map[string]interface{}{"hosts": []string{"Shop.Example.test", "*.cdn.example.test", "shop.example.test"}}, owner); r.Status != 200 {
		t.Fatalf("save hosts: %d %s", r.Status, r.Raw)
	}
	r := call(t, p.env, http.MethodGet, url, nil, owner)
	hosts, _ := r.data()["hosts"].([]interface{})
	if r.Status != 200 || len(hosts) != 2 || hosts[0] != "shop.example.test" {
		t.Errorf("get hosts: %d %s", r.Status, r.Raw)
	}
	hpp := func(u string) resp {
		return call(t, p.env, http.MethodPost, "/v1/payment/hpp/purchase", map[string]interface{}{"amount": 2, "reference_id": ref(), "success_callback_url": u}, hdr(pt.Key, ""))
	}
	if r := hpp("https://other.example.test/ok"); r.Status != 422 {
		t.Errorf("unlisted host after save: %d", r.Status)
	}
	if r := hpp("https://shop.example.test/ok"); r.Status != 200 {
		t.Errorf("listed host: %d %s", r.Status, r.Raw)
	}
	if r := call(t, p.env, http.MethodPut, url, map[string]interface{}{"hosts": []string{}}, owner); r.Status != 200 {
		t.Errorf("clear hosts: %d", r.Status)
	}
	if r := hpp("https://other.example.test/ok"); r.Status != 200 {
		t.Errorf("cleared allowlist (transition): %d", r.Status)
	}
}
