// Package stripeservice implements all business logic for the Stripe module.
//
// The service is the only layer that:
//   - decrypts credentials (using pkg/crypto) before passing them to the Stripe client
//   - encrypts credentials before persisting them via the repository
package stripeservice

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"github.com/stripe/stripe-go/v85/webhook"
	"log/slog"
	"strings"

	"github.com/google/uuid"
	"superso.io/core/pkg/crypto"

	stripeclient "superso.io/core/internal/modules/stripe/client"
	stripedto "superso.io/core/internal/modules/stripe/dto"
	stripeerrors "superso.io/core/internal/modules/stripe/errors"
	stripemodel "superso.io/core/internal/modules/stripe/model"
	striperepo "superso.io/core/internal/modules/stripe/repository"
)

// StripeService exposes all operations for the Stripe module.
type StripeService struct {
	repo   striperepo.StripeRepository
	encKey []byte // AES-256 key derived from JWT secret
}

// New creates a StripeService.
func New(repo striperepo.StripeRepository, jwtSecret string) *StripeService {
	return &StripeService{
		repo:   repo,
		encKey: crypto.DeriveKey(jwtSecret),
	}
}

// ── Internal helpers ──────────────────────────────────────────────────────────

func (s *StripeService) loadActiveGateway(ctx context.Context, projectID uuid.UUID) (*stripemodel.StripeGateway, error) {
	gw, err := s.repo.GetGateway(ctx, projectID)
	if err != nil {
		return nil, err
	}
	if gw.Status != stripemodel.GatewayStatusActive {
		return nil, stripeerrors.ErrGatewayNotActive
	}
	if gw.RestrictedKeyEncrypted == "" {
		return nil, stripeerrors.ErrCredentialsNotSet
	}
	return gw, nil
}

func (s *StripeService) decryptRAK(gw *stripemodel.StripeGateway) (string, error) {
	k, err := crypto.Decrypt(s.encKey, gw.RestrictedKeyEncrypted)
	if err != nil {
		return "", fmt.Errorf("stripe: decrypt restricted key: %w", err)
	}
	return k, nil
}

func (s *StripeService) newClient(gw *stripemodel.StripeGateway) (*stripeclient.Client, error) {
	rak, err := s.decryptRAK(gw)
	if err != nil {
		return nil, err
	}
	return stripeclient.New(rak), nil
}

// ── Gateway ───────────────────────────────────────────────────────────────────

// SaveGateway creates or updates Stripe credentials. Encrypts secrets before DB write.
// Passing an empty string for any secret preserves the existing encrypted value (via ON CONFLICT logic in repo).
func (s *StripeService) SaveGateway(ctx context.Context, projectID uuid.UUID, req stripedto.SaveGatewayRequest) (*stripedto.GatewayResponse, error) {
	env := req.Environment
	if env != stripemodel.EnvSandbox && env != stripemodel.EnvProduction {
		env = stripemodel.EnvSandbox
	}

	// Validate key prefixes against the selected environment before persisting.
	if err := validateKeyEnvironment(env, req.PublishableKey, req.RestrictedKey, req.WebhookSecret); err != nil {
		return nil, err
	}

	// Normalize the merchant-configured currency, if supplied. An empty
	// value is a valid, meaningful state — "the merchant has not configured
	// one" — distinct from an invalid one, so it is not defaulted here;
	// resolution to stripemodel.DefaultCurrency happens at request time.
	currency := strings.ToLower(strings.TrimSpace(req.Currency))
	if currency != "" && len(currency) != 3 {
		return nil, stripeerrors.ErrInvalidCurrency
	}

	var rakEnc, whsecEnc string
	if req.RestrictedKey != "" {
		enc, err := crypto.Encrypt(s.encKey, req.RestrictedKey)
		if err != nil {
			return nil, fmt.Errorf("stripe: encrypt restricted key: %w", err)
		}
		rakEnc = enc
	}
	if req.WebhookSecret != "" {
		enc, err := crypto.Encrypt(s.encKey, req.WebhookSecret)
		if err != nil {
			return nil, fmt.Errorf("stripe: encrypt webhook secret: %w", err)
		}
		whsecEnc = enc
	}

	g := &stripemodel.StripeGateway{
		ProjectID:              projectID,
		Status:                 stripemodel.GatewayStatusActive,
		Environment:            env,
		RestrictedKeyEncrypted: rakEnc,
		PublishableKey:         req.PublishableKey,
		WebhookSecretEncrypted: whsecEnc,
		APIVersion:             "2026-04-22.dahlia",
		Currency:               currency,
	}

	if err := s.repo.UpsertGateway(ctx, projectID, g); err != nil {
		return nil, fmt.Errorf("stripe: save gateway: %w", err)
	}

	saved, err := s.repo.GetGateway(ctx, projectID)
	if err != nil {
		return nil, err
	}
	return gatewayToResponse(saved), nil
}

