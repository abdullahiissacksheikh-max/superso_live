package paymentservice

import (
	"context"
	"encoding/json"
	"errors"
	"math"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/google/uuid"
	waaficlient "superso.io/core/internal/modules/payment/client"
	paymentdto "superso.io/core/internal/modules/payment/dto"
	paymenterrors "superso.io/core/internal/modules/payment/errors"
	paymentmodel "superso.io/core/internal/modules/payment/model"
	paymentrepo "superso.io/core/internal/modules/payment/repository"
)

func TestWaafiTransactionOutcomeRequiresExplicitEvidence(t *testing.T) {
	tests := []struct {
		name, code, errorCode string
		httpStatus            int
		params                map[string]interface{}
		want                  string
	}{
		{"approved purchase", "2001", "0", 200, map[string]interface{}{"state": "APPROVED", "transactionId": "T1"}, "approved"},
		{"approved hold commit cancel or refund operation", "2001", "0", 200, map[string]interface{}{"state": "approved", "transactionId": "T1"}, "approved"},
		{"lookup approved", "2001", "0", 200, map[string]interface{}{"status": "Approved", "tranStatusDesc": "Approved", "transactionId": "T1"}, "approved"},
		{"request accepted without payment state", "2001", "0", 200, map[string]interface{}{"transactionId": "T1"}, "unknown"},
		{"missing transaction identity", "2001", "0", 200, map[string]interface{}{"state": "APPROVED"}, "unknown"},
		{"declined despite request success", "2001", "0", 200, map[string]interface{}{"state": "DECLINED"}, "declined"},
		{"failed despite request success", "2001", "0", 200, map[string]interface{}{"state": "FAILED"}, "failed"},
		{"cancelled despite request success", "2001", "0", 200, map[string]interface{}{"state": "CANCELLED"}, "cancelled"},
		{"pending", "2001", "0", 200, map[string]interface{}{"state": "PENDING"}, "pending"},
		{"unrecognised state", "2001", "0", 200, map[string]interface{}{"state": "COMPLETED", "transactionId": "T1"}, "unknown"},
		{"numeric state is not guessed", "2001", "0", 200, map[string]interface{}{"state": 3, "transactionId": "T1"}, "unknown"},
		{"conflicting states", "2001", "0", 200, map[string]interface{}{"state": "APPROVED", "status": "DECLINED", "transactionId": "T1"}, "unknown"},
		{"conflicting error code", "2001", "E1", 200, map[string]interface{}{"state": "APPROVED", "transactionId": "T1"}, "unknown"},
		{"HTTP failure cannot approve", "2001", "0", 503, map[string]interface{}{"state": "APPROVED", "transactionId": "T1"}, "unknown"},
		{"HTTP failure cannot release key", "5009", "E1", 503, nil, "unknown"},
		{"known decline", "5009", "E1", 200, nil, "declined"},
		{"known decline with matching state", "5009", "E1", 200, map[string]interface{}{"state": "DECLINED"}, "declined"},
		{"known decline with malformed state", "5009", "E1", 200, map[string]interface{}{"state": 3}, "unknown"},
		{"known timeout", "5007", "E1", 200, nil, "timeout"},
		{"known cancellation", "5050", "E1", 200, nil, "cancelled"},
		{"unknown failure keeps reservation", "5001", "E1", 200, nil, "unknown"},
		{"contradictory rejection keeps reservation", "5009", "E1", 200, map[string]interface{}{"state": "APPROVED", "transactionId": "T1"}, "unknown"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := waafiStatusToTxStatus(&waaficlient.Response{ResponseCode: tt.code, ErrorCode: tt.errorCode, HTTPStatus: tt.httpStatus, Params: tt.params})
			if got != tt.want {
				t.Fatalf("status=%q want %q", got, tt.want)
			}
		})
	}
	if got := waafiStatusToTxStatus(nil); got != "unknown" {
		t.Fatalf("nil status=%q", got)
	}
}

type outcomeRepository struct {
	reads, failRead, gatewayReads int
	gatewayRepo
	rows     []*paymentmodel.PaymentTransaction
	outcomes []paymentrepo.TransactionOutcome
	attempts int
}

