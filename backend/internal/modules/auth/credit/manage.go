package credit

// Project-scoped management of dispatch limits and the prepaid ledger. Callers
// must verify that actorID owns projectID before using any function here. None
// of it enables provider delivery.

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
	"strings"
	"time"

	"github.com/google/uuid"
	"superso.io/core/internal/database"
)

var (
	ErrAccountNotFound  = errors.New("SMS_CREDIT_ACCOUNT_NOT_FOUND")
	ErrAccountExists    = errors.New("SMS_CREDIT_ACCOUNT_EXISTS")
	ErrDuplicatePackage = errors.New("SMS_CREDIT_PACKAGE_EXISTS")
)

const maxCap = int64(1_000_000_000)

var (
	prefixPattern     = regexp.MustCompile(`^\+[1-9][0-9]{0,14}$`)
	accountRefPattern = regexp.MustCompile(`^[A-Za-z0-9._-]{1,64}$`)
	currencyPattern   = regexp.MustCompile(`^[A-Z]{3}$`)
)

func invalid(message string) error { return fmt.Errorf("%w: %s", ErrInvalid, message) }

func validCaps(caps ...*int64) error {
	for _, c := range caps {
		if c != nil && (*c < 1 || *c > maxCap) {
			return invalid("caps must be null or between 1 and 1000000000")
		}
	}
	return nil
}

func nullableInt(v sql.NullInt64) *int64 {
	if !v.Valid {
		return nil
	}
	return &v.Int64
}

// Limits is the per-project SMS message budget. Null caps are unlimited and an
// empty prefix list allows any destination.
type Limits struct {
	HourCap         *int64   `json:"hour_cap"`
	DayCap          *int64   `json:"day_cap"`
	MonthCap        *int64   `json:"month_cap"`
	HardStop        bool     `json:"hard_stop"`
	AllowedPrefixes []string `json:"allowed_prefixes"`
}

// LimitsView adds the rolling-window consumption.
type LimitsView struct {
	Limits
	Configured bool       `json:"configured"`
	UsedHour   int64      `json:"used_hour"`
	UsedDay    int64      `json:"used_day"`
	UsedMonth  int64      `json:"used_month"`
	UpdatedAt  *time.Time `json:"updated_at"`
}

type Manager struct{ db *database.DB }

func NewManager(db *database.DB) *Manager { return &Manager{db: db} }

func audit(ctx context.Context, tx *sql.Tx, projectID, actorID uuid.UUID, action string, accountID *uuid.UUID, detail any) error {
	raw, err := json.Marshal(detail)
	if err != nil {
		return err
	}
	_, err = tx.ExecContext(ctx, `INSERT INTO auth_sms_audit(project_id,actor_id,action,account_id,detail) VALUES($1,$2,$3,$4,$5::jsonb)`, projectID, actorID, action, accountID, string(raw))
	return err
}

func (m *Manager) GetLimits(ctx context.Context, projectID uuid.UUID) (*LimitsView, error) {
	out := &LimitsView{Limits: Limits{AllowedPrefixes: []string{}}}
	var hour, day, month sql.NullInt64
	var raw []byte
	var updated time.Time
	err := m.db.QueryRowContext(ctx, `SELECT hour_cap,day_cap,month_cap,hard_stop,allowed_prefixes,updated_at FROM auth_sms_dispatch_limits WHERE project_id=$1`, projectID).Scan(&hour, &day, &month, &out.HardStop, &raw, &updated)
	switch {
	case errors.Is(err, sql.ErrNoRows):
		h, d, mo := DefaultHourCap, DefaultDayCap, DefaultMonthCap
		out.HourCap, out.DayCap, out.MonthCap = &h, &d, &mo
	case err != nil:
		return nil, err
	default:
		out.HourCap, out.DayCap, out.MonthCap = nullableInt(hour), nullableInt(day), nullableInt(month)
		if err := json.Unmarshal(raw, &out.AllowedPrefixes); err != nil {
			return nil, err
		}
		out.Configured, out.UpdatedAt = true, &updated
	}
	err = m.db.QueryRowContext(ctx, `SELECT
		COUNT(*) FILTER (WHERE created_at > statement_timestamp() - INTERVAL '1 hour'),
		COUNT(*) FILTER (WHERE created_at > statement_timestamp() - INTERVAL '24 hours'),
		COUNT(*) FROM auth_sms_dispatch_events
		WHERE project_id=$1 AND outcome<>'blocked' AND created_at > statement_timestamp() - INTERVAL '30 days'`, projectID).Scan(&out.UsedHour, &out.UsedDay, &out.UsedMonth)
	return out, err
}

