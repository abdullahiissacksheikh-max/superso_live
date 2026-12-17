package s3

import (
	"bytes"
	"context"
	"crypto/sha256"
	"io"
	"os"
	"superso.io/core/internal/testsupport/providercheck"
	"testing"

	"github.com/aws/aws-sdk-go-v2/aws"
	awss3 "github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/google/uuid"
	storageprovider "superso.io/core/internal/modules/storage/provider"
)

// TestMultipartUpload streams a body above the threshold to a real S3 server.
func TestMultipartUpload(t *testing.T) {
	endpoint := os.Getenv("S3_QUAL_ENDPOINT")
	if endpoint == "" {
		t.Skip("S3_QUAL_ENDPOINT not set")
	}
	providercheck.RequireLoopback(t, endpoint)
	ctx := context.Background()
	cfg := Config{Region: "us-east-1", Bucket: "multipart-" + uuid.NewString(), Endpoint: endpoint, UsePathStyle: true,
		AccessKeyID: os.Getenv("S3_QUAL_ACCESS_KEY"), SecretAccessKey: os.Getenv("S3_QUAL_SECRET_KEY"), AllowPrivateEndpoint: true}
	p := New(cfg)
	if _, err := p.client.CreateBucket(ctx, &awss3.CreateBucketInput{Bucket: aws.String(cfg.Bucket)}); err != nil {
		t.Fatal(err)
	}
	data := make([]byte, multipartThreshold+partSize/2)
	for i := range data {
		data[i] = byte(i*31 + i>>11)
	}
	upload := func(size int64) (*storageprovider.UploadResult, error) {
		// io.MultiReader hides Seek, as the service's checksum tee does.
		return p.Upload(ctx, storageprovider.UploadRequest{FileName: "big.bin", Folder: uuid.NewString(),
			MimeType: "video/x-matroska", Size: size, Body: io.MultiReader(bytes.NewReader(data))})
	}
	result, err := upload(int64(len(data)))
	if err != nil || result.Bytes != int64(len(data)) {
		t.Fatal(result, err)
	}
	body, err := p.Open(ctx, result.ProviderID)
	if err != nil {
		t.Fatal(err)
	}
	defer body.Close()
	h := sha256.New()
	if _, err := io.Copy(h, body); err != nil {
		t.Fatal(err)
	}
	if want := sha256.Sum256(data); !bytes.Equal(h.Sum(nil), want[:]) {
		t.Fatal("stored object differs")
	}
	if _, err := upload(int64(len(data)) + 1); err == nil {
		t.Fatal("a short body was accepted")
	}
}
