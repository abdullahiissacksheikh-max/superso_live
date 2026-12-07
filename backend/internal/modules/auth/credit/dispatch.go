package credit

import (
	"context"
	"errors"
	"fmt"
)

var (
	ErrDuplicateDispatch = errors.New("SMS_CREDIT_DUPLICATE_DISPATCH")
	ErrOutcomeUnverified = errors.New("SMS_PROVIDER_OUTCOME_UNVERIFIED")
)

// DeliveryClass is supplied by a provider adapter only after its actual
// account-specific billing response contract has been verified. A generic
// HTTP 2xx or queued acknowledgement is not proof of a billable send.
type DeliveryClass string

const (
	DeliveryConfirmedBillable     DeliveryClass = "confirmed_billable"
	DeliveryDefinitiveNonBillable DeliveryClass = "definitive_nonbillable"
	DeliveryUnknown               DeliveryClass = "unknown"
)

type DeliveryResult struct {
	Class       DeliveryClass
	ProviderRef string
	Parts       int // billable parts reported by the provider; 0 if unknown
}

// BillingAwareSender has no production Hormuud implementation yet. Tests use
// a mock. The existing Hormuud adapters remain fail-closed until an account-
// specific contract establishes exact response and segment-charge semantics.
type BillingAwareSender interface {
	Send(ctx context.Context, requestID, destination, body string) (DeliveryResult, error)
}

type Dispatcher struct {
	Store  *Store
	Sender BillingAwareSender
}

// Dispatch reserves credits and rechecks dispatchability before any sender
// call. A repeated request ID never invokes the sender, even if a previous
// process crashed after reserving. Unknown outcomes retain the credit hold.
func (d Dispatcher) Dispatch(ctx context.Context, req Request, body string) (*Reservation, error) {
	r, _, err := d.DispatchResult(ctx, req, body)
	return r, err
}

// DispatchResult is Dispatch that also returns the provider result.
func (d Dispatcher) DispatchResult(ctx context.Context, req Request, body string) (*Reservation, DeliveryResult, error) {
	var none DeliveryResult
	if d.Store == nil || body == "" {
		return nil, none, ErrInvalid
	}
	r, err := d.Store.Reserve(ctx, req)
	if err != nil {
		return nil, none, err
	}
	if !r.Fresh {
		if r.State == "reserved" {
			if err := d.Store.Finalize(ctx, req.AccountID, req.RequestID, "uncertain", ""); err != nil {
				return r, none, fmt.Errorf("duplicate hold reconciliation: %w", err)
			}
		}
		return r, none, ErrDuplicateDispatch
	}
	ok, err := d.Store.Dispatchable(ctx, r.ID)
	if err != nil {
		return r, none, fmt.Errorf("dispatchability: %w", err)
	}
	if !ok || d.Sender == nil {
		// No provider call occurred, so this fresh reservation is definitively
		// non-billable. Do not fall back to a second paid gateway.
		if err := d.Store.Finalize(ctx, req.AccountID, req.RequestID, "released", ""); err != nil {
			return r, none, fmt.Errorf("release unsent reservation: %w", err)
		}
		return r, none, ErrNotReady
	}
	result, sendErr := d.Sender.Send(ctx, req.RequestID, req.Destination, body)
	outcome := "uncertain"
	if sendErr == nil && result.Class == DeliveryConfirmedBillable {
		outcome = "confirmed"
	} else if result.Class == DeliveryDefinitiveNonBillable {
		outcome = "released"
	}
	var settleErr error
	if outcome == "confirmed" {
		settleErr = d.Store.Settle(ctx, req.AccountID, req.RequestID, result.Parts, result.ProviderRef)
	} else {
		settleErr = d.Store.Finalize(ctx, req.AccountID, req.RequestID, outcome, result.ProviderRef)
	}
	if settleErr != nil {
		return r, result, fmt.Errorf("reconcile provider result: %w", settleErr)
	}
	if sendErr != nil {
		return r, result, sendErr
	}
	if outcome == "uncertain" {
		return r, result, ErrOutcomeUnverified
	}
	if outcome == "released" {
		return r, result, ErrNotReady
	}
	return r, result, nil
}
