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
)
