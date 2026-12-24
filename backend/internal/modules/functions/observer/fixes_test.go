package observer

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"net/url"
	"os"
	"os/user"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	_ "github.com/jackc/pgx/v5/stdlib"
	"superso.io/core/internal/modules/functions/migrations/testutil"
)

// M3/R5 against a real disposable PostgreSQL. Isolated and self-cleaning:
// a fresh database and uniquely named roles per run, dropped afterwards.
// It SKIPS (never passes) without Linux testutil or OBSERVER_PG_ADMIN_DSN.
func TestReadOnlyRoleProof(t *testing.T) {
	ctx := context.Background()
	adminDSN := os.Getenv("OBSERVER_PG_ADMIN_DSN")
	if adminDSN == "" {
		if runtime.GOOS != "linux" {
			t.Skip("SKIP, NOT A PASS: needs Linux testutil or OBSERVER_PG_ADMIN_DSN (disposable superuser DSN)")
		}
		adminDSN = testutilAdminDSN(t)
	}
	server, e := sql.Open("pgx", adminDSN)
	if e != nil {
		t.Fatal(e)
	}
	defer server.Close()
	suffix := strings.ReplaceAll(uuid.NewString()[:8], "-", "")
	dbname := "obs_ro_" + suffix
	if _, e := server.ExecContext(ctx, `CREATE DATABASE `+dbname); e != nil {
		t.Fatal(e)
	}
	roles := map[string]bool{"ok": true, "member": false, "update": false, "column": false, "create": false, "super": false, "seq": false,
		"notimeout": false, "delete": false, "rwdefault": false, "extra": false, "extracol": false, "keyhash": false, "tablewide": false}
	name := func(r string) string { return "obs_" + r + "_" + suffix }
	t.Cleanup(func() {
		server.ExecContext(ctx, `DROP DATABASE IF EXISTS `+dbname+` WITH (FORCE)`)
		for r := range roles {
			server.ExecContext(ctx, `DROP ROLE IF EXISTS `+name(r))
		}
		server.ExecContext(ctx, `DROP ROLE IF EXISTS obs_helper_`+suffix)
	})
	u, e := url.Parse(adminDSN)
	if e != nil {
		t.Fatal(e)
	}
	u.Path = "/" + dbname
	admin, e := sql.Open("pgx", u.String())
	if e != nil {
		t.Fatal(e)
	}
	defer admin.Close()
	exec := func(q string) {
		if _, e := admin.ExecContext(ctx, q); e != nil {
			t.Fatal(q, e)
		}
	}
	exec(`REVOKE CREATE ON SCHEMA public FROM PUBLIC`)
	exec(`CREATE TABLE functions_workers(id uuid, state text)`)
	exec(`CREATE TABLE projects(id uuid, developer_id uuid, name text)`)
	exec(`CREATE TABLE api_keys(id uuid, project_id uuid, is_active bool, expires_at timestamptz, key_hash text)`)
	exec(`CREATE TABLE other(id uuid)`)
	exec(`CREATE SEQUENCE s1`)
	exec(`CREATE ROLE obs_helper_` + suffix + ` NOLOGIN`)
	for r := range roles {
		exec(`CREATE ROLE ` + name(r) + ` LOGIN`)
		exec(`GRANT SELECT ON functions_workers TO ` + name(r)) // only allowlisted columns exist
		exec(`GRANT SELECT(id,developer_id) ON projects TO ` + name(r))
		exec(`GRANT SELECT(id,project_id,is_active,expires_at) ON api_keys TO ` + name(r))
		if r != "notimeout" {
			exec(`ALTER ROLE ` + name(r) + ` SET statement_timeout='5s'`)
		}
		if r != "rwdefault" {
			exec(`ALTER ROLE ` + name(r) + ` SET default_transaction_read_only=on`)
		}
	}
	exec(`GRANT obs_helper_` + suffix + ` TO ` + name("member"))
	exec(`GRANT UPDATE ON functions_workers TO ` + name("update"))
	exec(`GRANT UPDATE(state) ON functions_workers TO ` + name("column"))
	exec(`GRANT CREATE ON SCHEMA public TO ` + name("create"))
	exec(`ALTER ROLE ` + name("super") + ` SUPERUSER`)
	exec(`GRANT USAGE ON SEQUENCE s1 TO ` + name("seq"))
	exec(`GRANT DELETE ON projects TO ` + name("delete"))
	exec(`GRANT SELECT ON other TO ` + name("extra"))
	exec(`GRANT SELECT(name) ON projects TO ` + name("extracol"))
	exec(`GRANT SELECT(key_hash) ON api_keys TO ` + name("keyhash"))
	exec(`GRANT SELECT ON api_keys TO ` + name("tablewide"))
	for r, want := range roles {
		ru := *u
		q := ru.Query()
		q.Set("user", name(r))
		ru.RawQuery = q.Encode()
		ru.User = nil
		db, e := sql.Open("pgx", ru.String())
		if e != nil {
			t.Fatal(e)
		}
		err := CheckReadOnlyRole(ctx, db, "staging", "physical")
		db.Close()
		if (err == nil) != want {
			t.Fatalf("role %s: read-only proof error %v, want pass=%v", r, err, want)
		}
	}
}

