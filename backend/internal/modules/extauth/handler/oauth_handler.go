package handler

// OAuth handoff (docs/decisions/ADR-0003). The party that starts a flow never
// receives anything it can redeem on its own: the single-use code is delivered
// by the consenting browser to an allow-listed return URL, and exchanging it
// also needs the PKCE verifier held by the app that started the flow.

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"database/sql"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"log/slog"
	"net/http"
	"net/url"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"superso.io/core/internal/database"
	authErrors "superso.io/core/internal/modules/auth/errors"
	authModel "superso.io/core/internal/modules/auth/model"
	authRepo "superso.io/core/internal/modules/auth/repository"
	authSvc "superso.io/core/internal/modules/auth/service"
	extMiddleware "superso.io/core/internal/modules/extauth/middleware"
	extRepo "superso.io/core/internal/modules/extauth/repository"
	extSvc "superso.io/core/internal/modules/extauth/service"
	"superso.io/core/pkg/crypto"
)

const maxPendingOAuthFlows = 500

// maxOAuthStartsPerIP bounds flows one client address can open per project in
// a flow lifetime, so one address cannot fill the project-wide cap.
const maxOAuthStartsPerIP = 10

const oauthFlowLifetime = 10 * time.Minute

var (
	pkceChallenge = regexp.MustCompile(`^[A-Za-z0-9_-]{43}$`)
	pkceVerifier  = regexp.MustCompile(`^[A-Za-z0-9._~-]{43,128}$`)
)

// OAuthDeps are the collaborators of the handoff. A nil database, repository or
// callback base URL leaves OAuth disabled (503).
type OAuthDeps struct {
	DB           *database.DB
	Providers    authRepo.ProviderRepository
	Integrations authRepo.IntegrationRepository
	Identity     authSvc.IdentityService
	Sessions     extSvc.SessionService
	Tracking     extSvc.TrackingService
	MasterSecret string
	CallbackBase string
	// Endpoints and HTTPClient override the real providers in tests only.
	Endpoints  map[string]OAuthEndpoints
	HTTPClient *http.Client
}

type OAuthHandler struct {
	d     OAuthDeps
	users authRepo.UserRepository
	key   []byte
}

func NewOAuthHandler(d OAuthDeps) *OAuthHandler {
	d.CallbackBase = strings.TrimRight(d.CallbackBase, "/")
	if d.Endpoints == nil {
		d.Endpoints = map[string]OAuthEndpoints{"google": defaultOAuthEndpoints("google"), "facebook": defaultOAuthEndpoints("facebook")}
	}
	h := &OAuthHandler{d: d, key: crypto.DeriveKey(d.MasterSecret)}
	if d.DB != nil {
		h.users = authRepo.NewUserRepository(d.DB)
	}
	return h
}

func oauthHash(raw string) string {
	sum := sha256.Sum256([]byte(raw))
	return hex.EncodeToString(sum[:])
}

func oauthRandom() (string, error) {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(b), nil
}

func s256(verifier string) string {
	sum := sha256.Sum256([]byte(verifier))
	return base64.RawURLEncoding.EncodeToString(sum[:])
}

func oauthFail(c *fiber.Ctx, status int, code, message string) error {
	return c.Status(status).JSON(fiber.Map{"success": false, "message": message, "error": fiber.Map{"code": code, "message": message}})
}

func (h *OAuthHandler) ready() bool {
	u, err := url.Parse(h.d.CallbackBase)
	return h.d.DB != nil && h.d.Providers != nil && h.d.Integrations != nil && h.d.Sessions != nil && err == nil && u.Host != "" &&
		(u.Scheme == "https" || (u.Scheme == "http" && (u.Hostname() == "localhost" || u.Hostname() == "127.0.0.1")))
}

func notReady(c *fiber.Ctx) error {
	return oauthFail(c, 503, "OAUTH_NOT_CONFIGURED", "OAuth is not configured on this server")
}

