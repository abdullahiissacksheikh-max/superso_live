// Package stripemigrations registers all Stripe SQL migrations.
package stripemigrations

import "superso.io/core/internal/migrations"

var schema001 = `
CREATE TABLE IF NOT EXISTS stripe_gateways (
  id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  project_id UUID NOT NULL REFERENCES projects(id) ON DELETE CASCADE,
  status VARCHAR(20) NOT NULL DEFAULT 'inactive' CHECK (status IN ('active','inactive')),
  environment VARCHAR(20) NOT NULL DEFAULT 'sandbox' CHECK (environment IN ('sandbox','production')),
  restricted_key_encrypted TEXT NOT NULL DEFAULT '',
  publishable_key TEXT NOT NULL DEFAULT '',
  webhook_secret_encrypted TEXT NOT NULL DEFAULT '',
  api_version VARCHAR(50) NOT NULL DEFAULT '2026-04-22.dahlia',
  created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  UNIQUE (project_id)
);`

var schema002 = `
CREATE TABLE IF NOT EXISTS stripe_customers (
  id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  project_id UUID NOT NULL REFERENCES projects(id) ON DELETE CASCADE,
  stripe_customer_id TEXT NOT NULL,
  internal_user_id TEXT NOT NULL DEFAULT '',
  email TEXT NOT NULL DEFAULT '',
  name TEXT NOT NULL DEFAULT '',
  metadata JSONB NOT NULL DEFAULT '{}',
  created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  UNIQUE (project_id, stripe_customer_id)
);`

var schema003 = `
CREATE TABLE IF NOT EXISTS stripe_payment_intents (
  id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  project_id UUID NOT NULL REFERENCES projects(id) ON DELETE CASCADE,
  stripe_pi_id TEXT NOT NULL,
  stripe_customer_id TEXT NOT NULL DEFAULT '',
  order_id TEXT NOT NULL DEFAULT '',
  amount_minor BIGINT NOT NULL,
  currency TEXT NOT NULL,
  status TEXT NOT NULL DEFAULT 'requires_payment_method',
  capture_method TEXT NOT NULL DEFAULT 'automatic',
  client_secret TEXT NOT NULL DEFAULT '',
  description TEXT NOT NULL DEFAULT '',
  metadata JSONB NOT NULL DEFAULT '{}',
  created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  UNIQUE (project_id, stripe_pi_id)
);`

var schema004 = `
CREATE TABLE IF NOT EXISTS stripe_setup_intents (
  id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  project_id UUID NOT NULL REFERENCES projects(id) ON DELETE CASCADE,
  stripe_si_id TEXT NOT NULL,
  stripe_customer_id TEXT NOT NULL DEFAULT '',
  status TEXT NOT NULL DEFAULT 'requires_payment_method',
  client_secret TEXT NOT NULL DEFAULT '',
  usage TEXT NOT NULL DEFAULT 'off_session',
  created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  UNIQUE (project_id, stripe_si_id)
);`

var schema005 = `
CREATE TABLE IF NOT EXISTS stripe_checkout_sessions (
  id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  project_id UUID NOT NULL REFERENCES projects(id) ON DELETE CASCADE,
  stripe_cs_id TEXT NOT NULL,
  stripe_pi_id TEXT NOT NULL DEFAULT '',
  stripe_customer_id TEXT NOT NULL DEFAULT '',
  mode TEXT NOT NULL DEFAULT 'payment',
  status TEXT NOT NULL DEFAULT 'open',
  amount_total BIGINT NOT NULL DEFAULT 0,
  currency TEXT NOT NULL DEFAULT '',
  url TEXT NOT NULL DEFAULT '',
  success_url TEXT NOT NULL DEFAULT '',
  cancel_url TEXT NOT NULL DEFAULT '',
  metadata JSONB NOT NULL DEFAULT '{}',
  created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  UNIQUE (project_id, stripe_cs_id)
);`

var schema006 = `
CREATE TABLE IF NOT EXISTS stripe_refunds (
  id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  project_id UUID NOT NULL REFERENCES projects(id) ON DELETE CASCADE,
  stripe_refund_id TEXT NOT NULL,
  stripe_pi_id TEXT NOT NULL,
  amount_minor BIGINT NOT NULL,
  currency TEXT NOT NULL DEFAULT '',
  status TEXT NOT NULL DEFAULT 'pending',
  reason TEXT NOT NULL DEFAULT '',
  created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  UNIQUE (project_id, stripe_refund_id)
);`

var schema007 = `
CREATE TABLE IF NOT EXISTS stripe_webhook_events (
  id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  project_id UUID NOT NULL REFERENCES projects(id) ON DELETE CASCADE,
  stripe_event_id TEXT NOT NULL,
  event_type TEXT NOT NULL,
  processed_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  UNIQUE (project_id, stripe_event_id)
);`

// schema008 adds a per-gateway merchant-configured default currency.
//
// An empty value means "not explicitly configured" — the service layer
// resolves the effective currency at request time as:
//  1. SDK-supplied `currency` on the request, if present
//  2. This column, if the merchant has set one
//  3. "USD" — the global backend default
//
// Deliberately NOT defaulted to 'USD' here (unlike the per-transaction
// currency columns on stripe_payment_intents/checkout_sessions/refunds,
// which record the *resolved* currency after the fact) — defaulting it would
// make "merchant explicitly chose USD" indistinguishable from "merchant
// never configured a currency", which is exactly the ambiguity the
// resolution order above needs to avoid.
var schema008 = `
ALTER TABLE stripe_gateways
  ADD COLUMN IF NOT EXISTS currency VARCHAR(8) NOT NULL DEFAULT '';`

// All contains every Stripe migration in execution order.
var All = []migrations.Migration{
	{Name: "stripe_001_gateways", SQL: schema001},
	{Name: "stripe_002_customers", SQL: schema002},
	{Name: "stripe_003_payment_intents", SQL: schema003},
	{Name: "stripe_004_setup_intents", SQL: schema004},
	{Name: "stripe_005_checkout_sessions", SQL: schema005},
	{Name: "stripe_006_refunds", SQL: schema006},
	{Name: "stripe_007_webhook_events", SQL: schema007},
	{Name: "stripe_008_gateway_currency", SQL: schema008},
	{Name: "stripe_009_security", SQL: schema009},
	{Name: "stripe_010_webhook_order", SQL: schema010},
}

// schema009 (ARCH-07): end-user ownership on Stripe objects created through
// the SDK. Additive; the previous binary ignores the columns.
var schema009 = `
ALTER TABLE stripe_payment_intents ADD COLUMN IF NOT EXISTS user_id TEXT;
ALTER TABLE stripe_checkout_sessions ADD COLUMN IF NOT EXISTS user_id TEXT;
ALTER TABLE stripe_customers ADD COLUMN IF NOT EXISTS user_id TEXT;
ALTER TABLE stripe_refunds ADD COLUMN IF NOT EXISTS user_id TEXT;
`

// schema010 (ARCH-07): creation time (Unix seconds) of the newest webhook
// event applied to a PaymentIntent; older, out-of-order events are ignored.
// Separate from 009 so a database that already ran 009 still gets it.
var schema010 = `
ALTER TABLE stripe_payment_intents ADD COLUMN IF NOT EXISTS last_event_created BIGINT NOT NULL DEFAULT 0;
`
