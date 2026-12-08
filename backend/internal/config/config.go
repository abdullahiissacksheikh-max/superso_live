package config

import (
	"fmt"
	"net"
	"net/url"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/joho/godotenv"
	"superso.io/core/pkg/tokenkeys"
)

// Config holds all application configuration loaded from environment variables.
type Config struct {
	Port                string
	AppEnv              string
	AppName             string
	DatabaseURL         string
	JWTSecret           string
	APIKeyEncryptionKey string
	Media               MediaConfig
	Proxy               ProxyConfig
	// TokenLegacy bounds acceptance of pre-ARCH-14 tokens (no aud/typ,
	// legacy signing key). See tokenkeys.LegacyPolicy.
	//
	//	TOKEN_LEGACY_CUTOFF  RFC 3339; legacy tokens must be issued before it.
	//	                     Empty (default): the process start instant.
	//	TOKEN_LEGACY_UNTIL   RFC 3339; no legacy token is accepted from then on.
	//	                     Empty (default): accepted until natural expiry.
	TokenLegacy tokenkeys.LegacyPolicy
}

// ProxyConfig controls which client IP the API sees (Fiber c.IP()), used by
// API key "Allowed IPs" enforcement.
//
//	TRUSTED_PROXIES       comma-separated IPs/CIDRs of your reverse proxies /
//	                      load balancers. Empty (default): the TCP peer address
//	                      is the client IP and no forwarding header is trusted.
//	TRUSTED_PROXY_HEADER  header those proxies set to the real client IP
//	                      (default X-Real-IP). It is honoured ONLY for requests
//	                      whose TCP peer is a trusted proxy, so clients cannot
//	                      spoof their address. The proxy must overwrite it.
type ProxyConfig struct {
	TrustedProxies []string
	Header         string
}

// MediaConfig is the Media Engine (SFU) transport configuration.
//
//	MEDIA_PUBLIC_IPS            comma-separated public IPs advertised behind 1:1 NAT
//	MEDIA_UDP_PORT_MIN/MAX      UDP port range for ICE/media (both or neither)
//	MEDIA_ICE_INCLUDE_LOOPBACK  "true" to gather loopback candidates (local dev only)
type MediaConfig struct {
	PublicIPs       []string
	UDPPortMin      uint16
	UDPPortMax      uint16
	IncludeLoopback bool
}

// Load reads configuration from .env (if present) and environment variables.
// Returns an error if any required variable is missing.
func Load() (*Config, error) {
	// The production service provides its own environment file. Keep dotenv
	// loading for local development and standalone tools.
	// Staging never reads .env: that file belongs to Development.
	if env := os.Getenv("APP_ENV"); env != "production" && env != "staging" {
		_ = godotenv.Load()
	}

	cfg := &Config{
		Port:                getEnv("PORT", "8080"),
		AppEnv:              getEnv("APP_ENV", "development"),
		AppName:             getEnv("APP_NAME", "Superso Core"),
		DatabaseURL:         os.Getenv("DATABASE_URL"),
		JWTSecret:           os.Getenv("JWT_SECRET"),
		APIKeyEncryptionKey: os.Getenv("API_KEY_ENCRYPTION_KEY"),
	}

	media, err := loadMediaConfig()
	if err != nil {
		return nil, err
	}
	cfg.Media = media

	proxy, err := loadProxyConfig()
	if err != nil {
		return nil, err
	}
	cfg.Proxy = proxy

	legacy, err := loadTokenLegacyPolicy()
	if err != nil {
		return nil, err
	}
	cfg.TokenLegacy = legacy

	if err := cfg.validate(); err != nil {
		return nil, err
	}

	return cfg, nil
}

func loadTokenLegacyPolicy() (tokenkeys.LegacyPolicy, error) {
	var p tokenkeys.LegacyPolicy
	for _, f := range []struct {
		key string
		dst *time.Time
	}{{"TOKEN_LEGACY_CUTOFF", &p.Cutoff}, {"TOKEN_LEGACY_UNTIL", &p.Until}} {
		v := strings.TrimSpace(os.Getenv(f.key))
		if v == "" {
			continue
		}
		t, err := time.Parse(time.RFC3339, v)
		if err != nil {
			return p, fmt.Errorf("%s must be an RFC 3339 timestamp", f.key)
		}
		*f.dst = t.UTC()
	}
	return p, nil
}

func loadProxyConfig() (ProxyConfig, error) {
	pc := ProxyConfig{Header: getEnv("TRUSTED_PROXY_HEADER", "X-Real-IP")}
	// Multi-value headers (X-Forwarded-For, Forwarded) would make the client
	// IP a list ("a, b") — or, with IP validation, the client-controlled
	// leftmost entry. Require a single-value header the proxy overwrites.
	switch strings.ToLower(pc.Header) {
	case "x-forwarded-for", "forwarded":
		return pc, fmt.Errorf("TRUSTED_PROXY_HEADER=%s is not supported: configure your proxy to set X-Real-IP (single value) and use that", pc.Header)
	}
	for _, raw := range strings.Split(os.Getenv("TRUSTED_PROXIES"), ",") {
		v := strings.TrimSpace(raw)
		if v == "" {
			continue
		}
		if net.ParseIP(v) == nil {
			if _, _, err := net.ParseCIDR(v); err != nil {
				return pc, fmt.Errorf("TRUSTED_PROXIES: %q is not an IP or CIDR", v)
			}
		}
		pc.TrustedProxies = append(pc.TrustedProxies, v)
	}
	return pc, nil
}