// G-a: the manifest is reloaded every pass; failure refuses everything.
func TestManifestWithdrawalRefusesAll(t *testing.T) {
	fx := newFixture(t)
	good := fx.peerOffer(fx.peer(), "python-v1")
	fx.m.offers = []Offer{good}
	fx.o.Load = func() (Manifest, error) { return Manifest{}, errors.New("missing") }
	var reasons []string
	fx.o.Audit = func(d string, o Offer, r string) { reasons = append(reasons, d+":"+r) }
	if s, r, _ := fx.o.Once(context.Background()); s != 0 || r != 1 || len(fx.m.published) != 0 || reasons[0] != "refused:manifest" {
		t.Fatal("signed after manifest withdrawal", s, r, reasons)
	}
	m := fx.o.Manifest
	fx.o.Load = func() (Manifest, error) { return m, nil }
	if s, _, _ := fx.o.Once(context.Background()); s != 1 {
		t.Fatal("restored manifest not applied")
	}
}

type slowFacts struct{ facts }

func (s *slowFacts) WorkerActive(ctx context.Context, id uuid.UUID, p, f string) (bool, error) {
	<-ctx.Done()
	return false, ctx.Err()
}

// G-b: a hung fact source is bounded per decision and refused.
func TestHungFactsAreBounded(t *testing.T) {
	fx := newFixture(t)
	fx.o.Facts = &slowFacts{facts{qualified: true, owner: fx.o.Manifest.OwnerID}}
	fx.o.Decision = 200 * time.Millisecond
	fx.m.offers = []Offer{fx.peerOffer(fx.peer(), "python-v1")}
	start := time.Now()
	s, r, _ := fx.o.Once(context.Background())
	if s != 0 || r != 1 || time.Since(start) > 2*time.Second {
		t.Fatal("hung decision not bounded", s, r, time.Since(start))
	}
}

// G-c: per-purpose rate limit, and refusals are summarised, not one line each.
func TestRateLimitAndRefusalSummary(t *testing.T) {
	fx := newFixture(t)
	fx.o.Manifest.MaxPerMinute = 1
	a := fx.peerOffer(fx.peer(), "python-v1")
	other := fx.peer()
	other.ID = uuid.New()
	fx.o.Manifest.Workers = append(fx.o.Manifest.Workers, Worker{ID: other.ID, Pool: other.Pool, CertificateSHA256: other.CertificateFingerprint})
	b := fx.peerOffer(other, "python-v1")
	var lines []string
	fx.o.Audit = func(d string, o Offer, r string) { lines = append(lines, d+":"+r) }
	fx.m.offers = []Offer{a, b}
	if s, r, _ := fx.o.Once(context.Background()); s != 1 || r != 1 {
		t.Fatal("rate limit", s, r)
	}
	fx.m.offers = nil
	for i := 0; i < 50; i++ {
		f := fx.peerOffer(fx.peer(), "python-v1")
		f.Binding = "00" + f.Binding[2:]
		fx.m.offers = append(fx.m.offers, f)
	}
	lines = nil
	fx.o.Once(context.Background())
	if len(lines) > 3 {
		t.Fatal("refusals flooded the audit log", len(lines))
	}
}

