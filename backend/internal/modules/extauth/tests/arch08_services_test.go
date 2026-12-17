package tests

// ARCH-08 (workstream C): service policies for notifications, storage and
// AI on the real SDK routes over the disposable test database. Every
// request that the authorization layer lets through is shaped to fail in
// the handler before any provider (malformed JSON body, wrong content type,
// unknown id), so nothing is sent, uploaded or billed.

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net"
	"net/http"
	"sync"
	"testing"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"

	"superso.io/core/internal/authz"
	"superso.io/core/internal/migrations"
	aiRepository "superso.io/core/internal/modules/ai/repository"
	aiRoutes "superso.io/core/internal/modules/ai/sdk/routes"
	aiService "superso.io/core/internal/modules/ai/service"
	apiKeyRepository "superso.io/core/internal/modules/apikey/repository"
	authRepository "superso.io/core/internal/modules/auth/repository"
	dbService "superso.io/core/internal/modules/database/service"
	notifRoutes "superso.io/core/internal/modules/notification/sdk/routes"
	notifService "superso.io/core/internal/modules/notification/service"
	storageRoutes "superso.io/core/internal/modules/storage/sdk/routes"
	storageService "superso.io/core/internal/modules/storage/service"
)

var (
	svcOnce sync.Once
	svcVal  *env
	svcErr  error
)

// getSvcEnv mounts the notification, storage and AI SDK routes (as
// cmd/api/main.go does, with the JWT secret passed explicitly) and installs
// the policy checker.
func getSvcEnv(t *testing.T) *env {
	t.Helper()
	base := getEnv(t)
	svcOnce.Do(func() {
		db := base.db
		if err := migrations.NewRunner(db).Run(context.Background(), authz.Migrations); err != nil {
			svcErr = err
			return
		}
		authz.SetDefault(&authz.Checker{Store: fixturePolicyStore(t, base), Roles: dbService.NewDatabaseServices(db).Roles})
		akRepo := apiKeyRepository.NewAPIKeyRepository(db)
		app := fiber.New(fiber.Config{DisableStartupMessage: true})
		notifRoutes.RegisterSDKNotificationRoutes(app,
			notifService.NewNotificationServices(db, authRepository.NewIntegrationRepository(db), testSecret), akRepo, testSecret)
		storageRoutes.RegisterSDKStorageRoutes(app, storageService.NewStorageServices(db), akRepo, testSecret)
		aiRoutes.RegisterAISDKRoutes(app, aiService.New(aiRepository.New(db), testSecret), akRepo, testSecret)
		ln, err := net.Listen("tcp", "127.0.0.1:0")
		if err != nil {
			svcErr = err
			return
		}
		go func() { _ = app.Listener(ln) }()
		svcVal = &env{db: db, base: "http://" + ln.Addr().String(), client: &http.Client{Timeout: 15 * time.Second}}
	})
	if svcErr != nil {
		t.Fatalf("services environment: %v", svcErr)
	}
	return svcVal
}

type svcTenant struct {
	*tenant
	Trusted      string
	userA, userB *user
	tokA, tokB   string
}

// newSvcTenant creates a project after authz_001, so it has no
// project_security_settings rows: every service is enforced.
func newSvcTenant(t *testing.T) *svcTenant {
	t.Helper()
	base := getEnv(t)
	tn := newTenant(t, base)
	st := &svcTenant{tenant: tn}
	st.Trusted = addKey(t, base, tn, `["read","write","delete"]`)
	mustExec(t, base, `UPDATE api_keys SET trusted_server = TRUE WHERE project_id = $1 AND name = 'k2'`, tn.ProjectID)
	st.userA, st.userB = newUser(t, base, tn), newUser(t, base, tn)
	st.tokA, st.tokB = login(t, base, tn, st.userA).Access, login(t, base, tn, st.userB).Access
	return st
}

func (st *svcTenant) reportOnly(t *testing.T, e *env, service string) {
	t.Helper()
	mustExec(t, e, `INSERT INTO project_security_settings (project_id, service, mode) VALUES ($1,$2,'report_only')`, st.ProjectID, service)
}