func (h *OAuthHandler) callbackURL(provider string) string {
	return h.d.CallbackBase + "/v1/auth/" + provider + "/callback"
}

type oauthSettings struct {
	clientID, secret  string
	redirects         []string
	allowRegistration bool
}

// settings re-reads provider and integration state, so a change made while a
// flow is in progress applies to it.
func (h *OAuthHandler) settings(c *fiber.Ctx, project uuid.UUID, name string) (oauthSettings, error) {
	var out oauthSettings
	p, err := h.d.Providers.FindByProvider(c.UserContext(), project, authModel.ProviderType(name))
	if err != nil || !p.IsEnabled {
		return out, errors.New("provider disabled")
	}
	i, err := h.d.Integrations.FindByProvider(c.UserContext(), project, authModel.IntegrationProvider(name))
	if err != nil || !i.Enabled || i.Status != authModel.IntegrationStatusActive {
		return out, errors.New("integration disabled")
	}
	idKey, secretKey := "client_id", "client_secret_enc"
	if name == "facebook" {
		// #nosec G101 -- error codes, column lists, header names, URLs or JSON key names; no secret value
		idKey, secretKey = "app_id", "app_secret_enc"
	}
	out.clientID, _ = i.Credentials[idKey].(string)
	enc, _ := i.Credentials[secretKey].(string)
	if out.clientID == "" || enc == "" {
		return out, errors.New("integration incomplete")
	}
	if out.secret, err = crypto.Decrypt(h.key, enc); err != nil || out.secret == "" {
		return out, errors.New("integration secret invalid")
	}
	out.redirects = p.Config.RedirectURLs()
	allow, set := p.Config["allow_registration"].(bool)
	out.allowRegistration = !set || allow
	return out, nil
}

// Start (project key) records the app's return URL and PKCE challenge.
func (h *OAuthHandler) Start(name string) fiber.Handler {
	return func(c *fiber.Ctx) error {
		if !h.ready() {
			return notReady(c)
		}
		var body struct {
			RedirectURI   string `json:"redirect_uri"`
			CodeChallenge string `json:"code_challenge"`
		}
		if c.BodyParser(&body) != nil || !pkceChallenge.MatchString(body.CodeChallenge) {
			return oauthFail(c, 400, "OAUTH_INVALID_REQUEST", "redirect_uri and an S256 code_challenge are required")
		}
		project := extMiddleware.GetProjectID(c)
		cfg, err := h.settings(c, project, name)
		if err != nil {
			return oauthFail(c, 403, "OAUTH_PROVIDER_UNAVAILABLE", "this sign-in provider is not enabled and configured")
		}
		if !slices.Contains(cfg.redirects, body.RedirectURI) || !authModel.ValidRedirectURL(body.RedirectURI) {
			return oauthFail(c, 400, "OAUTH_REDIRECT_NOT_ALLOWED", "redirect_uri is not in this project's allowed return URLs")
		}
		if _, err := h.d.DB.ExecContext(c.UserContext(), `DELETE FROM auth_oauth_flows WHERE project_id=$1 AND expires_at<=NOW()`, project); err != nil {
			return oauthFail(c, 500, "OAUTH_FAILED", "could not start sign-in")
		}
		if wait, err := extRepo.NewWindowLimiter(h.d.DB).ReserveWindow(c.UserContext(), project, "oauth_start", clientIP(c), maxOAuthStartsPerIP, oauthFlowLifetime); err != nil {
			return oauthFail(c, 500, "OAUTH_FAILED", "could not start sign-in")
		} else if wait > 0 {
			c.Set(fiber.HeaderRetryAfter, strconv.Itoa(int((wait+time.Second-1)/time.Second)))
			return oauthFail(c, 429, "RATE_LIMITED", "too many sign-ins were started from this address; try again shortly")
		}
		var pending int
		if err := h.d.DB.QueryRowContext(c.UserContext(), `SELECT count(*) FROM auth_oauth_flows WHERE project_id=$1`, project).Scan(&pending); err != nil {
			return oauthFail(c, 500, "OAUTH_FAILED", "could not start sign-in")
		}
		if pending >= maxPendingOAuthFlows {
			return oauthFail(c, 429, "RATE_LIMITED", "too many sign-ins are in progress; try again shortly")
		}
		state, err1 := oauthRandom()
		verifier, err2 := oauthRandom()
		if err1 != nil || err2 != nil {
			return oauthFail(c, 500, "OAUTH_FAILED", "could not start sign-in")
		}
		if _, err := h.d.DB.ExecContext(c.UserContext(), `INSERT INTO auth_oauth_flows
			(state_hash,project_id,provider,redirect_uri,code_challenge,provider_verifier,expires_at)
			VALUES($1,$2,$3,$4,$5,$6,NOW()+INTERVAL '10 minutes')`,
			oauthHash(state), project, name, body.RedirectURI, body.CodeChallenge, verifier); err != nil {
			return oauthFail(c, 500, "OAUTH_FAILED", "could not start sign-in")
		}
		c.Set("Cache-Control", "no-store")
		return ok(c, "OAuth flow started", fiber.Map{
			"authorization_url": h.d.CallbackBase + "/v1/auth/" + name + "?state=" + url.QueryEscape(state),
			"expires_in":        600,
		}, nil)
	}
}