// PutLimits replaces the whole limit set.
func (m *Manager) PutLimits(ctx context.Context, projectID, actorID uuid.UUID, in Limits) (*LimitsView, error) {
	if err := validCaps(in.HourCap, in.DayCap, in.MonthCap); err != nil {
		return nil, err
	}
	if len(in.AllowedPrefixes) > 50 {
		return nil, invalid("at most 50 allowed_prefixes")
	}
	prefixes := []string{}
	for _, p := range in.AllowedPrefixes {
		if !prefixPattern.MatchString(p) {
			return nil, invalid("allowed_prefixes must look like +252")
		}
		prefixes = append(prefixes, p)
	}
	in.AllowedPrefixes = prefixes
	raw, err := json.Marshal(prefixes)
	if err != nil {
		return nil, err
	}
	tx, err := m.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()
	// Same lock as Gate.Admit: a lowered limit applies to every later send.
	if _, err = tx.ExecContext(ctx, `SELECT pg_advisory_xact_lock(hashtextextended('auth_sms_dispatch:' || $1::text, 0))`, projectID); err != nil {
		return nil, err
	}
	if _, err = tx.ExecContext(ctx, `INSERT INTO auth_sms_dispatch_limits(project_id,hour_cap,day_cap,month_cap,hard_stop,allowed_prefixes,updated_by,updated_at)
		VALUES($1,$2,$3,$4,$5,$6::jsonb,$7,NOW())
		ON CONFLICT(project_id) DO UPDATE SET hour_cap=EXCLUDED.hour_cap,day_cap=EXCLUDED.day_cap,month_cap=EXCLUDED.month_cap,
		hard_stop=EXCLUDED.hard_stop,allowed_prefixes=EXCLUDED.allowed_prefixes,updated_by=EXCLUDED.updated_by,updated_at=NOW()`,
		projectID, in.HourCap, in.DayCap, in.MonthCap, in.HardStop, string(raw), actorID); err != nil {
		return nil, err
	}
	if err = audit(ctx, tx, projectID, actorID, "limits.update", nil, in); err != nil {
		return nil, err
	}
	if err = tx.Commit(); err != nil {
		return nil, err
	}
	return m.GetLimits(ctx, projectID)
}