// GetPublicGatewayConfig returns only the publicly-safe fields of the Stripe gateway.
// It satisfies the paymenthandler.StripeGatewayProvider interface so the payment module
// can discover Stripe without importing this package directly.
//
// notFound is true (err nil) when no gateway row exists for the project — the caller
// should return HTTP 404. err is non-nil only for unexpected failures (DB errors).
// The publishable key (pk_live_ / pk_test_) is safe to expose to clients.
func (s *StripeService) GetPublicGatewayConfig(ctx context.Context, projectID uuid.UUID) (publishableKey, environment, status string, notFound bool, err error) {
	gw, err := s.repo.GetGateway(ctx, projectID)
	if err != nil {
		if errors.Is(err, stripeerrors.ErrGatewayNotFound) {
			return "", "", "", true, nil
		}
		return "", "", "", false, err
	}
	return gw.PublishableKey, gw.Environment, gw.Status, false, nil
}

// GetGateway returns sanitized gateway config (no secrets exposed).
func (s *StripeService) GetGateway(ctx context.Context, projectID uuid.UUID) (*stripedto.GatewayResponse, error) {
	gw, err := s.repo.GetGateway(ctx, projectID)
	if err != nil {
		return nil, err
	}
	return gatewayToResponse(gw), nil
}

// UpdateGatewayStatus enables or disables the gateway.
func (s *StripeService) UpdateGatewayStatus(ctx context.Context, projectID uuid.UUID, status string) error {
	if status != stripemodel.GatewayStatusActive && status != stripemodel.GatewayStatusInactive {
		return fmt.Errorf("stripe: invalid status %q", status)
	}
	return s.repo.UpdateGatewayStatus(ctx, projectID, status)
}

func gatewayToResponse(gw *stripemodel.StripeGateway) *stripedto.GatewayResponse {
	return &stripedto.GatewayResponse{
		ID:               gw.ID.String(),
		Status:           gw.Status,
		Environment:      gw.Environment,
		PublishableKey:   gw.PublishableKey,
		APIVersion:       gw.APIVersion,
		Currency:         gw.Currency,
		HasRestrictedKey: gw.RestrictedKeyEncrypted != "",
		HasWebhookSecret: gw.WebhookSecretEncrypted != "",
		CreatedAt:        gw.CreatedAt.UTC().Format("2006-01-02T15:04:05Z"),
		UpdatedAt:        gw.UpdatedAt.UTC().Format("2006-01-02T15:04:05Z"),
	}
}

// resolveCurrency determines the effective currency for a Stripe operation.
// The backend is the single source of truth for currency — external
// applications are never required to know or send it.
//
// Resolution order:
//  1. requested — the SDK-supplied currency, if present. Validated as a
//     3-letter alphabetic ISO 4217 code and normalized to lowercase (Stripe's
//     convention). SDKs that already send a currency keep working exactly
//     as before.
//  2. gw.Currency — the merchant's configured default currency for this
//     gateway, if the merchant has explicitly set one.
//  3. stripemodel.DefaultCurrency ("usd") — the global backend default.
func resolveCurrency(requested string, gw *stripemodel.StripeGateway) (string, error) {
	if requested == "" {
		return gw.ResolveCurrency(""), nil
	}
	normalized := strings.ToLower(strings.TrimSpace(requested))
	if len(normalized) != 3 {
		return "", stripeerrors.ErrInvalidCurrency
	}
	for _, c := range normalized {
		if c < 'a' || c > 'z' {
			return "", stripeerrors.ErrInvalidCurrency
		}
	}
	return normalized, nil
}

// CheckGatewayHealth verifies that the stored keys are consistent with the configured
// environment. It decrypts the restricted key and checks its prefix — a test key in
// a production gateway (or a live key in sandbox) is reported as an error.
func (s *StripeService) CheckGatewayHealth(ctx context.Context, projectID uuid.UUID) (*stripedto.GatewayHealthResponse, error) {
	gw, err := s.repo.GetGateway(ctx, projectID)
	if err != nil {
		return nil, err
	}

	healthy := &stripedto.GatewayHealthResponse{
		Status:      "healthy",
		Environment: gw.Environment,
		Message:     "Gateway configuration is valid.",
	}

	// Validate stored publishable key (plaintext in DB) against environment.
	if gw.PublishableKey != "" {
		if err := validateKeyEnvironment(gw.Environment, gw.PublishableKey, "", ""); err != nil {
			return &stripedto.GatewayHealthResponse{
				Status:      "error",
				Environment: gw.Environment,
				Message:     err.Error(),
			}, nil
		}
	}

	// Decrypt and validate restricted key prefix against environment.
	if gw.RestrictedKeyEncrypted != "" {
		rak, decErr := crypto.Decrypt(s.encKey, gw.RestrictedKeyEncrypted)
		if decErr != nil {
			return &stripedto.GatewayHealthResponse{
				Status:      "error",
				Environment: gw.Environment,
				Message:     "Failed to decrypt Restricted Key — credentials may be corrupted.",
			}, nil
		}
		if err := validateKeyEnvironment(gw.Environment, "", rak, ""); err != nil {
			return &stripedto.GatewayHealthResponse{
				Status:      "error",
				Environment: gw.Environment,
				Message:     err.Error(),
			}, nil
		}
	} else {
		healthy.Message = "Gateway configuration is valid. No Restricted Key is set — SDK operations are disabled."
	}

	return healthy, nil
}

