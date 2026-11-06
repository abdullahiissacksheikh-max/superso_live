// Package tests is the Analytics integration suite: REAL routes, REAL admin
// JWT + ownership middleware, REAL migrations of every platform module, and a
// REAL PostgreSQL database seeded through the existing service tables.
//
// Skipped unless MEDIA_TEST_DATABASE_URL points at a disposable database (the
// shared convention of the Media and Auth suites); refuses DATABASE_URL. Run
// packages serially (-p 1) when they share one database.
package tests

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"os"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"

	"superso.io/core/internal/database"
	"superso.io/core/internal/migrations"
	adminMigrations "superso.io/core/internal/modules/admin/migrations"
	aiMigrations "superso.io/core/internal/modules/ai/migrations"
	"superso.io/core/internal/modules/analytics/model"
	anRepo "superso.io/core/internal/modules/analytics/repository"
	anRoutes "superso.io/core/internal/modules/analytics/routes"
	anSvc "superso.io/core/internal/modules/analytics/service"
	apiKeyMigrations "superso.io/core/internal/modules/apikey/migrations"
	authMigrations "superso.io/core/internal/modules/auth/migrations"
	dbMigrations "superso.io/core/internal/modules/database/migrations"
	extauthMigrations "superso.io/core/internal/modules/extauth/migrations"
	mediaMigrations "superso.io/core/internal/modules/media/migrations"
	notificationMigrations "superso.io/core/internal/modules/notification/migrations"
	paymentMigrations "superso.io/core/internal/modules/payment/migrations"
	projectMigrations "superso.io/core/internal/modules/project/migrations"
	projectRepository "superso.io/core/internal/modules/project/repository"
	rtMigrations "superso.io/core/internal/modules/realtime/migrations"
	storageMigrations "superso.io/core/internal/modules/storage/migrations"
	stripeMigrations "superso.io/core/internal/modules/stripe/migrations"
	"superso.io/core/internal/testsupport"
	pkgauth "superso.io/core/pkg/auth"
)

const testSecret = "analytics-integration-secret-0123456789abcdef"

// Values seeded into sensitive columns; none may ever appear in a response.
var secrets = []string{"203.0.113.77", "SECRET-UA", "SECRET-META", "SECRET-ERR", "+252610000000", "SECRET-BODY", "secret-recipient@example.test"}

type env struct {
	db     *database.DB
	base   string // healthy app
	broken string // same routes, with one source pointing at a missing table
	client *http.Client
}

var (
	once   sync.Once
	envVal *env
	envErr error
)

func getEnv(t *testing.T) *env {
	t.Helper()
	dsn := os.Getenv("MEDIA_TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("MEDIA_TEST_DATABASE_URL not set — Analytics integration tests skipped")
	}
	if p := os.Getenv("DATABASE_URL"); p != "" && p == dsn {
		t.Fatal("MEDIA_TEST_DATABASE_URL equals DATABASE_URL — refusing to run against a non-disposable database")
	}
	once.Do(func() { envVal, envErr = setup(dsn) })
	if envErr != nil {
		t.Fatalf("setup: %v", envErr)
	}
	return envVal
}

func platformMigrations() []migrations.Migration {
	all := []migrations.Migration{}
	all = append(all, adminMigrations.All...)
	all = append(all, projectMigrations.All...)
	all = append(all, apiKeyMigrations.All...)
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

func serve(db *database.DB, sources []model.Source) (string, error) {
	app := fiber.New(fiber.Config{DisableStartupMessage: true})
	anRoutes.RegisterAnalyticsRoutes(app.Group("/api/v1"), anSvc.New(anRepo.New(db), sources),
		projectRepository.NewProjectRepository(db), testSecret)
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return "", err
	}
	go func() { _ = app.Listener(ln) }()
	return "http://" + ln.Addr().String(), nil
}

func setup(dsn string) (*env, error) {
	db, err := database.Connect(dsn)
	if err != nil {
		return nil, err
	}
	testsupport.ConfigureDashboardAuth(db)
	if err := migrations.NewRunner(db).Run(context.Background(), platformMigrations()); err != nil {
		return nil, fmt.Errorf("migrations: %w", err)
	}
	base, err := serve(db, model.DefaultSources())
	if err != nil {
		return nil, err
	}
	broken := model.DefaultSources()
	for i := range broken {
		if broken[i].Service == model.ServiceAI {
			broken[i].Table = "analytics_test_missing_table"
		}
	}
	brokenBase, err := serve(db, broken)
	if err != nil {
		return nil, err
	}
	return &env{db: db, base: base, broken: brokenBase, client: &http.Client{Timeout: 20 * time.Second}}, nil
}

