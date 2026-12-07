// Package credit provides durable, fail-closed prepaid SMS credit accounting.
// It does not call a provider or expose an unauthenticated API. A caller must
// reserve credits before dispatch and use the same request ID for reconciliation.
package credit

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"database/sql"
	"errors"
	"fmt"
	"regexp"
	"strings"
	"time"

	"github.com/google/uuid"
	"superso.io/core/internal/database"
)

var (
	ErrNotReady     = errors.New("SMS_CREDIT_NOT_READY")
	ErrNoTariff     = errors.New("SMS_TARIFF_UNAPPROVED")
	ErrInsufficient = errors.New("SMS_CREDIT_INSUFFICIENT")
	ErrLimit        = errors.New("SMS_CREDIT_LIMIT")
	ErrConflict     = errors.New("SMS_CREDIT_REQUEST_CONFLICT")
	ErrInvalid      = errors.New("SMS_CREDIT_INVALID_INPUT")
)

var e164 = regexp.MustCompile(`^\+[1-9][0-9]{1,14}$`)

type Store struct {
	db        *database.DB
	digestKey []byte
	now       func() time.Time
}

// NewStore requires a distinct server-only secret. Never use a public API key:
// a plain hash of phone numbers would be enumerable.
func NewStore(db *database.DB, digestKey []byte, clock func() time.Time) (*Store, error) {
	if db == nil || db.DB == nil || len(digestKey) < 32 {
		return nil, ErrInvalid
	}
	if clock == nil {
		clock = time.Now
	}
	return &Store{db: db, digestKey: append([]byte(nil), digestKey...), now: clock}, nil
}

type Request struct {
	AccountID   uuid.UUID
	ProjectID   uuid.UUID
	RequestID   string
	Destination string // normalized E.164; never persisted
	NetworkTag  string // trusted classifier result; empty matches only generic tariff
	Segments    int
}

type Reservation struct {
	ID            uuid.UUID `json:"id"`
	AccountID     uuid.UUID `json:"account_id"`
	ProjectID     uuid.UUID `json:"project_id"`
	PackageID     uuid.UUID `json:"package_id"`
	RequestID     string    `json:"request_id"`
	TariffVersion string    `json:"tariff_version"`
	Credits       int64     `json:"credits"`
	State         string    `json:"state"`
	CreatedAt     time.Time `json:"created_at"`
	// Fresh is true only for the caller that inserted this reservation. It is
	// deliberately omitted from JSON and prevents duplicate dispatch after an
	// ambiguous crash between reservation and provider acknowledgement.
	Fresh bool `json:"-"`
}

func (s *Store) destinationDigest(destination string) []byte {
	h := hmac.New(sha256.New, s.digestKey)
	h.Write([]byte(destination))
	return h.Sum(nil)
}

