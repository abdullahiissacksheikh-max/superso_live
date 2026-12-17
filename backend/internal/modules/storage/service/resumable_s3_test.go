package storageservice_test

import (
	"bytes"
	"context"
	"crypto/sha256"
	"fmt"
	"io"
	"net/url"
	"os"
	"testing"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/credentials"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/google/uuid"
	dto "superso.io/core/internal/modules/storage/dto"
	s "superso.io/core/internal/modules/storage/service"
)

// Exercise the SQL part reader across the S3 multipart threshold on loopback.
func exerciseResumableS3(parent, t *testing.T, ctx context.Context, svc *s.StorageServices, project uuid.UUID) {
	endpoint := os.Getenv("S3_QUAL_ENDPOINT")
	u, err := url.Parse(endpoint)
	if err != nil || u.Scheme != "http" || u.Hostname() != "127.0.0.1" || u.Port() == "" || u.User != nil {
		t.Fatal("disposable IPv4 loopback MinIO required")
	}

	access, secret := os.Getenv("S3_QUAL_ACCESS_KEY"), os.Getenv("S3_QUAL_SECRET_KEY")
	client := s3.New(s3.Options{Region: "us-east-1", BaseEndpoint: aws.String(endpoint), UsePathStyle: true, Credentials: credentials.NewStaticCredentialsProvider(access, secret, "")})
	name := "resume-" + uuid.NewString()
	if _, err = client.CreateBucket(ctx, &s3.CreateBucketInput{Bucket: &name}); err != nil {
		t.Fatal(err)
	}
	// The project purge deliberately rechecks soft-deleted objects.
	parent.Cleanup(func() {
		cleanup, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		if _, err := client.DeleteBucket(cleanup, &s3.DeleteBucketInput{Bucket: &name}); err != nil {
			parent.Error("physical bucket not drained", err)
		}
	})
	cfg := map[string]any{"region": "us-east-1", "bucket": name, "access_key_id": access, "secret_access_key": secret, "endpoint": endpoint, "use_path_style": true}
	if _, err = svc.UpsertProviderConfig(ctx, project, dto.UpsertProviderConfigRequest{Provider: "s3", IsEnabled: true, Config: cfg}); err != nil {
		t.Fatal(err)
	}
	const size = 64<<20 + 17
	bucket, err := svc.CreateBucket(ctx, project, dto.CreateBucketRequest{Name: "resume-s3", Provider: "s3", Visibility: "private", QuotaBytes: aws.Int64(size), MaxFileSize: size})
	if err != nil {
		t.Fatal(err)
	}
	owner := "fixture-owner"
	session, err := svc.InitiateUpload(ctx, project, dto.InitiateUploadRequest{BucketID: bucket.ID, FileName: "parts.bin", MimeType: "application/octet-stream", TotalSize: size, ChunkSize: 5 << 20}, &owner)
	if err != nil {
		t.Fatal(err)
	}
	if session.ChunkSize != 2<<20 || session.TotalChunks != 33 {
		t.Fatal("chunk negotiation")
	}
	expected := sha256.New()
	for i := 0; i < session.TotalChunks; i++ {
		part := bytes.Repeat([]byte{byte(i)}, min(2<<20, size-i*(2<<20)))
		expected.Write(part)
		if _, err = svc.ChangeUpload(ctx, project, session.ID, &owner, s.UploadPart, i, part); err != nil {
			t.Fatal(err)
		}
	}
	completed, err := svc.ChangeUpload(ctx, project, session.ID, &owner, s.UploadComplete, 0, nil)
	if err != nil || completed.FileID == nil {
		t.Fatal("materialize", err)
	}
	file, body, err := svc.ReadFile(ctx, project, *completed.FileID)
	if err != nil {
		t.Fatal(err)
	}
	actual := sha256.New()
	n, err := io.Copy(actual, body)
	body.Close()
	if err != nil || n != size || !bytes.Equal(expected.Sum(nil), actual.Sum(nil)) || file.Checksum != fmt.Sprintf("%x", actual.Sum(nil)) {
		t.Fatal("S3 payload mismatch", n, err)
	}
	if err = svc.DeleteFile(ctx, *completed.FileID, project, nil); err != nil {
		t.Fatal(err)
	}
	t.Log("verified resumable SQL to S3 multipart transfer, 33 parts")
}
