package paymentservice

// ARCH-07 (workstream B): payment security layer — caller context,
// idempotent reservation of originals, locked reservation of children
// (reversal/refund/commit/cancel) and outcome finalization.

import (
	"context"
	"errors"
	"log/slog"
	"math"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"
	paymentdto "superso.io/core/internal/modules/payment/dto"
	paymenterrors "superso.io/core/internal/modules/payment/errors"
	paymentmodel "superso.io/core/internal/modules/payment/model"
	paymentrepo "superso.io/core/internal/modules/payment/repository"
)

// CallMeta is the authenticated caller of an SDK payment request.
type CallMeta struct {
	UserID         string // end user from a valid access token ("" when key-only)
	Actor          string // "user:<id>" or "key:<id>" (audit)
	IdempotencyKey string // Idempotency-Key header, if any
	Trusted        bool   // key holds the payments:server scope
}

type callMetaKey struct{}

// WithCallMeta attaches the caller to ctx (set by the SDK handler).
func WithCallMeta(ctx context.Context, m CallMeta) context.Context {
	return context.WithValue(ctx, callMetaKey{}, m)
}

func metaFrom(ctx context.Context) CallMeta {
	m, _ := ctx.Value(callMetaKey{}).(CallMeta)
	return m
}

// Operations that consume the refundable amount of an original.
var refundOperations = []string{paymentmodel.OpReversal, paymentmodel.OpRefund, paymentmodel.OpHPPRefund}

// statuses that end an attempt without a charge: the idempotency key is
// released so the same key/reference may be retried.
func isNonChargeFinal(status string) bool {
	switch status {
	case "declined", "failed", "cancelled", "expired":
		return true
	}
	return false
}

// reserveOriginal reserves a pending row for a purchase-like operation
// before the provider is called.
//
// Idempotency key: the merchant reference identifies the order — one charge
// per reference and operation, whatever Idempotency-Key header accompanies
// it (a varying header must not bypass the duplicate check). The header is
// the key only when no reference is given. Header keys and reference keys
// live in separate namespaces.
//
// A repeated request is answered from the stored row only when it is the
// same request (same caller, amount, currency and phone); a different
// request reusing the key gets ErrIdempotencyKeyReused and learns nothing
// about the stored payment. An attempt still in flight, or whose outcome is
// unknown, answers ErrIdempotencyInProgress.
func (s *paymentService) reserveOriginal(ctx context.Context, gw *paymentmodel.PaymentGateway, op, referenceID string, base *paymentmodel.PaymentTransaction) (*paymentmodel.PaymentTransaction, *paymentdto.PaymentResult, error) {
	m := metaFrom(ctx)
	key := ""
	if referenceID != "" {
		// One namespace for every purchase-like operation: a reference names
		// one order, whether it is charged directly, held or paid via HPP.
		key = "ref:" + referenceID
	} else if h := strings.TrimSpace(m.IdempotencyKey); h != "" {
		key = "hdr:" + op + ":" + h
	}
	if len(key) > 255 {
		key = key[:255]
	}
	if key != "" {
		existing, err := s.repo.FindByIdempotencyKey(ctx, gw.ProjectID, key)
		switch {
		case err == nil:
			if existing.Operation != op || !sameOriginalRequest(existing, base, m.UserID) {
				return nil, nil, paymenterrors.ErrIdempotencyKeyReused
			}
			if existing.Status == paymentmodel.TxApproved {
				return nil, replayResult(existing), nil
			}
			if s.tryReconcile(ctx, existing, true) {
				again, err2 := s.repo.FindByIdempotencyKey(ctx, gw.ProjectID, key)
				if err2 == nil && again.Status == paymentmodel.TxApproved {
					return nil, replayResult(again), nil
				}
				if err2 == nil {
					return nil, nil, paymenterrors.ErrIdempotencyInProgress
				}
				if !errors.Is(err2, paymenterrors.ErrTransactionNotFound) {
					return nil, nil, paymenterrors.ErrPersistence
				}
				// Only a confirmed missing reservation permits another attempt.
				break
			}
			if isOpenHPPSession(existing) {
				// The hosted page is still open: hand back the same page.
				return nil, replayResult(existing), nil
			}
			return nil, nil, paymenterrors.ErrIdempotencyInProgress
		case !errors.Is(err, paymenterrors.ErrTransactionNotFound):
			return nil, nil, paymenterrors.ErrPersistence
		}
	}
	base.ProjectID = gw.ProjectID
	base.GatewayID = &gw.ID
	base.Gateway = paymentmodel.GatewayWaafipay
	base.Operation = op
	base.Status = "pending"
	base.UserID = m.UserID
	base.Actor = m.Actor
	base.IdempotencyKey = key
	if base.RawResponse == nil {
		base.RawResponse = map[string]interface{}{}
	}
	row, err := s.repo.CreateTransaction(ctx, base)
	if err != nil {
		if strings.Contains(err.Error(), "idx_payment_transactions_idempotency") || strings.Contains(err.Error(), "duplicate key") {
			return nil, nil, paymenterrors.ErrIdempotencyInProgress
		}
		slog.Error("payment: reserve transaction failed; provider not called", "operation", op, "project_id", gw.ProjectID, "error", err)
		return nil, nil, paymenterrors.ErrPersistence
	}
	return row, nil, nil
}

