package notificationservice

import (
	"errors"
	"fmt"
	emailprovider "superso.io/core/internal/modules/notification/provider/email"
	"testing"
)

func TestQueueReceiptReconciliation(t *testing.T) {
	transient := errors.New("temporary")
	for _, tc := range []struct {
		err     error
		attempt int
		want    string
	}{
		{emailprovider.ErrDeliveryUnconfirmed, 1, "failed"},
		{fmt.Errorf("wrapped: %w", emailprovider.ErrDeliveryUnconfirmed), 1, "failed"},
		{transient, 1, "pending"}, {transient, 3, "failed"},
	} {
		if got := deliveryFailureStatus(tc.err, tc.attempt, 3); got != tc.want {
			t.Fatalf("attempt %d: got %s expected %s", tc.attempt, got, tc.want)
		}
	}
}
