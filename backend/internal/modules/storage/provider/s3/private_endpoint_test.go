package s3

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	storageprovider "superso.io/core/internal/modules/storage/provider"
)

// TestTenantEndpointCannotReachPrivateAddress is the local form of Storage
// acceptance check 10: a project-supplied endpoint that points at the API
// host's own network is refused unless the operator sets
// STORAGE_S3_ALLOW_PRIVATE_ENDPOINTS (AllowPrivateEndpoint). The refusal must
// happen before any byte reaches the internal service.
func TestTenantEndpointCannotReachPrivateAddress(t *testing.T) {
	var hits atomic.Int64
	internal := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits.Add(1)
		w.Header().Set("ETag", `"x"`)
		w.WriteHeader(http.StatusOK)
	}))
	defer internal.Close()
	port := internal.URL[strings.LastIndex(internal.URL, ":"):]

	upload := func(endpoint string, allow bool) error {
		p := New(Config{Region: "superso-vds", Bucket: "b", AccessKeyID: "AKIDEXAMPLE", SecretAccessKey: "example-secret",
			Endpoint: endpoint, UsePathStyle: true, AllowPrivateEndpoint: allow})
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		_, err := p.Upload(ctx, storageprovider.UploadRequest{FileName: "probe.txt", Folder: "f", MimeType: "text/plain",
			Size: 2, Body: strings.NewReader("ok")})
		return err
	}

	for _, endpoint := range []string{internal.URL, "http://localhost" + port} {
		if err := upload(endpoint, false); err == nil || !strings.Contains(err.Error(), "non-public address") {
			t.Fatalf("%s: tenant endpoint was not refused as private (err=%v)", endpoint, err)
		}
	}
	if n := hits.Load(); n != 0 {
		t.Fatalf("internal service received %d request(s) without operator opt-in", n)
	}

	// Control: the same request reaches the server once the operator opts in,
	// so the refusal above is the guard and not an unrelated failure.
	if err := upload(internal.URL, true); err != nil {
		t.Fatalf("operator opt-in should allow the loopback endpoint: %v", err)
	}
	if hits.Load() == 0 {
		t.Fatal("opt-in request never reached the server")
	}
}
