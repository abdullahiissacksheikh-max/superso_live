// Command migrate consumes just the dedicated direct migration credential.
// It does not load API configuration, provider credentials or dotenv files.
package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"net/url"
	"os"
	"path/filepath"
	"reflect"
	"regexp"
	"runtime/debug"
	"strconv"
	"strings"
	"syscall"
	"time"

	"superso.io/core/internal/database"
	"superso.io/core/internal/migrations"
	"superso.io/core/internal/schemacatalog"
)

var revision string // set by the release build when VCS metadata is unavailable
var denied = errors.New("migration target, history or approval rejected")
var sha = regexp.MustCompile(`^[a-f0-9]{64}$`)

type approval struct {
	Plan     migrations.Plan `json:"plan"`
	Approved bool            `json:"approved"`
	Backup   string          `json:"backup_sha256"`
	At       int64           `json:"backup_unix"`
	Expires  int64           `json:"expires_unix"`
}

func approve(data []byte, p migrations.Plan, now int64) error {
	var a approval
	d := json.NewDecoder(bytes.NewReader(data))
	d.DisallowUnknownFields()
	if d.Decode(&a) != nil || d.Decode(new(any)) != io.EOF || !a.Approved || !reflect.DeepEqual(a.Plan, p) || !sha.MatchString(a.Backup) || a.Backup == strings.Repeat("0", 64) || a.At > now || a.At < now-3600 || a.Expires <= now || a.Expires > a.At+3600 {
		return denied
	}
	return nil
}

func protectedApproval(path string, p migrations.Plan) error {
	expected := filepath.Join("/etc/superso", p.Stage, "migration-approved", p.Revision)
	if path != expected {
		return denied
	}
	for dir := filepath.Dir(path); dir != "/"; dir = filepath.Dir(dir) {
		info, e := os.Lstat(dir)
		if e != nil || !info.IsDir() || info.Sys().(*syscall.Stat_t).Uid != 0 || info.Mode().Perm()&0022 != 0 {
			return denied
		}
	}
	st, e := os.Lstat(path)
	if e != nil || !st.Mode().IsRegular() || st.Sys().(*syscall.Stat_t).Uid != 0 || st.Mode().Perm()&0137 != 0 || st.Size() > 65536 {
		return denied
	}
	data, e := os.ReadFile(path)
	if e != nil {
		return denied
	}
	return approve(data, p, time.Now().Unix())
}

func binaryDigest() (string, error) {
	path, e := os.Executable()
	if e != nil {
		return "", denied
	}
	f, e := os.Open(path)
	if e != nil {
		return "", denied
	}
	defer f.Close()
	h := sha256.New()
	if _, e = io.Copy(h, f); e != nil {
		return "", denied
	}
	return hex.EncodeToString(h.Sum(nil)), nil
}

func sourceRevision() string {
	if b, ok := debug.ReadBuildInfo(); ok {
		rev := ""
		for _, v := range b.Settings {
			if v.Key == "vcs.modified" && v.Value == "true" {
				return ""
			}
			if v.Key == "vcs.revision" {
				rev = v.Value
			}
		}
		if rev != "" {
			if revision != "" && revision != rev {
				return ""
			}
			return rev
		}
	}
	return revision
}

type target struct {
	stage, fixture, user, database string
	port                           int
}