func (st *svcTenant) adminRole(t *testing.T, e *env, policy string, admin *user) {
	t.Helper()
	if err := fixturePolicyStore(t, e).SetPolicy(context.Background(), st.ProjectID, policy,
		map[string]interface{}{"role": map[string]interface{}{"collection": "members", "field": "role", "in": []interface{}{"admin"}}}, "test"); err != nil {
		t.Fatalf("set policy: %v", err)
	}
	mustExec(t, e, `INSERT INTO db_documents (project_id, collection, doc_id, path, data) VALUES ($1,'members',$2,'members/'||$2,'{"role":"admin"}'::jsonb)`,
		st.ProjectID, admin.ID.String())
	mustExec(t, e, `INSERT INTO db_documents (project_id, collection, doc_id, path, data) VALUES ($1,'members',$2,'members/'||$2,'{"role":"member"}'::jsonb)`,
		st.ProjectID, st.userB.ID.String())
}

type hresp struct {
	resp
	Header http.Header
}

// svcCall is call() plus response headers; a string body is sent as a JSON
// string (a malformed object), which every handler rejects with 400.
func svcCall(t *testing.T, e *env, method, path string, body interface{}, headers map[string]string) hresp {
	t.Helper()
	var rd io.Reader
	if body != nil {
		b, _ := json.Marshal(body)
		rd = bytes.NewReader(b)
	}
	req, _ := http.NewRequest(method, e.base+path, rd)
	req.Header.Set("Content-Type", "application/json")
	for k, v := range headers {
		req.Header.Set(k, v)
	}
	res, err := e.client.Do(req)
	if err != nil {
		t.Fatalf("%s %s: %v", method, path, err)
	}
	defer res.Body.Close()
	raw, _ := io.ReadAll(res.Body)
	out := hresp{resp: resp{Status: res.StatusCode, Raw: string(raw)}, Header: res.Header}
	_ = json.Unmarshal(raw, &out.Body)
	return out
}

func expectStatus(t *testing.T, r hresp, status int, code, what string) {
	t.Helper()
	if r.Status != status || (code != "" && r.errCode() != code) {
		t.Fatalf("%s: want %d %s, got %d %s", what, status, code, r.Status, r.Raw)
	}
}

// expectPassed asserts the authorization layer let the request through to
// the handler, which then rejected the malformed body (400).
func expectPassed(t *testing.T, r hresp, wouldDeny, what string) {
	t.Helper()
	expectPassedStatus(t, r, http.StatusBadRequest, wouldDeny, what)
}

// expectPassedStatus is expectPassed for a handler that answers status
// (e.g. 415 from the multipart-only upload route: the policy runs before
// any body parsing, so denied callers get 403 POLICY_DENIED instead).
func expectPassedStatus(t *testing.T, r hresp, status int, wouldDeny, what string) {
	t.Helper()
	if r.Status != status {
		t.Fatalf("%s: want the handler's %d, got %d %s", what, status, r.Status, r.Raw)
	}
	got := r.Header.Get("X-Superso-Policy")
	if wouldDeny == "" && got != "" {
		t.Fatalf("%s: unexpected X-Superso-Policy %q", what, got)
	}
	if wouldDeny != "" && got != "would-deny "+wouldDeny {
		t.Fatalf("%s: want X-Superso-Policy would-deny %s, got %q", what, wouldDeny, got)
	}
}

const bad = "not-an-object"

var sendRoutes = [][2]string{
	{http.MethodPost, "/v1/notifications/send"},
	{http.MethodPost, "/v1/notifications/broadcast"},
	{http.MethodPost, "/v1/notifications/trigger"},
	{http.MethodPost, "/v1/notifications/schedules"},
}

