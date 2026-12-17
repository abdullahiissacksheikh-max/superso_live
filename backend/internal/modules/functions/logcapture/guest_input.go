package logcapture

import (
	"context"
	"reflect"

	"superso.io/core/internal/modules/functions/guestbridge"
)

var _ guestbridge.LogInputFinalizer = (*Session)(nil)

// FinishGuestInput connects authenticated Host EOF to bounded tail publication.
// It issues no receipt, physical-stop proof or lossless-delivery assertion.
func (s *Session) FinishGuestInput(ctx context.Context, b guestbridge.Binding) error {
	if s == nil {
		return ErrUnavailable
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if !reflect.DeepEqual(b, s.config.Binding) {
		return s.fail()
	}
	_, err := s.finishInput(ctx)
	return err
}
