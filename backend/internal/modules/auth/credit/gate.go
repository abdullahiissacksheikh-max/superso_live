package credit

// The dispatch gate is the single server-side check every SMS passes before a
// provider adapter is called. It records no destination or message content.

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"log/slog"
	"strings"
	"time"

	"github.com/google/uuid"
	"superso.io/core/internal/database"
)

// ErrDispatchBlocked matches every refusal returned by Gate.Admit.
var ErrDispatchBlocked = errors.New("SMS_DISPATCH_BLOCKED")

// Block reasons recorded with a refused dispatch.
const (
	BlockIntegrationDisabled = "INTEGRATION_DISABLED"
	BlockProviderDisabled    = "PROVIDER_DISABLED"
	BlockChannelDisabled     = "CHANNEL_DISABLED"
	BlockProviderNotReady    = "PROVIDER_NOT_READY"
	BlockHardStop            = "HARD_STOP"
	BlockDestination         = "DESTINATION_NOT_ALLOWED"
	BlockHourCap             = "HOUR_CAP"
	BlockDayCap              = "DAY_CAP"
	BlockMonthCap            = "MONTH_CAP"
	BlockUnavailable         = "ACCOUNTING_UNAVAILABLE"
)

// Dispatch outcomes.
const (
	OutcomeAccepted  = "accepted"
	OutcomeFailed    = "failed"
	OutcomeUncertain = "uncertain"
	OutcomeBlocked   = "blocked"
)

// SourceNotification marks Notification Engine sends. Auth sends use their
// template type as the source.
const SourceNotification = "notification"

// BlockedError carries the machine-readable refusal reason.
type BlockedError struct{ Reason string }

func (e *BlockedError) Error() string { return ErrDispatchBlocked.Error() + ": " + e.Reason }
func (e *BlockedError) Is(target error) bool {
	return target == ErrDispatchBlocked
}

// DispatchRequest describes one SMS about to be sent.
type DispatchRequest struct {
	ProjectID     uuid.UUID
	IntegrationID uuid.UUID // optional; Nil selects by provider
	Provider      string
	Source        string
	Destination   string // used for policy only; never persisted
}

// Gate enforces dispatch-time enablement and per-project message budgets.
type Gate struct{ db *database.DB }

// NewGate returns a gate. A nil database refuses every send.
func NewGate(db *database.DB) *Gate { return &Gate{db: db} }

// Admission is a granted dispatch which must be finished with its outcome.
type Admission struct {
	gate *Gate
	id   uuid.UUID
}

// Finish records the provider outcome. A failure to record leaves the event
// "reserved", which still counts against budgets and reports as uncertain.
// Every admitted attempt counts against budgets whatever its outcome, except
// one recorded as blocked (no provider call was made).
func (a *Admission) Finish(ctx context.Context, outcome, reason string) {
	if a == nil || a.id == uuid.Nil {
		return
	}
	ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
	defer cancel()
	if _, err := a.gate.db.ExecContext(ctx, `UPDATE auth_sms_dispatch_events SET outcome=$1,reason=$2 WHERE id=$3 AND outcome='reserved'`, outcome, reason, a.id); err != nil {
		slog.Error("sms gate: outcome not recorded", "event_id", a.id, "error", err)
	}
}

type dispatchLimits struct {
	hour, day, month sql.NullInt64
	hardStop         bool
	prefixes         []string
}

func (l dispatchLimits) constrained() bool {
	return l.hour.Valid || l.day.Valid || l.month.Valid || l.hardStop || len(l.prefixes) > 0
}

// Secure defaults for a project that has not saved limits. Counted across all
// SMS providers. A saved row, even with null caps, is authoritative.
const (
	DefaultHourCap  int64 = 20
	DefaultDayCap   int64 = 100
	DefaultMonthCap int64 = 1000
)

func defaultDispatchLimits() dispatchLimits {
	return dispatchLimits{
		hour:  sql.NullInt64{Int64: DefaultHourCap, Valid: true},
		day:   sql.NullInt64{Int64: DefaultDayCap, Valid: true},
		month: sql.NullInt64{Int64: DefaultMonthCap, Valid: true},
	}
}

type rowQuerier interface {
	QueryRowContext(context.Context, string, ...any) *sql.Row
}

func loadLimits(ctx context.Context, q rowQuerier, projectID uuid.UUID) (dispatchLimits, error) {
	var l dispatchLimits
	var raw []byte
	err := q.QueryRowContext(ctx, `SELECT hour_cap,day_cap,month_cap,hard_stop,allowed_prefixes FROM auth_sms_dispatch_limits WHERE project_id=$1`, projectID).Scan(&l.hour, &l.day, &l.month, &l.hardStop, &raw)
	if errors.Is(err, sql.ErrNoRows) {
		return defaultDispatchLimits(), nil
	}
	if err != nil {
		return l, err
	}
	return l, json.Unmarshal(raw, &l.prefixes)
}

