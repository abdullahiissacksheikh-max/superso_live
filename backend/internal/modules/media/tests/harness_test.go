// Package tests contains the Media Engine integration test-suite.
//
// The suite runs the REAL Media routes (Admin + SDK), the REAL shared
// middleware (admin JWT, API keys, end-user JWT), the REAL migrations of every
// platform module, and a REAL PostgreSQL database. It is skipped unless
// MEDIA_TEST_DATABASE_URL points at a disposable database.
package tests

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net"
	"net/http"
	"net/url"
	"os"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"

	"superso.io/core/internal/database"
	"superso.io/core/internal/migrations"
	adminMigrations "superso.io/core/internal/modules/admin/migrations"
	aiMigrations "superso.io/core/internal/modules/ai/migrations"
	apiKeyMigrations "superso.io/core/internal/modules/apikey/migrations"
	apiKeyRepository "superso.io/core/internal/modules/apikey/repository"
	authMigrations "superso.io/core/internal/modules/auth/migrations"
	authModel "superso.io/core/internal/modules/auth/model"
	authRepository "superso.io/core/internal/modules/auth/repository"
	dbMigrations "superso.io/core/internal/modules/database/migrations"
	extauthMigrations "superso.io/core/internal/modules/extauth/migrations"
	extSvc "superso.io/core/internal/modules/extauth/service"
	mediaAPI "superso.io/core/internal/modules/media/api"
	mediaEngine "superso.io/core/internal/modules/media/engine"
	mediaMigrations "superso.io/core/internal/modules/media/migrations"
	mediaService "superso.io/core/internal/modules/media/service"
	notificationMigrations "superso.io/core/internal/modules/notification/migrations"
	paymentMigrations "superso.io/core/internal/modules/payment/migrations"
	projectMigrations "superso.io/core/internal/modules/project/migrations"
	projectRepository "superso.io/core/internal/modules/project/repository"
	realtimeEngine "superso.io/core/internal/modules/realtime/engine"
	rtMigrations "superso.io/core/internal/modules/realtime/migrations"
	storageMigrations "superso.io/core/internal/modules/storage/migrations"
	stripeMigrations "superso.io/core/internal/modules/stripe/migrations"
	"superso.io/core/internal/testsupport"
	pkgauth "superso.io/core/pkg/auth"
)

const testJWTSecret = "media-integration-test-secret-0123456789abcdef"

// env is the shared, lazily-initialised test environment.
type env struct {
	db     *database.DB
	svcs   *mediaService.MediaServices
	app    *fiber.App
	base   string // http://127.0.0.1:<port>
	client *http.Client
	hub    *realtimeEngine.Hub
	events *recorder
}

// recorder captures every published Media event (and forwards to the Hub).
type recorder struct {
	hub *realtimeEngine.Hub
	mu  sync.Mutex
	evs []recordedEvent
}

type recordedEvent struct {
	ProjectID       uuid.UUID
	SessionID       uuid.UUID
	Event           string
	Data            map[string]interface{}
	AudienceUserIDs []string // nil = broadcast; non-nil = scoped (F04)
}

func (r *recorder) Publish(projectID, sessionID uuid.UUID, event string, data map[string]interface{}) {
	r.mu.Lock()
	r.evs = append(r.evs, recordedEvent{ProjectID: projectID, SessionID: sessionID, Event: event, Data: data})
	r.mu.Unlock()
	r.hub.Broadcast(realtimeEngine.BroadcastRequest{ProjectID: projectID, Channel: "media." + sessionID.String(), Event: event, Data: data})
}

func (r *recorder) PublishToUsers(projectID, sessionID uuid.UUID, event string, data map[string]interface{}, userIDs []string) {
	r.mu.Lock()
	r.evs = append(r.evs, recordedEvent{ProjectID: projectID, SessionID: sessionID, Event: event, Data: data, AudienceUserIDs: userIDs})
	r.mu.Unlock()
	r.hub.Broadcast(realtimeEngine.BroadcastRequest{
		ProjectID: projectID, Channel: "media." + sessionID.String(), Event: event, Data: data,
		AudienceUserIDs: userIDs,
	})
}

