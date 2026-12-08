// Package orderresolver reads trusted payment amounts from protected
// database documents (ARCH-07, owner decision 6).
package orderresolver

import (
	"context"
	"strings"

	"github.com/google/uuid"
	dbSvc "superso.io/core/internal/modules/database/service"
	paymenterrors "superso.io/core/internal/modules/payment/errors"
	paymenthandler "superso.io/core/internal/modules/payment/handler"
)

// New implements trusted payment amounts (ARCH-07, owner
// decision 6): a purchase may reference a database document whose amount
// the server reads. The collection must be write-protected from end users
// (create, update and delete rules deny everyone except trusted contexts),
// otherwise a buyer could edit the price. Generic: any collection, any app.
//
// Document fields: "amount" (major units, WaafiPay) and/or "amount_minor"
// (minor units, Stripe), optional "currency", optional "user_id" (must equal
// the caller), optional "paid" (true = not payable).
func New(svcs *dbSvc.DatabaseServices) paymenthandler.OrderResolver {
	return func(ctx context.Context, projectID uuid.UUID, collection, docID, userID string) (*paymenthandler.OrderAmount, error) {
		for _, op := range []string{"create", "update", "delete"} {
			anon, err := svcs.Rules.Evaluate(ctx, projectID, collection, op, nil)
			if err != nil || anon {
				return nil, paymenterrors.ErrOrderNotPayable
			}
			probe := "order-protection-probe"
			if user, err := svcs.Rules.Evaluate(ctx, projectID, collection, op, &probe); err != nil || user {
				return nil, paymenterrors.ErrOrderNotPayable
			}
		}
		doc, err := svcs.Document.Get(ctx, projectID, collection, docID)
		if err != nil || doc == nil || doc.IsDeleted {
			return nil, paymenterrors.ErrOrderNotPayable
		}
		if paid, _ := doc.Data["paid"].(bool); paid {
			return nil, paymenterrors.ErrOrderNotPayable
		}
		if owner, ok := doc.Data["user_id"].(string); ok && owner != "" && owner != userID {
			return nil, paymenterrors.ErrOrderNotPayable
		}
		out := &paymenthandler.OrderAmount{}
		if v, ok := doc.Data["amount"].(float64); ok && v > 0 {
			out.Amount = v
		}
		if v, ok := doc.Data["amount_minor"].(float64); ok && v > 0 {
			out.AmountMinor = int64(v)
		}
		if out.Amount <= 0 && out.AmountMinor <= 0 {
			return nil, paymenterrors.ErrOrderNotPayable
		}
		if cur, ok := doc.Data["currency"].(string); ok {
			out.Currency = strings.ToUpper(strings.TrimSpace(cur))
		}
		return out, nil
	}
}
