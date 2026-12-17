package managementauth

import (
	"context"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"database/sql"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"net/netip"
	"net/url"
	"slices"
	"strings"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"superso.io/core/internal/database"
)

// Options are supplied by Core wiring; no credential is sourced from the request.
type Options struct {
	Audience         string
	HashKey          []byte
	DashboardBaseURL string
	JWTSecret        string
	// CurrentOwner must fail closed unless account/session/project ownership are current.
	CurrentOwner func(context.Context, uuid.UUID, uuid.UUID, int64) error
	// CurrentOwnerTx must lock current account/project rows until resource commit.
	CurrentOwnerTx func(context.Context, *sql.Tx, uuid.UUID, uuid.UUID, int64) error
}
type Service struct {
	db  *database.DB
	opt Options
	now func() time.Time
}

func New(db *database.DB, opt Options) (*Service, error) {
	u, e := url.Parse(opt.DashboardBaseURL)
	if db == nil || len(opt.HashKey) < 32 || opt.Audience == "" || opt.JWTSecret == "" || opt.CurrentOwner == nil || e != nil || u.Host == "" || u.User != nil || (u.Scheme != "https" && !(u.Scheme == "http" && (u.Hostname() == "localhost" || u.Hostname() == "127.0.0.1"))) || u.RawQuery != "" || u.Fragment != "" {
		return nil, errors.New("invalid management authorization configuration")
	}
	opt.HashKey = slices.Clone(opt.HashKey)
	return &Service{db: db, opt: opt, now: func() time.Time { return time.Now().UTC() }}, nil
}

var scopeList = []string{"collections.read", "collections.write", "rules.read", "rules.write", "rules.deploy", "indexes.read", "indexes.write", "policies.read", "policies.write", "security.read", "security.write", "security.weaken", "resources.delete", "configuration.read", "configuration.plan", "configuration.approve", "configuration.apply", "operations.read", "operations.cancel", "audit.read"}

func Scopes() []string { return slices.Clone(scopeList) }
func normalizeScopes(in []string, ci bool) ([]string, error) {
	if len(in) == 0 || len(in) > len(scopeList) {
		return nil, errValidation
	}
	out := []string{}
	for _, s := range in {
		if !slices.Contains(scopeList, s) || (ci && slices.Contains([]string{"configuration.approve", "security.weaken", "resources.delete"}, s)) {
			return nil, errValidation
		}
		if !slices.Contains(out, s) {
			out = append(out, s)
		}
	}
	slices.Sort(out)
	return out, nil
}
func subset(wanted, ceiling []string) bool {
	for _, x := range wanted {
		if !slices.Contains(ceiling, x) {
			return false
		}
	}
	return true
}
func secret(prefix string) (string, error) {
	b := make([]byte, 32)
	if _, e := rand.Read(b); e != nil {
		return "", e
	}
	return prefix + base64.RawURLEncoding.EncodeToString(b), nil
}
func (s *Service) hash(kind, value string) string {
	m := hmac.New(sha256.New, s.opt.HashKey)
	m.Write([]byte(s.opt.Audience + "\x00" + kind + "\x00" + value))
	return hex.EncodeToString(m.Sum(nil))
}
func challenge(v string) string {
	x := sha256.Sum256([]byte(v))
	return base64.RawURLEncoding.EncodeToString(x[:])
}
func validVerifier(v string) bool {
	if len(v) < 43 || len(v) > 128 {
		return false
	}
	for _, c := range v {
		if !(c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c >= '0' && c <= '9' || strings.ContainsRune("-._~", c)) {
			return false
		}
	}
	return true
}
func validChallenge(v string) bool {
	b, e := base64.RawURLEncoding.DecodeString(v)
	return e == nil && len(b) == 32 && base64.RawURLEncoding.EncodeToString(b) == v
}
func validLabel(v string) bool {
	if len(v) < 1 || len(v) > 100 || strings.TrimSpace(v) != v {
		return false
	}
	for _, c := range v {
		if c < 32 || c == 127 {
			return false
		}
	}
	return true
}
func normalizeIPs(in []string) ([]string, error) {
	if len(in) > 20 {
		return nil, errValidation
	}
	out := []string{}
	for _, v := range in {
		if p, e := netip.ParsePrefix(v); e == nil {
			out = append(out, p.Masked().String())
		} else if a, e := netip.ParseAddr(v); e == nil && a.Zone() == "" {
			out = append(out, a.String())
		} else {
			return nil, errValidation
		}
	}
	return out, nil
}
func ipAllowed(in []string, ip string) bool {
	if len(in) == 0 {
		return true
	}
	a, e := netip.ParseAddr(ip)
	if e != nil {
		return false
	}
	for _, v := range in {
		if p, e := netip.ParsePrefix(v); e == nil && p.Contains(a) {
			return true
		}
		if b, e := netip.ParseAddr(v); e == nil && b.Unmap() == a.Unmap() {
			return true
		}
	}
	return false
}

type Grant struct {
	ID             uuid.UUID  `json:"id"`
	ProjectID      uuid.UUID  `json:"project_id"`
	ActorID        uuid.UUID  `json:"actor_id"`
	PrincipalID    *uuid.UUID `json:"principal_id,omitempty"`
	Scopes         []string   `json:"scopes"`
	ExpiresAt      time.Time  `json:"expires_at"`
	CreatedAt      time.Time  `json:"created_at"`
	RevokedAt      *time.Time `json:"revoked_at,omitempty"`
	SessionVersion int64      `json:"-"`
	ClientLabel    string     `json:"client_label"`
}

const subjectKey = "superso.management.subject"

func SubjectFrom(c *fiber.Ctx) (Grant, bool) { v, ok := c.Locals(subjectKey).(Grant); return v, ok }

var errValidation = errors.New("invalid input")

type failure struct {
	status int
	code   string
	retry  int
}

func (f *failure) Error() string         { return f.code }
func fail(status int, code string) error { return &failure{status: status, code: code} }