// sameOriginalRequest reports whether a repeated purchase-like request is
// the stored one: same caller (user or key-only), amount, currency, phone.
func sameOriginalRequest(stored, req *paymentmodel.PaymentTransaction, userID string) bool {
	if stored.UserID != userID {
		return false
	}
	if !sameAmount(stored.Amount, req.Amount) {
		return false
	}
	if !strings.EqualFold(stored.Currency, req.Currency) {
		return false
	}
	return normalizePhone(stored.Phone) == normalizePhone(req.Phone)
}

func sameAmount(a, b *float64) bool {
	if a == nil || b == nil {
		return a == nil && b == nil
	}
	ac, aok := paymentMinorUnits(*a)
	bc, bok := paymentMinorUnits(*b)
	return aok && bok && ac == bc
}

// Payment amounts must already represent finite, exact supported cents.
// Reject excess precision before reservation rather than silently formatting
// the requested amount to a different two-decimal value on the provider wire.
func paymentMinorUnits(value float64) (int64, bool) {
	if math.IsNaN(value) || math.IsInf(value, 0) || value < 0 {
		return 0, false
	}
	scaled := value * 100
	if scaled > 9007199254740991 || value != math.Round(scaled)/100 {
		return 0, false
	}
	return int64(math.Round(scaled)), true
}
func validPaymentAmount(value float64) bool {
	units, ok := paymentMinorUnits(value)
	return ok && units > 0
}

// normalizePhone keeps the digits of a wallet number (rate-limit keys and
// request comparison treat "+252 61…" and "25261…" alike).
func normalizePhone(p string) string {
	var b strings.Builder
	for _, r := range p {
		if r >= '0' && r <= '9' {
			b.WriteRune(r)
		}
	}
	return b.String()
}

// isOpenHPPSession: an HPP session was created and the customer has not
// completed it yet (ARCH-07: HPP creation is recorded as pending, not as an
// approved payment).
func isOpenHPPSession(t *paymentmodel.PaymentTransaction) bool {
	return t.Operation == paymentmodel.OpHPPPurchase && t.Status == "pending" && t.OrderID != ""
}

