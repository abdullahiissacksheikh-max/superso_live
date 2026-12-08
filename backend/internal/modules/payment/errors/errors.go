// Package paymenterrors defines sentinel errors for the Payment Gateways module.
package paymenterrors

import "errors"

var (
	// Configuration errors
	ErrGatewayNotFound      = errors.New("payment gateway not found for this project")
	ErrGatewayNotActive     = errors.New("payment gateway is not active — enable it first")
	ErrCredentialsNotSet    = errors.New("gateway API credentials are not configured")
	ErrHPPCredentialsNotSet = errors.New("gateway HPP credentials are not configured (store_id / hpp_key)")
	ErrInvalidEnvironment   = errors.New("environment must be 'sandbox' or 'production'")
	ErrInvalidGateway       = errors.New("unsupported gateway type")
	ErrInvalidAPIURL        = errors.New("api_url must be https://api.waafipay.net/... or https://sandbox.waafipay.com/... (leave empty for the environment default)")

	// Request validation errors
	ErrMissingPhone       = errors.New("phone number is required")
	ErrMissingAmount      = errors.New("amount is required")
	ErrInvalidAmount      = errors.New("amount must be greater than zero")
	ErrMissingReference   = errors.New("reference_id is required")
	ErrMissingTransaction = errors.New("transaction_id is required")
	ErrMissingField       = errors.New("missing required field")
	ErrInvalidCurrency    = errors.New("currency must be a valid 3-letter ISO 4217 code")

	// WaafiPay API errors
	ErrWaafiAPIError  = errors.New("WaafiPay API returned an error")
	ErrWaafiDeclined  = errors.New("transaction declined by WaafiPay")
	ErrWaafiTimeout   = errors.New("transaction timed out — customer did not respond")
	ErrWaafiCancelled = errors.New("transaction cancelled by customer")

	// Transaction errors
	ErrTransactionNotFound = errors.New("transaction not found")

	// ARCH-07 payment security.
	ErrInvalidTransactionState = errors.New("the original transaction is not in a state that allows this operation")
	ErrRefundExceedsOriginal   = errors.New("refund amount exceeds the amount still refundable on the original transaction")
	ErrCurrencyMismatch        = errors.New("currency must match the original transaction")
	ErrIdempotencyInProgress   = errors.New("a request with this idempotency key is still in progress; retry later")
	ErrPersistence             = errors.New("the payment could not be recorded; no provider request was made")
	ErrCallbackHostNotAllowed  = errors.New("callback URL host is not in the gateway's allowed callback hosts")
	ErrRateLimited             = errors.New("too many payment requests; retry later")
	ErrOrderNotPayable         = errors.New("order document cannot be used as a trusted amount source")
	ErrIdempotencyKeyReused    = errors.New("this reference or idempotency key was already used for a different request")
)