func (c *Config) validate() error {
	if c.DatabaseURL == "" {
		return fmt.Errorf("DATABASE_URL is required but not set")
	}
	if c.AppEnv == "production" {
		if err := validateProductionDatabaseURL(c.DatabaseURL); err != nil {
			return err
		}
	}
	if c.AppEnv != "production" {
		if err := validateLocalDatabaseURL(c.AppEnv, c.DatabaseURL, os.Getenv("DATABASE_EXPECTED_HOST")); err != nil {
			return err
		}
	}
	if c.JWTSecret == "" {
		return fmt.Errorf("JWT_SECRET is required but not set")
	}
	if len(c.JWTSecret) < 32 {
		return fmt.Errorf("JWT_SECRET must be at least 32 characters")
	}
	return nil
}

func validateProductionDatabaseURL(value string) error {
	u, err := url.Parse(value)
	if err != nil || (u.Scheme != "postgresql" && u.Scheme != "postgres") ||
		u.Host != "127.0.0.1:5432" || u.Path != "/superso_production" ||
		u.User == nil || u.User.Username() != "superso_live" || u.Fragment != "" {
		return fmt.Errorf("production DATABASE_URL must target superso_live on the local VPS PostgreSQL database")
	}
	query, err := url.ParseQuery(u.RawQuery)
	if err != nil || len(query) != 1 || len(query["sslmode"]) != 1 || query.Get("sslmode") != "disable" {
		return fmt.Errorf("production DATABASE_URL must specify sslmode=disable as its only option")
	}
	password, ok := u.User.Password()
	if !ok || strings.TrimSpace(password) == "" || password == "YOUR_PASSWORD" {
		return fmt.Errorf("production DATABASE_URL requires the privately configured VPS database password")
	}
	return nil
}

// validateLocalDatabaseURL keeps non-production modes away from the known
// Production database identity and, when DATABASE_EXPECTED_HOST is set (it is
// mandatory for staging), away from any other stage's database. Errors never
// include the connection string.
func validateLocalDatabaseURL(env, value, expectedHost string) error {
	if env == "staging" && expectedHost == "" {
		return fmt.Errorf("DATABASE_EXPECTED_HOST is required when APP_ENV=staging")
	}
	u, err := url.Parse(value)
	if err != nil {
		return fmt.Errorf("DATABASE_URL is not a valid URL")
	}
	host := strings.ToLower(u.Hostname())
	user := ""
	if u.User != nil {
		user = u.User.Username()
	}
	query := u.Query()
	if u.Path == "/superso_production" || user == "superso_live" || strings.HasSuffix(host, "superso.live") ||
		query.Get("dbname") == "superso_production" || query.Get("user") == "superso_live" {
		return fmt.Errorf("DATABASE_URL targets the Production database; refused for APP_ENV=%s", env)
	}
	if expectedHost != "" && (host != strings.ToLower(expectedHost) || query.Has("host") || query.Has("hostaddr") || query.Has("service")) {
		return fmt.Errorf("DATABASE_URL host does not match DATABASE_EXPECTED_HOST for APP_ENV=%s", env)
	}
	return nil
}

func getEnv(key, fallback string) string {
	if val := os.Getenv(key); val != "" {
		return val
	}
	return fallback
}

func loadMediaConfig() (MediaConfig, error) {
	var mc MediaConfig
	for _, raw := range strings.Split(os.Getenv("MEDIA_PUBLIC_IPS"), ",") {
		ip := strings.TrimSpace(raw)
		if ip == "" {
			continue
		}
		if net.ParseIP(ip) == nil {
			return mc, fmt.Errorf("MEDIA_PUBLIC_IPS: %q is not an IP address", ip)
		}
		mc.PublicIPs = append(mc.PublicIPs, ip)
	}
	port := func(key string) (uint16, error) {
		v := os.Getenv(key)
		if v == "" {
			return 0, nil
		}
		n, err := strconv.ParseUint(v, 10, 16)
		if err != nil || n == 0 {
			return 0, fmt.Errorf("%s must be a port number (1-65535)", key)
		}
		return uint16(n), nil
	}
	var err error
	if mc.UDPPortMin, err = port("MEDIA_UDP_PORT_MIN"); err != nil {
		return mc, err
	}
	if mc.UDPPortMax, err = port("MEDIA_UDP_PORT_MAX"); err != nil {
		return mc, err
	}
	if (mc.UDPPortMin == 0) != (mc.UDPPortMax == 0) || mc.UDPPortMin > mc.UDPPortMax {
		return mc, fmt.Errorf("MEDIA_UDP_PORT_MIN and MEDIA_UDP_PORT_MAX must both be set, with MIN <= MAX")
	}
	mc.IncludeLoopback = strings.EqualFold(os.Getenv("MEDIA_ICE_INCLUDE_LOOPBACK"), "true")
	return mc, nil
}
