package main

import (
	"bytes"
	"context"
	"database/sql"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/google/uuid"
	"superso.io/core/internal/database"
	coremigrations "superso.io/core/internal/migrations"
	adminmigrations "superso.io/core/internal/modules/admin/migrations"
	apikeymigrations "superso.io/core/internal/modules/apikey/migrations"
	functionsmigrations "superso.io/core/internal/modules/functions/migrations"
	"superso.io/core/internal/modules/functions/observer"
	projectmigrations "superso.io/core/internal/modules/project/migrations"
)

// G2: the role script carries only a SCRAM verifier; the plaintext password is
// fed on stdin only, never on argv, never in the script, never in the server
// log (log_statement=all), and the verifier really authenticates over SCRAM.
// Needs OBSERVER_PG_SCRAM_ADMIN_DSN (superuser, trust) on a disposable server
// whose hba requires scram-sha-256 for other roles on 127.0.0.1, and
// OBSERVER_PG_LOG (that server's log). Otherwise SKIP, NOT A PASS.
func TestRoleScriptPasswordNeverInPlaintext(t *testing.T) {
	adminDSN, logPath := os.Getenv("OBSERVER_PG_SCRAM_ADMIN_DSN"), os.Getenv("OBSERVER_PG_LOG")
	if adminDSN == "" || logPath == "" {
		t.Skip("SKIP, NOT A PASS: needs OBSERVER_PG_SCRAM_ADMIN_DSN + OBSERVER_PG_LOG (disposable scram server)")
	}
	ctx := context.Background()
	server, e := sql.Open("pgx", adminDSN)
	if e != nil {
		t.Fatal(e)
	}
	defer server.Close()
	suffix := strings.ReplaceAll(uuid.NewString()[:8], "-", "")
	dbname, role := "obs_g2_"+suffix, "obs_g2_ro_"+suffix
	if _, e := server.ExecContext(ctx, `CREATE DATABASE `+dbname); e != nil {
		t.Fatal(e)
	}
	t.Cleanup(func() {
		server.ExecContext(ctx, `DROP DATABASE IF EXISTS `+dbname+` WITH (FORCE)`)
		server.ExecContext(ctx, `DROP ROLE IF EXISTS `+role)
	})
	u, _ := url.Parse(adminDSN)
	u.Path = "/" + dbname
	raw, e := sql.Open("pgx", u.String())
	if e != nil {
		t.Fatal(e)
	}
	defer raw.Close()
	for _, all := range [][]coremigrations.Migration{adminmigrations.All, projectmigrations.All, apikeymigrations.All, functionsmigrations.All} {
		if e := coremigrations.NewRunner(&database.DB{DB: raw}).Run(ctx, all); e != nil {
			t.Fatal(e)
		}
	}
	if _, e := raw.ExecContext(ctx, `REVOKE CONNECT ON DATABASE `+dbname+` FROM PUBLIC`); e != nil {
		t.Fatal(e)
	}
	plaintext := "canary-" + strings.ReplaceAll(uuid.NewString(), "-", "")
	dir := t.TempDir()
	pwFile := filepath.Join(dir, "password")
	os.WriteFile(pwFile, []byte(plaintext+"\n"), 0o600)
	bin := filepath.Join(dir, "functions-observer")
	build := exec.Command("go", "build", "-o", bin, ".")
	build.Env = append(os.Environ(), "CGO_ENABLED=0")
	if out, e := build.CombinedOutput(); e != nil {
		t.Fatal(string(out))
	}
	var argv [][]string
	run := func(stdin []byte, name string, args ...string) []byte {
		argv = append(argv, append([]string{name}, args...))
		c := exec.Command(name, args...)
		c.Stdin = bytes.NewReader(stdin)
		out, e := c.CombinedOutput()
		if e != nil {
			t.Fatal(name, e, string(out))
		}
		return out
	}
	pw, _ := os.ReadFile(pwFile)
	script := run(pw, bin, "role-sql", role, dbname, "staging", "policy") // password on stdin only
	if bytes.Contains(script, []byte(plaintext)) || !bytes.Contains(script, []byte("PASSWORD 'SCRAM-SHA-256$4096:")) {
		t.Fatal("script must hold only the verifier")
	}
	run(script, "psql", "-X", "-q", "-v", "ON_ERROR_STOP=1", adminDSNFor(u), "-f", "-") // script on stdin
	for _, a := range argv {
		if strings.Contains(strings.Join(a, " "), plaintext) {
			t.Fatal("plaintext on a command line")
		}
	}
	login := func(password string) error {
		lu := *u
		lu.User = url.UserPassword(role, password)
		q := lu.Query()
		q.Del("user")
		lu.RawQuery = q.Encode()
		db, e := sql.Open("pgx", lu.String())
		if e != nil {
			return e
		}
		defer db.Close()
		if e := db.PingContext(ctx); e != nil {
			return e
		}
		return observer.CheckReadOnlyRole(ctx, db, "staging", "policy")
	}
	if e := login(plaintext); e != nil {
		t.Fatal("verifier does not authenticate the plaintext over SCRAM:", e)
	}
	if login(plaintext+"x") == nil {
		t.Fatal("wrong password accepted")
	}
	logBytes, e := os.ReadFile(logPath)
	if e != nil {
		t.Fatal(e)
	}
	if !bytes.Contains(logBytes, []byte("SCRAM-SHA-256$4096:")) {
		t.Fatal("server log is not capturing statements (log_statement=all?), test proves nothing")
	}
	if bytes.Contains(logBytes, []byte(plaintext)) {
		t.Fatal("plaintext password reached the server log")
	}
}

func adminDSNFor(u *url.URL) string { return u.String() }