// Reserve locks the provider account, so the package and all account/project
// windows are serialized even when several projects and server nodes share it.
// A duplicate request ID returns the original reservation only if its project,
// destination, segment count and tariff/credit cost still match. It never buys
// credits or selects an unapproved tariff.
func (s *Store) Reserve(ctx context.Context, req Request) (*Reservation, error) {
	if req.AccountID == uuid.Nil || req.ProjectID == uuid.Nil || len(req.RequestID) < 8 || len(req.RequestID) > 128 || !e164.MatchString(req.Destination) || req.Segments < 1 || req.Segments > 10 || len(req.NetworkTag) > 64 {
		return nil, ErrInvalid
	}
	now := s.now().UTC()
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()
	var enabled, hardStop bool
	var hourCap, dayCap, monthCap sql.NullInt64
	err = tx.QueryRowContext(ctx, `SELECT enabled,hard_stop,hour_cap,day_cap,month_cap FROM auth_sms_credit_accounts WHERE id=$1 AND provider='hormuud' FOR UPDATE`, req.AccountID).Scan(&enabled, &hardStop, &hourCap, &dayCap, &monthCap)
	if errors.Is(err, sql.ErrNoRows) || !enabled || !hardStop {
		return nil, ErrNotReady
	}
	if err != nil {
		return nil, fmt.Errorf("credit account: %w", err)
	}
	var projectEnabled bool
	var projectHour, projectDay, projectMonth sql.NullInt64
	err = tx.QueryRowContext(ctx, `SELECT enabled,hour_cap,day_cap,month_cap FROM auth_sms_credit_project_limits WHERE account_id=$1 AND project_id=$2`, req.AccountID, req.ProjectID).Scan(&projectEnabled, &projectHour, &projectDay, &projectMonth)
	if errors.Is(err, sql.ErrNoRows) || !projectEnabled {
		return nil, ErrNotReady
	}
	if err != nil {
		return nil, fmt.Errorf("credit project limit: %w", err)
	}
	var version string
	var perSegment int64
	err = tx.QueryRowContext(ctx, `SELECT tariff_version,credits_per_segment FROM auth_sms_credit_tariffs WHERE account_id=$1 AND enabled AND left($2,length(destination_prefix))=destination_prefix AND (network_tag='' OR network_tag=$3) ORDER BY length(destination_prefix) DESC, (network_tag=$3) DESC, created_at DESC LIMIT 1`, req.AccountID, req.Destination, req.NetworkTag).Scan(&version, &perSegment)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNoTariff
	}
	if err != nil {
		return nil, fmt.Errorf("credit tariff: %w", err)
	}
	if perSegment > 1_000_000 || perSegment > int64(^uint64(0)>>1)/int64(req.Segments) {
		return nil, ErrInvalid
	}
	credits := perSegment * int64(req.Segments)
	digest := s.destinationDigest(req.Destination)
	var prior Reservation
	var priorDigest []byte
	var priorSegments int
	err = tx.QueryRowContext(ctx, `SELECT id,account_id,project_id,package_id,request_id,tariff_version,credits,state,created_at,destination_digest,segments FROM auth_sms_credit_reservations WHERE account_id=$1 AND request_id=$2`, req.AccountID, req.RequestID).Scan(&prior.ID, &prior.AccountID, &prior.ProjectID, &prior.PackageID, &prior.RequestID, &prior.TariffVersion, &prior.Credits, &prior.State, &prior.CreatedAt, &priorDigest, &priorSegments)
	if err == nil {
		if prior.ProjectID != req.ProjectID || !hmac.Equal(priorDigest, digest) || priorSegments != req.Segments || (prior.Credits != credits && prior.State != "confirmed") || prior.TariffVersion != version {
			// A confirmed charge may have been settled to the provider-reported parts.
			return nil, ErrConflict
		}
		return &prior, nil
	}
	if !errors.Is(err, sql.ErrNoRows) {
		return nil, fmt.Errorf("credit duplicate check: %w", err)
	}
	// All active and uncertain holds count against every cap. Released, proven
	// non-billable requests are excluded; caps use rolling UTC windows.
	for _, c := range []struct {
		cap     sql.NullInt64
		since   time.Time
		project bool
	}{
		{hourCap, now.Add(-time.Hour), false}, {dayCap, now.Add(-24 * time.Hour), false}, {monthCap, now.Add(-30 * 24 * time.Hour), false},
		{projectHour, now.Add(-time.Hour), true}, {projectDay, now.Add(-24 * time.Hour), true}, {projectMonth, now.Add(-30 * 24 * time.Hour), true},
	} {
		if !c.cap.Valid {
			continue
		}
		var used int64
		query := `SELECT COALESCE(SUM(credits),0) FROM auth_sms_credit_reservations WHERE account_id=$1 AND state<>'released' AND created_at >= $2`
		args := []any{req.AccountID, c.since}
		if c.project {
			query += ` AND project_id=$3`
			args = append(args, req.ProjectID)
		}
		if err = tx.QueryRowContext(ctx, query, args...).Scan(&used); err != nil {
			return nil, fmt.Errorf("credit cap: %w", err)
		}
		if used > c.cap.Int64-credits {
			return nil, ErrLimit
		}
	}
	// Earliest-expiring usable package is selected under the account lock.
	var packageID uuid.UUID
	err = tx.QueryRowContext(ctx, `SELECT p.id FROM auth_sms_credit_packages p WHERE p.account_id=$1 AND p.purchased_at <= $2 AND p.expires_at > $2 AND p.purchased_credits - COALESCE((SELECT SUM(r.credits) FROM auth_sms_credit_reservations r WHERE r.package_id=p.id AND r.state<>'released'),0) >= $3 ORDER BY p.expires_at,p.purchased_at,p.id LIMIT 1`, req.AccountID, now, credits).Scan(&packageID)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrInsufficient
	}
	if err != nil {
		return nil, fmt.Errorf("credit package: %w", err)
	}
	r := &Reservation{ID: uuid.New(), AccountID: req.AccountID, ProjectID: req.ProjectID, PackageID: packageID, RequestID: req.RequestID, TariffVersion: version, Credits: credits, State: "reserved", CreatedAt: now, Fresh: true}
	_, err = tx.ExecContext(ctx, `INSERT INTO auth_sms_credit_reservations(id,account_id,project_id,package_id,request_id,destination_digest,tariff_version,segments,credits,state,created_at,updated_at) VALUES($1,$2,$3,$4,$5,$6,$7,$8,$9,'reserved',$10,$10)`, r.ID, r.AccountID, r.ProjectID, r.PackageID, r.RequestID, digest, r.TariffVersion, req.Segments, r.Credits, now)
	if err != nil {
		return nil, fmt.Errorf("credit reservation: %w", err)
	}
	_, err = tx.ExecContext(ctx, `INSERT INTO auth_sms_credit_events(account_id,reservation_id,event_type,credits,created_at) VALUES($1,$2,'reserved',$3,$4)`, r.AccountID, r.ID, r.Credits, now)
	if err != nil {
		return nil, fmt.Errorf("credit event: %w", err)
	}
	if err = tx.Commit(); err != nil {
		return nil, fmt.Errorf("credit commit: %w", err)
	}
	return r, nil
}