// validateKeyEnvironment checks that every supplied key prefix is consistent with
// the chosen environment. Pass an empty string for any key that is not being set.
//
// Rules:
//
//	sandbox    → pk_test_, rk_test_, whsec_
//	production → pk_live_, rk_live_, whsec_
func validateKeyEnvironment(env, publishableKey, restrictedKey, webhookSecret string) error {
	isSandbox := env == stripemodel.EnvSandbox

	if publishableKey != "" {
		switch {
		case !hasPrefix(publishableKey, "pk_test_", "pk_live_"):
			return stripeerrors.ErrInvalidPublishableKey
		case isSandbox && hasPrefix(publishableKey, "pk_live_"):
			return stripeerrors.ErrLivePublishableKeyInSandbox
		case !isSandbox && hasPrefix(publishableKey, "pk_test_"):
			return stripeerrors.ErrTestPublishableKeyInProduction
		}
	}

	if restrictedKey != "" {
		switch {
		case !hasPrefix(restrictedKey, "rk_test_", "rk_live_"):
			return stripeerrors.ErrInvalidRestrictedKey
		case isSandbox && hasPrefix(restrictedKey, "rk_live_"):
			return stripeerrors.ErrLiveRestrictedKeyInSandbox
		case !isSandbox && hasPrefix(restrictedKey, "rk_test_"):
			return stripeerrors.ErrTestRestrictedKeyInProduction
		}
	}

	if webhookSecret != "" && !hasPrefix(webhookSecret, "whsec_") {
		return stripeerrors.ErrInvalidWebhookSecret
	}

	return nil
}

// hasPrefix returns true if s starts with any of the given prefixes.
func hasPrefix(s string, prefixes ...string) bool {
	for _, p := range prefixes {
		if len(s) >= len(p) && s[:len(p)] == p {
			return true
		}
	}
	return false
}

// ── PaymentIntent ─────────────────────────────────────────────────────────────

// CreatePaymentIntent creates a Stripe PaymentIntent, persists it, and returns the client_secret.
func (s *StripeService) CreatePaymentIntent(ctx context.Context, projectID uuid.UUID, req stripedto.CreatePaymentIntentRequest) (*stripedto.PaymentIntentResponse, error) {
	if req.AmountMinor <= 0 {
		return nil, stripeerrors.ErrInvalidAmountMinor
	}
	if req.OrderID == "" {
		return nil, stripeerrors.ErrMissingOrderID
	}

	gw, err := s.loadActiveGateway(ctx, projectID)
	if err != nil {
		return nil, err
	}
	currency, err := resolveCurrency(req.Currency, gw)
	if err != nil {
		return nil, err
	}
	client, err := s.newClient(gw)
	if err != nil {
		return nil, err
	}

	out, err := client.CreatePaymentIntent(ctx, stripeclient.CreatePaymentIntentInput{
		AmountMinor:   req.AmountMinor,
		Currency:      currency,
		OrderID:       req.OrderID,
		CustomerID:    req.CustomerID,
		CaptureMethod: req.CaptureMethod,
		Description:   req.Description,
		Metadata:      req.Metadata,
	})
	if err != nil {
		return nil, err
	}

	captureMethod := req.CaptureMethod
	if captureMethod == "" {
		captureMethod = stripemodel.CaptureMethodAutomatic
	}

	pi := &stripemodel.StripePaymentIntent{
		ProjectID:        projectID,
		StripePIID:       out.StripeID,
		StripeCustomerID: req.CustomerID,
		OrderID:          req.OrderID,
		AmountMinor:      out.AmountMinor,
		Currency:         out.Currency,
		Status:           out.Status,
		CaptureMethod:    captureMethod,
		ClientSecret:     out.ClientSecret,
		Description:      req.Description,
		Metadata:         req.Metadata,
	}
	if err := s.repo.CreatePaymentIntent(ctx, pi); err != nil {
		slog.Error("stripe: persist payment intent", "error", err)
	}

	resp := piToResponse(pi)
	resp.ClientSecret = out.ClientSecret
	return resp, nil
}