func parse(raw, stage, fixture string) (target, error) {
	var t target
	u, e := url.Parse(raw)
	if e != nil || u.User == nil || u.Scheme != "postgres" && u.Scheme != "postgresql" || u.Fragment != "" || u.RawQuery != "sslmode=disable" || u.RawPath != "" || !strings.HasPrefix(u.Path, "/") {
		return t, denied
	}
	port, e := strconv.Atoi(u.Port())
	if e != nil || u.Host != "127.0.0.1:"+strconv.Itoa(port) || port < 1024 || port > 65535 {
		return t, denied
	}
	t = target{stage, fixture, u.User.Username(), u.Path[1:], port}
	if stage != "development" && stage != "staging" && stage != "production" {
		return t, denied
	}
	if fixture != "" {
		if !fixturePath(t) || t.user != "postgres" || port == 5432 || port == 6432 {
			return t, denied
		}
	} else {
		password, ok := u.User.Password()
		if !ok || password == "" || t.database != "superso_"+stage || t.user != t.database+"_ddl" || port != 5432 {
			return t, denied
		}
	}
	return t, nil
}
func (t target) check(ctx context.Context, c *sql.Conn) error {
	var ok bool
	if c.QueryRowContext(ctx, `SELECT current_database()=$1 AND current_user=$2 AND session_user=current_user AND
 inet_server_addr()='127.0.0.1'::inet AND inet_server_port()=$3 AND NOT pg_is_in_recovery()
 AND NOT current_setting('transaction_read_only')::boolean AND has_schema_privilege('public','CREATE')
 AND has_schema_privilege('public','USAGE')`, t.database, t.user, t.port).Scan(&ok) != nil || !ok {
		return denied
	}
	if t.fixture != "" {
		return t.verifyFixture(ctx, c)
	}
	if c.QueryRowContext(ctx, `SELECT NOT (rolsuper OR rolcreaterole OR rolcreatedb OR rolreplication OR rolbypassrls)
 AND NOT EXISTS (SELECT FROM pg_catalog.pg_class WHERE relnamespace='public'::regnamespace AND relname IN ('schema_migrations','schema_migration_attempts') AND (relkind<>'r' OR relowner<>current_user::regrole))
 FROM pg_catalog.pg_roles WHERE rolname=current_user`).Scan(&ok) != nil || !ok {
		return denied
	}
	return nil
}

func run() error {
	var stage, fixture, path, rev string
	var functions, plan bool
	flag.StringVar(&stage, "stage", "", "target environment")
	flag.StringVar(&rev, "revision", "", "reviewed Git commit SHA")
	flag.BoolVar(&functions, "functions", false, "include registered Functions migrations")
	flag.StringVar(&path, "approval", "", "protected owner approval")
	flag.BoolVar(&plan, "plan", false, "read-only inventory")
	flag.StringVar(&fixture, "fixture-root", "", "owned disposable qualification PGDATA")
	flag.Usage = func() { fmt.Fprintln(os.Stderr, "provide a reviewed target, revision and plan or approval") }
	flag.CommandLine.SetOutput(io.Discard)
	flag.Parse()
	if flag.NArg() != 0 || rev == "" || fixture == "" && rev != sourceRevision() || plan && path != "" || !plan && (fixture == "") == (path == "") {
		return denied
	}
	for _, v := range os.Environ() {
		k, _, _ := strings.Cut(v, "=")
		if strings.HasPrefix(k, "PG") || k == "SUPERSO_INDEX_WORKER_DSN" || k == "DATABASE_URL" || k == "MEDIA_WORKER_DATABASE_URL" || k == "MEDIA_TEST_DATABASE_URL" {
			return denied
		}
	}
	raw := os.Getenv("MIGRATION_DATABASE_URL")
	t, e := parse(raw, stage, fixture)
	if e != nil {
		return denied
	}
	binary, e := binaryDigest()
	if e != nil {
		return denied
	}
	if fixture != "" {
		// Supply a non-secret value to prevent pgx from consulting a user passfile.
		u, _ := url.Parse(raw)
		if password, _ := u.User.Password(); password == "" {
			u.User = url.UserPassword("postgres", "disposable-trust")
			raw = u.String()
		}
	}
	db, e := database.Connect(raw)
	if e != nil {
		return denied
	}
	defer db.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 14*time.Minute)
	defer cancel()
	r := migrations.Release{Stage: stage, Revision: rev, BinarySHA256: binary, Functions: functions, Target: t.check}
	if !plan {
		r.Approve = func(p migrations.Plan) error {
			if fixture != "" {
				return nil
			}
			return protectedApproval(path, p)
		}
		if fixture != "" {
			r.FixtureGrants = t.grantFixture
		}
	}
	p, e := migrations.Migrate(ctx, db.DB, schemacatalog.For(functions), r)
	if e != nil {
		return e
	}
	return json.NewEncoder(os.Stdout).Encode(p)
}

func main() {
	if e := run(); e != nil {
		fmt.Fprintln(os.Stderr, e)
		os.Exit(1)
	}
}
