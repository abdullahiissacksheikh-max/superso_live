package storageservice_test

import (
	"bytes"
	"context"
	"io"
	"os"
	"runtime"
	"testing"
	"time"

	"github.com/google/uuid"
	"superso.io/core/internal/database"
	coremigrations "superso.io/core/internal/migrations"
	adminmigrations "superso.io/core/internal/modules/admin/migrations"
	projectmigrations "superso.io/core/internal/modules/project/migrations"
	storagedto "superso.io/core/internal/modules/storage/dto"
	storagemigrations "superso.io/core/internal/modules/storage/migrations"
	storageservice "superso.io/core/internal/modules/storage/service"
)

// TestStorageEngineIntegration verifies the Storage Engine service layer end-to-end:
// bucket creation, file upload (local provider), access token creation, and
// project isolation. Requires STORAGE_TEST_DATABASE_URL to point at a
// disposable database; skipped otherwise.
func TestStorageEngineIntegration(t *testing.T) {
	t.Setenv("STORAGE_LOCAL_ROOT", t.TempDir())
	dsn := os.Getenv("STORAGE_TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("STORAGE_TEST_DATABASE_URL not set — integration test skipped")
	}

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()

	db, err := database.Connect(dsn)
	if err != nil {
		t.Fatalf("connect: %v", err)
	}
	defer db.Close()

	// Run prerequisite migrations in FK order: admin → project → storage.
	runner := coremigrations.NewRunner(db)
	var allMigrations []coremigrations.Migration
	allMigrations = append(allMigrations, adminmigrations.All...)
	allMigrations = append(allMigrations, projectmigrations.All...)
	allMigrations = append(allMigrations, storagemigrations.All...)
	if err := runner.Run(ctx, allMigrations); err != nil {
		t.Fatalf("migrate: %v", err)
	}

	// Seed admin, project, and storage provider config to satisfy FK chain.
	projectID := uuid.New()
	actorID := uuid.New()
	_, err = db.DB.ExecContext(ctx,
		`INSERT INTO admins (id, username, email, password_hash, full_name)
		 VALUES ($1, 'test-admin', 'test@example.com', 'x', 'Test Admin')`,
		actorID)
	if err != nil {
		t.Fatalf("seed admin: %v", err)
	}
	_, err = db.DB.ExecContext(ctx,
		`INSERT INTO projects (id, developer_id, name, slug) VALUES ($1, $2, 'test-project', 'test-project')`,
		projectID, actorID)
	if err != nil {
		t.Fatalf("seed project: %v", err)
	}
	// Seed an enabled local provider config so the service can resolve the provider.
	_, err = db.DB.ExecContext(ctx,
		`INSERT INTO storage_provider_configs (project_id, provider, is_enabled, is_default, config)
		 VALUES ($1, 'local', TRUE, TRUE, '{"base_path":"","base_url":"http://localhost/storage"}')`,
		projectID)
	if err != nil {
		t.Fatalf("seed provider config: %v", err)
	}

	svc := storageservice.NewStorageServices(db)

	// Re-saving an S3 configuration loaded from the dashboard (secret scrubbed
	// from the response) keeps the stored secret; a new secret rotates it.
	s3cfg := func(secret any) storagedto.UpsertProviderConfigRequest {
		c := map[string]any{"region": "superso-vds", "bucket": "b", "access_key_id": "AK", "endpoint": "https://s3.example.com", "use_path_style": true}
		if secret != nil {
			c["secret_access_key"] = secret
		}
		return storagedto.UpsertProviderConfigRequest{Provider: "s3", Config: c}
	}
	storedSecret := func() string {
		var v string
		if e := db.QueryRowContext(ctx, `SELECT config->>'secret_access_key' FROM storage_provider_configs WHERE project_id=$1 AND provider='s3'`, projectID).Scan(&v); e != nil {
			t.Fatal(e)
		}
		return v
	}
	for i, req := range []storagedto.UpsertProviderConfigRequest{s3cfg("first"), s3cfg(""), s3cfg(nil), s3cfg("rotated")} {
		resp, e := svc.UpsertProviderConfig(ctx, projectID, req)
		if e != nil {
			t.Fatalf("upsert s3 %d: %v", i, e)
		}
		if _, leaked := resp.Config["secret_access_key"]; leaked {
			t.Fatal("secret returned in provider response")
		}
		if want := map[int]string{0: "first", 1: "first", 2: "first", 3: "rotated"}[i]; storedSecret() != want {
			t.Fatalf("upsert s3 %d: stored secret is not %q", i, want)
		}
	}
	exerciseProviderHTTP(t, svc, projectID)
	if storedSecret() != "rotated" {
		t.Fatal("HTTP re-save changed the stored secret")
	}
	if _, e := db.ExecContext(ctx, `DELETE FROM storage_provider_configs WHERE project_id=$1 AND provider='s3'`, projectID); e != nil {
		t.Fatal(e)
	}

	// 1. Create a private bucket using the local provider.
	desc := "integration test bucket"
	bucket, err := svc.CreateBucket(ctx, projectID, storagedto.CreateBucketRequest{
		Name:        "test-bucket",
		Description: &desc,
		Visibility:  "private",
		MaxFileSize: 10 * 1024 * 1024,
		Provider:    "local",
	})
	if err != nil {
		t.Fatalf("CreateBucket: %v", err)
	}
	if bucket.Name != "test-bucket" {
		t.Errorf("bucket name = %q, want %q", bucket.Name, "test-bucket")
	}
	if bucket.ProjectID != projectID {
		t.Error("bucket project isolation violated")
	}
	t.Logf("bucket created: %s", bucket.ID)

	// 2. Upload a file.
	content := []byte("hello superso storage engine integration test")
	resp, err := svc.UploadFile(
		ctx,
		projectID,
		storagedto.UploadFileRequest{BucketID: bucket.ID, Path: "tests"},
		"test.txt",
		"text/plain",
		int64(len(content)),
		bytes.NewReader(content),
		&actorID,
	)
	if err != nil {
		t.Fatalf("UploadFile: %v", err)
	}
	if resp.Name != "test.txt" {
		t.Errorf("file name = %q, want test.txt", resp.Name)
	}
	t.Logf("file uploaded: %s provider_id=%s", resp.ID, resp.ProviderID)

	delivery, err := svc.DeliverFile(ctx, projectID, resp.ID, time.Minute)
	if err != nil || delivery == nil || delivery.Body == nil {
		t.Fatal("missing local delivery")
	}
	if _, ok := delivery.Body.(io.WriterTo); runtime.GOOS == "darwin" && ok {
		delivery.Body.Close()
		t.Fatal("Darwin delivery exposes descriptor fast path")
	}
	data, err := io.ReadAll(io.LimitReader(delivery.Body, int64(len(content)+1)))
	if delivery.Body.Close() != nil || err != nil || !bytes.Equal(data, content) {
		t.Fatal("local delivery incomplete")
	}

	// 3. Create an access token (default expiry).
	token, err := svc.CreateAccessToken(
		ctx,
		projectID,
		storagedto.CreateAccessTokenRequest{FileID: resp.ID, ExpiresIn: 3600},
		&actorID,
	)
	if err != nil {
		t.Fatalf("CreateAccessToken: %v", err)
	}
	if token.Token == "" {
		t.Error("access token is empty")
	}
	if token.ExpiresAt.IsZero() {
		t.Error("access token expiry not set")
	}
	exerciseSessions(t, ctx, db, svc, projectID)
	exerciseHTTP(t, svc, projectID, bucket.ID)
	t.Setenv("STORAGE_S3_ALLOW_PRIVATE_ENDPOINTS", "true")
	t.Run("resumable-multipart", func(child *testing.T) {
		if os.Getenv("S3_QUAL_ENDPOINT") == "" {
			child.Skip("loopback MinIO required")
		}
		exerciseResumableS3(t, child, ctx, svc, projectID)
	})
	// 4. Project isolation: file must not be accessible from another project.
	_, err = svc.GetFile(ctx, resp.ID, uuid.New())
	if err == nil {
		t.Error("GetFile from wrong project should have failed — project isolation violated")
	}

	// 5. Created bucket appears in ListBuckets.
	buckets, err := svc.ListBuckets(ctx, projectID)
	if err != nil {
		t.Fatalf("ListBuckets: %v", err)
	}
	found := false
	for _, b := range buckets {
		if b.ID == bucket.ID {
			found = true
			break
		}
	}
	if !found {
		t.Error("created bucket not found in ListBuckets")
	}

	// 6. Delete the file.
	if err := svc.DeleteFile(ctx, resp.ID, projectID, &actorID); err != nil {
		t.Fatalf("DeleteFile: %v", err)
	}
	if result, e := svc.PurgeProjectObjects(ctx, projectID); e != nil || result.Failed != 0 {
		t.Fatalf("project cleanup %v %v", result, e)
	}
	var pending int
	if e := db.QueryRowContext(ctx, "SELECT count(*) FROM storage_upload_intents WHERE project_id=$1", projectID).Scan(&pending); e != nil || pending != 0 {
		t.Fatal("intent cleanup", pending, e)
	}
	if _, e := db.ExecContext(ctx, "DELETE FROM projects WHERE id=$1", projectID); e != nil {
		t.Fatal(e)
	}
	t.Log("Storage Engine integration test passed")
}