func exec(t *testing.T, e *env, q string, args ...interface{}) {
	t.Helper()
	if _, err := e.db.ExecContext(context.Background(), q, args...); err != nil {
		t.Fatalf("exec %q: %v", q, err)
	}
}

type tenant struct {
	AdminJWT  string
	ProjectID uuid.UUID
}

func newTenant(t *testing.T, e *env, tz string) *tenant {
	t.Helper()
	admin, pid := uuid.New(), uuid.New()
	sfx := admin.String()[:8]
	exec(t, e, `INSERT INTO admins (id, username, email, password_hash, full_name) VALUES ($1,$2,$3,'x','A')`, admin, "an"+sfx, "an"+sfx+"@example.test")
	exec(t, e, `INSERT INTO projects (id, developer_id, name, slug, timezone) VALUES ($1,$2,$3,$4,$5)`, pid, admin, "P "+sfx, "p-"+sfx, tz)
	tok, err := pkgauth.GenerateToken(admin, "an"+sfx+"@example.test", "admin", testSecret)
	if err != nil {
		t.Fatal(err)
	}
	return &tenant{AdminJWT: tok, ProjectID: pid}
}

// seed inserts a fixed, known set of rows for every source at time at.
// Counts per call: auth 2 (1 user), database 3, realtime 3 counted (+1
// MESSAGE_DELIVERED excluded; 1 failure), media 2, storage 1,
// notifications 4 (2 success, 1 failure, 1 queued), payments 2 (1 error),
// ai 3 (1 failure). Total 20; outcome-tracked 12: 7 success, 4 failure,
// 1 neither (notification queued).
func seed(t *testing.T, e *env, pid uuid.UUID, at time.Time) {
	t.Helper()
	uid := uuid.New()
	exec(t, e, `INSERT INTO auth_users (id, public_id, project_id, email, full_name, verified, provider, created_at)
		VALUES ($1,$2,$3,$4,'U',TRUE,'email',$5)`, uid, "usr_"+uid.String()[:12], pid, "u-"+uid.String()[:8]+"@example.test", at)
	for _, ev := range []string{"register", "login"} {
		exec(t, e, `INSERT INTO auth_activity (user_id, project_id, event_type, ip_address, user_agent, metadata, created_at)
			VALUES ($1,$2,$3,'203.0.113.77','SECRET-UA','{"k":"SECRET-META"}',$4)`, uid, pid, ev, at)
	}
	for _, op := range []string{"create", "read", "update"} {
		exec(t, e, `INSERT INTO db_audit_logs (project_id, collection, operation, ip, error_message, created_at)
			VALUES ($1,'notes',$2,'203.0.113.77','SECRET-ERR',$3)`, pid, op, at)
	}
	for _, r := range [][2]string{{"CONNECTED", "success"}, {"SUBSCRIBED", "failure"}, {"PUBLISHED", "success"}, {"MESSAGE_DELIVERED", "success"}} {
		exec(t, e, `INSERT INTO rt_audit (project_id, event_type, channel, ip_address, user_agent, result, message, created_at)
			VALUES ($1,$2,'user:secret-channel','203.0.113.77','SECRET-UA',$3,'SECRET-BODY',$4)`, pid, r[0], r[1], at)
	}
	sid := uuid.New()
	exec(t, e, `INSERT INTO live_sessions (id, project_id, title, created_by) VALUES ($1,$2,'S',$3)`, sid, pid, uuid.New())
	for _, ev := range []string{"session.created", "participant.joined"} {
		exec(t, e, `INSERT INTO live_session_events (session_id, project_id, event_type, data, created_at)
			VALUES ($1,$2,$3,'{"k":"SECRET-META"}',$4)`, sid, pid, ev, at)
	}
	exec(t, e, `INSERT INTO storage_activity_logs (project_id, actor_type, action, ip_address, user_agent, created_at)
		VALUES ($1,'sdk_user','upload','203.0.113.77','SECRET-UA',$2)`, pid, at)
	for _, st := range []string{"sent", "delivered", "failed", "queued"} {
		exec(t, e, `INSERT INTO notification_logs (project_id, channel, recipient_ref, subject, body, status, error_message, created_at)
			VALUES ($1,'email','secret-recipient@example.test','SECRET-BODY','SECRET-BODY',$2,'SECRET-ERR',$3)`, pid, st, at)
	}
	for _, st := range []string{"success", "error"} {
		exec(t, e, `INSERT INTO payment_logs (project_id, operation, status, request_data, error, created_at)
			VALUES ($1,'purchase',$2,'{"phone":"+252610000000"}','SECRET-ERR',$3)`, pid, st, at)
	}
	for _, ok := range []bool{true, true, false} {
		exec(t, e, `INSERT INTO ai_usage_logs (project_id, provider, model, success, error_message, ip_address, user_id, created_at)
			VALUES ($1,'openai','gpt-x',$2,'SECRET-ERR','203.0.113.77','secret-user',$3)`, pid, ok, at)
	}
}