// events returns recorded events of a session (optionally filtered by name).
func (r *recorder) of(sessionID uuid.UUID, name string) []recordedEvent {
	r.mu.Lock()
	defer r.mu.Unlock()
	var out []recordedEvent
	for _, e := range r.evs {
		if e.SessionID == sessionID && (name == "" || e.Event == name) {
			out = append(out, e)
		}
	}
	return out
}

// waitEvent waits up to d for an event to be recorded.
func (r *recorder) waitEvent(sessionID uuid.UUID, name string, d time.Duration) bool {
	deadline := time.Now().Add(d)
	for time.Now().Before(deadline) {
		if len(r.of(sessionID, name)) > 0 {
			return true
		}
		time.Sleep(20 * time.Millisecond)
	}
	return false
}

var (
	envOnce sync.Once
	envVal  *env
	envErr  error
)

func getEnv(t *testing.T) *env {
	t.Helper()
	dsn := os.Getenv("MEDIA_TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("MEDIA_TEST_DATABASE_URL not set — integration tests skipped")
	}
	envOnce.Do(func() {
		slog.SetDefault(slog.New(&failureWatch{next: slog.NewTextHandler(os.Stderr, nil)}))
		envVal, envErr = setupEnv(dsn)
	})
	if envErr != nil {
		t.Fatalf("test environment setup failed: %v", envErr)
	}
	start := watchedFailures.Load()
	t.Cleanup(func() {
		if n := watchedFailures.Load(); n != start {
			t.Errorf("%d Media background write(s) failed during this test (see WARN/ERROR log lines)", n-start)
		}
	})
	return envVal
}

// failureWatch counts Media WARN/ERROR log records so that best-effort
// writes which fail (and are only logged) still fail the test suite.
type failureWatch struct{ next slog.Handler }

var watchedFailures atomic.Int64

func (h *failureWatch) Enabled(ctx context.Context, l slog.Level) bool { return h.next.Enabled(ctx, l) }
func (h *failureWatch) Handle(ctx context.Context, r slog.Record) error {
	if r.Level >= slog.LevelWarn && strings.HasPrefix(r.Message, "media:") {
		watchedFailures.Add(1)
	}
	return h.next.Handle(ctx, r)
}
func (h *failureWatch) WithAttrs(a []slog.Attr) slog.Handler {
	return &failureWatch{next: h.next.WithAttrs(a)}
}
func (h *failureWatch) WithGroup(n string) slog.Handler {
	return &failureWatch{next: h.next.WithGroup(n)}
}

// platformMigrations is every platform migration in the order a database
// receives them.
func platformMigrations() []migrations.Migration {
	all := make([]migrations.Migration, 0)
	all = append(all, adminMigrations.All...)
	all = append(all, projectMigrations.All...)
	all = append(all, apiKeyMigrations.All...)
	// Same order as cmd/api/main.go (extauth between auth_004 and auth_005).
	all = append(all, authMigrations.All[:4]...)
	all = append(all, extauthMigrations.All...)
	all = append(all, authMigrations.All[4:]...)
	all = append(all, dbMigrations.All...)
	all = append(all, rtMigrations.All...)
	all = append(all, mediaMigrations.All...)
	all = append(all, storageMigrations.All...)
	all = append(all, notificationMigrations.All...)
	all = append(all, paymentMigrations.All...)
	all = append(all, stripeMigrations.All...)
	all = append(all, aiMigrations.All...)
	return all
}

func setupEnv(dsn string) (*env, error) {
	db, err := database.Connect(dsn)
	if err != nil {
		return nil, fmt.Errorf("connect: %w", err)
	}
	testsupport.ConfigureDashboardAuth(db)
	all := platformMigrations()
	if err := migrations.NewRunner(db).Run(context.Background(), all); err != nil {
		return nil, fmt.Errorf("migrations: %w", err)
	}

	svcs, err := mediaService.NewMediaServices(db, testJWTSecret, mediaEngine.NetworkConfig{LoopbackOnly: true})
	if err != nil {
		return nil, err
	}
	hub := realtimeEngine.NewHub(nil)
	svcs.SetHub(hub)
	rec := &recorder{hub: hub}
	svcs.SetPublisher(rec)
	// Mirror cmd/api/main.go: Auth is Media's identity source of truth. Without
	// this the suite exercised Media with identity enrichment disabled, so no
	// test could ever observe a missing display name on a REST response or a
	// realtime event (see TestWebRTCIdentityTravelsWithMedia).
	svcs.SetUserDirectory(mediaService.NewAuthUserDirectory(authRepository.NewUserRepository(db)))
	mediaService.LeaveGrace = 300 * time.Millisecond

	app := fiber.New(fiber.Config{DisableStartupMessage: true})
	api := app.Group("/api/v1")
	akRepo := apiKeyRepository.NewAPIKeyRepository(db)
	projRepo := projectRepository.NewProjectRepository(db)
	mediaAPI.RegisterAdminRoutes(api, svcs, projRepo, testJWTSecret)
	mediaAPI.RegisterSDKRoutes(app, svcs, akRepo, testJWTSecret)

	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return nil, err
	}
	go func() { _ = app.Listener(ln) }()
	return &env{
		db:     db,
		svcs:   svcs,
		app:    app,
		base:   "http://" + ln.Addr().String(),
		client: &http.Client{Timeout: 15 * time.Second},
		hub:    hub,
		events: rec,
	}, nil
}