// reserveChild validates the original locally and reserves the child row
// under a row lock (refund ceiling / single commit-or-cancel). With an
// Idempotency-Key header, a retry of an approved child returns its stored
// result; a retry of one in flight answers ErrIdempotencyInProgress; a key
// reused for a different child answers ErrIdempotencyKeyReused.
func (s *paymentService) reserveChild(ctx context.Context, gw *paymentmodel.PaymentGateway, op string, providerTxID, referenceID string, originalOps []string, amount *float64, rule paymentrepo.ChildRule) (*paymentmodel.PaymentTransaction, *paymentmodel.PaymentTransaction, *paymentdto.PaymentResult, error) {
	orig, err := s.repo.GetOriginal(ctx, gw.ProjectID, providerTxID, referenceID, originalOps)
	if err != nil {
		if errors.Is(err, paymenterrors.ErrTransactionNotFound) {
			return nil, nil, nil, err
		}
		slog.Error("payment: load original failed; provider not called", "operation", op, "project_id", gw.ProjectID, "error", err)
		return nil, nil, nil, paymenterrors.ErrPersistence
	}
	if orig.Status != paymentmodel.TxApproved && s.tryReconcile(ctx, orig, false) {
		if again, err := s.repo.GetTransactionByID(ctx, orig.ID, orig.ProjectID); err == nil {
			orig = again
		}
	}
	if orig.Status != paymentmodel.TxApproved {
		return nil, nil, nil, paymenterrors.ErrInvalidTransactionState
	}
	if amount == nil {
		amount = orig.Amount
	}
	if amount == nil || !validPaymentAmount(*amount) {
		return nil, nil, nil, paymenterrors.ErrInvalidAmount
	}
	m := metaFrom(ctx)
	key := ""
	if h := strings.TrimSpace(m.IdempotencyKey); h != "" {
		key = "hdr:" + op + ":" + h
		if len(key) > 255 {
			key = key[:255]
		}
		existing, err := s.repo.FindByIdempotencyKey(ctx, gw.ProjectID, key)
		switch {
		case err == nil:
			if existing.ParentTransactionID == nil || *existing.ParentTransactionID != orig.ID || !sameAmount(existing.Amount, amount) {
				return nil, nil, nil, paymenterrors.ErrIdempotencyKeyReused
			}
			if existing.Status == paymentmodel.TxApproved {
				return orig, nil, replayResult(existing), nil
			}
			return nil, nil, nil, paymenterrors.ErrIdempotencyInProgress
		case !errors.Is(err, paymenterrors.ErrTransactionNotFound):
			return nil, nil, nil, paymenterrors.ErrPersistence
		}
	}
	child := &paymentmodel.PaymentTransaction{
		ProjectID:      gw.ProjectID,
		GatewayID:      &gw.ID,
		Gateway:        paymentmodel.GatewayWaafipay,
		Operation:      op,
		ReferenceID:    orig.ReferenceID,
		TransactionID:  orig.TransactionID,
		OrderID:        orig.OrderID,
		Amount:         amount,
		Currency:       orig.Currency,
		Phone:          orig.Phone,
		UserID:         orig.UserID,
		Actor:          m.Actor,
		IdempotencyKey: key,
		RawResponse:    map[string]interface{}{"original_transaction_id": orig.TransactionID},
	}
	row, err := s.repo.ReserveChild(ctx, orig, child, rule)
	if err != nil {
		if errors.Is(err, paymenterrors.ErrRefundExceedsOriginal) || errors.Is(err, paymenterrors.ErrInvalidTransactionState) || errors.Is(err, paymenterrors.ErrTransactionNotFound) {
			return nil, nil, nil, err
		}
		if strings.Contains(err.Error(), "duplicate key") {
			return nil, nil, nil, paymenterrors.ErrIdempotencyInProgress
		}
		slog.Error("payment: reserve child failed; provider not called", "operation", op, "project_id", gw.ProjectID, "error", err)
		return nil, nil, nil, paymenterrors.ErrPersistence
	}
	return orig, row, nil, nil
}