// CapturePaymentIntent captures a previously authorized PaymentIntent.
func (s *StripeService) CapturePaymentIntent(ctx context.Context, projectID uuid.UUID, req stripedto.CapturePaymentIntentRequest) (*stripedto.PaymentIntentResponse, error) {
	if req.StripePaymentIntentID == "" {
		return nil, stripeerrors.ErrMissingPaymentIntentID
	}

	gw, err := s.loadActiveGateway(ctx, projectID)
	if err != nil {
		return nil, err
	}
	client, err := s.newClient(gw)
	if err != nil {
		return nil, err
	}

	// ARCH-07: only payment intents created through this project.
	if _, err := s.repo.GetPaymentIntentByStripeID(ctx, projectID, req.StripePaymentIntentID); err != nil {
		return nil, stripeerrors.ErrPaymentIntentNotFound
	}
	out, err := client.CapturePaymentIntent(ctx, req.StripePaymentIntentID, req.AmountToCapture)
	if err != nil {
		return nil, err
	}

	if dbErr := s.repo.UpdatePaymentIntentStatus(ctx, projectID, out.StripeID, out.Status); dbErr != nil {
		slog.Error("stripe: update pi status after capture", "error", dbErr)
	}

	fetched, err := s.repo.GetPaymentIntentByStripeID(ctx, projectID, out.StripeID)
	if err != nil {
		return &stripedto.PaymentIntentResponse{StripePIID: out.StripeID, Status: out.Status}, nil
	}
	return piToResponse(fetched), nil
}

// CancelPaymentIntent cancels an uncaptured PaymentIntent.
func (s *StripeService) CancelPaymentIntent(ctx context.Context, projectID uuid.UUID, req stripedto.CancelPaymentIntentRequest) (*stripedto.PaymentIntentResponse, error) {
	if req.StripePaymentIntentID == "" {
		return nil, stripeerrors.ErrMissingPaymentIntentID
	}

	gw, err := s.loadActiveGateway(ctx, projectID)
	if err != nil {
		return nil, err
	}
	client, err := s.newClient(gw)
	if err != nil {
		return nil, err
	}

	// ARCH-07: only payment intents created through this project.
	if _, err := s.repo.GetPaymentIntentByStripeID(ctx, projectID, req.StripePaymentIntentID); err != nil {
		return nil, stripeerrors.ErrPaymentIntentNotFound
	}
	out, err := client.CancelPaymentIntent(ctx, req.StripePaymentIntentID)
	if err != nil {
		return nil, err
	}

	if dbErr := s.repo.UpdatePaymentIntentStatus(ctx, projectID, out.StripeID, out.Status); dbErr != nil {
		slog.Error("stripe: update pi status after cancel", "error", dbErr)
	}

	fetched, err := s.repo.GetPaymentIntentByStripeID(ctx, projectID, out.StripeID)
	if err != nil {
		return &stripedto.PaymentIntentResponse{StripePIID: out.StripeID, Status: out.Status}, nil
	}
	return piToResponse(fetched), nil
}

// GetPaymentIntent retrieves the live status of a PaymentIntent directly from Stripe,
// syncs the local database when the status has changed, and returns the authoritative result.
//
// Without webhooks the local DB record is never updated after creation — it stays at
// "requires_payment_method" forever. This method queries Stripe on every call so the
// SDK always receives the real current status.
func (s *StripeService) GetPaymentIntent(ctx context.Context, projectID uuid.UUID, stripePIID string) (*stripedto.PaymentIntentResponse, error) {
	// 1. Build Stripe client from the active gateway credentials.
	gw, err := s.loadActiveGateway(ctx, projectID)
	if err != nil {
		return nil, err
	}
	client, err := s.newClient(gw)
	if err != nil {
		return nil, err
	}

	// ARCH-07: unknown ids are never proxied to Stripe.
	if _, err := s.repo.GetPaymentIntentByStripeID(ctx, projectID, stripePIID); err != nil {
		return nil, stripeerrors.ErrPaymentIntentNotFound
	}

	// 2. Fetch live status from Stripe — this is the authoritative source of truth.
	slog.Info("stripe: reading PaymentIntent from Stripe API",
		"project_id", projectID, "pi_id", stripePIID)
	livePI, err := client.GetPaymentIntent(ctx, stripePIID)
	if err != nil {
		slog.Error("stripe: Stripe API error fetching PaymentIntent",
			"pi_id", stripePIID, "error", err)
		return nil, err
	}
	slog.Info("stripe: Stripe API status", "pi_id", stripePIID, "stripe_status", livePI.Status)

	// 3. Load DB record for enriched fields (order_id, metadata, etc.).
	dbPI, dbErr := s.repo.GetPaymentIntentByStripeID(ctx, projectID, stripePIID)
	if dbErr != nil {
		// ARCH-07: never return live data for a payment intent this project
		// did not create (it may belong to the merchant account at large).
		return nil, stripeerrors.ErrPaymentIntentNotFound
	}
	slog.Info("stripe: database status", "pi_id", stripePIID, "db_status", dbPI.Status)

	// 4. Sync DB when Stripe reports a different (newer) status.
	if dbPI.Status != livePI.Status {
		slog.Info("stripe: status mismatch — updating database",
			"pi_id", stripePIID,
			"old_status", dbPI.Status,
			"new_status", livePI.Status)
		if updateErr := s.repo.UpdatePaymentIntentStatus(ctx, projectID, stripePIID, livePI.Status); updateErr != nil {
			slog.Error("stripe: failed to update PaymentIntent status in DB",
				"pi_id", stripePIID, "error", updateErr)
		} else {
			dbPI.Status = livePI.Status
		}
	}

	// 5. Return the full DB record but always with the authoritative Stripe status.
	resp := piToResponse(dbPI)
	resp.Status = livePI.Status
	slog.Info("stripe: returning status to SDK", "pi_id", stripePIID, "status", livePI.Status)
	return resp, nil
}