// ── Tenant fixtures ───────────────────────────────────────────────────────────

// tenant is one developer + project + API keys, fully isolated from others.
type tenant struct {
	AdminID   uuid.UUID
	AdminJWT  string
	ProjectID uuid.UUID
	ReadKey   string
	WriteKey  string
	DeleteKey string
}

func newTenant(t *testing.T, e *env) *tenant {
	t.Helper()
	ctx := context.Background()
	tn := &tenant{AdminID: uuid.New(), ProjectID: uuid.New()}
	suffix := tn.AdminID.String()[:8]
	mustExec(t, e, `INSERT INTO admins (id, username, email, password_hash, full_name)
		VALUES ($1, $2, $3, 'x', 'Test Admin')`, tn.AdminID, "adm"+suffix, "adm"+suffix+"@example.test")
	mustExec(t, e, `INSERT INTO projects (id, developer_id, name, slug) VALUES ($1, $2, $3, $4)`,
		tn.ProjectID, tn.AdminID, "Proj "+suffix, "proj-"+suffix)
	tn.ReadKey = insertKey(t, e, tn, `["read"]`)
	tn.WriteKey = insertKey(t, e, tn, `["write"]`)
	tn.DeleteKey = insertKey(t, e, tn, `["delete"]`)
	tok, err := pkgauth.GenerateToken(tn.AdminID, "adm"+suffix+"@example.test", "admin", testJWTSecret)
	if err != nil {
		t.Fatalf("admin token: %v", err)
	}
	tn.AdminJWT = tok
	_ = ctx
	return tn
}

func insertKey(t *testing.T, e *env, tn *tenant, perms string) string {
	t.Helper()
	plain := "sk_test_" + strings.ReplaceAll(uuid.New().String(), "-", "")
	sum := sha256.Sum256([]byte(plain))
	mustExec(t, e, `INSERT INTO api_keys (project_id, name, created_by, key_prefix, key_hash, permissions)
		VALUES ($1, 'k', $2, $3, $4, $5::jsonb)`,
		tn.ProjectID, tn.AdminID, plain[:12], hex.EncodeToString(sum[:]), perms)
	return plain
}

// endUser is an Auth end user of a tenant project with a valid access token.
type endUser struct {
	ID    uuid.UUID
	Token string
}

func newUser(t *testing.T, e *env, tn *tenant, name string) *endUser {
	t.Helper()
	id := uuid.New()
	email := strings.ToLower(strings.ReplaceAll(name, " ", ".")) + "-" + id.String()[:6] + "@example.test"
	// Rows are shaped exactly as the Auth service creates them (public_id is
	// always set by auth/service and extauth/service); the Auth repository
	// scans public_id into a non-nullable string, so a fixture without it would
	// make every Media identity lookup fail and no participant would ever carry
	// a display name.
	mustExec(t, e, `INSERT INTO auth_users (id, public_id, project_id, email, full_name, verified) VALUES ($1, $2, $3, $4, $5, TRUE)`,
		id, authModel.GeneratePublicID(), tn.ProjectID, email, name)
	tok, _, err := extSvc.NewJWTService(testJWTSecret, tn.ProjectID).IssueAccessToken(&authModel.AuthUser{
		ID: id, ProjectID: tn.ProjectID, Email: &email, Provider: "email",
	})
	if err != nil {
		t.Fatalf("issue user token: %v", err)
	}
	return &endUser{ID: id, Token: tok}
}