func TestARCH08NotificationSendPolicy(t *testing.T) {
	e := getSvcEnv(t)

	t.Run("enforced: public key alone and signed-in users are denied", func(t *testing.T) {
		st := newSvcTenant(t)
		for _, rt := range sendRoutes {
			expectStatus(t, svcCall(t, e, rt[0], rt[1], bad, hdr(st.Key, "")), 403, "POLICY_DENIED", rt[1]+" key only")
			expectStatus(t, svcCall(t, e, rt[0], rt[1], bad, hdr(st.Key, st.tokA)), 403, "POLICY_DENIED", rt[1]+" user")
		}
		id := uuid.NewString()
		expectStatus(t, svcCall(t, e, http.MethodPatch, "/v1/notifications/schedules/"+id, bad, hdr(st.Key, "")), 403, "POLICY_DENIED", "schedule update")
		expectStatus(t, svcCall(t, e, http.MethodDelete, "/v1/notifications/schedules/"+id, nil, hdr(st.Key, "")), 403, "POLICY_DENIED", "schedule delete")
		expectStatus(t, svcCall(t, e, http.MethodPost, "/v1/notifications/events/"+id+"/test", bad, hdr(st.Key, "")), 403, "POLICY_DENIED", "event test")
		expectStatus(t, svcCall(t, e, http.MethodPost, "/v1/notifications/queue/"+id+"/retry", nil, hdr(st.Key, "")), 403, "POLICY_DENIED", "queue retry")
		// Non-send routes keep key-only behaviour.
		if r := svcCall(t, e, http.MethodGet, "/v1/notifications/templates", nil, hdr(st.Key, "")); r.Status != 200 {
			t.Fatalf("templates list: %d %s", r.Status, r.Raw)
		}
	})

	t.Run("invalid user token is 401", func(t *testing.T) {
		st := newSvcTenant(t)
		expectStatus(t, svcCall(t, e, http.MethodPost, "/v1/notifications/send", bad, hdr(st.Key, "not-a-token")), 401, "", "bad token")
	})

	t.Run("report-only: allowed with would-deny header", func(t *testing.T) {
		st := newSvcTenant(t)
		st.reportOnly(t, e, authz.ServiceNotifications)
		for _, rt := range sendRoutes {
			expectPassed(t, svcCall(t, e, rt[0], rt[1], bad, hdr(st.Key, "")), authz.PolicyNotificationsSend, rt[1])
		}
	})

	t.Run("trusted server key passes", func(t *testing.T) {
		st := newSvcTenant(t)
		for _, rt := range sendRoutes {
			expectPassed(t, svcCall(t, e, rt[0], rt[1], bad, hdr(st.Trusted, "")), "", rt[1])
		}
	})

	t.Run("role policy: signed-in admin sends, others denied", func(t *testing.T) {
		st := newSvcTenant(t)
		st.adminRole(t, e, authz.PolicyNotificationsSend, st.userA)
		for _, rt := range sendRoutes {
			expectPassed(t, svcCall(t, e, rt[0], rt[1], bad, hdr(st.Key, st.tokA)), "", rt[1]+" admin")
			expectStatus(t, svcCall(t, e, rt[0], rt[1], bad, hdr(st.Key, st.tokB)), 403, "POLICY_DENIED", rt[1]+" member")
			expectStatus(t, svcCall(t, e, rt[0], rt[1], bad, hdr(st.Key, "")), 403, "POLICY_DENIED", rt[1]+" anonymous")
		}
	})
}

func insertInbox(t *testing.T, e *env, st *svcTenant, userID string) string {
	t.Helper()
	var id string
	if err := e.db.QueryRowContext(context.Background(),
		`INSERT INTO notification_inbox (project_id, user_id, title, body) VALUES ($1,$2,'t','b') RETURNING id`,
		st.ProjectID, userID).Scan(&id); err != nil {
		t.Fatal(err)
	}
	return id
}

func inboxTotal(t *testing.T, r hresp) float64 {
	t.Helper()
	if r.Status != 200 {
		t.Fatalf("inbox: %d %s", r.Status, r.Raw)
	}
	n, _ := r.data()["total"].(float64)
	return n
}