// Finalize changes a reservation at most once per outcome. A provider timeout
// must be marked uncertain, not released or retried. Only a verified nonbillable
// failure may release credits. Uncertain may later reconcile to either result.
func (s *Store) Finalize(ctx context.Context, accountID uuid.UUID, requestID, outcome, providerRef string) error {
	if accountID == uuid.Nil || (outcome != "confirmed" && outcome != "uncertain" && outcome != "released") {
		return ErrInvalid
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	var id uuid.UUID
	var state string
	var credits int64
	err = tx.QueryRowContext(ctx, `SELECT id,state,credits FROM auth_sms_credit_reservations WHERE account_id=$1 AND request_id=$2 FOR UPDATE`, accountID, requestID).Scan(&id, &state, &credits)
	if errors.Is(err, sql.ErrNoRows) {
		return ErrConflict
	}
	if err != nil {
		return err
	}
	if state == outcome {
		return nil
	}
	if state != "reserved" && !(state == "uncertain" && outcome != "uncertain") {
		return ErrConflict
	}
	_, err = tx.ExecContext(ctx, `UPDATE auth_sms_credit_reservations SET state=$1,provider_ref=NULLIF($2,''),updated_at=$3 WHERE id=$4`, outcome, providerRef, s.now().UTC(), id)
	if err != nil {
		return err
	}
	_, err = tx.ExecContext(ctx, `INSERT INTO auth_sms_credit_events(account_id,reservation_id,event_type,credits) VALUES($1,$2,$3,$4)`, accountID, id, outcome, credits)
	if err != nil {
		return err
	}
	return tx.Commit()
}

// Dispatchable rechecks package validity and reservation state immediately
// before a queued network call. A false result must not trigger paid fallback.
func (s *Store) Dispatchable(ctx context.Context, id uuid.UUID) (bool, error) {
	var ok bool
	err := s.db.QueryRowContext(ctx, `SELECT r.state='reserved' AND p.expires_at>$2 AND a.enabled AND a.hard_stop AND l.enabled FROM auth_sms_credit_reservations r JOIN auth_sms_credit_packages p ON p.id=r.package_id JOIN auth_sms_credit_accounts a ON a.id=r.account_id JOIN auth_sms_credit_project_limits l ON l.account_id=r.account_id AND l.project_id=r.project_id WHERE r.id=$1`, id, s.now().UTC()).Scan(&ok)
	if errors.Is(err, sql.ErrNoRows) {
		return false, nil
	}
	return ok, err
}

// Snapshot reports local estimates, not a provider invoice or confirmed live
// balance. Missing package/account is an explicit not-ready result.
type Snapshot struct {
	Purchased                int64      `json:"purchased_credits"`
	Confirmed                int64      `json:"confirmed_credits"`
	Reserved                 int64      `json:"reserved_credits"`
	Uncertain                int64      `json:"uncertain_credits"`
	Released                 int64      `json:"released_credits"`
	Available                int64      `json:"estimated_available_credits"`
	ExpiresAt                time.Time  `json:"next_expiry"`
	ProviderConfirmedBalance *int64     `json:"provider_confirmed_balance,omitempty"`
	ReconciledAt             *time.Time `json:"reconciled_at,omitempty"`
}

func (s *Store) Snapshot(ctx context.Context, accountID uuid.UUID) (*Snapshot, error) {
	if accountID == uuid.Nil {
		return nil, ErrInvalid
	}
	now := s.now().UTC()
	out := &Snapshot{}
	var expiry sql.NullTime
	err := s.db.QueryRowContext(ctx, `SELECT COALESCE(SUM(purchased_credits),0),MIN(expires_at) FROM auth_sms_credit_packages WHERE account_id=$1 AND purchased_at<=$2 AND expires_at>$2`, accountID, now).Scan(&out.Purchased, &expiry)
	if err != nil {
		return nil, err
	}
	if expiry.Valid {
		out.ExpiresAt = expiry.Time
	}
	err = s.db.QueryRowContext(ctx, `SELECT COALESCE(SUM(r.credits) FILTER(WHERE r.state='confirmed'),0),COALESCE(SUM(r.credits) FILTER(WHERE r.state='reserved'),0),COALESCE(SUM(r.credits) FILTER(WHERE r.state='uncertain'),0),COALESCE(SUM(r.credits) FILTER(WHERE r.state='released'),0) FROM auth_sms_credit_reservations r JOIN auth_sms_credit_packages p ON p.id=r.package_id WHERE r.account_id=$1 AND p.purchased_at<=$2 AND p.expires_at>$2`, accountID, now).Scan(&out.Confirmed, &out.Reserved, &out.Uncertain, &out.Released)
	if err != nil {
		return nil, err
	}
	out.Available = out.Purchased - out.Confirmed - out.Reserved - out.Uncertain
	var balance sql.NullInt64
	var observed sql.NullTime
	err = s.db.QueryRowContext(ctx, `SELECT provider_confirmed_balance,observed_at FROM auth_sms_credit_reconciliations WHERE account_id=$1 ORDER BY observed_at DESC LIMIT 1`, accountID).Scan(&balance, &observed)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return nil, err
	}
	if balance.Valid {
		v := balance.Int64
		out.ProviderConfirmedBalance = &v
	}
	if observed.Valid {
		v := observed.Time
		out.ReconciledAt = &v
	}
	return out, nil
}

// RecordManualBalance stores an operator-observed provider balance separately
// from the local estimate; it never creates or releases credits automatically.
func (s *Store) RecordManualBalance(ctx context.Context, accountID, actorID uuid.UUID, balance int64, observed time.Time, sourceNote string) error {
	if accountID == uuid.Nil || actorID == uuid.Nil || balance < 0 || observed.IsZero() || strings.TrimSpace(sourceNote) == "" {
		return ErrInvalid
	}
	_, err := s.db.ExecContext(ctx, `INSERT INTO auth_sms_credit_reconciliations(account_id,actor_id,provider_confirmed_balance,observed_at,source_note) VALUES($1,$2,$3,$4,$5)`, accountID, actorID, balance, observed.UTC(), sourceNote)
	return err
}