type resp struct {
	Status int
	Raw    string
	Body   struct {
		Success bool            `json:"success"`
		Data    json.RawMessage `json:"data"`
		Errors  map[string]string
		Error   *struct{ Code string } `json:"error"`
	}
}

func get(t *testing.T, e *env, base, jwt string, pid uuid.UUID, path string, q url.Values) resp {
	t.Helper()
	u := base + "/api/v1/projects/" + pid.String() + "/analytics/" + path
	if len(q) > 0 {
		u += "?" + q.Encode()
	}
	req, _ := http.NewRequest(http.MethodGet, u, nil)
	if jwt != "" {
		req.Header.Set("Authorization", "Bearer "+jwt)
	}
	res, err := e.client.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	b, _ := io.ReadAll(res.Body)
	r := resp{Status: res.StatusCode, Raw: string(b)}
	_ = json.Unmarshal(b, &r.Body)
	return r
}

type overview struct {
	Range struct {
		From, To, Timezone, Bucket string
		TimezoneFallback           bool `json:"timezone_fallback"`
	}
	Partial bool
	KPIs    struct {
		TotalEvents          int64 `json:"total_events"`
		OutcomeTrackedEvents int64 `json:"outcome_tracked_events"`
		Successes, Failures  int64
		FailureRate          *float64 `json:"failure_rate"`
		ActiveEndUsers       *int64   `json:"active_end_users"`
		NewEndUsers          *int64   `json:"new_end_users"`
	} `json:"kpis"`
	Services []struct {
		Service, Status             string
		Events, Successes, Failures *int64
		OutcomeTracked              bool `json:"outcome_tracked"`
	}
	Series []struct {
		BucketStart string           `json:"bucket_start"`
		Events      int64            `json:"events"`
		ByService   map[string]int64 `json:"by_service"`
	}
}

func decodeOverview(t *testing.T, r resp) overview {
	t.Helper()
	if r.Status != 200 {
		t.Fatalf("overview: %d %s", r.Status, r.Raw)
	}
	var o overview
	if err := json.Unmarshal(r.Body.Data, &o); err != nil {
		t.Fatal(err)
	}
	return o
}

func svcMap(o overview) map[string]struct {
	Status     string
	Ev, Sc, Fl int64
	HasEv      bool
} {
	m := map[string]struct {
		Status     string
		Ev, Sc, Fl int64
		HasEv      bool
	}{}
	for _, s := range o.Services {
		v := m[s.Service]
		v.Status = s.Status
		if s.Events != nil {
			v.Ev, v.HasEv = *s.Events, true
		}
		if s.Successes != nil {
			v.Sc = *s.Successes
		}
		if s.Failures != nil {
			v.Fl = *s.Failures
		}
		m[s.Service] = v
	}
	return m
}

func rfc(t time.Time) string { return t.UTC().Format(time.RFC3339) }