// finalize records the provider outcome on the reserved row.
func (s *paymentService) finalize(ctx context.Context, row *paymentmodel.PaymentTransaction, result *paymentdto.PaymentResult, raw map[string]interface{}) error {
	if row == nil {
		return paymenterrors.ErrPersistence
	}
	if row.ParentTransactionID != nil {
		copyRaw := map[string]interface{}{}
		for k, v := range raw {
			copyRaw[k] = v
		}
		copyRaw["original_transaction_id"] = row.RawResponse["original_transaction_id"]
		raw = copyRaw
	}
	out := paymentrepo.TransactionOutcome{
		Status:        result.Status,
		TransactionID: result.TransactionID,
		OrderID:       result.OrderID,
		ErrorCode:     result.ProviderErrorCode,
		Raw:           raw,
		ReleaseKey:    isNonChargeFinal(result.Status),
	}
	if out.Status == "" {
		out.Status = "unknown"
	}
	if isNonChargeFinal(out.Status) {
		out.ErrorMessage = result.Description
	}
	if err := s.repo.FinalizeTransaction(context.WithoutCancel(ctx), row.ProjectID, row.ID, out); err != nil {
		slog.Error("payment: finalize transaction", "id", row.ID, "error", err)
		return paymenterrors.ErrPersistence
	}
	// The repository's existing UPDATE does not report affected-row counts.
	// Re-read the project-scoped row before reporting durable success.
	persisted, err := s.repo.GetTransactionByID(context.WithoutCancel(ctx), row.ID, row.ProjectID)
	if err != nil || persisted == nil || persisted.Status != out.Status || (out.TransactionID != "" && persisted.TransactionID != out.TransactionID) || (out.ReleaseKey && persisted.IdempotencyKey != "") {
		return paymenterrors.ErrPersistence
	}
	return nil
}

// finalizeTimeout marks a reserved row whose provider call failed at the
// transport level: the outcome is unknown and the key stays held until the
// status lookup resolves it.
func (s *paymentService) finalizeTimeout(ctx context.Context, row *paymentmodel.PaymentTransaction, callErr error) {
	if row == nil {
		return
	}
	if err := s.repo.FinalizeTransaction(context.WithoutCancel(ctx), row.ProjectID, row.ID, paymentrepo.TransactionOutcome{
		Status: "timeout", ErrorMessage: callErr.Error(), Raw: map[string]interface{}{},
	}); err != nil {
		slog.Error("payment: mark transaction timeout", "id", row.ID, "error", err)
	}
}

// tryReconcile resolves a pending/timeout/unknown original through the
// provider status lookup. Returns true when the row was finalized. With
// grace, rows younger than 15 seconds are left alone (still in flight).
//
// Only an explicit transaction state counts (a 2001 lookup alone proves
// nothing). The lookup is by merchant reference, and a reference may be
// reused after a declined attempt, so an answer could describe an earlier
// attempt: a non-charge state releases the row only when it is the
// reference's only attempt, and an approved state must not contradict the
// row's provider transaction id or amount. Anything else stays unresolved
// (IN_PROGRESS) for a merchant to resolve.
func (s *paymentService) tryReconcile(ctx context.Context, row *paymentmodel.PaymentTransaction, grace bool) bool {
	switch row.Status {
	case "pending", paymentmodel.TxTimeout, paymentmodel.TxUnknown:
	default:
		return false
	}
	if (grace && time.Since(row.CreatedAt) < 15*time.Second) || row.ReferenceID == "" {
		return false
	}
	res, err := s.TransactionLookup(ctx, row.ProjectID, paymentdto.TransactionLookupRequest{ReferenceID: row.ReferenceID, TransactionID: row.TransactionID})
	if err != nil || res == nil {
		return false
	}
	state := lookupState(res.Raw)
	if state == "" || state == paymentmodel.TxPending || state != res.Status {
		return false
	}
	if res.TransactionID == "" || (row.TransactionID != "" && res.TransactionID != row.TransactionID) {
		return false
	}
	ref, _ := res.Raw["referenceId"].(string)
	if ref == "" || ref != row.ReferenceID {
		return false
	}
	amt, ok := lookupAmount(res.Raw)
	if row.Amount != nil && (!ok || math.Abs(amt-*row.Amount) >= 0.005) {
		return false
	}
	currency, _ := res.Raw["currency"].(string)
	if row.Currency != "" && !strings.EqualFold(strings.TrimSpace(currency), row.Currency) {
		return false
	}
	if state != paymentmodel.TxApproved {
		n, err := s.repo.CountAttempts(ctx, row.ProjectID, row.ReferenceID)
		if err != nil || n != 1 {
			return false
		}
	}
	out := *res
	out.Status = state
	if out.TransactionID == "" {
		out.TransactionID = row.TransactionID
	}
	raw := map[string]interface{}{"reconciled": true}
	for k, v := range row.RawResponse {
		if _, exists := raw[k]; !exists {
			raw[k] = v
		}
	}
	return s.finalize(ctx, row, &out, raw) == nil
}