// Account is a credit account private to one project.
type Account struct {
	ID         uuid.UUID `json:"id"`
	Provider   string    `json:"provider"`
	AccountRef string    `json:"account_ref"`
	Currency   string    `json:"currency"`
	Enabled    bool      `json:"enabled"`
	HardStop   bool      `json:"hard_stop"`
	HourCap    *int64    `json:"hour_cap"`
	DayCap     *int64    `json:"day_cap"`
	MonthCap   *int64    `json:"month_cap"`
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`
}

type Package struct {
	ID                 uuid.UUID `json:"id"`
	PurchasedCredits   int64     `json:"purchased_credits"`
	PurchaseMinorUnits int64     `json:"purchase_minor_units"`
	Currency           string    `json:"currency"`
	PurchasedAt        time.Time `json:"purchased_at"`
	ExpiresAt          time.Time `json:"expires_at"`
	SourceNote         string    `json:"source_note"`
}

type Tariff struct {
	DestinationPrefix string `json:"destination_prefix"`
	NetworkTag        string `json:"network_tag"`
	TariffVersion     string `json:"tariff_version"`
	CreditsPerSegment int64  `json:"credits_per_segment"`
	Enabled           bool   `json:"enabled"`
}

type Reconciliation struct {
	ProviderConfirmedBalance int64     `json:"provider_confirmed_balance"`
	ObservedAt               time.Time `json:"observed_at"`
	SourceNote               string    `json:"source_note"`
}

type AccountDetail struct {
	Account         Account          `json:"account"`
	Balance         Snapshot         `json:"balance"`
	Packages        []Package        `json:"packages"`
	Tariffs         []Tariff         `json:"tariffs"`
	Reconciliations []Reconciliation `json:"reconciliations"`
	// LastProviderBalanceFailure is the latest Hormuud 204/205 response.
	LastProviderBalanceFailure *BalanceFailure `json:"last_provider_balance_failure"`
	SendReady                  bool            `json:"send_ready"`
	// BlockedReason is set when SendReady is false (see Readiness).
	BlockedReason string `json:"blocked_reason,omitempty"`
}

// Readiness reasons. They mirror the refusals of Store.Reserve and
// DispatchHormuud, so the dashboard never reports a state the ledger would not
// enforce. They describe whether the ledger can fund a send now; they never
// claim that an SMS was delivered.
const (
	ReadyNoAccount       = "no_credit_account"
	ReadyAccountDisabled = "credit_account_disabled"
	ReadyProjectDisabled = "project_not_attached"
	ReadyCapsNotEnforced = "credit_caps_not_enforced"
	ReadyNoPackage       = "no_package"
	ReadyPackageNotStart = "package_not_started"
	ReadyPackageExpired  = "package_expired"
	ReadyInsufficient    = "insufficient_credits"
	ReadyNoTariff        = "no_enabled_tariff"
)

// Readiness is the ledger's current ability to fund a one-segment Hormuud
// send at the cheapest enabled tariff. It is a configuration check, not a
// guarantee for every send: the destination still needs a matching tariff
// prefix, longer messages cost more, and the hour/day/month credit caps are
// checked by Reserve for each send.
type Readiness struct {
	SendReady     bool   `json:"send_ready"`
	BlockedReason string `json:"blocked_reason,omitempty"`
}

// accountReadiness applies the Reserve admission rules for one account and
// project: account enabled with enforced caps, project attached and enabled,
// a started, unexpired package with unreserved credits, and an enabled tariff.
func (m *Manager) accountReadiness(ctx context.Context, projectID, accountID uuid.UUID) (Readiness, error) {
	var enabled, hardStop, attached, projectEnabled, anyPackage, started, active, funded, tariff bool
	err := m.db.QueryRowContext(ctx, `SELECT a.enabled, a.hard_stop, l.project_id IS NOT NULL, COALESCE(l.enabled,false),
		EXISTS(SELECT 1 FROM auth_sms_credit_packages p WHERE p.account_id=a.id),
		EXISTS(SELECT 1 FROM auth_sms_credit_packages p WHERE p.account_id=a.id AND p.purchased_at<=NOW()),
		EXISTS(SELECT 1 FROM auth_sms_credit_packages p WHERE p.account_id=a.id AND p.purchased_at<=NOW() AND p.expires_at>NOW()),
		EXISTS(SELECT 1 FROM auth_sms_credit_packages p WHERE p.account_id=a.id AND p.purchased_at<=NOW() AND p.expires_at>NOW()
			AND p.purchased_credits - COALESCE((SELECT SUM(r.credits) FROM auth_sms_credit_reservations r WHERE r.package_id=p.id AND r.state<>'released'),0)
				>= GREATEST(1, COALESCE((SELECT MIN(t.credits_per_segment) FROM auth_sms_credit_tariffs t WHERE t.account_id=a.id AND t.enabled),1))),
		EXISTS(SELECT 1 FROM auth_sms_credit_tariffs t WHERE t.account_id=a.id AND t.enabled)
		FROM auth_sms_credit_accounts a LEFT JOIN auth_sms_credit_project_limits l ON l.account_id=a.id AND l.project_id=$2
		WHERE a.id=$1 AND a.provider='hormuud'`, accountID, projectID).Scan(&enabled, &hardStop, &attached, &projectEnabled, &anyPackage, &started, &active, &funded, &tariff)
	if errors.Is(err, sql.ErrNoRows) {
		return Readiness{BlockedReason: ReadyNoAccount}, nil
	}
	if err != nil {
		return Readiness{}, fmt.Errorf("credit readiness: %w", err)
	}
	reason := ""
	switch {
	case !enabled:
		reason = ReadyAccountDisabled
	case !attached || !projectEnabled:
		reason = ReadyProjectDisabled
	case !hardStop:
		reason = ReadyCapsNotEnforced
	case !anyPackage:
		reason = ReadyNoPackage
	case !started:
		reason = ReadyPackageNotStart
	case !active:
		reason = ReadyPackageExpired
	case !funded:
		reason = ReadyInsufficient
	case !tariff:
		reason = ReadyNoTariff
	}
	return Readiness{SendReady: reason == "", BlockedReason: reason}, nil
}

// ProjectReadiness reports readiness for the account DispatchHormuud would
// use for this project (same selection order).
func (m *Manager) ProjectReadiness(ctx context.Context, projectID uuid.UUID) (Readiness, error) {
	var accountID uuid.UUID
	err := m.db.QueryRowContext(ctx, `SELECT a.id FROM auth_sms_credit_project_limits l
		JOIN auth_sms_credit_accounts a ON a.id=l.account_id
		WHERE l.project_id=$1 AND a.provider='hormuud'
		ORDER BY (a.enabled AND l.enabled) DESC, a.created_at, a.id LIMIT 1`, projectID).Scan(&accountID)
	if errors.Is(err, sql.ErrNoRows) {
		return Readiness{BlockedReason: ReadyNoAccount}, nil
	}
	if err != nil {
		return Readiness{}, fmt.Errorf("credit readiness: %w", err)
	}
	return m.accountReadiness(ctx, projectID, accountID)
}

type AccountSettings struct {
	Enabled  bool   `json:"enabled"`
	HourCap  *int64 `json:"hour_cap"`
	DayCap   *int64 `json:"day_cap"`
	MonthCap *int64 `json:"month_cap"`
}

type NewAccount struct {
	AccountRef string `json:"account_ref"`
	Currency   string `json:"currency"`
	AccountSettings
}

// ownedAccount is the isolation rule: the account was created by this project
// and no other project is attached to it.
const ownedAccount = ` a.provider='hormuud' AND a.owner_project_id=$1 AND NOT EXISTS (
	SELECT 1 FROM auth_sms_credit_project_limits x WHERE x.account_id=a.id AND x.project_id<>$1)`

const accountColumns = `a.id,a.provider,a.account_ref,a.currency,a.enabled,a.hard_stop,a.hour_cap,a.day_cap,a.month_cap,a.created_at,a.updated_at`

func scanAccount(row interface{ Scan(...any) error }, projectID uuid.UUID) (Account, error) {
	var a Account
	var hour, day, month sql.NullInt64
	err := row.Scan(&a.ID, &a.Provider, &a.AccountRef, &a.Currency, &a.Enabled, &a.HardStop, &hour, &day, &month, &a.CreatedAt, &a.UpdatedAt)
	a.AccountRef = strings.TrimPrefix(a.AccountRef, projectID.String()+":")
	a.HourCap, a.DayCap, a.MonthCap = nullableInt(hour), nullableInt(day), nullableInt(month)
	return a, err
}

func (m *Manager) ListAccounts(ctx context.Context, projectID uuid.UUID) ([]Account, error) {
	rows, err := m.db.QueryContext(ctx, `SELECT `+accountColumns+` FROM auth_sms_credit_accounts a WHERE`+ownedAccount+` ORDER BY a.created_at,a.id`, projectID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []Account{}
	for rows.Next() {
		a, err := scanAccount(rows, projectID)
		if err != nil {
			return nil, err
		}
		out = append(out, a)
	}
	return out, rows.Err()
}

func (m *Manager) GetAccount(ctx context.Context, projectID, accountID uuid.UUID) (*AccountDetail, error) {
	account, err := scanAccount(m.db.QueryRowContext(ctx, `SELECT `+accountColumns+` FROM auth_sms_credit_accounts a WHERE`+ownedAccount+` AND a.id=$2`, projectID, accountID), projectID)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrAccountNotFound
	}
	if err != nil {
		return nil, err
	}
	snapshot, err := (&Store{db: m.db, now: time.Now}).Snapshot(ctx, accountID)
	if err != nil {
		return nil, err
	}
	out := &AccountDetail{Account: account, Balance: *snapshot, Packages: []Package{}, Tariffs: []Tariff{}, Reconciliations: []Reconciliation{}}
	each := func(query string, scan func(*sql.Rows) error) error {
		rows, err := m.db.QueryContext(ctx, query, accountID)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			if err := scan(rows); err != nil {
				return err
			}
		}
		return rows.Err()
	}
	if err = each(`SELECT id,purchased_credits,purchase_minor_units,currency,purchased_at,expires_at,source_note FROM auth_sms_credit_packages WHERE account_id=$1 ORDER BY purchased_at DESC,id LIMIT 100`, func(r *sql.Rows) error {
		var p Package
		err := r.Scan(&p.ID, &p.PurchasedCredits, &p.PurchaseMinorUnits, &p.Currency, &p.PurchasedAt, &p.ExpiresAt, &p.SourceNote)
		out.Packages = append(out.Packages, p)
		return err
	}); err != nil {
		return nil, err
	}
	if err = each(`SELECT destination_prefix,network_tag,tariff_version,credits_per_segment,enabled FROM auth_sms_credit_tariffs WHERE account_id=$1 ORDER BY destination_prefix,network_tag,created_at DESC LIMIT 500`, func(r *sql.Rows) error {
		var t Tariff
		err := r.Scan(&t.DestinationPrefix, &t.NetworkTag, &t.TariffVersion, &t.CreditsPerSegment, &t.Enabled)
		out.Tariffs = append(out.Tariffs, t)
		return err
	}); err != nil {
		return nil, err
	}
	if err = each(`SELECT provider_confirmed_balance,observed_at,source_note FROM auth_sms_credit_reconciliations WHERE account_id=$1 ORDER BY observed_at DESC LIMIT 50`, func(r *sql.Rows) error {
		var c Reconciliation
		err := r.Scan(&c.ProviderConfirmedBalance, &c.ObservedAt, &c.SourceNote)
		out.Reconciliations = append(out.Reconciliations, c)
		return err
	}); err != nil {
		return nil, err
	}
	if out.LastProviderBalanceFailure, err = m.lastBalanceFailure(ctx, accountID); err != nil {
		return nil, err
	}
	// Ready means the ledger can admit a send now (same rules as Reserve);
	// delivery also needs an enabled Hormuud integration.
	ready, err := m.accountReadiness(ctx, projectID, accountID)
	if err != nil {
		return nil, err
	}
	out.SendReady, out.BlockedReason = ready.SendReady, ready.BlockedReason
	return out, nil
}

func (m *Manager) CreateAccount(ctx context.Context, projectID, actorID uuid.UUID, in NewAccount) (*AccountDetail, error) {
	if !accountRefPattern.MatchString(in.AccountRef) {
		return nil, invalid("account_ref must be 1-64 characters of letters, digits, dot, dash or underscore")
	}
	if !currencyPattern.MatchString(in.Currency) {
		return nil, invalid("currency must be a 3-letter uppercase code")
	}
	if err := validCaps(in.HourCap, in.DayCap, in.MonthCap); err != nil {
		return nil, err
	}
	tx, err := m.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()
	var id uuid.UUID
	// The stored reference is namespaced so one project can neither collide
	// with nor discover another project's reference.
	err = tx.QueryRowContext(ctx, `INSERT INTO auth_sms_credit_accounts(provider,account_ref,currency,hour_cap,day_cap,month_cap,hard_stop,enabled,owner_project_id)
		VALUES('hormuud',$1,$2,$3,$4,$5,TRUE,$6,$7) ON CONFLICT(account_ref) DO NOTHING RETURNING id`,
		projectID.String()+":"+in.AccountRef, in.Currency, in.HourCap, in.DayCap, in.MonthCap, in.Enabled, projectID).Scan(&id)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrAccountExists
	}
	if err != nil {
		return nil, err
	}
	if _, err = tx.ExecContext(ctx, `INSERT INTO auth_sms_credit_project_limits(account_id,project_id,enabled) VALUES($1,$2,$3)`, id, projectID, in.Enabled); err != nil {
		return nil, err
	}
	if err = audit(ctx, tx, projectID, actorID, "credit_account.create", &id, in); err != nil {
		return nil, err
	}
	if err = tx.Commit(); err != nil {
		return nil, err
	}
	return m.GetAccount(ctx, projectID, id)
}

// change locks an owned account, applies fn and audits in one transaction.
func (m *Manager) change(ctx context.Context, projectID, actorID, accountID uuid.UUID, action string, detail any, fn func(*sql.Tx, string) error) (*AccountDetail, error) {
	tx, err := m.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()
	var currency string
	err = tx.QueryRowContext(ctx, `SELECT a.currency FROM auth_sms_credit_accounts a WHERE`+ownedAccount+` AND a.id=$2 FOR UPDATE OF a`, projectID, accountID).Scan(&currency)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrAccountNotFound
	}
	if err != nil {
		return nil, err
	}
	if err = fn(tx, currency); err != nil {
		return nil, err
	}
	if err = audit(ctx, tx, projectID, actorID, action, &accountID, detail); err != nil {
		return nil, err
	}
	if err = tx.Commit(); err != nil {
		return nil, err
	}
	return m.GetAccount(ctx, projectID, accountID)
}

func (m *Manager) UpdateAccount(ctx context.Context, projectID, actorID, accountID uuid.UUID, in AccountSettings) (*AccountDetail, error) {
	if err := validCaps(in.HourCap, in.DayCap, in.MonthCap); err != nil {
		return nil, err
	}
	return m.change(ctx, projectID, actorID, accountID, "credit_account.update", in, func(tx *sql.Tx, _ string) error {
		if _, err := tx.ExecContext(ctx, `UPDATE auth_sms_credit_accounts SET enabled=$1,hour_cap=$2,day_cap=$3,month_cap=$4,updated_at=NOW() WHERE id=$5`, in.Enabled, in.HourCap, in.DayCap, in.MonthCap, accountID); err != nil {
			return err
		}
		_, err := tx.ExecContext(ctx, `UPDATE auth_sms_credit_project_limits SET enabled=$1 WHERE account_id=$2 AND project_id=$3`, in.Enabled, accountID, projectID)
		return err
	})
}

// AddPackage records a purchase made outside the platform. source_note (the
// invoice or receipt reference) is unique per account so a repeated submit
// cannot create credit twice.
func (m *Manager) AddPackage(ctx context.Context, projectID, actorID, accountID uuid.UUID, in Package) (*AccountDetail, error) {
	in.SourceNote = strings.TrimSpace(in.SourceNote)
	if in.PurchasedCredits < 1 || in.PurchasedCredits > maxCap || in.PurchaseMinorUnits < 0 {
		return nil, invalid("purchased_credits must be positive and purchase_minor_units not negative")
	}
	if in.PurchasedAt.IsZero() || !in.ExpiresAt.After(in.PurchasedAt) || in.PurchasedAt.After(time.Now().Add(5*time.Minute)) {
		return nil, invalid("purchased_at must not be in the future and expires_at must follow it")
	}
	if in.SourceNote == "" || len(in.SourceNote) > 500 {
		return nil, invalid("source_note is required (max 500 characters)")
	}
	return m.change(ctx, projectID, actorID, accountID, "credit_package.add", in, func(tx *sql.Tx, currency string) error {
		if in.Currency != strings.TrimSpace(currency) {
			return invalid("currency must match the account currency")
		}
		var exists bool
		if err := tx.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM auth_sms_credit_packages WHERE account_id=$1 AND source_note=$2)`, accountID, in.SourceNote).Scan(&exists); err != nil {
			return err
		}
		if exists {
			return ErrDuplicatePackage
		}
		_, err := tx.ExecContext(ctx, `INSERT INTO auth_sms_credit_packages(account_id,purchased_credits,purchase_minor_units,currency,purchased_at,expires_at,source_note) VALUES($1,$2,$3,$4,$5,$6,$7)`,
			accountID, in.PurchasedCredits, in.PurchaseMinorUnits, in.Currency, in.PurchasedAt.UTC(), in.ExpiresAt.UTC(), in.SourceNote)
		return err
	})
}