// ListPaymentIntents returns a paginated list of PaymentIntents.
func (s *StripeService) ListPaymentIntents(ctx context.Context, projectID uuid.UUID, limit, offset int) ([]*stripedto.PaymentIntentResponse, error) {
	if limit <= 0 {
		limit = 20
	}
	pis, err := s.repo.ListPaymentIntents(ctx, projectID, limit, offset)
	if err != nil {
		return nil, err
	}
	out := make([]*stripedto.PaymentIntentResponse, len(pis))
	for i, pi := range pis {
		out[i] = piToResponse(pi)
	}
	return out, nil
}

func piToResponse(pi *stripemodel.StripePaymentIntent) *stripedto.PaymentIntentResponse {
	return &stripedto.PaymentIntentResponse{
		ID:            pi.ID.String(),
		StripePIID:    pi.StripePIID,
		Status:        pi.Status,
		AmountMinor:   pi.AmountMinor,
		Currency:      pi.Currency,
		OrderID:       pi.OrderID,
		CustomerID:    pi.StripeCustomerID,
		CaptureMethod: pi.CaptureMethod,
		Description:   pi.Description,
		Metadata:      pi.Metadata,
		CreatedAt:     pi.CreatedAt.UTC().Format("2006-01-02T15:04:05Z"),
		UpdatedAt:     pi.UpdatedAt.UTC().Format("2006-01-02T15:04:05Z"),
	}
}

// ── Customer ──────────────────────────────────────────────────────────────────

// CreateCustomer creates a Stripe Customer and persists it.
func (s *StripeService) CreateCustomer(ctx context.Context, projectID uuid.UUID, req stripedto.CreateCustomerRequest) (*stripedto.CustomerResponse, error) {
	gw, err := s.loadActiveGateway(ctx, projectID)
	if err != nil {
		return nil, err
	}
	client, err := s.newClient(gw)
	if err != nil {
		return nil, err
	}

	out, err := client.CreateCustomer(ctx, stripeclient.CreateCustomerInput{
		Email:          req.Email,
		Name:           req.Name,
		InternalUserID: req.InternalUserID,
		Metadata:       req.Metadata,
	})
	if err != nil {
		return nil, err
	}

	cust := &stripemodel.StripeCustomer{
		ProjectID:        projectID,
		StripeCustomerID: out.StripeID,
		InternalUserID:   req.InternalUserID,
		Email:            req.Email,
		Name:             req.Name,
		Metadata:         req.Metadata,
	}
	if err := s.repo.CreateCustomer(ctx, cust); err != nil {
		slog.Error("stripe: persist customer", "error", err)
	}

	fetched, err := s.repo.GetCustomerByStripeID(ctx, projectID, out.StripeID)
	if err != nil {
		return custToResponse(cust), nil
	}
	return custToResponse(fetched), nil
}

// GetCustomer fetches a customer from the local database.
func (s *StripeService) GetCustomer(ctx context.Context, projectID uuid.UUID, stripeCustomerID string) (*stripedto.CustomerResponse, error) {
	cust, err := s.repo.GetCustomerByStripeID(ctx, projectID, stripeCustomerID)
	if err != nil {
		return nil, err
	}
	return custToResponse(cust), nil
}

// ListCustomers returns a paginated list of customers.
func (s *StripeService) ListCustomers(ctx context.Context, projectID uuid.UUID, limit, offset int) ([]*stripedto.CustomerResponse, error) {
	if limit <= 0 {
		limit = 20
	}
	custs, err := s.repo.ListCustomers(ctx, projectID, limit, offset)
	if err != nil {
		return nil, err
	}
	out := make([]*stripedto.CustomerResponse, len(custs))
	for i, c := range custs {
		out[i] = custToResponse(c)
	}
	return out, nil
}

func custToResponse(c *stripemodel.StripeCustomer) *stripedto.CustomerResponse {
	return &stripedto.CustomerResponse{
		ID:               c.ID.String(),
		StripeCustomerID: c.StripeCustomerID,
		Email:            c.Email,
		Name:             c.Name,
		InternalUserID:   c.InternalUserID,
		Metadata:         c.Metadata,
		CreatedAt:        c.CreatedAt.UTC().Format("2006-01-02T15:04:05Z"),
	}
}