func (r *outcomeRepository) FindByIdempotencyKey(_ context.Context, pid uuid.UUID, key string) (*paymentmodel.PaymentTransaction, error) {
	r.reads++
	if r.reads == r.failRead {
		return nil, errors.New("fixture read failure")
	}
	for _, row := range r.rows {
		if row.ProjectID == pid && row.IdempotencyKey == key && key != "" {
			cp := *row
			return &cp, nil
		}
	}
	return nil, paymenterrors.ErrTransactionNotFound
}
func (r *outcomeRepository) GetTransactionByID(_ context.Context, id, projectID uuid.UUID) (*paymentmodel.PaymentTransaction, error) {
	for _, row := range r.rows {
		if row.ID == id && row.ProjectID == projectID {
			cp := *row
			return &cp, nil
		}
	}
	return nil, paymenterrors.ErrTransactionNotFound
}

func (r *outcomeRepository) GetTransactionByWaafiID(_ context.Context, projectID uuid.UUID, transactionID string) (*paymentmodel.PaymentTransaction, error) {
	for _, row := range r.rows {
		if row.ProjectID == projectID && row.TransactionID == transactionID {
			cp := *row
			return &cp, nil
		}
	}
	return nil, paymenterrors.ErrTransactionNotFound
}
func (r *outcomeRepository) GetTransactionByReference(_ context.Context, projectID uuid.UUID, referenceID string) (*paymentmodel.PaymentTransaction, error) {
	for _, row := range r.rows {
		if row.ProjectID == projectID && row.ReferenceID == referenceID {
			cp := *row
			return &cp, nil
		}
	}
	return nil, paymenterrors.ErrTransactionNotFound
}

func (r *outcomeRepository) CreateTransaction(_ context.Context, row *paymentmodel.PaymentTransaction) (*paymentmodel.PaymentTransaction, error) {
	cp := *row
	cp.ID = uuid.New()
	cp.CreatedAt = time.Now()
	r.rows = append(r.rows, &cp)
	return &cp, nil
}
func (r *outcomeRepository) FinalizeTransaction(_ context.Context, pid, id uuid.UUID, out paymentrepo.TransactionOutcome) error {
	for _, row := range r.rows {
		if row.ProjectID == pid && row.ID == id {
			row.Status = out.Status
			row.TransactionID = out.TransactionID
			row.OrderID = out.OrderID
			row.RawResponse = out.Raw
			if out.ReleaseKey {
				row.IdempotencyKey = ""
			}
			r.outcomes = append(r.outcomes, out)
			return nil
		}
	}
	return errors.New("missing row")
}
func (r *outcomeRepository) CreateLog(_ context.Context, l *paymentmodel.PaymentLog) (*paymentmodel.PaymentLog, error) {
	return l, nil
}
func (r *outcomeRepository) CountAttempts(context.Context, uuid.UUID, string) (int, error) {
	return r.attempts, nil
}
func (r *outcomeRepository) GetCallbackHosts(context.Context, uuid.UUID) ([]string, error) {
	return []string{"checkout.example.test"}, nil
}

func outcomeService(t *testing.T, params map[string]interface{}, hpp bool) (*paymentService, *outcomeRepository, *int) {
	t.Helper()
	calls := new(int)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		*calls++
		_ = json.NewEncoder(w).Encode(map[string]interface{}{"responseCode": "2001", "errorCode": "0", "params": params})
	}))
	t.Cleanup(srv.Close)
	repo := &outcomeRepository{attempts: 1}
	svc := NewWithURLValidator(repo, "synthetic-outcome-fixture-not-a-real-secret", func(string) error { return nil }).(*paymentService)
	request := paymentdto.SaveGatewayRequest{MerchantUID: "M-fixture", APIUserID: "U-fixture", APIKey: "synthetic-direct-key", APIURL: srv.URL, Environment: "sandbox"}
	if hpp {
		request.StoreID = str("S-fixture")
		request.HPPKey = "synthetic-hpp-key"
	}
	if _, err := svc.SaveGateway(context.Background(), uuid.New(), request); err != nil {
		t.Fatal(err)
	}
	return svc, repo, calls
}