// lookupAmount reads the transaction amount from a provider lookup, if any.
func lookupAmount(params map[string]interface{}) (float64, bool) {
	var amount float64
	found := false
	for _, k := range []string{"amount", "txAmount", "tranAmount"} {
		raw, present := params[k]
		if !present {
			continue
		}
		var value float64
		switch v := raw.(type) {
		case float64:
			value = v
		case string:
			var err error
			value, err = strconv.ParseFloat(strings.TrimSpace(v), 64)
			if err != nil {
				return 0, false
			}
		default:
			return 0, false
		}
		if _, valid := paymentMinorUnits(value); !valid || (found && !sameAmount(&value, &amount)) {
			return 0, false
		}
		amount, found = value, true
	}
	return amount, found
}

// lookupState maps the transaction state reported by a provider lookup to a
// local status; "" when absent, unrecognised or contradictory. Do not guess
// numeric status IDs or accept generic SUCCESS/COMPLETED as payment approval.
func lookupState(params map[string]interface{}) string {
	state := ""
	for _, k := range []string{"state", "transactionStatus", "status", "tranStatusDesc"} {
		raw, exists := params[k]
		if !exists {
			continue
		}
		v, ok := raw.(string)
		if !ok || strings.TrimSpace(v) == "" {
			return ""
		}
		var next string
		switch strings.ToUpper(strings.TrimSpace(v)) {
		case "APPROVED":
			next = paymentmodel.TxApproved
		case "DECLINED":
			next = paymentmodel.TxDeclined
		case "FAILED":
			next = paymentmodel.TxFailed
		case "CANCELLED", "CANCELED":
			next = paymentmodel.TxCancelled
		case "PENDING":
			next = paymentmodel.TxPending
		default:
			return ""
		}
		if state != "" && state != next {
			return ""
		}
		state = next
	}
	return state
}

func replayResult(t *paymentmodel.PaymentTransaction) *paymentdto.PaymentResult {
	status := t.Status
	var hppURL, link string
	if t.Operation == paymentmodel.OpHPPPurchase {
		hppURL, _ = t.RawResponse["hppUrl"].(string)
		link, _ = t.RawResponse["directPaymentLink"].(string)
		if isOpenHPPSession(t) {
			// Same answer as the original call (session created).
			status = paymentmodel.TxApproved
		}
	}
	return &paymentdto.PaymentResult{
		HPPUrl:           hppURL,
		DirectLink:       link,
		Status:           status,
		TransactionID:    t.TransactionID,
		ReferenceID:      t.ReferenceID,
		OrderID:          t.OrderID,
		Amount:           t.Amount,
		Currency:         t.Currency,
		Phone:            MaskPhone(t.Phone),
		IdempotentReplay: true,
	}
}

// MaskPhone keeps the last three digits of a phone number for logs and
// non-trusted responses.
func MaskPhone(p string) string {
	if len(p) <= 3 {
		return strings.Repeat("*", len(p))
	}
	return strings.Repeat("*", len(p)-3) + p[len(p)-3:]
}