func TestOverviewCountsRealRowsScopedToProjectAndRange(t *testing.T) {
	e := getEnv(t)
	a, b := newTenant(t, e, "UTC"), newTenant(t, e, "UTC")
	now := time.Now().UTC()
	seed(t, e, a.ProjectID, now.Add(-2*time.Hour))
	seed(t, e, a.ProjectID, now.Add(-30*24*time.Hour)) // outside the range
	seed(t, e, b.ProjectID, now.Add(-2*time.Hour))     // another project

	q := url.Values{"from": {rfc(now.Add(-7 * 24 * time.Hour))}, "to": {rfc(now)}}
	o := decodeOverview(t, get(t, e, e.base, a.AdminJWT, a.ProjectID, "overview", q))
	k := o.KPIs
	if k.TotalEvents != 20 || k.OutcomeTrackedEvents != 12 || k.Successes != 7 || k.Failures != 4 {
		t.Fatalf("kpis %+v", k)
	}
	if k.FailureRate == nil || *k.FailureRate != 4.0/11.0 {
		t.Fatalf("failure rate %v", k.FailureRate)
	}
	if k.ActiveEndUsers == nil || *k.ActiveEndUsers != 1 || k.NewEndUsers == nil || *k.NewEndUsers != 1 {
		t.Fatalf("end users %+v", k)
	}
	m := svcMap(o)
	want := map[string][3]int64{
		"auth": {2, 0, 0}, "database": {3, 0, 0}, "realtime": {3, 2, 1}, "media": {2, 0, 0}, "storage": {1, 0, 0},
		"notifications": {4, 2, 1}, "payments": {2, 1, 1}, "ai": {3, 2, 1},
	}
	for s, w := range want {
		g := m[s]
		if g.Status != "ok" || g.Ev != w[0] || g.Sc != w[1] || g.Fl != w[2] {
			t.Errorf("%s: got %+v want %v", s, g, w)
		}
	}
	if m["api_keys"].Status != "unavailable" || m["api_keys"].HasEv {
		t.Errorf("api_keys must be unavailable with null events: %+v", m["api_keys"])
	}
	if o.Partial || o.Range.Bucket != "day" {
		t.Fatalf("partial=%v bucket=%s", o.Partial, o.Range.Bucket)
	}
	var seriesTotal int64
	for _, p := range o.Series {
		seriesTotal += p.Events
	}
	if seriesTotal != 20 || len(o.Series) < 7 {
		t.Fatalf("series total %d over %d buckets", seriesTotal, len(o.Series))
	}
	for _, s := range secrets {
		if strings.Contains(get(t, e, e.base, a.AdminJWT, a.ProjectID, "overview", q).Raw, s) {
			t.Fatalf("overview leaks %q", s)
		}
	}
}

func TestEmptyProjectIsTruthfulZero(t *testing.T) {
	e := getEnv(t)
	a := newTenant(t, e, "UTC")
	o := decodeOverview(t, get(t, e, e.base, a.AdminJWT, a.ProjectID, "overview", nil))
	if o.KPIs.TotalEvents != 0 || o.KPIs.FailureRate != nil || o.Partial {
		t.Fatalf("%+v", o.KPIs)
	}
	for s, v := range svcMap(o) {
		if s == "api_keys" {
			continue
		}
		if v.Status != "ok" || !v.HasEv || v.Ev != 0 {
			t.Errorf("%s should be a measured zero: %+v", s, v)
		}
	}
}

func TestSourceFailureIsReportedNotZero(t *testing.T) {
	e := getEnv(t)
	a := newTenant(t, e, "UTC")
	seed(t, e, a.ProjectID, time.Now().UTC().Add(-time.Hour))
	o := decodeOverview(t, get(t, e, e.broken, a.AdminJWT, a.ProjectID, "overview", nil))
	m := svcMap(o)
	if !o.Partial || m["ai"].Status != "error" || m["ai"].HasEv {
		t.Fatalf("partial=%v ai=%+v", o.Partial, m["ai"])
	}
	if o.KPIs.TotalEvents != 17 { // 20 minus the 3 AI rows
		t.Fatalf("total %d", o.KPIs.TotalEvents)
	}
	r := get(t, e, e.broken, a.AdminJWT, a.ProjectID, "overview", url.Values{"services": {"ai"}})
	if r.Status != 503 || r.Body.Error == nil || r.Body.Error.Code != "ANALYTICS_QUERY_FAILED" {
		t.Fatalf("all-failed: %d %s", r.Status, r.Raw)
	}
	for _, raw := range []string{r.Raw, get(t, e, e.broken, a.AdminJWT, a.ProjectID, "overview", nil).Raw} {
		if strings.Contains(raw, "does not exist") || strings.Contains(raw, "SQLSTATE") || strings.Contains(raw, "SELECT") {
			t.Fatalf("SQL error text leaked: %s", raw)
		}
	}
}

