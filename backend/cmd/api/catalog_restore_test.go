package main

import (
	"context"
	"crypto/sha256"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"superso.io/core/internal/database"
	"superso.io/core/internal/migrations"
)

// Own the cluster, database names and socket. No DSN or provider configuration
// is accepted from the caller. Run explicitly on PostgreSQL qualification hosts.
func TestDisposableCatalogRestore(t *testing.T) {
	if os.Getenv("SUPERSO_CATALOG_DRILL") != "1" {
		t.Skip("requires local initdb and PostgreSQL binaries")
	}
	root, err := os.MkdirTemp("/tmp", "catalog-")
	if err != nil {
		t.Fatal(err)
	}
	data := filepath.Join(root, "pg")
	t.Cleanup(func() {
		if _, e := os.Stat(filepath.Join(data, "postmaster.pid")); e == nil {
			stop, finish := context.WithTimeout(context.Background(), 45*time.Second)
			defer finish()
			if err := exec.CommandContext(stop, "pg_ctl", "-D", data, "-m", "fast", "stop").Run(); err != nil {
				t.Errorf("retaining cluster %s after stop failure: %v", root, err)
				return
			}
		} else if !os.IsNotExist(e) {
			t.Error(e)
			return
		}
		if e := os.RemoveAll(root); e != nil {
			t.Error(e)
		}
	})
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Minute)
	defer cancel()
	run := func(name string, args ...string) {
		cmd := exec.CommandContext(ctx, name, args...)
		cmd.Env = []string{"PATH=" + os.Getenv("PATH"), "LC_ALL=C", "PGHOST=" + root, "PGUSER=postgres", "PGPORT=55129"}
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("%s: %v %s", name, err, out)
		}
	}
	run("initdb", "-D", data, "--no-locale", "-E", "UTF8", "-U", "postgres", "-A", "trust")
	run("pg_ctl", "-D", data, "-l", root+"/log", "-o", "-k "+root+" -p 55129 -c listen_addresses=''", "start")
	dbFor := func(name string) *database.DB {
		run("createdb", name)
		db, e := database.Connect("postgres:///" + name + "?host=" + root + "&port=55129&user=postgres&sslmode=disable")
		if e != nil {
			t.Fatal(e)
		}
		t.Cleanup(func() { db.Close() })
		return db
	}
	twice := func(db *database.DB, catalog []migrations.Migration) {
		for i := 0; i < 2; i++ {
			if err := migrations.NewRunner(db).Run(ctx, catalog); err != nil {
				t.Fatal(err)
			}
		}
	}
	ledger := func(db *database.DB) string {
		var names string
		if e := db.QueryRow("SELECT string_agg(name,',' ORDER BY id) FROM schema_migrations").Scan(&names); e != nil {
			t.Fatal(e)
		}
		return names
	}
	for _, enabled := range []bool{false, true} {
		name := fmt.Sprintf("fixture_%t", enabled)
		catalog := startupMigrations(enabled)
		var previous []migrations.Migration
		var names []string
		hash := sha256.New()
		for _, m := range catalog {
			fmt.Fprintf(hash, "%s\x00%s\x00", m.Name, m.SQL)
			names = append(names, m.Name)
			if m.Name != "storage_002_resumable" && m.Name != "storage_003_upload_intents" {
				previous = append(previous, m)
			}
		}
		fresh := dbFor(name)
		twice(fresh, catalog)
		if ledger(fresh) != strings.Join(names, ",") {
			t.Fatal("fresh migration order")
		}
		old := dbFor(name + "_old")
		twice(old, previous)
		if _, e := old.Exec("CREATE TABLE drill(id serial PRIMARY KEY, v text);INSERT INTO drill(v) VALUES ('retained'); GRANT SELECT ON drill TO PUBLIC"); e != nil {
			t.Fatal(e)
		}
		dump := root + "/" + name + ".dump"
		run("pg_dump", "-Fc", "-f", dump, name+"_old")
		restore := func(suffix string) *database.DB {
			db := dbFor(name + suffix)
			run("pg_restore", "--exit-on-error", "--single-transaction", "-d", name+suffix, dump)
			if ledger(db) != ledger(old) {
				t.Fatal("restored ledger changed")
			}
			return db
		}
		upgraded := restore("_up")
		twice(upgraded, catalog)
		twice(upgraded, previous)
		if ledger(upgraded) != ledger(old)+",storage_002_resumable,storage_003_upload_intents" {
			t.Fatal("upgrade rewrote historical order")
		}
		for _, db := range []*database.DB{upgraded, restore("_rollback")} {
			var valid bool
			if e := db.QueryRow("SELECT v='retained' AND nextval('drill_id_seq')=2 AND has_table_privilege('public','drill','SELECT') FROM drill WHERE id=1").Scan(&valid); e != nil || !valid {
				t.Fatal("row, sequence or grant", e)
			}
		}
		t.Logf("functions=%v migrations=%d ordered SHA256=%x", enabled, len(names), hash.Sum(nil))
	}
}
