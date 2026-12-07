package notificationservice

import (
	"context"
	"errors"
	"testing"

	"github.com/google/uuid"
	"superso.io/core/internal/modules/auth/credit"
	notificationerrors "superso.io/core/internal/modules/notification/errors"
	notificationmodel "superso.io/core/internal/modules/notification/model"
)

func TestSMSRequiresExplicitProviderSelection(t *testing.T) {
	s := &NotificationServices{}
	for _, settings := range []*notificationmodel.NotificationSettings{nil, {}, {SMSProvider: ""}} {
		provider, err := s.resolveSMSProvider(context.Background(), uuid.New(), settings)
		if provider != nil || !errors.Is(err, notificationerrors.ErrProviderNotConfigured) {
			t.Fatalf("implicit paid fallback: %v %v", provider, err)
		}
	}
}

// A service without a gate must never reach an SMS adapter.
func TestSMSGateAbsentRefuses(t *testing.T) {
	s := &NotificationServices{}
	if _, err := s.smsGate.Admit(context.Background(), credit.DispatchRequest{ProjectID: uuid.New()}); !errors.Is(err, credit.ErrDispatchBlocked) {
		t.Fatalf("ungated send: %v", err)
	}
}
