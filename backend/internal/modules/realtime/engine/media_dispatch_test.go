package engine

import (
	"context"
	"errors"
	"github.com/google/uuid"
	"testing"
	"time"
)

func TestMediaQueuePressure(t *testing.T) {
	h := &Hub{broadcast: make(chan BroadcastRequest, 1)}
	request := BroadcastRequest{Channel: "media." + uuid.NewString(), ProjectID: uuid.New()}
	ctx, cancel := context.WithTimeout(context.Background(), 100*time.Millisecond)
	defer cancel()
	if err := h.EnqueueMedia(ctx, request); err != nil {
		t.Fatal(err)
	}
	if err := h.EnqueueMedia(ctx, request); !errors.Is(err, context.DeadlineExceeded) {
		t.Fatal("full queue acknowledged", err)
	}
	<-h.broadcast
	if err := h.EnqueueMedia(context.Background(), request); err != nil {
		t.Fatal(err)
	}
}
