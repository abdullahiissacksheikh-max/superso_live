package engine

import (
	"context"
	"encoding/json"
	"github.com/google/uuid"
)

type BroadcastAcceptance uint8

const (
	BroadcastUnavailable BroadcastAcceptance = iota
	BroadcastAccepted
	BroadcastFull
	BroadcastCanceled
)
const maxAcceptedBroadcastBytes = 256 << 10

// TryBroadcast accepts only an owned bounded server JSON value. Accepted proves
// one entry in the transient native queue, never persistence or delivery. Legacy
// Broadcast behavior is unchanged. Caller retains policy/rate/lease authority.
func (h *Hub) TryBroadcast(ctx context.Context, req BroadcastRequest) BroadcastAcceptance {
	if ctx == nil || h == nil || h.broadcast == nil {
		return BroadcastUnavailable
	}
	if ctx.Err() != nil {
		return BroadcastCanceled
	}
	raw, ok := req.Data.(json.RawMessage)
	if !ok || len(raw) < 1 || len(raw) > maxAcceptedBroadcastBytes || !json.Valid(raw) || req.ProjectID == uuid.Nil || req.Channel == "" || req.Event == "" || req.ActorType != "server" || req.Doc != nil || req.PublisherUserID != nil || req.ExcludeID != "" || req.PublisherIP != "" || req.PublisherUA != "" {
		return BroadcastUnavailable
	}
	req.Data = append(json.RawMessage(nil), raw...)
	if ctx.Err() != nil {
		return BroadcastCanceled
	}
	select {
	case <-ctx.Done():
		return BroadcastCanceled
	case h.broadcast <- req:
		return BroadcastAccepted
	default:
		return BroadcastFull
	}
}