// Redirect (public: a browser cannot send the project key) sends the user to
// the provider.
func (h *OAuthHandler) Redirect(name string) fiber.Handler {
	return func(c *fiber.Ctx) error {
		if !h.ready() {
			return notReady(c)
		}
		state := c.Query("state")
		if state == "" {
			return oauthFail(c, 400, "OAUTH_INVALID_REQUEST", "start the flow with POST /v1/auth/"+name+"/start")
		}
		var project uuid.UUID
		var verifier string
		if err := h.d.DB.QueryRowContext(c.UserContext(), `SELECT project_id,provider_verifier FROM auth_oauth_flows
			WHERE state_hash=$1 AND provider=$2 AND expires_at>NOW() AND consumed_at IS NULL`,
			oauthHash(state), name).Scan(&project, &verifier); err != nil {
			return oauthFail(c, 400, "OAUTH_STATE_INVALID", "sign-in link is invalid or expired")
		}
		cfg, err := h.settings(c, project, name)
		if err != nil {
			return oauthFail(c, 403, "OAUTH_PROVIDER_UNAVAILABLE", "this sign-in provider is not available")
		}
		provider := oauthProvider{endpoints: h.d.Endpoints[name], client: h.d.HTTPClient}
		location, err := provider.authorizationURL(name, cfg.clientID, h.callbackURL(name), state, s256(verifier))
		if err != nil {
			return oauthFail(c, 500, "OAUTH_FAILED", "could not start sign-in")
		}
		c.Set("Cache-Control", "no-store")
		c.Set("Referrer-Policy", "no-referrer")
		return c.Redirect(location, http.StatusFound)
	}
}

func returnToApp(c *fiber.Ctx, redirectURI, provider, key, value string) error {
	u, err := url.Parse(redirectURI)
	if err != nil {
		return oauthFail(c, 400, "OAUTH_REDIRECT_NOT_ALLOWED", "invalid return URL")
	}
	q := u.Query()
	q.Set(key, value)
	q.Set("provider", provider)
	u.RawQuery = q.Encode()
	c.Set("Cache-Control", "no-store")
	c.Set("Referrer-Policy", "no-referrer")
	return c.Redirect(u.String(), http.StatusFound)
}