func TestAccessControl(t *testing.T) {
	e := getEnv(t)
	a, b := newTenant(t, e, "UTC"), newTenant(t, e, "UTC")
	if r := get(t, e, e.base, "", a.ProjectID, "overview", nil); r.Status != 401 {
		t.Fatalf("anonymous: %d", r.Status)
	}
	if r := get(t, e, e.base, "garbage", a.ProjectID, "overview", nil); r.Status != 401 {
		t.Fatalf("bad jwt: %d", r.Status)
	}
	for _, p := range []string{"overview", "activity"} {
		if r := get(t, e, e.base, b.AdminJWT, a.ProjectID, p, nil); r.Status != 404 {
			t.Fatalf("cross-tenant %s: %d %s", p, r.Status, r.Raw)
		}
	}
	if r := get(t, e, e.base, a.AdminJWT, uuid.New(), "overview", nil); r.Status != 404 {
		t.Fatalf("unknown project: %d", r.Status)
	}
	req, _ := http.NewRequest(http.MethodGet, e.base+"/api/v1/projects/not-a-uuid/analytics/overview", nil)
	req.Header.Set("Authorization", "Bearer "+a.AdminJWT)
	if res, err := e.client.Do(req); err != nil || res.StatusCode != 404 {
		t.Fatalf("bad project id: %v %v", res, err)
	}
}

func TestInvalidParamsRejected(t *testing.T) {
	e := getEnv(t)
	a := newTenant(t, e, "UTC")
	for _, q := range []url.Values{
		{"from": {"2026-01-01"}, "to": {"2026-10-01"}},
		{"from": {"nope"}},
		{"from": {"2026-10-02"}, "to": {"2026-10-01"}},
		{"to": {rfc(time.Now().Add(72 * time.Hour))}},
		{"services": {"logs"}},
	} {
		if r := get(t, e, e.base, a.AdminJWT, a.ProjectID, "overview", q); r.Status != 422 || len(r.Body.Errors) == 0 {
			t.Errorf("%v: %d %s", q, r.Status, r.Raw)
		}
	}
	for _, q := range []url.Values{{"limit": {"500"}}, {"offset": {"999999"}}, {"outcome": {"maybe"}}} {
		if r := get(t, e, e.base, a.AdminJWT, a.ProjectID, "activity", q); r.Status != 422 {
			t.Errorf("activity %v: %d", q, r.Status)
		}
	}
}

func TestProjectTimezoneBuckets(t *testing.T) {
	e := getEnv(t)
	a := newTenant(t, e, "Africa/Nairobi") // UTC+3
	// 2026-10-20 22:30 UTC = 2026-10-21 01:30 Nairobi.
	at := time.Date(2026, 10, 20, 22, 30, 0, 0, time.UTC)
	exec(t, e, `INSERT INTO payment_logs (project_id, operation, status, created_at) VALUES ($1,'purchase','success',$2)`, a.ProjectID, at)
	o := decodeOverview(t, get(t, e, e.base, a.AdminJWT, a.ProjectID, "overview",
		url.Values{"from": {"2026-10-20"}, "to": {"2026-10-22"}, "services": {"payments"}}))
	if o.Range.Timezone != "Africa/Nairobi" || o.Range.Bucket != "day" || len(o.Series) != 3 {
		t.Fatalf("%+v buckets=%d", o.Range, len(o.Series))
	}
	// Local day 2026-10-21 starts at 2026-10-20T21:00:00Z.
	for _, p := range o.Series {
		want := int64(0)
		if p.BucketStart == "2026-10-20T21:00:00Z" {
			want = 1
		}
		if p.Events != want {
			t.Fatalf("bucket %s = %d (want %d): %+v", p.BucketStart, p.Events, want, o.Series)
		}
	}
	bad := newTenant(t, e, "Mars/Olympus")
	o = decodeOverview(t, get(t, e, e.base, bad.AdminJWT, bad.ProjectID, "overview", nil))
	if o.Range.Timezone != "UTC" || !o.Range.TimezoneFallback {
		t.Fatalf("invalid timezone must fall back to UTC visibly: %+v", o.Range)
	}
}

