package tests

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/google/uuid"
)

// Exercise the normal retry path without a force override. Both providers
// use the same relative object names under separate disposable project roots.
func TestProjectObjectCleanupRetry(t *testing.T) {
	root := t.TempDir()
	t.Setenv("STORAGE_LOCAL_ROOT", root)
	e := getEnv(t)
	a, b := newTenant(t, e), newTenant(t, e)
	seed := func(pid uuid.UUID) string {
		seedProject(t, e, pid, adminOf(t, e, pid))
		dir := filepath.Join(root, pid.String())
		if err := os.Mkdir(dir, 0700); err != nil {
			t.Fatal(err)
		}
		exec(t, e, `INSERT INTO storage_provider_configs(project_id,provider,is_enabled,is_default,config)
       VALUES($1,'local',true,true,jsonb_build_object('base_path',$2::text,'base_url','http://localhost/storage'))`, pid, dir)
		for _, key := range []string{"one", "two"} {
			if err := os.WriteFile(filepath.Join(dir, key), []byte("x"), 0600); err != nil {
				t.Fatal(err)
			}
			exec(t, e, `INSERT INTO storage_files(project_id,bucket_id,name,path,mime_type,size_bytes,checksum,provider,provider_id,provider_url)
      SELECT $1,id,$2,$2,'text/plain',1,'00','local',$2,'http://localhost/storage/'||$2 FROM storage_buckets WHERE project_id=$1 LIMIT 1`, pid, key)
		}
		return dir
	}
	first, other := seed(a.ProjectID), seed(b.ProjectID)
	tables := projectTables(t, e)
	path := "/projects/" + a.ProjectID.String()
	second := filepath.Join(first, "two")
	if err := os.Rename(second, second+".held"); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(second, 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.Rename(second+".held", filepath.Join(second, "held")); err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 2; i++ {
		r := admin(t, e, a, "DELETE", path, nil)
		if r.Status != 409 || r.code() != "PROJECT_DELETE_INCOMPLETE" {
			t.Fatalf("partial cleanup %d", r.Status)
		}
		if _, err := os.Stat(filepath.Join(first, "one")); !os.IsNotExist(err) {
			t.Fatal("first object not removed")
		}
		var key string
		if err := e.db.QueryRowContext(context.Background(), "SELECT provider_id FROM storage_files WHERE project_id=$1", a.ProjectID).Scan(&key); err != nil || key != "two" || countsFor(t, e, tables, a.ProjectID)["storage_files"] != 1 {
			t.Fatal("incorrect retry inventory")
		}
	}
	if err := os.Rename(filepath.Join(second, "held"), second+".held"); err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(second); err != nil {
		t.Fatal(err)
	}
	if err := os.Rename(second+".held", second); err != nil {
		t.Fatal(err)
	}
	if r := admin(t, e, a, "DELETE", path, nil); r.Status != 200 {
		t.Fatalf("retry %d", r.Status)
	}
	if _, err := os.Stat(second); !os.IsNotExist(err) || len(countsFor(t, e, tables, a.ProjectID)) != 0 {
		t.Fatal("cleanup incomplete")
	}
	for _, k := range []string{"one", "two"} {
		data, err := os.ReadFile(filepath.Join(other, k))
		if err != nil || string(data) != "x" {
			t.Fatal("other provider changed")
		}
	}
	if countsFor(t, e, tables, b.ProjectID)["storage_files"] != 2 {
		t.Fatal("foreign metadata changed")
	}
}