// Callback (public) consumes the state once, resolves the user and hands a
// single-use code to the allow-listed return URL.
func (h *OAuthHandler) Callback(name string) fiber.Handler {
	return func(c *fiber.Ctx) error {
		if !h.ready() {
			return notReady(c)
		}
		state := c.Query("state")
		if state == "" {
			return oauthFail(c, 400, "OAUTH_STATE_INVALID", "missing state")
		}
		var project uuid.UUID
		var redirectURI, verifier string
		if err := h.d.DB.QueryRowContext(c.UserContext(), `UPDATE auth_oauth_flows SET consumed_at=NOW()
			WHERE state_hash=$1 AND provider=$2 AND expires_at>NOW() AND consumed_at IS NULL
			RETURNING project_id,redirect_uri,provider_verifier`,
			oauthHash(state), name).Scan(&project, &redirectURI, &verifier); err != nil {
			return oauthFail(c, 400, "OAUTH_STATE_INVALID", "sign-in link is invalid, expired or already used")
		}
		cfg, err := h.settings(c, project, name)
		if err != nil || !slices.Contains(cfg.redirects, redirectURI) {
			return oauthFail(c, 403, "OAUTH_PROVIDER_UNAVAILABLE", "this sign-in provider is not available")
		}
		code := c.Query("code")
		if c.Query("error") != "" || code == "" {
			return returnToApp(c, redirectURI, name, "error", "access_denied")
		}
		provider := oauthProvider{endpoints: h.d.Endpoints[name], client: h.d.HTTPClient}
		profile, err := provider.exchange(c.UserContext(), name, cfg.clientID, cfg.secret, h.callbackURL(name), code, verifier)
		if err != nil {
			slog.Warn("oauth: provider exchange failed", "provider", name, "project", project)
			return returnToApp(c, redirectURI, name, "error", "provider_error")
		}
		userID, failure := h.resolveUser(c, project, name, profile, cfg.allowRegistration)
		if failure != "" {
			return returnToApp(c, redirectURI, name, "error", failure)
		}
		appCode, err := oauthRandom()
		if err != nil {
			return returnToApp(c, redirectURI, name, "error", "server_error")
		}
		result, err := h.d.DB.ExecContext(c.UserContext(), `UPDATE auth_oauth_flows
			SET user_id=$1, code_hash=$2, expires_at=NOW()+INTERVAL '2 minutes' WHERE state_hash=$3`,
			userID, oauthHash(appCode), oauthHash(state))
		if err != nil {
			return returnToApp(c, redirectURI, name, "error", "server_error")
		}
		if n, _ := result.RowsAffected(); n != 1 {
			return returnToApp(c, redirectURI, name, "error", "server_error")
		}
		return returnToApp(c, redirectURI, name, "code", appCode)
	}
}

// resolveUser matches only on the provider's stable subject. Accounts are never
// merged by email.
func (h *OAuthHandler) resolveUser(c *fiber.Ctx, project uuid.UUID, name string, profile oauthProfile, allowRegistration bool) (uuid.UUID, string) {
	find := func() (uuid.UUID, bool, error) {
		var id uuid.UUID
		var disabled bool
		err := h.d.DB.QueryRowContext(c.UserContext(), `SELECT id,disabled FROM auth_users
			WHERE project_id=$1 AND provider=$2 AND provider_uid=$3 AND deleted_at IS NULL`,
			project, name, profile.ID).Scan(&id, &disabled)
		return id, disabled, err
	}
	id, disabled, err := find()
	if err == nil {
		if disabled {
			return uuid.Nil, "account_disabled"
		}
		return id, ""
	}
	if !errors.Is(err, sql.ErrNoRows) {
		return uuid.Nil, "server_error"
	}
	if !allowRegistration {
		return uuid.Nil, "registration_disabled"
	}
	var metadata map[string]interface{}
	if h.d.Identity != nil {
		if metadata, err = h.d.Identity.ValidateCreate(c.UserContext(), project, nil, false); err != nil {
			return uuid.Nil, "profile_required"
		}
	}
	subject := profile.ID
	user := &authModel.AuthUser{ProjectID: project, PublicID: authModel.GeneratePublicID(), Provider: name,
		ProviderUID: &subject, FullName: profile.Name, Role: "user", Metadata: metadata}
	// Claim a verified email only when no account already holds it.
	if profile.EmailVerified && profile.Email != "" {
		if _, findErr := h.users.FindByEmail(c.UserContext(), profile.Email, project); errors.Is(findErr, authErrors.ErrUserNotFound) {
			email := profile.Email
			user.Email, user.Verified = &email, true
		}
	}
	saved, err := h.users.Create(c.UserContext(), user)
	if err == nil {
		return saved.ID, ""
	}
	// A concurrent callback for the same identity wins the unique index.
	if id, disabled, lookupErr := find(); lookupErr == nil && !disabled {
		return id, ""
	}
	return uuid.Nil, "server_error"
}