func TestDirectPurchasePersistsOutcomeAndRetainsAmbiguousReservation(t *testing.T) {
	for _, state := range []string{"APPROVED", "DECLINED", "FAILED", "PENDING", ""} {
		t.Run("state_"+state, func(t *testing.T) {
			params := map[string]interface{}{"transactionId": "T1", "referenceId": "R1", "txAmount": "10.00"}
			if state != "" {
				params["state"] = state
			}
			svc, repo, calls := outcomeService(t, params, false)
			request := paymentdto.PurchaseRequest{Phone: "0000000000", Amount: 10, Currency: "USD", ReferenceID: "R1"}
			result, err := svc.Purchase(context.Background(), repo.gw.ProjectID, request)
			if state == "DECLINED" || state == "FAILED" {
				if !errors.Is(err, paymenterrors.ErrWaafiDeclined) {
					t.Fatalf("rejected outcome error=%v", err)
				}
			} else if err != nil {
				t.Fatal(err)
			}
			want := map[string]string{"APPROVED": "approved", "DECLINED": "declined", "FAILED": "failed", "PENDING": "pending", "": "unknown"}[state]
			if result.Status != want || len(repo.rows) != 1 || repo.rows[0].Status != want {
				t.Fatalf("outcome %q rows=%+v", result.Status, repo.rows)
			}
			if repo.gw.HasHPPCredentials() {
				t.Fatal("direct fixture unexpectedly has HPP credentials")
			}
			if state == "DECLINED" || state == "FAILED" {
				if repo.rows[0].IdempotencyKey != "" {
					t.Fatal("explicit noncharge outcome did not release reservation")
				}
				return
			}
			_, err = svc.Purchase(context.Background(), repo.gw.ProjectID, request)
			if state == "APPROVED" {
				if err != nil {
					t.Fatal(err)
				}
			} else if !errors.Is(err, paymenterrors.ErrIdempotencyInProgress) {
				t.Fatalf("ambiguous replay err=%v", err)
			}
			if *calls != 1 {
				t.Fatalf("replay dispatched %d provider requests", *calls)
			}
		})
	}
}

func TestHPPSessionResponseCompatibilityDoesNotApprovePayment(t *testing.T) {
	svc, repo, calls := outcomeService(t, map[string]interface{}{"hppUrl": "https://sandbox.waafipay.com/hpp/fixture", "orderId": "O1", "referenceId": "R1"}, true)
	request := paymentdto.HPPPurchaseRequest{Amount: 10, Currency: "USD", ReferenceID: "R1", SuccessCallbackURL: "https://checkout.example.test/success", FailureCallbackURL: "https://checkout.example.test/failure"}
	result, err := svc.HPPPurchase(context.Background(), repo.gw.ProjectID, request)
	if err != nil {
		t.Fatal(err)
	}
	if result.Status != "approved" || result.HPPUrl == "" || repo.rows[0].Status != "pending" {
		t.Fatalf("session=%+v stored=%+v", result, repo.rows[0])
	}
	replay, err := svc.HPPPurchase(context.Background(), repo.gw.ProjectID, request)
	if err != nil || replay.Status != "approved" || !replay.IdempotentReplay || *calls != 1 {
		t.Fatalf("session replay=%+v err=%v calls=%d", replay, err, *calls)
	}
	if got := waafiStatusToTxStatus(&waaficlient.Response{ResponseCode: "2001", HTTPStatus: 200, Params: map[string]interface{}{"hppUrl": "https://sandbox.waafipay.com/hpp/fixture", "orderId": "O1"}}); got != "unknown" {
		t.Fatal("session-only response approved a direct transaction")
	}
}