// R1: withdrawal between two offers of the same pass refuses the second.
func TestWithdrawalBetweenOffersOfOnePass(t *testing.T) {
	fx := newFixture(t)
	a := fx.peerOffer(fx.peer(), "python-v1")
	other := fx.peer()
	other.ID = uuid.New()
	fx.o.Manifest.Workers = append(fx.o.Manifest.Workers, Worker{ID: other.ID, Pool: other.Pool, CertificateSHA256: other.CertificateFingerprint})
	b := fx.peerOffer(other, "python-v1")
	m := fx.o.Manifest
	calls := 0
	fx.o.Load = func() (Manifest, error) {
		calls++
		if calls > 1 {
			return Manifest{}, errors.New("withdrawn")
		}
		return m, nil
	}
	fx.m.offers = []Offer{a, b}
	if s, r, _ := fx.o.Once(context.Background()); s != 1 || r != 1 || len(fx.m.published) != 1 {
		t.Fatal("second offer signed after withdrawal", s, r)
	}
	if _, ok := fx.m.published["peer-"+b.Binding+".json"]; ok {
		t.Fatal("withdrawn manifest still signed")
	}
}

// R2: refusals do not consume the signature window, and verification work is
// bounded per purpose per pass (the remainder stays for the next pass).
func TestRefusalsDoNotStarveSignatures(t *testing.T) {
	fx := newFixture(t)
	fx.o.Manifest.MaxPerMinute = 1
	for i := 0; i < 60; i++ {
		f := fx.peerOffer(fx.peer(), "python-v1")
		f.Binding = fmt.Sprintf("%02x", i) + f.Binding[2:]
		fx.m.offers = append(fx.m.offers, f)
	}
	good := fx.peerOffer(fx.peer(), "python-v1")
	fx.m.offers = append(fx.m.offers, good)
	if s, _, _ := fx.o.Once(context.Background()); s != 1 {
		t.Fatal("valid offer starved by refusals", s)
	}
	fx2 := newFixture(t)
	fx2.o.VerifyPerPurpose = 2
	for i := 0; i < 5; i++ {
		f := fx2.peerOffer(fx2.peer(), "python-v1")
		f.Binding = fmt.Sprintf("%02x", i) + f.Binding[2:]
		fx2.m.offers = append(fx2.m.offers, f)
	}
	fx2.o.Once(context.Background())
	if fx2.m.done != 2 {
		t.Fatal("verification not bounded per purpose", fx2.m.done)
	}
}

type failingDone struct{ memory }

func (f *failingDone) Done(context.Context, Offer) error { return errors.New("unlink denied") }

// R3: a failed consumption is an audited error, never silent.
func TestFailedDoneIsAudited(t *testing.T) {
	fx := newFixture(t)
	out := &failingDone{memory{published: map[string][]byte{}}}
	out.offers = []Offer{fx.peerOffer(fx.peer(), "python-v1")}
	fx.o.Out = out
	var lines []string
	fx.o.Audit = func(d string, o Offer, r string) { lines = append(lines, d+":"+r) }
	fx.o.Once(context.Background())
	found := false
	for _, l := range lines {
		if l == "error:done" {
			found = true
		}
	}
	if !found {
		t.Fatal("failed Done not audited", lines)
	}
}

// R1: the pass is time-bounded; with hung facts later offers stay pending.
func TestPassBudgetLeavesRemainder(t *testing.T) {
	fx := newFixture(t)
	fx.o.Facts = &slowFacts{facts{qualified: true, owner: fx.o.Manifest.OwnerID}}
	fx.o.PassBudget = 300 * time.Millisecond
	fx.o.Decision = 200 * time.Millisecond
	for i := 0; i < 10; i++ {
		p := fx.peer()
		p.ID = uuid.New()
		fx.o.Manifest.Workers = append(fx.o.Manifest.Workers, Worker{ID: p.ID, Pool: p.Pool, CertificateSHA256: p.CertificateFingerprint})
		fx.m.offers = append(fx.m.offers, fx.peerOffer(p, "python-v1"))
	}
	start := time.Now()
	fx.o.Once(context.Background())
	if time.Since(start) > time.Second || fx.m.done >= 10 {
		t.Fatal("pass not bounded", time.Since(start), fx.m.done)
	}
}

// testutilAdminDSN starts the repo's disposable cluster (Linux) and returns a
// superuser DSN for it. testutil.New returns the SOCKET DIRECTORY, not a DSN
// (T1); the DSN is built exactly as testutil builds its own.
func testutilAdminDSN(t *testing.T) string {
	_, socket := testutil.New(t)
	account, e := user.Current()
	if e != nil {
		t.Fatal(e)
	}
	return "postgresql:///postgres?" + url.Values{"host": {socket}, "port": {"5432"}, "sslmode": {"disable"}, "user": {account.Username}}.Encode()
}
