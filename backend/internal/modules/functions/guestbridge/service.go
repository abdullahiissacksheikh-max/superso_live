package guestbridge

import (
	"context"
	"crypto/ed25519"
	"encoding/json"
	"github.com/google/uuid"
	fn "superso.io/core/internal/modules/functions/runtime"
	"time"
)

// BrokerPort is independent of the single-request control and source streams.
// The guest cannot choose a project, credential, lease or execution.
const BrokerPort uint32 = 5002

type Operation struct {
	ID       uuid.UUID       `json:"operation_id"`
	Action   string          `json:"action"`
	Resource string          `json:"resource"`
	Input    json.RawMessage `json:"input"`
}
type Broker interface {
	Invoke(context.Context, Binding, Operation) (json.RawMessage, error)
}
type serviceConnector interface {
	ConnectBroker(context.Context, Binding) (ControlConn, error)
}

func VerifiedBinding(s SignedAssignment, keys map[string]ed25519.PublicKey) (Binding, error) {
	a, err := verifyAssignment(s, keys, time.Now())
	if err != nil {
		return Binding{}, err
	}
	return a.Binding, nil
}

func (h *Host) serveBroker(ctx context.Context, c ControlConn, b Binding) {
	defer c.Close()
	if b.Kind != "execution" || h.Broker == nil || h.Guard == nil || c.SetDeadline(b.Deadline) != nil {
		return
	}
	if b.SettingsSHA256 != "" && h.bootstrap(ctx, c, b) != nil {
		return
	}
	for i := 0; i < 128; i++ {
		raw, err := readOne(c)
		if err != nil || len(raw) > 64<<10 {
			return
		}
		var op Operation
		if exact(raw, &op, "operation_id", "action", "resource", "input") != nil || op.ID == uuid.Nil || op.Action == "" || op.Resource == "" || len(op.Input) == 0 {
			return
		}
		if ctx.Err() != nil || h.Guard.CheckCurrent(ctx, b) != nil {
			return
		}
		out, err := h.Broker.Invoke(ctx, b, op)
		if ctx.Err() != nil || h.Guard.CheckCurrent(ctx, b) != nil {
			return
		}
		reply := struct {
			ID     uuid.UUID       `json:"operation_id"`
			OK     bool            `json:"ok"`
			Output json.RawMessage `json:"output,omitempty"`
		}{ID: op.ID}
		if err == nil && fn.ValidateJSON(out, fn.MaxValueBytes) == nil {
			reply.OK = true
			reply.Output = out
		}
		if writeJSON(c, reply) != nil {
			return
		}
	}
}
