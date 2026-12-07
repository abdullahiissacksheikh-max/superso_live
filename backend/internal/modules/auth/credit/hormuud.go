package credit

// Hormuud prepaid dispatch: reserve credits under Superso's own request id
// (duplicate protection is Superso-side; the id is not sent to Hormuud), send
// once, then settle, release or hold as uncertain.

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"database/sql"
	"errors"
	"time"

	"github.com/google/uuid"
	"superso.io/core/pkg/messaging"
)

var (
	// ErrAccountRequired: the project has no Hormuud credit account. The owner
	// creates one, with a package and tariffs, in the dashboard.
	ErrAccountRequired = errors.New("SMS_CREDIT_ACCOUNT_REQUIRED")
	ErrTooManyParts    = errors.New("SMS_MESSAGE_TOO_LONG")
)

// Block reasons for provider-reported balance failures (Hormuud 204/205).
const (
	ReasonProviderZeroBalance         = "PROVIDER_ZERO_BALANCE"
	ReasonProviderInsufficientBalance = "PROVIDER_INSUFFICIENT_BALANCE"
)

// Ledger refusals: no provider request was made.
var ledgerRefusals = []error{ErrAccountRequired, ErrTooManyParts, ErrNotReady, ErrNoTariff, ErrInsufficient, ErrLimit, ErrInvalid, ErrConflict, ErrDuplicateDispatch}

// Ledger derives the destination-digest key from a server secret and returns
// the prepaid ledger store.
func (g *Gate) Ledger(secret []byte) (*Store, error) {
	if g == nil || len(secret) < 32 {
		return nil, ErrInvalid
	}
	m := hmac.New(sha256.New, secret)
	m.Write([]byte("superso-sms-destination-digest-v1"))
	return NewStore(g.db, m.Sum(nil), nil)
}

// HormuudSender adapts the Hormuud adapter to the ledger. It never retries.
type HormuudSender struct {
	Provider messaging.SMSProvider
	From     string
}

func (h HormuudSender) Send(ctx context.Context, requestID, destination, body string) (DeliveryResult, error) {
	res, err := h.Provider.Send(ctx, messaging.SMSMessage{To: destination, Body: body, From: h.From, LogMeta: map[string]string{"refid": requestID}})
	out := DeliveryResult{ProviderRef: res.MessageID, Parts: res.Parts, Class: DeliveryUnknown}
	switch {
	case err == nil && res.Status == "sent":
		out.Class = DeliveryConfirmedBillable
	// ErrHormuudRejected is returned only when the token exchange failed, so no
	// SMS request was made.
	case messaging.IsDefinitiveHormuudFailure(err), errors.Is(err, messaging.ErrHormuudRejected):
		out.Class = DeliveryDefinitiveNonBillable
	}
	return out, err
}

// DispatchHormuud reserves credits for the project's Hormuud account and sends
// at most once per requestID. A ledger refusal never contacts Hormuud.
func (s *Store) DispatchHormuud(ctx context.Context, projectID uuid.UUID, requestID, destination, body string, sender BillingAwareSender) (DeliveryResult, error) {
	var none DeliveryResult
	if s == nil {
		return none, ErrNotReady
	}
	var accountID uuid.UUID
	var enabled bool
	err := s.db.QueryRowContext(ctx, `SELECT a.id, a.enabled AND l.enabled FROM auth_sms_credit_project_limits l
		JOIN auth_sms_credit_accounts a ON a.id=l.account_id
		WHERE l.project_id=$1 AND a.provider='hormuud'
		ORDER BY (a.enabled AND l.enabled) DESC, a.created_at, a.id LIMIT 1`, projectID).Scan(&accountID, &enabled)
	if errors.Is(err, sql.ErrNoRows) {
		return none, ErrAccountRequired
	}
	if err != nil {
		return none, err
	}
	if !enabled {
		return none, ErrNotReady
	}
	segments := messaging.EstimateSMSParts(body)
	if segments > 10 {
		return none, ErrTooManyParts
	}
	r, res, err := Dispatcher{Store: s, Sender: sender}.DispatchResult(ctx, Request{
		AccountID: accountID, ProjectID: projectID, RequestID: requestID, Destination: destination, Segments: segments,
	}, body)
	if r != nil && (errors.Is(err, messaging.ErrHormuudZeroBalance) || errors.Is(err, messaging.ErrHormuudInsufficientBalance)) {
		code := ReasonProviderZeroBalance
		if errors.Is(err, messaging.ErrHormuudInsufficientBalance) {
			code = ReasonProviderInsufficientBalance
		}
		if _, e := s.db.ExecContext(context.WithoutCancel(ctx), `INSERT INTO auth_sms_credit_events(account_id,reservation_id,event_type,detail) VALUES($1,$2,'provider_balance_failure',jsonb_build_object('code',$3::text))`, accountID, r.ID, code); e != nil {
			return res, errors.Join(err, e)
		}
	}
	return res, err
}