// PutTariff upserts one tariff version. Enabling it disables other versions of
// the same prefix and network so cost selection stays unambiguous.
func (m *Manager) PutTariff(ctx context.Context, projectID, actorID, accountID uuid.UUID, in Tariff) (*AccountDetail, error) {
	if !prefixPattern.MatchString(in.DestinationPrefix) || len(in.NetworkTag) > 64 || in.TariffVersion == "" || len(in.TariffVersion) > 64 || in.CreditsPerSegment < 1 || in.CreditsPerSegment > 1_000_000 {
		return nil, invalid("destination_prefix, tariff_version and credits_per_segment (1-1000000) are required")
	}
	return m.change(ctx, projectID, actorID, accountID, "credit_tariff.put", in, func(tx *sql.Tx, _ string) error {
		if in.Enabled {
			if _, err := tx.ExecContext(ctx, `UPDATE auth_sms_credit_tariffs SET enabled=FALSE WHERE account_id=$1 AND destination_prefix=$2 AND network_tag=$3`, accountID, in.DestinationPrefix, in.NetworkTag); err != nil {
				return err
			}
		}
		_, err := tx.ExecContext(ctx, `INSERT INTO auth_sms_credit_tariffs(account_id,destination_prefix,network_tag,tariff_version,credits_per_segment,enabled) VALUES($1,$2,$3,$4,$5,$6)
			ON CONFLICT(account_id,destination_prefix,network_tag,tariff_version) DO UPDATE SET credits_per_segment=EXCLUDED.credits_per_segment,enabled=EXCLUDED.enabled`,
			accountID, in.DestinationPrefix, in.NetworkTag, in.TariffVersion, in.CreditsPerSegment, in.Enabled)
		return err
	})
}

// Reconcile stores an operator-observed balance; it never changes credits.
func (m *Manager) Reconcile(ctx context.Context, projectID, actorID, accountID uuid.UUID, in Reconciliation) (*AccountDetail, error) {
	in.SourceNote = strings.TrimSpace(in.SourceNote)
	if in.ProviderConfirmedBalance < 0 || in.ObservedAt.IsZero() || in.ObservedAt.After(time.Now().Add(5*time.Minute)) || in.SourceNote == "" || len(in.SourceNote) > 500 {
		return nil, invalid("a non-negative balance, past observed_at and source_note are required")
	}
	return m.change(ctx, projectID, actorID, accountID, "credit_balance.reconcile", in, func(tx *sql.Tx, _ string) error {
		_, err := tx.ExecContext(ctx, `INSERT INTO auth_sms_credit_reconciliations(account_id,actor_id,provider_confirmed_balance,observed_at,source_note) VALUES($1,$2,$3,$4,$5)`,
			accountID, actorID, in.ProviderConfirmedBalance, in.ObservedAt.UTC(), in.SourceNote)
		return err
	})
}