func TestARCH08NotificationInbox(t *testing.T) {
	e := getSvcEnv(t)

	t.Run("enforced: token binds the inbox", func(t *testing.T) {
		st := newSvcTenant(t)
		a, b := st.userA.ID.String(), st.userB.ID.String()
		insertInbox(t, e, st, a)
		itemB := insertInbox(t, e, st, b)

		expectStatus(t, svcCall(t, e, http.MethodGet, "/v1/notifications/inbox?user_id="+a, nil, hdr(st.Key, "")), 401, "MISSING_ACCESS_TOKEN", "key only")
		expectStatus(t, svcCall(t, e, http.MethodGet, "/v1/notifications/inbox/all", nil, hdr(st.Key, "")), 401, "MISSING_ACCESS_TOKEN", "all key only")
		if n := inboxTotal(t, svcCall(t, e, http.MethodGet, "/v1/notifications/inbox", nil, hdr(st.Key, st.tokA))); n != 1 {
			t.Fatalf("own inbox total %v, want 1", n)
		}
		if n := inboxTotal(t, svcCall(t, e, http.MethodGet, "/v1/notifications/inbox?user_id="+a, nil, hdr(st.Key, st.tokA))); n != 1 {
			t.Fatalf("own inbox (matching user_id) total %v, want 1", n)
		}
		if n := inboxTotal(t, svcCall(t, e, http.MethodGet, "/v1/notifications/inbox/all", nil, hdr(st.Key, st.tokA))); n != 1 {
			t.Fatalf("inbox/all with token total %v, want 1 (own only)", n)
		}
		expectStatus(t, svcCall(t, e, http.MethodGet, "/v1/notifications/inbox?user_id="+b, nil, hdr(st.Key, st.tokA)), 403, "FORBIDDEN_USER", "other user_id")
		expectStatus(t, svcCall(t, e, http.MethodGet, "/v1/notifications/inbox/users/"+b, nil, hdr(st.Key, st.tokA)), 403, "FORBIDDEN_USER", "other :userId")
		expectStatus(t, svcCall(t, e, http.MethodGet, "/v1/notifications/inbox/count?user_id="+b, nil, hdr(st.Key, st.tokA)), 403, "FORBIDDEN_USER", "other count")
		expectStatus(t, svcCall(t, e, http.MethodPatch, "/v1/notifications/inbox/read-all", map[string]string{"user_id": b}, hdr(st.Key, st.tokA)), 403, "FORBIDDEN_USER", "other read-all")
		expectStatus(t, svcCall(t, e, http.MethodGet, "/v1/notifications/inbox/"+itemB, nil, hdr(st.Key, st.tokA)), 404, "", "other item")
		expectStatus(t, svcCall(t, e, http.MethodDelete, "/v1/notifications/inbox/"+itemB+"/permanent", nil, hdr(st.Key, st.tokA)), 404, "", "other item delete")
		if r := svcCall(t, e, http.MethodGet, "/v1/notifications/inbox/"+itemB, nil, hdr(st.Key, st.tokB)); r.Status != 200 {
			t.Fatalf("own item: %d %s", r.Status, r.Raw)
		}
		// count without user_id uses the token.
		if r := svcCall(t, e, http.MethodGet, "/v1/notifications/inbox/count", nil, hdr(st.Key, st.tokB)); r.Status != 200 || r.data()["total"].(float64) != 1 {
			t.Fatalf("count from token: %d %s", r.Status, r.Raw)
		}
		// Trusted server keys keep the project-wide key behaviour.
		if n := inboxTotal(t, svcCall(t, e, http.MethodGet, "/v1/notifications/inbox", nil, hdr(st.Trusted, ""))); n != 2 {
			t.Fatalf("trusted project-wide total %v, want 2", n)
		}
		if n := inboxTotal(t, svcCall(t, e, http.MethodGet, "/v1/notifications/inbox/all", nil, hdr(st.Trusted, ""))); n != 2 {
			t.Fatalf("trusted inbox/all total %v, want 2", n)
		}
		expectStatus(t, svcCall(t, e, http.MethodGet, "/v1/notifications/inbox", nil, hdr(st.Key, "bad-token")), 401, "", "invalid token")
	})

	t.Run("report-only: key + user_id continues, never project-wide", func(t *testing.T) {
		st := newSvcTenant(t)
		st.reportOnly(t, e, authz.ServiceNotifications)
		b := st.userB.ID.String()
		insertInbox(t, e, st, st.userA.ID.String())
		insertInbox(t, e, st, b)
		r := svcCall(t, e, http.MethodGet, "/v1/notifications/inbox?user_id="+b, nil, hdr(st.Key, ""))
		if n := inboxTotal(t, r); n != 1 {
			t.Fatalf("report-only key + user_id total %v, want 1", n)
		}
		if h := r.Header.Get("X-Superso-Policy"); h != "would-deny notifications.inbox" {
			t.Fatalf("report-only header %q", h)
		}
		expectStatus(t, svcCall(t, e, http.MethodGet, "/v1/notifications/inbox", nil, hdr(st.Key, "")), 400, "USER_ID_REQUIRED", "empty user_id")
		expectStatus(t, svcCall(t, e, http.MethodGet, "/v1/notifications/inbox/all", nil, hdr(st.Key, "")), 403, "TRUSTED_KEY_REQUIRED", "inbox/all")
		// A token still binds the inbox in report-only mode.
		expectStatus(t, svcCall(t, e, http.MethodGet, "/v1/notifications/inbox?user_id="+b, nil, hdr(st.Key, st.tokA)), 403, "FORBIDDEN_USER", "token mismatch")
	})
}