func TestReconcileRequiresMatchingAuthoritativeOutcome(t *testing.T) {
	tests := []struct {
		name     string
		modify   func(map[string]interface{})
		attempts int
		want     bool
		status   string
	}{
		{"approved", func(map[string]interface{}) {}, 1, true, "approved"},
		{"declined", func(p map[string]interface{}) { p["status"] = "Declined"; p["tranStatusDesc"] = "Declined" }, 1, true, "declined"},
		{"declined earlier attempt cannot release key", func(p map[string]interface{}) { p["status"] = "Declined"; p["tranStatusDesc"] = "Declined" }, 2, false, ""},
		{"pending", func(p map[string]interface{}) { p["status"] = "Pending"; p["tranStatusDesc"] = "Pending" }, 1, false, ""},
		{"missing state", func(p map[string]interface{}) { delete(p, "status"); delete(p, "tranStatusDesc") }, 1, false, ""},
		{"conflicting state", func(p map[string]interface{}) { p["tranStatusDesc"] = "Declined" }, 1, false, ""},
		{"foreign transaction", func(p map[string]interface{}) { p["transactionId"] = "T-other" }, 1, false, ""},
		{"missing transaction", func(p map[string]interface{}) { delete(p, "transactionId") }, 1, false, ""},
		{"foreign reference", func(p map[string]interface{}) { p["referenceId"] = "R-other" }, 1, false, ""},
		{"missing reference", func(p map[string]interface{}) { delete(p, "referenceId") }, 1, false, ""},
		{"wrong amount", func(p map[string]interface{}) { p["amount"] = "9.00" }, 1, false, ""},
		{"missing amount", func(p map[string]interface{}) { delete(p, "amount") }, 1, false, ""},
		{"NaN amount", func(p map[string]interface{}) { p["amount"] = "NaN" }, 1, false, ""},
		{"wrong currency", func(p map[string]interface{}) { p["currency"] = "SOS" }, 1, false, ""},
		{"missing currency", func(p map[string]interface{}) { delete(p, "currency") }, 1, false, ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			params := map[string]interface{}{"status": "Approved", "tranStatusDesc": "Approved", "transactionId": "T1", "referenceId": "R1", "amount": "10.00", "currency": "USD"}
			tt.modify(params)
			svc, repo, _ := outcomeService(t, params, true)
			repo.attempts = tt.attempts
			amount := 10.0
			row := &paymentmodel.PaymentTransaction{ID: uuid.New(), ProjectID: repo.gw.ProjectID, Operation: paymentmodel.OpPurchase, Status: "unknown", TransactionID: "T1", ReferenceID: "R1", Amount: &amount, Currency: "USD", IdempotencyKey: "ref:R1", CreatedAt: time.Now().Add(-time.Minute)}
			repo.rows = append(repo.rows, row)
			if got := svc.tryReconcile(context.Background(), row, false); got != tt.want {
				t.Fatalf("reconcile=%v want %v", got, tt.want)
			}
			if tt.want {
				if row.Status != tt.status {
					t.Fatalf("status=%q", row.Status)
				}
			} else if len(repo.outcomes) != 0 || row.IdempotencyKey == "" {
				t.Fatal("unverified outcome changed reservation")
			}
		})
	}
}

func TestLookupAmountRejectsNonFiniteValues(t *testing.T) {
	for _, value := range []interface{}{math.NaN(), math.Inf(1), "NaN", "+Inf", "-1", -1.0} {
		if _, ok := lookupAmount(map[string]interface{}{"amount": value}); ok {
			t.Errorf("accepted invalid amount %v", value)
		}
	}
	if amount, ok := lookupAmount(map[string]interface{}{"tranAmount": "10.00"}); !ok || amount != 10 {
		t.Fatal("documented tranAmount unsupported")
	}
}

func TestOriginalApprovalCorrelatesReservedOrder(t *testing.T) {
	amount := 10.0
	row := &paymentmodel.PaymentTransaction{ReferenceID: "R1", Amount: &amount, Currency: "USD"}
	tests := []struct {
		name   string
		modify func(map[string]interface{})
		want   string
	}{
		{"documented direct fields", func(map[string]interface{}) {}, "approved"},
		{"foreign reference", func(p map[string]interface{}) { p["referenceId"] = "R-other" }, "unknown"},
		{"missing reference", func(p map[string]interface{}) { delete(p, "referenceId") }, "unknown"},
		{"different amount", func(p map[string]interface{}) { p["txAmount"] = "9" }, "unknown"},
		{"missing amount", func(p map[string]interface{}) { delete(p, "txAmount") }, "unknown"},
		{"conflicting amount aliases", func(p map[string]interface{}) { p["amount"] = "9" }, "unknown"},
		{"nonfinite amount", func(p map[string]interface{}) { p["txAmount"] = "NaN" }, "unknown"},
		{"foreign currency", func(p map[string]interface{}) { p["currency"] = "SOS" }, "unknown"},
		{"zero transaction id", func(p map[string]interface{}) { p["transactionId"] = "0" }, "unknown"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			params := map[string]interface{}{"state": "APPROVED", "referenceId": "R1", "transactionId": "T1", "txAmount": "10.00"}
			tt.modify(params)
			got := waafiOriginalStatus(&waaficlient.Response{HTTPStatus: 200, ResponseCode: "2001", ErrorCode: "0", Params: params}, row)
			if got != tt.want {
				t.Fatalf("status=%q want %q", got, tt.want)
			}
		})
	}
}