// ── SetupIntent ───────────────────────────────────────────────────────────────

// CreateSetupIntent creates a Stripe SetupIntent and persists it.
func (s *StripeService) CreateSetupIntent(ctx context.Context, projectID uuid.UUID, req stripedto.CreateSetupIntentRequest) (*stripedto.SetupIntentResponse, error) {
	gw, err := s.loadActiveGateway(ctx, projectID)
	if err != nil {
		return nil, err
	}
	client, err := s.newClient(gw)
	if err != nil {
		return nil, err
	}

	out, err := client.CreateSetupIntent(ctx, stripeclient.CreateSetupIntentInput{
		StripeCustomerID: req.StripeCustomerID,
		Usage:            req.Usage,
	})
	if err != nil {
		return nil, err
	}

	usage := req.Usage
	if usage == "" {
		usage = stripemodel.SetupUsageOffSession
	}
	si := &stripemodel.StripeSetupIntent{
		ProjectID:        projectID,
		StripeSIID:       out.StripeID,
		StripeCustomerID: req.StripeCustomerID,
		Status:           out.Status,
		ClientSecret:     out.ClientSecret,
		Usage:            usage,
	}
	if err := s.repo.CreateSetupIntent(ctx, si); err != nil {
		slog.Error("stripe: persist setup intent", "error", err)
	}

	return &stripedto.SetupIntentResponse{
		ID:               si.ID.String(),
		StripeSIID:       out.StripeID,
		ClientSecret:     out.ClientSecret,
		Status:           out.Status,
		StripeCustomerID: req.StripeCustomerID,
		Usage:            usage,
		CreatedAt:        si.CreatedAt.UTC().Format("2006-01-02T15:04:05Z"),
	}, nil
}

// GetSetupIntent fetches a SetupIntent from the local database.
func (s *StripeService) GetSetupIntent(ctx context.Context, projectID uuid.UUID, stripeSIID string) (*stripedto.SetupIntentResponse, error) {
	si, err := s.repo.GetSetupIntentByStripeID(ctx, projectID, stripeSIID)
	if err != nil {
		return nil, err
	}
	return siToResponse(si), nil
}

// ListSetupIntents returns a paginated list of SetupIntents.
func (s *StripeService) ListSetupIntents(ctx context.Context, projectID uuid.UUID, limit, offset int) ([]*stripedto.SetupIntentResponse, error) {
	if limit <= 0 {
		limit = 20
	}
	sis, err := s.repo.ListSetupIntents(ctx, projectID, limit, offset)
	if err != nil {
		return nil, err
	}
	out := make([]*stripedto.SetupIntentResponse, len(sis))
	for i, si := range sis {
		out[i] = siToResponse(si)
	}
	return out, nil
}

func siToResponse(si *stripemodel.StripeSetupIntent) *stripedto.SetupIntentResponse {
	return &stripedto.SetupIntentResponse{
		ID:               si.ID.String(),
		StripeSIID:       si.StripeSIID,
		ClientSecret:     si.ClientSecret,
		Status:           si.Status,
		StripeCustomerID: si.StripeCustomerID,
		Usage:            si.Usage,
		CreatedAt:        si.CreatedAt.UTC().Format("2006-01-02T15:04:05Z"),
	}
}

// ── CheckoutSession ───────────────────────────────────────────────────────────

// CreateCheckoutSession creates a Stripe Checkout Session and persists it.
func (s *StripeService) CreateCheckoutSession(ctx context.Context, projectID uuid.UUID, req stripedto.CreateCheckoutSessionRequest) (*stripedto.CheckoutSessionResponse, error) {
	if req.SuccessURL == "" {
		return nil, stripeerrors.ErrMissingSuccessURL
	}
	if req.CancelURL == "" {
		return nil, stripeerrors.ErrMissingCancelURL
	}
	if len(req.LineItems) == 0 {
		return nil, stripeerrors.ErrMissingLineItems
	}

	gw, err := s.loadActiveGateway(ctx, projectID)
	if err != nil {
		return nil, err
	}
	client, err := s.newClient(gw)
	if err != nil {
		return nil, err
	}

	lineItems := make([]stripeclient.CheckoutLineItem, len(req.LineItems))
	for i, li := range req.LineItems {
		lineItems[i] = stripeclient.CheckoutLineItem{PriceID: li.PriceID, Quantity: li.Quantity}
	}

	out, err := client.CreateCheckoutSession(ctx, stripeclient.CreateCheckoutSessionInput{
		Mode:       req.Mode,
		LineItems:  lineItems,
		SuccessURL: req.SuccessURL,
		CancelURL:  req.CancelURL,
		CustomerID: req.CustomerID,
		Metadata:   req.Metadata,
	})
	if err != nil {
		return nil, err
	}

	mode := req.Mode
	if mode == "" {
		mode = stripemodel.CheckoutModePayment
	}
	cs := &stripemodel.StripeCheckoutSession{
		ProjectID:        projectID,
		StripeCSID:       out.StripeID,
		StripePIID:       out.PiID,
		StripeCustomerID: req.CustomerID,
		Mode:             mode,
		Status:           out.Status,
		AmountTotal:      out.AmountTotal,
		Currency:         out.Currency,
		URL:              out.URL,
		SuccessURL:       req.SuccessURL,
		CancelURL:        req.CancelURL,
		Metadata:         req.Metadata,
	}
	if err := s.repo.CreateCheckoutSession(ctx, cs); err != nil {
		slog.Error("stripe: persist checkout session", "error", err)
	}

	return &stripedto.CheckoutSessionResponse{
		ID:               cs.ID.String(),
		StripeCSID:       out.StripeID,
		URL:              out.URL,
		Status:           out.Status,
		Mode:             mode,
		AmountTotal:      out.AmountTotal,
		Currency:         out.Currency,
		StripeCustomerID: req.CustomerID,
		CreatedAt:        cs.CreatedAt.UTC().Format("2006-01-02T15:04:05Z"),
	}, nil
}

