package service

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"github.com/google/uuid"
	"math"
	"reflect"
	"strings"
	"superso.io/core/internal/modules/realtime/engine"
	"time"
	"unicode"
	"unicode/utf8"
)

var ErrFunctionsPublishUnavailable = errors.New("native realtime publish unavailable")
var ErrFunctionsPublishUnknown = errors.New("native realtime publish outcome unknown")

// FunctionsPolicy is explicit persisted native policy, not a qualification flag.
// ReadPolicy uses the caller's same database transaction, with no default write.
type FunctionsPolicy struct {
	ProjectID                 uuid.UUID
	Environment               string
	Enabled, BroadcastEnabled bool
	MaxMessageBytes           int64
	RatePerSecond             int
	UpdatedAt                 time.Time
}
type FunctionsPublisher struct {
	DB  *sql.DB
	Hub *engine.Hub
}

func (s *FunctionsPublisher) RealtimeDatabase() *sql.DB {
	if s == nil {
		return nil
	}
	return s.DB
}
func (s *FunctionsPublisher) ReadFunctionsPolicy(ctx context.Context, tx *sql.Tx, id uuid.UUID) (FunctionsPolicy, error) {
	var p FunctionsPolicy
	p.ProjectID = id
	if s == nil || s.DB == nil || s.Hub == nil || tx == nil || id == uuid.Nil || ctx == nil || ctx.Err() != nil {
		return p, ErrFunctionsPublishUnavailable
	}
	var active bool
	var kb int64
	e := tx.QueryRowContext(ctx, `SELECT p.environment::text,p.status='active' AND NOT p.is_archived,s.enabled,s.broadcast_enabled,s.max_message_size_kb,s.rate_limit_per_sec,s.updated_at FROM projects p JOIN rt_settings s ON s.project_id=p.id WHERE p.id=$1 FOR SHARE OF p,s`, id).Scan(&p.Environment, &active, &p.Enabled, &p.BroadcastEnabled, &kb, &p.RatePerSecond, &p.UpdatedAt)
	if e != nil || !active || (p.Environment != "development" && p.Environment != "production") || !p.Enabled || !p.BroadcastEnabled || kb <= 0 || kb > 2147483647 || p.RatePerSecond < 0 {
		return FunctionsPolicy{}, ErrFunctionsPublishUnavailable
	}
	p.MaxMessageBytes = kb * 1024
	return p, nil
}

func publishShape(channel, event string, data json.RawMessage, maxBytes int) bool {
	if channel == "" || len(channel) > 2048 || !utf8.ValidString(channel) || utf8.RuneCountInString(channel) > 512 || strings.TrimSpace(channel) != channel || strings.HasPrefix(channel, "database:") || strings.HasPrefix(channel, "media.") || event == "" || strings.TrimSpace(event) == "" || !utf8.ValidString(event) || utf8.RuneCountInString(event) > 100 || len(data) < 1 || len(data) > maxBytes || maxBytes < 1 || maxBytes > 64<<10 {
		return false
	}
	for _, c := range channel {
		if unicode.IsControl(c) || unicode.IsSpace(c) || strings.ContainsRune("/\\%?#*", c) {
			return false
		}
	}
	return finitePublishJSON(data)
}

// PublishFunctions must run outside the broker's Core metadata transaction.
// It holds native project/settings read locks through immediate enqueue and same
// transaction usage accounting. Rate reservations must already be committed by
// the Functions-owned limiter; full/canceled/unknown never refunds them.
func (s *FunctionsPublisher) PublishFunctions(ctx context.Context, expected FunctionsPolicy, channel, event string, data json.RawMessage, maxBytes int) (engine.BroadcastAcceptance, error) {
	if ctx == nil || ctx.Err() != nil || s == nil || s.DB == nil || !publishShape(channel, event, data, maxBytes) {
		return engine.BroadcastUnavailable, ErrFunctionsPublishUnavailable
	}
	ctx, cancel := context.WithTimeout(ctx, 2*time.Second)
	defer cancel()
	tx, e := s.DB.BeginTx(ctx, nil)
	if e != nil {
		return engine.BroadcastUnavailable, ErrFunctionsPublishUnavailable
	}
	defer tx.Rollback()
	current, e := s.ReadFunctionsPolicy(ctx, tx, expected.ProjectID)
	if e != nil || !reflect.DeepEqual(current, expected) {
		return engine.BroadcastUnavailable, ErrFunctionsPublishUnavailable
	}
	// Measure the actual native outbound event envelope, not only the data value.
	raw, e := json.Marshal(engine.OutboundMessage{Type: "event", Channel: channel, Event: event, Data: data, Timestamp: int64(1<<63 - 1)})
	if e != nil || int64(len(raw)) > current.MaxMessageBytes || len(raw) > maxBytes {
		return engine.BroadcastUnavailable, ErrFunctionsPublishUnavailable
	}
	result := s.Hub.TryBroadcast(ctx, engine.BroadcastRequest{ProjectID: expected.ProjectID, Channel: channel, Event: event, Data: data, ActorType: "server"})
	if result != engine.BroadcastAccepted {
		return result, ErrFunctionsPublishUnavailable
	}
	// Same total_broadcasts upsert as native TrackBroadcast, but caller-bounded,
	// synchronous, and on this native TX. Failure after enqueue stays unknown.
	if _, e = tx.ExecContext(ctx, `INSERT INTO rt_usage_daily(id,project_id,date,total_broadcasts,updated_at) VALUES(gen_random_uuid(),$1,CURRENT_DATE,1,NOW()) ON CONFLICT(project_id,date) DO UPDATE SET total_broadcasts=rt_usage_daily.total_broadcasts+1,updated_at=NOW()`, expected.ProjectID); e != nil {
		return result, ErrFunctionsPublishUnknown
	}
	if e = tx.Commit(); e != nil {
		return result, ErrFunctionsPublishUnknown
	}
	return result, nil
}

func finitePublishJSON(raw []byte) bool {
	if !json.Valid(raw) {
		return false
	}
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.UseNumber()
	var value any
	if dec.Decode(&value) != nil {
		return false
	}
	var finite func(any, int) bool
	finite = func(v any, depth int) bool {
		if depth > 32 {
			return false
		}
		switch x := v.(type) {
		case json.Number:
			n, e := x.Float64()
			return e == nil && !math.IsInf(n, 0) && !math.IsNaN(n)
		case []any:
			for _, item := range x {
				if !finite(item, depth+1) {
					return false
				}
			}
		case map[string]any:
			for _, item := range x {
				if !finite(item, depth+1) {
					return false
				}
			}
		}
		return true
	}
	return finite(value, 0)
}