func TestPreauthorizationApprovedRemainsAnApprovedHold(t *testing.T) {
	svc, repo, _ := outcomeService(t, map[string]interface{}{"state": "APPROVED", "referenceId": "H1", "transactionId": "T-hold", "txAmount": "10.00"}, false)
	result, err := svc.Preauthorize(context.Background(), repo.gw.ProjectID, paymentdto.PreauthorizeRequest{Phone: "0000000000", Amount: 10, Currency: "USD", ReferenceID: "H1"})
	if err != nil || result.Status != "approved" || len(repo.rows) != 1 || repo.rows[0].Operation != paymentmodel.OpPreauthorize {
		t.Fatalf("hold=%+v err=%v rows=%+v", result, err, repo.rows)
	}
}

func TestDirectOnlyLookupFailsWithoutInventedProviderFallback(t *testing.T) {
	svc, repo, calls := outcomeService(t, nil, false)
	repo.rows = append(repo.rows, &paymentmodel.PaymentTransaction{ID: uuid.New(), ProjectID: repo.gw.ProjectID, ReferenceID: "R1", Status: "unknown"})
	_, err := svc.TransactionLookup(context.Background(), repo.gw.ProjectID, paymentdto.TransactionLookupRequest{ReferenceID: "R1"})
	if !errors.Is(err, paymenterrors.ErrHPPCredentialsNotSet) || *calls != 0 {
		t.Fatalf("lookup err=%v calls=%d", err, *calls)
	}
}

func TestAllTerminalOriginalAndChildEvidenceRejectsContradictions(t *testing.T) {
	amount := 10.0
	row := &paymentmodel.PaymentTransaction{ReferenceID: "R1", Amount: &amount, Currency: "USD"}
	for _, state := range []string{"APPROVED", "DECLINED", "FAILED", "CANCELLED"} {
		for _, field := range []string{"referenceId", "amount", "currency"} {
			t.Run(state+"/"+field, func(t *testing.T) {
				params := map[string]interface{}{"state": state, "transactionId": "child-or-original-provider-id", "referenceId": "R1", "amount": "10.00", "currency": "USD"}
				switch field {
				case "referenceId":
					params[field] = "FOREIGN"
				case "amount":
					params[field] = "9.00"
				case "currency":
					params[field] = "SOS"
				}
				resp := &waaficlient.Response{HTTPStatus: 200, ResponseCode: "2001", ErrorCode: "0", Params: params}
				if got := waafiOriginalStatus(resp, row); got != "unknown" {
					t.Fatalf("original accepted contradictory %s: %s", field, got)
				}
				if got := waafiChildStatus(resp, row); got != "unknown" {
					t.Fatalf("child accepted contradictory %s: %s", field, got)
				}
			})
		}
	}
	// A child has its own provider ID; the original charge ID is not its identity.
	row.TransactionID = "ORIGINAL"
	resp := &waaficlient.Response{HTTPStatus: 200, ResponseCode: "2001", ErrorCode: "0", Params: map[string]interface{}{"state": "APPROVED", "transactionId": "CHILD", "referenceId": "R1", "amount": "10.00", "currency": "USD"}}
	if got := waafiChildStatus(resp, row); got != "approved" {
		t.Fatal("documented distinct child ID rejected")
	}
}