// GetCheckoutSession fetches a Checkout Session from the local database.
func (s *StripeService) GetCheckoutSession(ctx context.Context, projectID uuid.UUID, stripeCSID string) (*stripedto.CheckoutSessionResponse, error) {
	cs, err := s.repo.GetCheckoutSessionByStripeID(ctx, projectID, stripeCSID)
	if err != nil {
		return nil, err
	}
	return csToResponse(cs), nil
}

// ListCheckoutSessions returns a paginated list of Checkout Sessions.
func (s *StripeService) ListCheckoutSessions(ctx context.Context, projectID uuid.UUID, limit, offset int) ([]*stripedto.CheckoutSessionResponse, error) {
	if limit <= 0 {
		limit = 20
	}
	css, err := s.repo.ListCheckoutSessions(ctx, projectID, limit, offset)
	if err != nil {
		return nil, err
	}
	out := make([]*stripedto.CheckoutSessionResponse, len(css))
	for i, cs := range css {
		out[i] = csToResponse(cs)
	}
	return out, nil
}

func csToResponse(cs *stripemodel.StripeCheckoutSession) *stripedto.CheckoutSessionResponse {
	return &stripedto.CheckoutSessionResponse{
		ID:               cs.ID.String(),
		StripeCSID:       cs.StripeCSID,
		URL:              cs.URL,
		Status:           cs.Status,
		Mode:             cs.Mode,
		AmountTotal:      cs.AmountTotal,
		Currency:         cs.Currency,
		StripeCustomerID: cs.StripeCustomerID,
		CreatedAt:        cs.CreatedAt.UTC().Format("2006-01-02T15:04:05Z"),
	}
}

// ── Refund ────────────────────────────────────────────────────────────────────

// Refund creates a Stripe refund and persists it.
func (s *StripeService) Refund(ctx context.Context, projectID uuid.UUID, req stripedto.RefundRequest) (*stripedto.RefundResponse, error) {
	if req.StripePaymentIntentID == "" {
		return nil, stripeerrors.ErrMissingPaymentIntentID
	}

	gw, err := s.loadActiveGateway(ctx, projectID)
	if err != nil {
		return nil, err
	}
	client, err := s.newClient(gw)
	if err != nil {
		return nil, err
	}

	// ARCH-07: only payment intents created through this project.
	if _, err := s.repo.GetPaymentIntentByStripeID(ctx, projectID, req.StripePaymentIntentID); err != nil {
		return nil, stripeerrors.ErrPaymentIntentNotFound
	}
	out, err := client.CreateRefund(ctx, stripeclient.CreateRefundInput{
		PaymentIntentID: req.StripePaymentIntentID,
		AmountMinor:     req.AmountMinor,
		Reason:          req.Reason,
		OrderID:         req.OrderID,
		RequestKey:      req.RequestKey,
	})
	if err != nil {
		return nil, err
	}

	rf := &stripemodel.StripeRefund{
		ProjectID:      projectID,
		StripeRefundID: out.StripeID,
		StripePIID:     req.StripePaymentIntentID,
		AmountMinor:    out.AmountMinor,
		Currency:       out.Currency,
		Status:         out.Status,
		Reason:         req.Reason,
	}
	if err := s.repo.CreateRefund(ctx, rf); err != nil {
		slog.Error("stripe: persist refund", "error", err)
	}

	return &stripedto.RefundResponse{
		ID:             rf.ID.String(),
		StripeRefundID: out.StripeID,
		StripePIID:     req.StripePaymentIntentID,
		AmountMinor:    out.AmountMinor,
		Currency:       out.Currency,
		Status:         out.Status,
		Reason:         req.Reason,
		CreatedAt:      rf.CreatedAt.UTC().Format("2006-01-02T15:04:05Z"),
	}, nil
}