// LocalTransaction implements PaymentService.
func (s *paymentService) LocalTransaction(ctx context.Context, projectID uuid.UUID, referenceID, transactionID string) (*paymentmodel.PaymentTransaction, error) {
	if transactionID != "" {
		return s.repo.GetTransactionByWaafiID(ctx, projectID, transactionID)
	}
	return s.repo.GetTransactionByReference(ctx, projectID, referenceID)
}

// validateCallbackURLs checks HPP callback URLs supplied by the client:
// https only, a host, no credentials, and — when the gateway has an
// allowlist — a listed host. An empty allowlist accepts any https host and
// logs it (transition until the dashboard manages the list; ARCH-07).
func (s *paymentService) validateCallbackURLs(ctx context.Context, gw *paymentmodel.PaymentGateway, urls ...string) error {
	var hosts []string
	if gw != nil {
		hosts, _ = s.repo.GetCallbackHosts(ctx, gw.ID)
	}
	for _, raw := range urls {
		if strings.TrimSpace(raw) == "" {
			continue
		}
		u, err := url.Parse(raw)
		if err != nil || u.Scheme != "https" || u.Hostname() == "" || u.User != nil {
			return paymenterrors.ErrCallbackHostNotAllowed
		}
		host := strings.ToLower(u.Hostname())
		if len(hosts) == 0 {
			slog.Warn("payment: HPP callback host not allowlisted (no allowlist configured)", "project_id", gw.ProjectID, "host", host)
			continue
		}
		ok := false
		for _, h := range hosts {
			h = strings.ToLower(strings.TrimSpace(h))
			if host == h || (strings.HasPrefix(h, "*.") && strings.HasSuffix(host, h[1:])) {
				ok = true
				break
			}
		}
		if !ok {
			return paymenterrors.ErrCallbackHostNotAllowed
		}
	}
	return nil
}

// GetCallbackHosts returns the project's HPP callback host allowlist.
func (s *paymentService) GetCallbackHosts(ctx context.Context, projectID uuid.UUID) ([]string, error) {
	gw, err := s.repo.GetGatewayByProject(ctx, projectID, paymentmodel.GatewayWaafipay)
	if err != nil || gw == nil {
		return nil, paymenterrors.ErrGatewayNotFound
	}
	hosts, err := s.repo.GetCallbackHosts(ctx, gw.ID)
	if hosts == nil {
		hosts = []string{}
	}
	return hosts, err
}

// SetCallbackHosts validates and stores the allowlist: lower-case host
// names (optionally "*.example.com"), no scheme, port, path or IP literal
// wildcards; at most 20 entries.
func (s *paymentService) SetCallbackHosts(ctx context.Context, projectID uuid.UUID, hosts []string) ([]string, error) {
	gw, err := s.repo.GetGatewayByProject(ctx, projectID, paymentmodel.GatewayWaafipay)
	if err != nil || gw == nil {
		return nil, paymenterrors.ErrGatewayNotFound
	}
	if len(hosts) > 20 {
		return nil, paymenterrors.ErrCallbackHostNotAllowed
	}
	out := make([]string, 0, len(hosts))
	seen := map[string]bool{}
	for _, h := range hosts {
		h = strings.ToLower(strings.TrimSpace(h))
		if h == "" {
			continue
		}
		name := strings.TrimPrefix(h, "*.")
		if strings.ContainsAny(name, "/:@*, ") || !strings.Contains(name, ".") || len(h) > 253 {
			return nil, paymenterrors.ErrCallbackHostNotAllowed
		}
		if !seen[h] {
			seen[h] = true
			out = append(out, h)
		}
	}
	if err := s.repo.SetCallbackHosts(ctx, gw.ID, out); err != nil {
		return nil, err
	}
	return out, nil
}
