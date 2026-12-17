package main

import (
	"encoding/json"
	"strings"
	"superso.io/core/internal/migrations"
	"testing"
)

// No connection is opened. Exercise the target and authorization parser only.
func TestReleaseTargetAndApproval(t *testing.T) {
	base := "postgres://superso_staging_ddl:fixture@127.0.0.1:5432/superso_staging?sslmode=disable"
	if _, e := parse(base, "staging", ""); e != nil {
		t.Fatal(e)
	}
	for _, q := range []string{
		strings.Replace(base, "5432", "6432", 1), strings.Replace(base, "superso_staging_ddl", "superso_stage_local", 1),
		strings.Replace(base, "/superso_staging", "/superso_production", 1), strings.Replace(base, "127.0.0.1", "localhost", 1),
		base + "&host=elsewhere", base + "&user=postgres", base + "#fragment", base + "&options=-csearch_path%3Dother",
	} {
		if _, e := parse(q, "staging", ""); e == nil {
			t.Fatal("unexpected target")
		}
	}
	for _, stage := range []string{"development", "production", ""} {
		if _, e := parse(base, stage, ""); e == nil {
			t.Fatal("cross-stage")
		}
	}
	fixture := "postgres://postgres@127.0.0.1:55972/ops_staging_restored?sslmode=disable"
	for _, dir := range []string{"/tmp/x", "/tmp/.run/ops-readiness/stages/run-owned/pg"} {
		_, e := parse(fixture, "staging", dir)
		if (e == nil) != strings.HasSuffix(dir, "/pg") {
			t.Fatal("fixture contract")
		}
		if _, e = parse(base, "staging", dir); e == nil {
			t.Fatal("fixture overrides deployment")
		}
		if _, e = parse(fixture, "production", dir); e == nil {
			t.Fatal("production fixture")
		}
	}
	p := migrations.Plan{Stage: "staging", Revision: strings.Repeat("a", 40), BinarySHA256: strings.Repeat("b", 64), CatalogSHA256: strings.Repeat("c", 64), HistorySHA256: strings.Repeat("d", 64), Pending: []string{"trial"}}
	a := approval{Plan: p, Approved: true, Backup: strings.Repeat("f", 64), At: 10000, Expires: 12000}
	valid, _ := json.Marshal(a)
	if approve(valid, p, 10001) != nil || approve(valid, p, 12000) == nil || approve(valid, p, 9999) == nil || approve(append(valid, valid...), p, 10001) == nil {
		t.Fatal("approval freshness or trailing fields")
	}
	for _, change := range []func(*approval){
		func(v *approval) { v.Approved = false }, func(v *approval) { v.Backup = "" }, func(v *approval) { v.Plan.Stage = "production" },
		func(v *approval) { v.Plan.Revision = strings.Repeat("f", 40) }, func(v *approval) { v.Plan.BinarySHA256 = v.Plan.CatalogSHA256 },
		func(v *approval) { v.Plan.CatalogSHA256 = v.Backup }, func(v *approval) { v.Plan.Legacy = true }, func(v *approval) { v.Plan.Pending = nil },
		func(v *approval) { v.Plan.HistorySHA256 = v.Backup }, func(v *approval) { v.Plan.Functions = true }, func(v *approval) { v.Expires = v.At + 3601 },
	} {
		b := a
		change(&b)
		raw, _ := json.Marshal(b)
		if approve(raw, p, 10001) == nil {
			t.Fatal("unapproved plan")
		}
	}
}