// Settle confirms a reservation with the provider-reported part count. The
// gateway's count is authoritative; an unknown count keeps the estimate.
func (s *Store) Settle(ctx context.Context, accountID uuid.UUID, requestID string, parts int, providerRef string) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	var id uuid.UUID
	var state string
	var credits int64
	var segments int
	err = tx.QueryRowContext(ctx, `SELECT id,state,credits,segments FROM auth_sms_credit_reservations WHERE account_id=$1 AND request_id=$2 FOR UPDATE`, accountID, requestID).Scan(&id, &state, &credits, &segments)
	if errors.Is(err, sql.ErrNoRows) {
		return ErrConflict
	}
	if err != nil {
		return err
	}
	if state == "confirmed" {
		return nil
	}
	if state != "reserved" && state != "uncertain" {
		return ErrConflict
	}
	charged := credits
	if parts > 0 && parts != segments {
		charged = credits / int64(segments) * int64(parts)
	}
	now := s.now().UTC()
	if _, err = tx.ExecContext(ctx, `UPDATE auth_sms_credit_reservations SET state='confirmed',credits=$1,provider_ref=NULLIF($2,''),updated_at=$3 WHERE id=$4`, charged, providerRef, now, id); err != nil {
		return err
	}
	if _, err = tx.ExecContext(ctx, `INSERT INTO auth_sms_credit_events(account_id,reservation_id,event_type,credits,detail,created_at) VALUES($1,$2,'confirmed',$3,jsonb_build_object('estimated_credits',$4::bigint,'estimated_parts',$5::int,'reported_parts',$6::int),$7)`,
		accountID, id, charged, credits, segments, parts, now); err != nil {
		return err
	}
	return tx.Commit()
}

// Classify maps a dispatch error to a gate outcome and reason.
func Classify(err error) (outcome, reason string) {
	if err == nil {
		return OutcomeAccepted, ""
	}
	for _, e := range ledgerRefusals {
		if errors.Is(err, e) {
			return OutcomeBlocked, e.Error()
		}
	}
	switch {
	case errors.Is(err, messaging.ErrHormuudZeroBalance):
		return OutcomeFailed, ReasonProviderZeroBalance
	case errors.Is(err, messaging.ErrHormuudInsufficientBalance):
		return OutcomeFailed, ReasonProviderInsufficientBalance
	case messaging.IsDefinitiveHormuudFailure(err), errors.Is(err, messaging.ErrHormuudRejected):
		return OutcomeFailed, providerReason(err)
	}
	return OutcomeUncertain, providerReason(err)
}

// providerReason names the provider error class for the dispatch record, so
// operators can tell an authentication failure, a refused number, a token
// endpoint failure and an uncertain outcome apart. Only fixed codes are
// recorded, never provider text, numbers or credentials.
func providerReason(err error) string {
	for _, e := range []error{messaging.ErrHormuudAuthFailed, messaging.ErrHormuudInvalidSender, messaging.ErrHormuudTooManyParts,
		messaging.ErrHormuudWrongMobile, messaging.ErrHormuudIncompleteCredential, messaging.ErrHormuudRejected, messaging.ErrHormuudUncertain} {
		if errors.Is(err, e) {
			return e.Error()
		}
	}
	return "PROVIDER_TRANSPORT_UNCERTAIN"
}

// LastProviderBalanceFailure reports the most recent 204/205 for an account.
func (m *Manager) lastBalanceFailure(ctx context.Context, accountID uuid.UUID) (*BalanceFailure, error) {
	var f BalanceFailure
	err := m.db.QueryRowContext(ctx, `SELECT detail->>'code',created_at FROM auth_sms_credit_events WHERE account_id=$1 AND event_type='provider_balance_failure' ORDER BY created_at DESC LIMIT 1`, accountID).Scan(&f.Code, &f.At)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	return &f, err
}

type BalanceFailure struct {
	Code string    `json:"code"`
	At   time.Time `json:"at"`
}
