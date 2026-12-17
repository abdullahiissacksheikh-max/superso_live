package broker

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"github.com/google/uuid"
	"reflect"
	"strings"
	fnruntime "superso.io/core/internal/modules/functions/runtime"
	"superso.io/core/internal/modules/functions/security"
	"superso.io/core/internal/modules/realtime/engine"
	rtservice "superso.io/core/internal/modules/realtime/service"
	"time"
	"unicode/utf8"
)

var ErrRealtimeRate = errors.New("Functions realtime project publish rate exhausted")

type RealtimePublisher interface {
	RealtimeDatabase() *sql.DB
	ReadFunctionsPolicy(context.Context, *sql.Tx, uuid.UUID) (rtservice.FunctionsPolicy, error)
	PublishFunctions(context.Context, rtservice.FunctionsPolicy, string, string, json.RawMessage, int) (engine.BroadcastAcceptance, error)
}
type Realtime struct {
	Publisher              RealtimePublisher
	Guard                  OperationGuard
	MaxBytes, MaxPerSecond int
}
type realtimeInput struct {
	Event string          `json:"event"`
	Data  json.RawMessage `json:"data"`
}

func (s Realtime) validate(a Authority, r Request) (string, realtimeInput, error) {
	var in realtimeInput
	if missingBrokerProvider(s.Publisher) || s.Publisher.RealtimeDatabase() == nil || s.MaxBytes < 1 || s.MaxBytes > 64<<10 || s.MaxPerSecond < 1 || s.MaxPerSecond > 1000 {
		return "", in, security.ErrUnavailable
	}
	if a.ProjectID == uuid.Nil || r.OperationID == uuid.Nil || a.Mode != "service" || r.Action != "realtime.channel.publish" {
		return "", in, security.ErrDenied
	}
	action, e := security.ParseAction(r.Action, r.Resource)
	if e != nil || action.Resource != r.Resource || action.Service != "realtime" {
		return "", in, security.ErrDenied
	}
	if e = security.Authorize(r.Action, r.Resource, a.SubjectID, a.Mode, a.PriorCalls, a.Layers...); e != nil {
		return "", in, e
	}
	if len(r.Input) > s.MaxBytes || fnruntime.ValidateJSON(r.Input, 64<<10) != nil {
		return "", in, security.ErrDenied
	}
	var fields map[string]json.RawMessage
	if json.Unmarshal(r.Input, &fields) != nil || len(fields) != 2 || fields["event"] == nil || fields["data"] == nil || json.Unmarshal(fields["event"], &in.Event) != nil || in.Event == "" || strings.TrimSpace(in.Event) == "" || !utf8.ValidString(in.Event) || utf8.RuneCountInString(in.Event) > 100 {
		return "", in, security.ErrDenied
	}
	in.Data = append(json.RawMessage(nil), fields["data"]...)
	return strings.Split(action.Resource, "/")[2], in, nil
}
func (s Realtime) policyValid(p rtservice.FunctionsPolicy, project uuid.UUID) bool {
	return p.ProjectID == project && (p.Environment == "development" || p.Environment == "production") && p.Enabled && p.BroadcastEnabled && p.MaxMessageBytes > 0 && p.RatePerSecond >= 0
}

// Check is the sameDB caller-TX current policy seam for later shared Runtime
// pre/post integration. It never consumes rate or enqueues; no other connection.
func (s Realtime) Check(ctx context.Context, tx *sql.Tx, a Authority, r Request) (rtservice.FunctionsPolicy, error) {
	var empty rtservice.FunctionsPolicy
	if ctx == nil || ctx.Err() != nil {
		return empty, security.ErrUnavailable
	}
	channel, in, e := s.validate(a, r)
	if e != nil {
		return empty, e
	}
	if tx == nil {
		return empty, security.ErrUnavailable
	}
	p, e := s.Publisher.ReadFunctionsPolicy(ctx, tx, a.ProjectID)
	if e != nil || !s.policyValid(p, a.ProjectID) {
		return empty, security.ErrUnavailable
	}
	raw, e := json.Marshal(engine.OutboundMessage{Type: "event", Channel: channel, Event: in.Event, Data: in.Data, Timestamp: int64(1<<63 - 1)})
	if e != nil || len(raw) > s.MaxBytes || int64(len(raw)) > p.MaxMessageBytes {
		return empty, security.ErrDenied
	}
	return p, nil
}
func (s Realtime) standaloneCheck(ctx context.Context, a Authority, r Request) (rtservice.FunctionsPolicy, error) {
	var empty rtservice.FunctionsPolicy
	if missingBrokerProvider(s.Publisher) || s.Publisher.RealtimeDatabase() == nil {
		return empty, security.ErrUnavailable
	}
	tx, e := s.Publisher.RealtimeDatabase().BeginTx(ctx, nil)
	if e != nil {
		return empty, security.ErrUnavailable
	}
	defer tx.Rollback()
	return s.Check(ctx, tx, a, r)
}
func (s Realtime) Call(ctx context.Context, a Authority, r Request) (json.RawMessage, error) {
	if ctx == nil || ctx.Err() != nil {
		return nil, security.ErrUnavailable
	}
	ctx, cancel := context.WithTimeout(ctx, 2*time.Second)
	defer cancel()
	channel, in, e := s.validate(a, r)
	if e != nil {
		return nil, e
	}
	if missingBrokerProvider(s.Guard) {
		return nil, security.ErrUnavailable
	}
	before, e := s.standaloneCheck(ctx, a, r)
	if e != nil {
		return nil, e
	}
	out, e := s.Guard.Execute(ctx, a, r, func() (json.RawMessage, error) {
		policy, e := s.reserveRate(ctx, a.ProjectID)
		if e != nil {
			return nil, e
		}
		result, e := s.Publisher.PublishFunctions(ctx, policy, channel, in.Event, in.Data, s.MaxBytes)
		if e != nil || result != engine.BroadcastAccepted {
			return nil, security.ErrUnavailable
		}
		return json.RawMessage(`{"accepted":true}`), nil
	})
	if e != nil {
		clear(out)
		return nil, e
	}
	after, e := s.standaloneCheck(ctx, a, r)
	if e != nil || !reflect.DeepEqual(before, after) {
		clear(out)
		return nil, security.ErrUnavailable
	}
	if fnruntime.ValidateJSON(out, 256<<10) != nil || len(out) > s.MaxBytes {
		clear(out)
		return nil, security.ErrDenied
	}
	var projected map[string]json.RawMessage
	var accepted bool
	if json.Unmarshal(out, &projected) != nil || len(projected) != 1 || json.Unmarshal(projected["accepted"], &accepted) != nil || !accepted {
		clear(out)
		return nil, security.ErrDenied
	}
	return out, nil
}
