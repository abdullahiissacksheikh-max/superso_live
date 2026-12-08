// Package paymentmigrations registers all Payment Gateway SQL migrations.
package paymentmigrations

import (
	_ "embed"

	"superso.io/core/internal/migrations"
)

//go:embed 001_payment_gateways.sql
var schema001 string

//go:embed 002_gateway_currency.sql
var schema002 string

//go:embed 003_payment_security.sql
var schema003 string

// All contains every payment migration in execution order.
var All = []migrations.Migration{
	{
		Name: "payment_001_gateways",
		SQL:  schema001,
	},
	{
		Name: "payment_002_gateway_currency",
		SQL:  schema002,
	},
	{
		Name: "payment_003_security",
		SQL:  schema003,
	},
}
