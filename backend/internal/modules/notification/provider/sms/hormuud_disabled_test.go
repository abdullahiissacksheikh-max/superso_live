package smsprovider

import (
	"context"
	"testing"

	notificationprovider "superso.io/core/internal/modules/notification/provider"
)

func TestHormuudPlaceholderNeverDispatches(t *testing.T) {
	p := NewHormuudProvider(nil)
	result, err := p.Send(context.Background(), notificationprovider.Message{RecipientRef: "+252615000000", Body: "test"})
	if err == nil || result.Status != "failed" {
		t.Fatalf("unverified provider was permitted: %+v %v", result, err)
	}
}