func TestARCH08StoragePolicies(t *testing.T) {
	e := getSvcEnv(t)
	id := uuid.NewString()
	manage := [][2]string{
		{http.MethodPost, "/v1/storage/buckets"},
		{http.MethodPatch, "/v1/storage/buckets/" + id},
		{http.MethodDelete, "/v1/storage/buckets/" + id},
	}
	write := [][2]string{
		{http.MethodPost, "/v1/storage/files/upload"},
		{http.MethodDelete, "/v1/storage/files/" + id},
		{http.MethodPost, "/v1/storage/uploads"},
	}

	t.Run("enforced: management denied to key and users, write needs a user", func(t *testing.T) {
		st := newSvcTenant(t)
		for _, rt := range manage {
			expectStatus(t, svcCall(t, e, rt[0], rt[1], bad, hdr(st.Key, "")), 403, "POLICY_DENIED", rt[1]+" key only")
			expectStatus(t, svcCall(t, e, rt[0], rt[1], bad, hdr(st.Key, st.tokA)), 403, "POLICY_DENIED", rt[1]+" user")
		}
		for _, rt := range write {
			expectStatus(t, svcCall(t, e, rt[0], rt[1], bad, hdr(st.Key, "")), 403, "POLICY_DENIED", rt[1]+" key only")
			if r := svcCall(t, e, rt[0], rt[1], bad, hdr(st.Key, st.tokA)); r.Status == 401 || r.Status == 403 {
				t.Fatalf("%s signed-in: %d %s", rt[1], r.Status, r.Raw)
			}
		}
		expectPassedStatus(t, svcCall(t, e, http.MethodPost, "/v1/storage/files/upload", bad, hdr(st.Key, st.tokA)), http.StatusUnsupportedMediaType, "", "upload signed-in")
		expectStatus(t, svcCall(t, e, http.MethodPost, "/v1/storage/files/upload", bad, hdr(st.Key, "bad-token")), 401, "", "invalid token")
		// Reads unchanged.
		if r := svcCall(t, e, http.MethodGet, "/v1/storage/buckets", nil, hdr(st.Key, "")); r.Status != 200 {
			t.Fatalf("list buckets: %d %s", r.Status, r.Raw)
		}
	})

	t.Run("report-only: management allowed with header", func(t *testing.T) {
		st := newSvcTenant(t)
		st.reportOnly(t, e, authz.ServiceStorage)
		expectPassed(t, svcCall(t, e, http.MethodPost, "/v1/storage/buckets", bad, hdr(st.Key, "")), authz.PolicyStorageManage, "create bucket")
		expectPassedStatus(t, svcCall(t, e, http.MethodPost, "/v1/storage/files/upload", bad, hdr(st.Key, "")), http.StatusUnsupportedMediaType, authz.PolicyStorageWrite, "upload")
	})

	t.Run("trusted key passes", func(t *testing.T) {
		st := newSvcTenant(t)
		expectPassed(t, svcCall(t, e, http.MethodPost, "/v1/storage/buckets", bad, hdr(st.Trusted, "")), "", "create bucket")
		expectPassedStatus(t, svcCall(t, e, http.MethodPost, "/v1/storage/files/upload", bad, hdr(st.Trusted, "")), http.StatusUnsupportedMediaType, "", "upload")
	})

	t.Run("role policy: admin manages, others denied", func(t *testing.T) {
		st := newSvcTenant(t)
		st.adminRole(t, e, authz.PolicyStorageManage, st.userA)
		expectPassed(t, svcCall(t, e, http.MethodPost, "/v1/storage/buckets", bad, hdr(st.Key, st.tokA)), "", "admin create bucket")
		expectStatus(t, svcCall(t, e, http.MethodPost, "/v1/storage/buckets", bad, hdr(st.Key, st.tokB)), 403, "POLICY_DENIED", "member create bucket")
	})
}

func TestARCH08AIChatPolicy(t *testing.T) {
	e := getSvcEnv(t)

	t.Run("enforced: default auth requires a signed-in user", func(t *testing.T) {
		st := newSvcTenant(t)
		expectStatus(t, svcCall(t, e, http.MethodPost, "/v1/ai/chat", bad, hdr(st.Key, "")), 403, "POLICY_DENIED", "key only")
		expectPassed(t, svcCall(t, e, http.MethodPost, "/v1/ai/chat", bad, hdr(st.Key, st.tokA)), "", "signed-in")
		expectPassed(t, svcCall(t, e, http.MethodPost, "/v1/ai/chat", bad, hdr(st.Trusted, "")), "", "trusted")
		expectStatus(t, svcCall(t, e, http.MethodPost, "/v1/ai/chat", bad, hdr(st.Key, "bad-token")), 401, "", "invalid token")
	})

	t.Run("report-only: key alone allowed with header", func(t *testing.T) {
		st := newSvcTenant(t)
		st.reportOnly(t, e, authz.ServiceAI)
		expectPassed(t, svcCall(t, e, http.MethodPost, "/v1/ai/chat", bad, hdr(st.Key, "")), authz.PolicyAIChat, "key only")
	})
}