// ListRefunds returns a paginated list of refunds.
func (s *StripeService) ListRefunds(ctx context.Context, projectID uuid.UUID, limit, offset int) ([]*stripedto.RefundResponse, error) {
	if limit <= 0 {
		limit = 20
	}
	rfs, err := s.repo.ListRefunds(ctx, projectID, limit, offset)
	if err != nil {
		return nil, err
	}
	out := make([]*stripedto.RefundResponse, len(rfs))
	for i, rf := range rfs {
		out[i] = &stripedto.RefundResponse{
			ID:             rf.ID.String(),
			StripeRefundID: rf.StripeRefundID,
			StripePIID:     rf.StripePIID,
			AmountMinor:    rf.AmountMinor,
			Currency:       rf.Currency,
			Status:         rf.Status,
			Reason:         rf.Reason,
			CreatedAt:      rf.CreatedAt.UTC().Format("2006-01-02T15:04:05Z"),
		}
	}
	return out, nil
}

// ── ARCH-07: ownership and webhooks ──────────────────────────────────────────

// SetPaymentIntentOwner records the end user who created a payment intent.
func (s *StripeService) SetPaymentIntentOwner(ctx context.Context, projectID uuid.UUID, stripePIID, userID string) error {
	return s.repo.SetPaymentIntentOwner(ctx, projectID, stripePIID, userID)
}

// PaymentIntentOwner returns the end user who created a payment intent ("" if none).
func (s *StripeService) PaymentIntentOwner(ctx context.Context, projectID uuid.UUID, stripePIID string) (string, error) {
	return s.repo.GetPaymentIntentOwner(ctx, projectID, stripePIID)
}

// HandleWebhook verifies a Stripe webhook with the project's stored signing
// secret, ignores replays (stripe_webhook_events) and applies payment intent
// status updates that are not older than the local record. It returns
// ErrWebhookSecretNotSet when the project has no secret, and a signature
// error for invalid payloads; nothing is changed in either case.
func (s *StripeService) HandleWebhook(ctx context.Context, projectID uuid.UUID, payload []byte, signature string) error {
	gw, err := s.repo.GetGateway(ctx, projectID)
	if err != nil || gw == nil {
		return stripeerrors.ErrGatewayNotFound
	}
	if gw.WebhookSecretEncrypted == "" {
		return stripeerrors.ErrWebhookSecretNotSet
	}
	secret, err := crypto.Decrypt(s.encKey, gw.WebhookSecretEncrypted)
	if err != nil {
		return stripeerrors.ErrWebhookSecretNotSet
	}
	ev, err := webhook.ConstructEventWithOptions(payload, signature, secret, webhook.ConstructEventOptions{IgnoreAPIVersionMismatch: true})
	if err != nil {
		return ErrWebhookSignature
	}
	// Test-mode events never change a production gateway's records and vice
	// versa.
	if ev.Livemode != (gw.Environment == "production") {
		slog.Warn("stripe webhook: event mode does not match the gateway environment", "event", ev.ID, "project_id", projectID)
		return nil
	}
	// Apply first, then record: an event is marked processed only after it
	// was applied, so a failed attempt is retried by Stripe. Applying is
	// idempotent and ordered: an event older than the newest one applied to
	// a PaymentIntent, or one for a final PaymentIntent, changes nothing.
	if strings.HasPrefix(string(ev.Type), "payment_intent.") {
		var obj struct {
			ID     string `json:"id"`
			Status string `json:"status"`
		}
		if err := json.Unmarshal(ev.Data.Raw, &obj); err == nil && obj.ID != "" && obj.Status != "" {
			if _, err := s.repo.ApplyPaymentIntentEvent(ctx, projectID, obj.ID, obj.Status, ev.Created); err != nil {
				return err
			}
		}
	}
	if _, err := s.repo.RecordWebhookEvent(ctx, projectID, ev.ID, string(ev.Type)); err != nil {
		slog.Warn("stripe webhook: record event", "event", ev.ID, "error", err)
	}
	return nil
}

// ErrWebhookSignature is returned for a webhook with an invalid signature.
var ErrWebhookSignature = errors.New("invalid stripe webhook signature")

// SetCustomerOwner records the end user who created a customer (ARCH-07).
func (s *StripeService) SetCustomerOwner(ctx context.Context, projectID uuid.UUID, stripeCustomerID, userID string) error {
	return s.repo.SetCustomerOwner(ctx, projectID, stripeCustomerID, userID)
}

// CustomerOwner returns the end user who created a customer ("" if none).
func (s *StripeService) CustomerOwner(ctx context.Context, projectID uuid.UUID, stripeCustomerID string) (string, error) {
	return s.repo.GetCustomerOwner(ctx, projectID, stripeCustomerID)
}
