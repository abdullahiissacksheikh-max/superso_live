package testutil

import "testing"

func TestPrivateTargetIgnoresInheritedPostgresSelection(t *testing.T) {
	t.Setenv("PGHOST", "fixture-never-connect.example.invalid")
	t.Setenv("PGPORT", "1")
	t.Setenv("PGUSER", "fixture-never-use")
	t.Setenv("PGDATABASE", "fixture-never-use")
	t.Setenv("PGSERVICE", "fixture-never-use")
	t.Setenv("PGPASSWORD", "synthetic-unused-fixture")
	db, _ := New(t)
	var local bool
	var database, port string
	if e := db.QueryRow(`SELECT inet_server_addr() IS NULL,current_database(),current_setting('port')`).Scan(&local, &database, &port); e != nil || !local || database != "postgres" || port != "5432" {
		t.Fatalf("private target guard local=%v database=%s port=%s error=%v", local, database, port, e)
	}
}