func mustExec(t *testing.T, e *env, q string, args ...interface{}) {
	t.Helper()
	if _, err := e.db.ExecContext(context.Background(), q, args...); err != nil {
		t.Fatalf("exec %q: %v", q, err)
	}
}

// ── HTTP helpers ──────────────────────────────────────────────────────────────

// req is a single HTTP call description.
type req struct {
	Method  string
	Path    string
	Body    interface{}
	APIKey  string
	Bearer  string
	PToken  string            // X-Media-Participant-Token
	Headers map[string]string // extra headers (e.g. X-Rtmp-Secret)
}

// resp is a decoded response envelope.
type resp struct {
	Status  int
	Success bool            `json:"success"`
	Message string          `json:"message"`
	Data    json.RawMessage `json:"data"`
	Error   *struct {
		Code    string `json:"code"`
		Message string `json:"message"`
	} `json:"error"`
	Raw string
}

func (r *resp) code() string {
	if r.Error == nil {
		return ""
	}
	return r.Error.Code
}

func (r *resp) into(t *testing.T, v interface{}) {
	t.Helper()
	if err := json.Unmarshal(r.Data, v); err != nil {
		t.Fatalf("decode data: %v — raw: %s", err, r.Raw)
	}
}

// rawJSON is a request body sent verbatim (malformed-input tests).
type rawJSON string

func do(t *testing.T, e *env, rq req) *resp {
	t.Helper()
	var body io.Reader
	if raw, ok := rq.Body.(rawJSON); ok {
		body = strings.NewReader(string(raw))
	} else if rq.Body != nil {
		b, _ := json.Marshal(rq.Body)
		body = bytes.NewReader(b)
	}
	hr, err := http.NewRequest(rq.Method, e.base+rq.Path, body)
	if err != nil {
		t.Fatalf("new request: %v", err)
	}
	if rq.Body != nil {
		hr.Header.Set("Content-Type", "application/json")
	}
	if rq.APIKey != "" {
		hr.Header.Set("x-api-key", rq.APIKey)
	}
	if rq.Bearer != "" {
		hr.Header.Set("Authorization", "Bearer "+rq.Bearer)
	}
	if rq.PToken != "" {
		hr.Header.Set("X-Media-Participant-Token", rq.PToken)
	}
	for k, v := range rq.Headers {
		hr.Header.Set(k, v)
	}
	res, err := e.client.Do(hr)
	if err != nil {
		t.Fatalf("%s %s: %v", rq.Method, rq.Path, err)
	}
	defer res.Body.Close()
	raw, _ := io.ReadAll(res.Body)
	out := &resp{Status: res.StatusCode, Raw: string(raw)}
	_ = json.Unmarshal(raw, out)
	return out
}

// formReq is a form-encoded HTTP request (for AT Voice webhook simulation).
type formReq struct {
	Method  string
	Path    string
	Form    map[string]string
	Headers map[string]string
}

// doForm sends a application/x-www-form-urlencoded request (for AT webhook tests).
func doForm(t *testing.T, e *env, rq formReq) *resp {
	t.Helper()
	form := url.Values{}
	for k, v := range rq.Form {
		form.Set(k, v)
	}
	hr, err := http.NewRequest(rq.Method, e.base+rq.Path, strings.NewReader(form.Encode()))
	if err != nil {
		t.Fatalf("new form request: %v", err)
	}
	hr.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	for k, v := range rq.Headers {
		hr.Header.Set(k, v)
	}
	res, err := e.client.Do(hr)
	if err != nil {
		t.Fatalf("%s %s (form): %v", rq.Method, rq.Path, err)
	}
	defer res.Body.Close()
	raw, _ := io.ReadAll(res.Body)
	out := &resp{Status: res.StatusCode, Raw: string(raw)}
	_ = json.Unmarshal(raw, out)
	return out
}

// expect asserts an HTTP status (and optionally an error code).
func expect(t *testing.T, r *resp, status int, code string) {
	t.Helper()
	if r.Status != status {
		t.Fatalf("expected HTTP %d (%s), got %d: %s", status, code, r.Status, r.Raw)
	}
	if code != "" && r.code() != code {
		t.Fatalf("expected error code %s, got %q: %s", code, r.code(), r.Raw)
	}
}
