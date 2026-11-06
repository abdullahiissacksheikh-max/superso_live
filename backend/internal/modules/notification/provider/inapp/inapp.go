// Package inappprovider delivers in-app notifications by writing directly
// to the notification_inbox table and broadcasting via the realtime hub.
// No external HTTP call is made — this is a pure DB + realtime write.
package inappprovider

import (
	"context"
	"log/slog"

	notificationprovider "superso.io/core/internal/modules/notification/provider"
)

// InAppProvider writes in-app notifications to the database.
// The actual DB insert is handled by the service layer (which has the repo);
// this provider exists to satisfy the Provider interface uniformly.
// The Send method is a no-op signal — the service handles persistence directly
// before calling Send, so here we just confirm success.
type InAppProvider struct{}

func NewInAppProvider() *InAppProvider {
	return &InAppProvider{}
}

func (p *InAppProvider) Channel() string      { return "inapp" }
func (p *InAppProvider) ProviderName() string { return "inapp" }

func (p *InAppProvider) Send(_ context.Context, msg notificationprovider.Message) (notificationprovider.Result, error) {
	// In-app delivery is performed by the service via DB + realtime broadcast.
	// This method is called after the DB record is written to maintain interface
	// symmetry. It always reports success.
	slog.Info("inapp: notification delivered", "user", msg.RecipientRef, "title", msg.Subject)
	return notificationprovider.Result{
		Status: "sent",
	}, nil
}