type activity struct {
	Items []struct {
		ID, Service, Action, Detail, Outcome string
		OccurredAt                           string `json:"occurred_at"`
	}
	HasMore bool `json:"has_more"`
	Partial bool
	Sources []struct{ Service, Status string }
}

func TestActivityPaginationFiltersAndNoSensitiveData(t *testing.T) {
	e := getEnv(t)
	a := newTenant(t, e, "UTC")
	now := time.Now().UTC()
	seed(t, e, a.ProjectID, now.Add(-3*time.Hour))
	seed(t, e, a.ProjectID, now.Add(-time.Hour))

	seen := map[string]bool{}
	var prev string
	total := 0
	for offset := 0; ; offset += 7 {
		r := get(t, e, e.base, a.AdminJWT, a.ProjectID, "activity", url.Values{"limit": {"7"}, "offset": {fmt.Sprint(offset)}})
		if r.Status != 200 {
			t.Fatalf("%d %s", r.Status, r.Raw)
		}
		for _, s := range secrets {
			if strings.Contains(r.Raw, s) {
				t.Fatalf("activity leaks %q", s)
			}
		}
		if strings.Contains(r.Raw, "secret-channel") || strings.Contains(r.Raw, "secret-user") {
			t.Fatal("activity leaks actor/channel identifiers")
		}
		var a activity
		_ = json.Unmarshal(r.Body.Data, &a)
		for _, it := range a.Items {
			if seen[it.ID] {
				t.Fatalf("duplicate %s across pages", it.ID)
			}
			seen[it.ID] = true
			if prev != "" && it.OccurredAt > prev {
				t.Fatalf("not newest-first: %s after %s", it.OccurredAt, prev)
			}
			prev = it.OccurredAt
			if it.Service == "realtime" && it.Action == "MESSAGE_DELIVERED" {
				t.Fatal("per-recipient deliveries must be excluded")
			}
			total++
		}
		if !a.HasMore {
			break
		}
	}
	if total != 40 {
		t.Fatalf("paged through %d items, want 40", total)
	}

	r := get(t, e, e.base, a.AdminJWT, a.ProjectID, "activity", url.Values{"outcome": {"failure"}, "limit": {"100"}})
	var f activity
	_ = json.Unmarshal(r.Body.Data, &f)
	if len(f.Items) != 8 { // 4 per seed
		t.Fatalf("failures: %d", len(f.Items))
	}
	for _, it := range f.Items {
		if it.Outcome != "failure" {
			t.Fatalf("%+v", it)
		}
	}
	st := map[string]string{}
	for _, s := range f.Sources {
		st[s.Service] = s.Status
	}
	if st["database"] != "excluded" || st["ai"] != "ok" || st["api_keys"] != "unavailable" {
		t.Fatalf("%v", st)
	}
	r = get(t, e, e.base, a.AdminJWT, a.ProjectID, "activity", url.Values{"services": {"ai"}, "limit": {"100"}})
	var ai activity
	_ = json.Unmarshal(r.Body.Data, &ai)
	if len(ai.Items) != 6 || ai.Items[0].Detail != "openai / gpt-x" {
		t.Fatalf("%+v", ai.Items)
	}
}

func TestHourlyBucketsAcrossDSTFallBack(t *testing.T) {
	e := getEnv(t)
	a := newTenant(t, e, "America/New_York") // EDT→EST on 2026-11-01 at 06:00Z
	for _, at := range []time.Time{
		time.Date(2026, 11, 1, 5, 30, 0, 0, time.UTC), // 01:30 EDT
		time.Date(2026, 11, 1, 6, 30, 0, 0, time.UTC), // 01:30 EST (repeated wall-clock hour)
		time.Date(2026, 11, 1, 6, 45, 0, 0, time.UTC), // 01:45 EST
	} {
		exec(t, e, `INSERT INTO payment_logs (project_id, operation, status, created_at) VALUES ($1,'purchase','success',$2)`, a.ProjectID, at)
	}
	o := decodeOverview(t, get(t, e, e.base, a.AdminJWT, a.ProjectID, "overview", url.Values{
		"from": {"2026-11-01T04:00:00Z"}, "to": {"2026-11-01T08:00:00Z"}, "services": {"payments"}}))
	got := map[string]int64{}
	for _, p := range o.Series {
		got[p.BucketStart] = p.Events
	}
	want := map[string]int64{"2026-11-01T04:00:00Z": 0, "2026-11-01T05:00:00Z": 1, "2026-11-01T06:00:00Z": 2, "2026-11-01T07:00:00Z": 0}
	if len(got) != len(want) {
		t.Fatalf("buckets %v", got)
	}
	for k, v := range want {
		if got[k] != v {
			t.Fatalf("bucket %s = %d, want %d (all: %v)", k, got[k], v, got)
		}
	}
}

