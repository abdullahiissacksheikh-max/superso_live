package custody

import (
	"context"
	"sync"
)

// TransferBudget is one explicit process-wide budget shared by private artifact
// uploads and assigned-object downloads. Every slot permits at most100MiB of
// buffered plaintext; no unencrypted temporary files or implicit unlimited pool.
type TransferBudget struct{ slots chan struct{} }

func NewTransferBudget(slots int) (*TransferBudget, error) {
	if slots < 1 || slots > 4 {
		return nil, ErrUnavailable
	}
	return &TransferBudget{slots: make(chan struct{}, slots)}, nil
}
func (b *TransferBudget) Acquire(ctx context.Context) (func(), error) {
	if b == nil || b.slots == nil || ctx.Err() != nil {
		return nil, ErrUnavailable
	}
	select {
	case b.slots <- struct{}{}:
		var once sync.Once
		return func() { once.Do(func() { <-b.slots }) }, nil
	default:
		return nil, ErrUnavailable
	}
}
