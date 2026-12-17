package engine

import (
	"context"
	"errors"
	"github.com/google/uuid"
	"strings"
)

// EnqueueMedia applies backpressure to the durable worker dispatcher.
// Success means queue admission, not delivery to a connected device.
func (h *Hub) EnqueueMedia(ctx context.Context, req BroadcastRequest) error {
	id, err := uuid.Parse(strings.TrimPrefix(req.Channel, "media."))
	if err != nil || req.Channel != "media."+id.String() || id == uuid.Nil || req.ProjectID == uuid.Nil {
		return errors.New("project and session required")
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	select {
	case h.broadcast <- req:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

// BroadcastMediaAndWait keeps a durable worker event retryable until its
// ordered delivery attempt completes. An acknowledgement does not imply that
// a disconnected or slow client received the event.
func (h *Hub) BroadcastMediaAndWait(ctx context.Context, req BroadcastRequest) error {
	req.mediaCtx = ctx
	req.completed = make(chan error, 1)
	if err := h.EnqueueMedia(ctx, req); err != nil {
		return err
	}
	select {
	case err := <-req.completed:
		return err
	case <-ctx.Done():
		return ctx.Err()
	}
}

// Authorization can involve database reads. Never perform those reads on
// the central hub goroutine. A bounded project shard retains channel order.
func (h *Hub) runMediaDelivery(q <-chan BroadcastRequest) {
	for req := range q {
		parent := req.mediaCtx
		if parent == nil {
			parent = context.Background()
		}
		ctx, cancel := context.WithTimeout(parent, databaseAuthTimeout)
		req.mediaCtx = ctx
		if ctx.Err() == nil {
			h.deliver(req)
		}
		if req.completed != nil {
			req.completed <- ctx.Err()
		}
		cancel()
	}
}