func TestHalfHourOffsetHourlyBuckets(t *testing.T) {
	e := getEnv(t)
	a := newTenant(t, e, "Asia/Kolkata") // UTC+5:30
	exec(t, e, `INSERT INTO payment_logs (project_id, operation, status, created_at) VALUES ($1,'purchase','success',$2)`,
		a.ProjectID, time.Date(2026, 10, 30, 4, 45, 0, 0, time.UTC)) // 10:15 IST → bucket 10:00 IST = 04:30Z
	o := decodeOverview(t, get(t, e, e.base, a.AdminJWT, a.ProjectID, "overview", url.Values{
		"from": {"2026-10-30T03:30:00Z"}, "to": {"2026-10-30T06:30:00Z"}, "services": {"payments"}}))
	for _, p := range o.Series {
		want := int64(0)
		if p.BucketStart == "2026-10-30T04:30:00Z" {
			want = 1
		}
		if p.Events != want {
			t.Fatalf("bucket %s = %d: %+v", p.BucketStart, p.Events, o.Series)
		}
	}
}

func TestPostgresUnknownTimezoneFallsBackToUTC(t *testing.T) {
	e := getEnv(t)
	for _, tz := range []string{"Local", "local"} {
		a := newTenant(t, e, tz)
		o := decodeOverview(t, get(t, e, e.base, a.AdminJWT, a.ProjectID, "overview", nil))
		if o.Range.Timezone != "UTC" || !o.Range.TimezoneFallback || o.Partial {
			t.Fatalf("%s: %+v partial=%v", tz, o.Range, o.Partial)
		}
	}
}

func TestNoDataSourceSelectionHasNullTotals(t *testing.T) {
	e := getEnv(t)
	a := newTenant(t, e, "UTC")
	r := get(t, e, e.base, a.AdminJWT, a.ProjectID, "overview", url.Values{"services": {"api_keys"}})
	if r.Status != 200 || !strings.Contains(r.Raw, `"total_events":null`) || !strings.Contains(r.Raw, `"failure_rate":null`) {
		t.Fatalf("%d %s", r.Status, r.Raw)
	}
	r = get(t, e, e.base, a.AdminJWT, a.ProjectID, "overview", url.Values{"services": {"media"}})
	if !strings.Contains(r.Raw, `"total_events":0`) || !strings.Contains(r.Raw, `"successes":null`) {
		t.Fatalf("media-only: successes must be null (not recorded), total a measured 0: %s", r.Raw)
	}
}

func TestDailyBucketWhenLocalMidnightDoesNotExist(t *testing.T) {
	e := getEnv(t)
	a := newTenant(t, e, "America/Havana") // 2026-03-08 00:00 → 01:00
	exec(t, e, `INSERT INTO payment_logs (project_id, operation, status, created_at) VALUES ($1,'purchase','success',$2)`,
		a.ProjectID, time.Date(2026, 3, 8, 12, 0, 0, 0, time.UTC))
	o := decodeOverview(t, get(t, e, e.base, a.AdminJWT, a.ProjectID, "overview", url.Values{
		"from": {"2026-03-07"}, "to": {"2026-03-09"}, "services": {"payments"}}))
	if len(o.Series) != 3 {
		t.Fatalf("want exactly 3 daily buckets (Go and PostgreSQL agree), got %+v", o.Series)
	}
	if o.Series[1].BucketStart != "2026-03-08T05:00:00Z" || o.Series[1].Events != 1 {
		t.Fatalf("%+v", o.Series)
	}
}
