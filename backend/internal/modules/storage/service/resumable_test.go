package storageservice_test

import (
	"bytes"
	"context"
	"crypto/sha256"
	"fmt"
	"github.com/google/uuid"
	"io"
	"os"
	"path/filepath"
	"superso.io/core/internal/database"
	dto "superso.io/core/internal/modules/storage/dto"
	fault "superso.io/core/internal/modules/storage/errors"
	s "superso.io/core/internal/modules/storage/service"
	"testing"
)

func exerciseSessions(t *testing.T, ctx context.Context, db *database.DB, svc *s.StorageServices, p uuid.UUID) {
	quota := int64(7)
	bucket, err := svc.CreateBucket(ctx, p, dto.CreateBucketRequest{Name: "resume", Provider: "local", QuotaBytes: &quota, AllowedTypes: []string{"text/plain"}, MaxFileSize: 8})
	if err != nil {
		t.Fatal(err)
	}
	b := bucket.ID
	owner, other := "owner", "other"
	req := dto.InitiateUploadRequest{BucketID: b, FileName: "a.txt", MimeType: "text/plain", TotalSize: 7, ChunkSize: 4, Tags: []string{"a,b", "quoted\"tag"}}
	create := func() uuid.UUID {
		u, e := svc.InitiateUpload(ctx, p, req, &owner)
		if e != nil {
			t.Fatal(e)
		}
		if u.TotalChunks != 2 || u.ChunkSize != 4 {
			t.Fatal(u)
		}
		return u.ID
	}
	sqlRun := func(q string, args ...any) {
		t.Helper()
		if _, e := db.ExecContext(ctx, q, args...); e != nil {
			t.Fatal(e)
		}
	}
	check := func(used, reserved, files, parts, intents int) {
		t.Helper()
		var got [5]int
		e := db.QueryRowContext(ctx, `SELECT used_bytes,reserved_bytes,file_count,
   (SELECT count(*) FROM storage_upload_parts JOIN storage_uploads ON id=session_id WHERE bucket_id=$1),
   (SELECT count(*) FROM storage_upload_intents WHERE project_id=$2) FROM storage_buckets WHERE id=$1`, b, p).Scan(&got[0], &got[1], &got[2], &got[3], &got[4])
		if e != nil || got != [5]int{used, reserved, files, parts, intents} {
			t.Fatalf("counters %v err %v", got, e)
		}
	}
	bad := req
	bad.Path = "../test"
	if _, e := svc.InitiateUpload(ctx, p, bad, &owner); e != fault.ErrInvalidPath {
		t.Fatalf("path %v", e)
	}
	bad = req
	bad.TotalSize = 9
	if _, e := svc.InitiateUpload(ctx, p, bad, &owner); e != fault.ErrFileSizeExceeded {
		t.Fatalf("size %v", e)
	}
	bad = req
	bad.MimeType = "image/png"
	if _, e := svc.InitiateUpload(ctx, p, bad, &owner); e != fault.ErrFileTypeNotAllowed {
		t.Fatalf("type %v", e)
	}
	id := create()
	check(0, 7, 0, 0, 0)
	if e := svc.DeleteBucket(ctx, b, p); e == nil {
		t.Fatal("deleted reserved bucket")
	}
	if _, e := svc.InitiateUpload(ctx, p, req, &owner); e != fault.ErrBucketQuotaExceeded {
		t.Fatalf("reserve %v", e)
	}
	if _, e := svc.UploadFile(ctx, p, dto.UploadFileRequest{BucketID: b}, "x", "text/plain", 1, bytes.NewBufferString("x"), nil); e != fault.ErrBucketQuotaExceeded {
		t.Fatalf("ordinary upload %v", e)
	}
	call := func(action s.UploadAction, i int, v string, want error) *dto.UploadResponse {
		t.Helper()
		u, e := svc.ChangeUpload(ctx, p, id, &owner, action, i, []byte(v))
		if e != want {
			t.Fatalf("%s: %v want %v", action, e, want)
		}
		return u
	}
	for _, action := range []s.UploadAction{s.UploadPart, s.UploadAbort, s.UploadComplete, s.UploadStatus} {
		for _, actor := range []*string{nil, &other} {
			if _, e := svc.ChangeUpload(ctx, p, id, actor, action, 0, []byte("abcd")); e != fault.ErrUploadNotFound {
				t.Fatalf("wrong actor %v", e)
			}
		}
		if _, e := svc.ChangeUpload(ctx, uuid.New(), id, &owner, action, 0, nil); e != fault.ErrUploadNotFound {
			t.Fatalf("wrong tenant %v", e)
		}
	}
	call(s.UploadPart, 1, "efg", fault.ErrInvalidChunkIndex)
	call(s.UploadPart, 0, "a", fault.ErrChunkSizeMismatch)
	sqlRun("UPDATE storage_buckets SET is_active=false WHERE id=$1", b)
	call(s.UploadPart, 0, "abcd", fault.ErrBucketInactive)
	sqlRun("UPDATE storage_buckets SET is_active=true WHERE id=$1", b)
	call(s.UploadPart, 0, "abcd", nil)
	svc = s.NewStorageServices(db)
	if u := call(s.UploadStatus, 0, "", nil); u.ReceivedBytes != 4 || u.UploadedChunks != 1 {
		t.Fatal(u)
	}
	call(s.UploadPart, 0, "abcd", nil)
	call(s.UploadPart, 0, "dcba", s.ErrUploadConflict)
	call(s.UploadComplete, 0, "", s.ErrUploadConflict)
	call(s.UploadPart, 1, "efgh", fault.ErrChunkSizeMismatch)
	call(s.UploadPart, 1, "efg", nil)
	check(0, 7, 0, 2, 0)
	sqlRun("UPDATE storage_provider_configs SET is_enabled=false WHERE project_id=$1", p)
	call(s.UploadComplete, 0, "", fault.ErrProviderNotConfigured)
	call(s.UploadAbort, 0, "", nil)
	call(s.UploadAbort, 0, "", nil)
	check(0, 0, 0, 0, 0)
	sqlRun("UPDATE storage_provider_configs SET is_enabled=true WHERE project_id=$1", p)
	id = create()
	call(s.UploadPart, 0, "abcd", nil)
	sqlRun("UPDATE storage_uploads SET expires_at=now()-interval '1 second' WHERE id=$1", id)
	if e := svc.ExpireUploads(ctx); e != nil {
		t.Fatal(e)
	}
	call(s.UploadPart, 1, "efg", fault.ErrUploadExpired)
	check(0, 0, 0, 0, 0)
	// Force failure after the provider write, then exercise abort and cleanup.
	fail := func() {
		id = create()
		call(s.UploadPart, 0, "abcd", nil)
		call(s.UploadPart, 1, "efg", nil)
		sqlRun("ALTER TABLE storage_files ADD CONSTRAINT test_materialization_failure CHECK (name <> 'a.txt') NOT VALID")
		if _, e := svc.ChangeUpload(ctx, p, id, &owner, s.UploadComplete, 0, nil); e == nil {
			t.Fatal("expected materialization failure")
		}
		sqlRun("ALTER TABLE storage_files DROP CONSTRAINT test_materialization_failure")
		check(0, 7, 0, 2, 1)
	}
	fail()
	if _, e := db.ExecContext(ctx, `UPDATE storage_provider_configs SET config=config||'{"base_path":"other"}'::jsonb WHERE project_id=$1`, p); e == nil {
		t.Fatal("changed pending destination")
	}
	call(s.UploadAbort, 0, "", nil)
	check(0, 0, 0, 0, 1)
	root := os.Getenv("STORAGE_LOCAL_ROOT")
	payload := filepath.Join(root, "projects", p.String(), b.String(), "sessions", id.String(), "payload")
	if data, e := os.ReadFile(payload); e != nil || string(data) != "abcdefg" {
		t.Fatal("expected staged object", e)
	}
	t.Setenv("STORAGE_LOCAL_ROOT", "")
	if e := svc.ExpireUploads(ctx); e == nil {
		t.Fatal("expected deferred cleanup")
	}
	check(0, 0, 0, 0, 1)
	t.Setenv("STORAGE_LOCAL_ROOT", root)
	sqlRun("UPDATE storage_upload_intents SET retry_at=now() WHERE session_id=$1", id)
	if e := svc.ExpireUploads(ctx); e != nil {
		t.Fatal(e)
	}
	check(0, 0, 0, 0, 0)
	if _, e := os.Stat(payload); !os.IsNotExist(e) {
		t.Fatal("aborted payload survived cleanup")
	}
	fail()
	type outcome struct {
		u *dto.UploadResponse
		e error
	}
	results := make(chan outcome, 6)
	for range 6 {
		go func() {
			u, e := svc.ChangeUpload(ctx, p, id, &owner, s.UploadComplete, 0, nil)
			results <- outcome{u, e}
		}()
	}
	var file uuid.UUID
	for range 6 {
		r := <-results
		if r.e != nil || r.u.FileID == nil || r.u.Status != "complete" {
			t.Fatal(r.e, r.u)
		}
		if file != uuid.Nil && file != *r.u.FileID {
			t.Fatal("duplicate completion")
		}
		file = *r.u.FileID
	}
	check(7, 0, 1, 0, 0)
	if e := svc.DeleteBucket(ctx, b, p); e == nil {
		t.Fatal("deleted populated bucket")
	}
	f, body, e := svc.ReadFile(ctx, p, file)
	if e != nil {
		t.Fatal(e)
	}
	data, e := io.ReadAll(body)
	body.Close()
	if e != nil || string(data) != "abcdefg" || f.Checksum != fmt.Sprintf("%x", sha256.Sum256(data)) || len(f.Tags) != 2 || f.Tags[0] != "a,b" || f.Tags[1] != "quoted\"tag" {
		t.Fatalf("content or tags %v %v", f.Tags, e)
	}
	if e = svc.DeleteFile(ctx, file, p, nil); e != nil {
		t.Fatal(e)
	}
	check(0, 0, 0, 0, 0)
	// A direct cascade cannot discard the only locator. The lifecycle path
	// drains this session and cleans its object before project deletion.
	fail()
	if _, e := db.ExecContext(ctx, "DELETE FROM storage_uploads WHERE id=$1", id); e == nil {
		t.Fatal("lost pending locator")
	}
	if e := svc.DeleteBucket(ctx, b, p); e == nil {
		t.Fatal("deleted bucket before drain")
	}
	call(s.UploadAbort, 0, "", nil)
	check(0, 0, 0, 0, 1)
}