// Complete (project key) exchanges the single-use code plus PKCE verifier for a
// session. A wrong verifier burns the code.
func (h *OAuthHandler) Complete(name string) fiber.Handler {
	return func(c *fiber.Ctx) error {
		if !h.ready() {
			return notReady(c)
		}
		var body struct {
			Code         string `json:"code"`
			CodeVerifier string `json:"code_verifier"`
		}
		if c.BodyParser(&body) != nil || body.Code == "" || !pkceVerifier.MatchString(body.CodeVerifier) {
			return oauthFail(c, 400, "OAUTH_INVALID_REQUEST", "code and code_verifier are required")
		}
		project := extMiddleware.GetProjectID(c)
		cfg, err := h.settings(c, project, name)
		if err != nil {
			return oauthFail(c, 403, "OAUTH_PROVIDER_UNAVAILABLE", "this sign-in provider is not enabled and configured")
		}
		var userID uuid.UUID
		var challenge, redirectURI string
		err = h.d.DB.QueryRowContext(c.UserContext(), `DELETE FROM auth_oauth_flows
			WHERE code_hash=$1 AND project_id=$2 AND provider=$3 AND user_id IS NOT NULL AND expires_at>NOW()
			RETURNING user_id,code_challenge,redirect_uri`,
			oauthHash(body.Code), project, name).Scan(&userID, &challenge, &redirectURI)
		invalid := func() error {
			return oauthFail(c, 400, "OAUTH_CODE_INVALID", "the sign-in code is invalid, expired or already used")
		}
		if errors.Is(err, sql.ErrNoRows) {
			return invalid()
		}
		if err != nil {
			return oauthFail(c, 500, "OAUTH_FAILED", "could not complete sign-in")
		}
		if subtle.ConstantTimeCompare([]byte(s256(body.CodeVerifier)), []byte(challenge)) != 1 || !slices.Contains(cfg.redirects, redirectURI) {
			return invalid()
		}
		user, err := h.users.FindByID(c.UserContext(), userID, project)
		if err != nil || user.Disabled {
			return oauthFail(c, 403, "ACCOUNT_DISABLED", "this account cannot sign in")
		}
		ua := strings.Clone(clientUA(c))
		ip := strings.Clone(clientIP(c))
		if h.d.Tracking != nil {
			hints := extSvc.DeviceHints{IP: ip}
			h.d.Tracking.InspectDevice(c.UserContext(), user.ID, project, ua, hints)
			go h.d.Tracking.RecordDevice(context.Background(), user.ID, project, ua, hints)
		}
		access, refresh, expiry, err := h.d.Sessions.Create(c.UserContext(), user, ip, ua)
		if err != nil {
			return oauthFail(c, 500, "OAUTH_FAILED", "could not complete sign-in")
		}
		_ = h.users.UpdateLastLogin(c.UserContext(), user.ID, ip)
		if h.d.Identity != nil {
			visible, err := h.d.Identity.Visible(c.UserContext(), project, user.Metadata)
			if err != nil {
				visible = map[string]interface{}{}
			}
			user.PublicMetadata = visible
		}
		c.Set("Cache-Control", "no-store")
		return ok(c, "Login successful", fiber.Map{"user": user, "access_token": access, "refresh_token": refresh,
			"token_type": "Bearer", "expires_in": expiry}, nil)
	}
}
