package main

import (
	"context"
	"database/sql"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"time"
)

// The only exception to the release target is a just-created private
// qualification cluster. No caller-provided arbitrary role, database or path.
func fixturePath(t target) bool {
	if t.stage != "development" && t.stage != "staging" || !filepath.IsAbs(t.fixture) || filepath.Clean(t.fixture) != t.fixture {
		return false
	}
	parent := filepath.Dir(t.fixture)
	if t.database == "upgrade" {
		return filepath.Base(t.fixture) == t.stage && strings.HasPrefix(filepath.Base(parent), "upgrade-") && filepath.Base(filepath.Dir(parent)) == ".run"
	}
	return (t.database == "ops_"+t.stage || t.database == "ops_"+t.stage+"_restored") && filepath.Base(t.fixture) == "pg" && strings.HasPrefix(filepath.Base(parent), "run-") && strings.HasSuffix(filepath.Dir(parent), "/.run/ops-readiness/stages")
}
func (t target) verifyFixture(ctx context.Context, c *sql.Conn) error {
	st, e := os.Lstat(t.fixture)
	if e != nil || !st.IsDir() || st.Mode().Perm() != 0700 || st.Sys().(*syscall.Stat_t).Uid != uint32(os.Getuid()) {
		return denied
	}
	pid, e := os.ReadFile(filepath.Join(t.fixture, "postmaster.pid"))
	lines := strings.Split(string(pid), "\n")
	if e != nil || len(lines) < 5 || lines[3] != strconv.Itoa(t.port) {
		return denied
	}
	started, e := strconv.ParseInt(lines[2], 10, 64)
	if e != nil || started > time.Now().Unix() || started < time.Now().Unix()-7200 {
		return denied
	}
	var ok bool
	if c.QueryRowContext(ctx, `SELECT current_setting('data_directory')=$1 AND current_setting('listen_addresses')='127.0.0.1'
 AND abs(extract(epoch FROM pg_postmaster_start_time())-$2)<5 AND current_setting('is_superuser')='on'`, t.fixture, started).Scan(&ok) != nil || !ok {
		return denied
	}
	return nil
}
func (t target) grantFixture(ctx context.Context, c *sql.Conn) error {
	if !fixturePath(t) || t.verifyFixture(ctx, c) != nil {
		return denied
	}
	role := "superso_dev_local"
	if t.stage == "staging" {
		role = "superso_stage_local"
	}
	tx, e := c.BeginTx(ctx, nil)
	if e != nil {
		return denied
	}
	defer tx.Rollback()
	var exists bool
	if tx.QueryRowContext(ctx, `SELECT EXISTS(SELECT FROM pg_roles WHERE rolname=$1)`, role).Scan(&exists) != nil {
		return denied
	}
	if !exists {
		if _, e = tx.ExecContext(ctx, "CREATE ROLE "+role+" LOGIN"); e != nil {
			return denied
		}
	}
	if _, e = tx.ExecContext(ctx, `REVOKE CREATE ON SCHEMA public FROM PUBLIC;
 GRANT USAGE ON SCHEMA public TO `+role+`;
 GRANT SELECT, INSERT, UPDATE, DELETE ON ALL TABLES IN SCHEMA public TO `+role+`;
 GRANT USAGE, SELECT ON ALL SEQUENCES IN SCHEMA public TO `+role+`;
 REVOKE ALL ON public.schema_migrations,public.schema_migration_attempts FROM `+role+`;
 REVOKE ALL ON SEQUENCE public.schema_migrations_id_seq,public.schema_migration_attempts_id_seq FROM `+role+`;
 GRANT SELECT ON public.schema_migrations TO `+role); e != nil {
		return denied
	}
	if tx.Commit() != nil {
		return denied
	}
	return nil
}
