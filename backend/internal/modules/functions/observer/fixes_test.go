package observer

import (
	"context"
	"database/sql"
	"errors"
	"net/url"
	"os"
	"testing"
	"time"

	"github.com/google/uuid"
	_ "github.com/jackc/pgx/v5/stdlib"
	"superso.io/core/internal/modules/functions/migrations/testutil"
)

// M3 against a real disposable PostgreSQL.
func TestReadOnlyRoleProof(t *testing.T) {
	// Linux: the repo's disposable cluster. Elsewhere: OBSERVER_PG_ADMIN_DSN
	// names a disposable superuser DSN (never a shared database).
	var admin *sql.DB
	dsn := os.Getenv("OBSERVER_PG_ADMIN_DSN")
	if dsn == "" {
		db, d := testutil.New(t)
		admin, dsn = db.DB, d
	} else {
		var e error
		if admin, e = sql.Open("pgx", dsn); e != nil {
			t.Fatal(e)
		}
		defer admin.Close()
	}
	ctx := context.Background()
	exec := func(q string) {
		if _, e := admin.ExecContext(ctx, q); e != nil {
			t.Fatal(q, e)
		}
	}
	exec(`CREATE TABLE functions_workers(id uuid, state text)`)
	exec(`CREATE TABLE projects(id uuid, developer_id uuid)`)
	exec(`CREATE SEQUENCE s1`)
	exec(`REVOKE CREATE ON SCHEMA public FROM PUBLIC`)
	exec(`CREATE ROLE helper NOLOGIN`)
	roles := map[string]bool{"obs_ok": true, "obs_member": false, "obs_update": false, "obs_column": false, "obs_create": false, "obs_super": false, "obs_seq": false, "obs_notimeout": false, "obs_delete": false}
	for r := range roles {
		exec(`CREATE ROLE ` + r + ` LOGIN`)
		exec(`GRANT SELECT ON functions_workers, projects TO ` + r)
		if r != "obs_notimeout" {
			exec(`ALTER ROLE ` + r + ` SET statement_timeout='5s'`)
		}
	}
	exec(`GRANT helper TO obs_member`)
	exec(`GRANT UPDATE ON functions_workers TO obs_update`)
	exec(`GRANT UPDATE(state) ON functions_workers TO obs_column`)
	exec(`GRANT CREATE ON SCHEMA public TO obs_create`)
	exec(`ALTER ROLE obs_super SUPERUSER`)
	exec(`GRANT USAGE ON SEQUENCE s1 TO obs_seq`)
	exec(`GRANT DELETE ON projects TO obs_delete`)
	for r, want := range roles {
		u, e := url.Parse(dsn)
		if e != nil {
			t.Fatal(e)
		}
		q := u.Query()
		q.Set("user", r)
		u.RawQuery = q.Encode()
		u.User = nil
		db, e := sql.Open("pgx", u.String())
		if e != nil {
			t.Fatal(e)
		}
		got := CheckReadOnlyRole(ctx, db) == nil
		db.Close()
		if got != want {
			t.Fatalf("role %s: read-only proof %v, want %v", r, got, want)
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