// Admit rechecks that sending is still enabled and reserves one message of the
// project budget. It fails closed when that cannot be determined.
func (g *Gate) Admit(ctx context.Context, req DispatchRequest) (*Admission, error) {
	if g == nil || g.db == nil || g.db.DB == nil || req.ProjectID == uuid.Nil {
		return nil, &BlockedError{BlockUnavailable}
	}
	reason, err := g.enablement(ctx, req)
	if err != nil {
		return nil, g.unavailable(req, err)
	}
	if reason != "" {
		return nil, g.refuse(ctx, req, reason)
	}
	var limits dispatchLimits

	tx, err := g.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, g.unavailable(req, err)
	}
	defer tx.Rollback()
	// Serializes admissions for this project across every app instance.
	if _, err = tx.ExecContext(ctx, `SELECT pg_advisory_xact_lock(hashtextextended('auth_sms_dispatch:' || $1::text, 0))`, req.ProjectID); err != nil {
		return nil, g.unavailable(req, err)
	}
	if limits, err = loadLimits(ctx, tx, req.ProjectID); err != nil {
		return nil, g.unavailable(req, err)
	}
	reason = limits.destinationReason(req.Destination)
	if reason == "" {
		var hour, day, month int64
		if err = tx.QueryRowContext(ctx, `SELECT
			COUNT(*) FILTER (WHERE created_at > statement_timestamp() - INTERVAL '1 hour'),
			COUNT(*) FILTER (WHERE created_at > statement_timestamp() - INTERVAL '24 hours'),
			COUNT(*)
			FROM auth_sms_dispatch_events
			WHERE project_id=$1 AND outcome<>'blocked' AND created_at > statement_timestamp() - INTERVAL '30 days'`, req.ProjectID).Scan(&hour, &day, &month); err != nil {
			return nil, g.unavailable(req, err)
		}
		switch {
		case limits.month.Valid && month >= limits.month.Int64:
			reason = BlockMonthCap
		case limits.day.Valid && day >= limits.day.Int64:
			reason = BlockDayCap
		case limits.hour.Valid && hour >= limits.hour.Int64:
			reason = BlockHourCap
		}
	}
	if reason != "" {
		_ = tx.Rollback()
		return nil, g.refuse(ctx, req, reason)
	}
	id := uuid.New()
	if _, err = tx.ExecContext(ctx, `INSERT INTO auth_sms_dispatch_events(id,project_id,provider,source,outcome) VALUES($1,$2,$3,$4,'reserved')`, id, req.ProjectID, req.Provider, req.Source); err != nil {
		return nil, g.unavailable(req, err)
	}
	if err = tx.Commit(); err != nil {
		return nil, g.unavailable(req, err)
	}
	return &Admission{gate: g, id: id}, nil
}

// destinationReason applies the hard stop and destination rules. A constrained
// project may only send to one number per dispatch, so a recipient list cannot
// count as a single message.
func (l dispatchLimits) destinationReason(destination string) string {
	// Every project: one admission is one recipient. Providers accept
	// comma-separated lists, which would otherwise send many paid messages.
	if strings.ContainsAny(destination, ",;\n") {
		return BlockDestination
	}
	if !l.constrained() {
		return ""
	}
	if l.hardStop {
		return BlockHardStop
	}
	d := strings.NewReplacer(" ", "", "-", "", "(", "", ")", "", ".", "").Replace(strings.TrimSpace(destination))
	if strings.HasPrefix(d, "00") {
		d = "+" + d[2:]
	}
	digits := strings.TrimPrefix(d, "+")
	if digits == "" || len(digits) > 15 || strings.Trim(digits, "0123456789") != "" {
		return BlockDestination
	}
	if len(l.prefixes) == 0 {
		return ""
	}
	if e164.MatchString(d) {
		for _, p := range l.prefixes {
			if strings.HasPrefix(d, p) {
				return ""
			}
		}
	}
	return BlockDestination
}

func (g *Gate) enablement(ctx context.Context, req DispatchRequest) (string, error) {
	var enabled bool
	query := `SELECT enabled FROM auth_integrations WHERE project_id=$1 AND provider=$2 AND type='sms'`
	args := []any{req.ProjectID, req.Provider}
	if req.IntegrationID != uuid.Nil {
		query += ` AND id=$3`
		args = append(args, req.IntegrationID)
	}
	err := g.db.QueryRowContext(ctx, query, args...).Scan(&enabled)
	if errors.Is(err, sql.ErrNoRows) || (err == nil && !enabled) {
		return BlockIntegrationDisabled, nil
	}
	if err != nil {
		return "", err
	}
	// Phone OTPs also obey the phone sign-in provider. A missing row predates
	// provider controls and stays allowed. Recovery messages are not gated here.
	var flagQuery, reason string
	switch req.Source {
	case "otp_sms", "phone_change_sms":
		flagQuery, reason = `SELECT is_enabled FROM auth_provider_configs WHERE project_id=$1 AND provider='phone'`, BlockProviderDisabled
	case SourceNotification:
		flagQuery, reason = `SELECT sms_enabled FROM notification_settings WHERE project_id=$1`, BlockChannelDisabled
	default:
		return "", nil
	}
	err = g.db.QueryRowContext(ctx, flagQuery, req.ProjectID).Scan(&enabled)
	if errors.Is(err, sql.ErrNoRows) || (err == nil && enabled) {
		return "", nil
	}
	if err != nil {
		return "", err
	}
	return reason, nil
}

func (g *Gate) refuse(ctx context.Context, req DispatchRequest, reason string) error {
	if _, err := g.db.ExecContext(ctx, `INSERT INTO auth_sms_dispatch_events(project_id,provider,source,outcome,reason) VALUES($1,$2,$3,'blocked',$4)`, req.ProjectID, req.Provider, req.Source, reason); err != nil {
		slog.Error("sms gate: blocked event not recorded", "project", req.ProjectID, "error", err)
	}
	slog.Warn("sms gate: dispatch blocked", "project", req.ProjectID, "provider", req.Provider, "source", req.Source, "reason", reason)
	return &BlockedError{reason}
}

func (g *Gate) unavailable(req DispatchRequest, err error) error {
	slog.Error("sms gate: accounting unavailable, send refused", "project", req.ProjectID, "error", err)
	return &BlockedError{BlockUnavailable}
}