func TestPublicTransactionLookupRejectsForeignTerminalEvidence(t *testing.T) {
	for _, state := range []string{"Approved", "Declined"} {
		t.Run(state, func(t *testing.T) {
			svc, repo, calls := outcomeService(t, map[string]interface{}{"status": state, "transactionId": "T-FOREIGN", "referenceId": "R1", "amount": "10.00", "currency": "USD"}, true)
			amount := 10.0
			repo.rows = append(repo.rows, &paymentmodel.PaymentTransaction{ID: uuid.New(), ProjectID: repo.gw.ProjectID, TransactionID: "T1", ReferenceID: "R1", Amount: &amount, Currency: "USD", Status: "unknown"})
			result, err := svc.TransactionLookup(context.Background(), repo.gw.ProjectID, paymentdto.TransactionLookupRequest{TransactionID: "T1", ReferenceID: "R1"})
			if err != nil || result == nil || result.Status != "unknown" || *calls != 1 {
				t.Fatalf("foreign evidence result=%+v err=%v", result, err)
			}
			if repo.rows[0].Status != "unknown" {
				t.Fatal("lookup mutated original transaction")
			}
		})
	}
}

func TestPaymentAmountRequiresFiniteWholeMinorUnits(t *testing.T) {
	for _, v := range []float64{math.NaN(), math.Inf(1), math.Inf(-1), 0, -1, 0.001, 10.001, 10.999, 1.00999999999, 10.9999999999, 0.009999999999} {
		if validPaymentAmount(v) {
			t.Fatalf("invalid amount accepted %v", v)
		}
	}
	for _, v := range []float64{0.01, 0.29, 10, 10.99} {
		if !validPaymentAmount(v) {
			t.Fatalf("valid cents rejected %v", v)
		}
	}
}

func (r *outcomeRepository) GetGatewayByProject(ctx context.Context, p uuid.UUID, env string) (*paymentmodel.PaymentGateway, error) {
	r.gatewayReads++
	return r.gatewayRepo.GetGatewayByProject(ctx, p, env)
}

func TestAgedDirectOnlyReplay(t *testing.T) {
	for _, state := range []string{"pending", "timeout", "unknown"} {
		t.Run(state, func(t *testing.T) {
			svc, repo, calls := outcomeService(t, map[string]interface{}{"state": "PENDING", "transactionId": "T1", "referenceId": "R1", "txAmount": "10.00"}, false)
			req := paymentdto.PurchaseRequest{Phone: "0000000000", Amount: 10, Currency: "USD", ReferenceID: "R1"}
			ctx := context.Background()
			if _, err := svc.Purchase(ctx, repo.gw.ProjectID, req); err != nil {
				t.Fatal(err)
			}
			row := repo.rows[0]
			row.CreatedAt = time.Now().Add(-time.Minute)
			row.Status = state
			before := repo.gatewayReads
			if _, e := svc.Purchase(ctx, repo.gw.ProjectID, req); !errors.Is(e, paymenterrors.ErrIdempotencyInProgress) {
				t.Fatal(e)
			}
			if repo.gatewayReads-before < 2 || *calls != 1 || len(repo.rows) != 1 || len(repo.outcomes) != 1 || row.Status != state || row.IdempotencyKey != "ref:R1" {
				t.Fatalf("unexpected replay gateway reads %d provider calls %d", repo.gatewayReads-before, *calls)
			}
		})
	}
}
func TestReconcileReadFailureCannotReserveAgain(t *testing.T) {
	svc, r, calls := outcomeService(t, map[string]interface{}{"status": "Declined", "tranStatusDesc": "Declined", "transactionId": "T1", "referenceId": "R1", "amount": "10.00", "currency": "USD"}, true)
	amount := 10.0
	row := paymentmodel.PaymentTransaction{ID: uuid.New(), ProjectID: r.gw.ProjectID, Operation: paymentmodel.OpPurchase, Status: "unknown", TransactionID: "T1", ReferenceID: "R1", Amount: &amount, Currency: "USD", IdempotencyKey: "ref:R1", CreatedAt: time.Now().Add(-time.Minute)}
	base := row
	r.rows = append(r.rows, &row)
	r.failRead = 2
	_, _, err := svc.reserveOriginal(context.Background(), r.gw, row.Operation, "R1", &base)
	if !errors.Is(err, paymenterrors.ErrPersistence) || len(r.rows) != 1 || *calls != 1 || r.reads != 2 {
		t.Fatalf("err=%v calls=%d reads=%d", err, *calls, r.reads)
	}
}
