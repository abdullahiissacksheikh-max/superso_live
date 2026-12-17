package tests

// End-to-end qualification of the Storage Engine and recording playback over
// real HTTP routes, the compiled media worker and FFmpeg.
//
// The "local" provider runs whenever MEDIA_TEST_DATABASE_URL is set. The "s3"
// provider additionally needs a disposable S3-compatible server:
//
//	S3_QUAL_ENDPOINT, S3_QUAL_ACCESS_KEY, S3_QUAL_SECRET_KEY

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"io"
	"mime/multipart"
	"net"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"superso.io/core/internal/schemacatalog"
	"superso.io/core/internal/testsupport"
	"superso.io/core/internal/testsupport/providercheck"
	"sync"
	"syscall"
	"testing"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/credentials"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"superso.io/core/internal/authz"
	"superso.io/core/internal/migrations"
	apiKeyRepository "superso.io/core/internal/modules/apikey/repository"
	"superso.io/core/internal/modules/media/model"
	mediaService "superso.io/core/internal/modules/media/service"
	storagedto "superso.io/core/internal/modules/storage/dto"
	sdkStorageRoutes "superso.io/core/internal/modules/storage/sdk/routes"
	storageservice "superso.io/core/internal/modules/storage/service"
)

type storageQual struct {
	workerDSN string
	t         *testing.T
	e         *env
	svcs      *storageservice.StorageServices
	base      string
	provider  string
	config    map[string]any
	// objects counts stored objects in the backing store.
	objects func() int
}

type qualTenant struct {
	*tenant
	serverKey string
}

func TestStorageDeliveryQualification(t *testing.T) {
	if os.Getenv("MEDIA_TEST_DATABASE_URL") == "" {
		t.Skip("MEDIA_TEST_DATABASE_URL not set")
	}
	// Keep global failure monitoring on the shared test harness. The process
	// qualification gets its own Unix-only cluster with a real restricted role.
	original := getEnv(t)
	prior := authz.Default()
	// Start PostgreSQL as a direct child. This works under the loopback
	// sandbox without requiring system-wide process inspection or new TCP ports.
	socket, err := os.MkdirTemp("/tmp", "media-worker-pg-")
	if err != nil {
		t.Fatal("private cluster directory")
	}
	data := filepath.Join(socket, "data")
	clean := []string{"PATH=" + os.Getenv("PATH"), "LC_ALL=C", "HOME=" + socket, "TMPDIR=" + socket}
	initdb := exec.Command("initdb", "-D", data, "--no-locale", "-E", "UTF8", "-U", "postgres", "-A", "trust")
	initdb.Env = clean
	if initdb.Run() != nil {
		os.RemoveAll(socket)
		t.Fatal("private initdb")
	}
	server := exec.Command("postgres", "-D", data, "-k", socket, "-c", "listen_addresses=")
	server.Env = clean
	if server.Start() != nil {
		os.RemoveAll(socket)
		t.Fatal("private postgres startup")
	}
	done := make(chan error, 1)
	go func() { done <- server.Wait() }()
	t.Cleanup(func() {
		_ = server.Process.Signal(syscall.SIGINT)
		select {
		case e := <-done:
			if e != nil {
				t.Error("private cluster exited unexpectedly")
				return
			}
		case <-time.After(20 * time.Second):
			_ = server.Process.Kill()
			<-done
			t.Error("private cluster did not drain")
			return
		}
		if os.RemoveAll(socket) != nil {
			t.Error("private cluster cleanup")
		}
	})
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	for {
		create := exec.CommandContext(ctx, "createdb", "-U", "postgres", "-h", socket, "-p", "5432", "superso_development")
		create.Env = clean
		if create.Run() == nil {
			break
		}
		if ctx.Err() != nil {
			t.Fatal("private fixture creation")
		}
		time.Sleep(50 * time.Millisecond)
	}
	dsn := func(user string) string {
		return "postgresql:///superso_development?" + url.Values{"host": {socket}, "user": {user}, "port": {"5432"}, "password": {"fixture"}, "sslmode": {"disable"}}.Encode()
	}
	e, err := setupEnv(dsn("postgres"))
	if err != nil {
		t.Fatal("private media environment")
	}
	t.Cleanup(func() {
		e.svcs.BeginShutdown()
		e.app.Shutdown()
		e.db.Close()
		authz.SetDefault(prior)
		testsupport.ConfigureDashboardAuth(original.db)
	})
	r := migrations.Release{Stage: "development", Revision: strings.Repeat("a", 40), BinarySHA256: strings.Repeat("b", 64),
		Target: func(ctx context.Context, c *sql.Conn) error {
			var ok bool
			if c.QueryRowContext(ctx, `SELECT inet_server_addr() IS NULL AND current_setting('unix_socket_directories')=$1 AND current_database()='superso_development'`, socket).Scan(&ok) != nil || !ok {
				return migrations.ErrLedger
			}
			return nil
		}, Approve: func(migrations.Plan) error { return nil }}
	if _, err := migrations.Migrate(context.Background(), e.db.DB, schemacatalog.For(false), r); err != nil {
		t.Fatal(err)
	}
	if _, err := e.db.Exec(`CREATE ROLE superso_dev_media LOGIN;
 GRANT USAGE ON SCHEMA public TO superso_dev_media;
 GRANT SELECT ON schema_migrations,storage_provider_configs TO superso_dev_media;
 GRANT SELECT,UPDATE ON live_processing_jobs TO superso_dev_media;
 GRANT INSERT,SELECT ON media_worker_events TO superso_dev_media;
 GRANT USAGE ON SEQUENCE media_worker_events_seq_seq TO superso_dev_media;
 GRANT SELECT,INSERT,UPDATE,DELETE ON storage_buckets,storage_files,storage_uploads,storage_upload_intents,storage_usage,storage_activity_logs TO superso_dev_media`); err != nil {
		t.Fatal("worker grants")
	}
	workerDSN := dsn("superso_dev_media")
	authz.SetDefault(&authz.Checker{Store: authz.NewStore(e.db)})
	svcs := storageservice.NewStorageServices(e.db)
	e.svcs.SetRecordingStorage(mediaService.NewMediaStorageIntegration(svcs))

	app := fiber.New(fiber.Config{DisableStartupMessage: true})
	sdkStorageRoutes.RegisterSDKStorageRoutes(app, svcs, apiKeyRepository.NewAPIKeyRepository(e.db), testJWTSecret)
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("fixture operation failed (%T)", err)
	}
	go func() { _ = app.Listener(ln) }()
	t.Cleanup(func() { _ = app.Shutdown() })
	base := "http://" + ln.Addr().String()

	t.Run("local", func(t *testing.T) {
		dir := t.TempDir()
		t.Setenv("STORAGE_LOCAL_ROOT", dir)
		q := &storageQual{workerDSN: workerDSN, t: t, e: e, svcs: svcs, base: base, provider: "local",
			config: map[string]any{"base_path": dir, "base_url": "http://unused.invalid"}}
		q.objects = func() int {
			n := 0
			_ = filepath.WalkDir(dir, func(_ string, d os.DirEntry, err error) error {
				if err == nil && !d.IsDir() {
					n++
				}
				return nil
			})
			return n
		}
		q.run()
	})

	t.Run("s3", func(t *testing.T) {
		endpoint := os.Getenv("S3_QUAL_ENDPOINT")
		if endpoint == "" {
			t.Skip("S3_QUAL_ENDPOINT not set")
		}
		providercheck.RequireLoopback(t, endpoint)
		t.Setenv("STORAGE_S3_ALLOW_PRIVATE_ENDPOINTS", "true") // disposable loopback server
		access, secret := os.Getenv("S3_QUAL_ACCESS_KEY"), os.Getenv("S3_QUAL_SECRET_KEY")
		client := s3.New(s3.Options{Region: "us-east-1", BaseEndpoint: aws.String(endpoint), UsePathStyle: true,
			Credentials: credentials.NewStaticCredentialsProvider(access, secret, "")})
		// One physical bucket shared by every project, as a platform would.
		bucket := "qual-" + uuid.NewString()
		if _, err := client.CreateBucket(context.Background(), &s3.CreateBucketInput{Bucket: &bucket}); err != nil {
			t.Fatalf("create physical bucket: %T", err)
		}
		q := &storageQual{workerDSN: workerDSN, t: t, e: e, svcs: svcs, base: base, provider: "s3", config: map[string]any{
			"region": "us-east-1", "bucket": bucket, "access_key_id": access, "secret_access_key": secret,
			"endpoint": endpoint, "use_path_style": true}}
		q.objects = func() int {
			n := 0
			pages := s3.NewListObjectsV2Paginator(client, &s3.ListObjectsV2Input{Bucket: &bucket})
			for pages.HasMorePages() {
				page, err := pages.NextPage(context.Background())
				if err != nil {
					t.Fatalf("list objects: %T", err)
				}
				n += len(page.Contents)
			}
			return n
		}
		q.run()
	})
}

func (q *storageQual) newTenant() *qualTenant {
	q.t.Helper()
	tn := &qualTenant{tenant: newTenant(q.t, q.e)}
	tn.serverKey = insertKey(q.t, q.e, tn.tenant, `["read","write","delete"]`)
	mustExec(q.t, q.e, `UPDATE api_keys SET trusted_server=TRUE WHERE project_id=$1 AND key_prefix=$2`, tn.ProjectID, tn.serverKey[:12])
	q.configure(tn, q.config)
	return tn
}

func (q *storageQual) configure(tn *qualTenant, config map[string]any) {
	q.t.Helper()
	if _, err := q.svcs.UpsertProviderConfig(context.Background(), tn.ProjectID, storagedto.UpsertProviderConfigRequest{
		Provider: q.provider, IsEnabled: true, IsDefault: true, Config: config}); err != nil {
		q.t.Fatalf("configure provider: %T", err)
	}
}

func (q *storageQual) bucket(tn *qualTenant, name string, quota int64) uuid.UUID {
	q.t.Helper()
	req := storagedto.CreateBucketRequest{Name: name, Visibility: "private", Provider: q.provider}
	if quota > 0 {
		req.QuotaBytes = &quota
	}
	b, err := q.svcs.CreateBucket(context.Background(), tn.ProjectID, req)
	if err != nil {
		q.t.Fatalf("create bucket: %T", err)
	}
	return b.ID
}

var noRedirect = &http.Client{Timeout: 20 * time.Second,
	CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}

func (q *storageQual) call(method, url, key, contentType string, body io.Reader) (int, http.Header, []byte) {
	hr, err := http.NewRequest(method, url, body)
	if err != nil {
		q.t.Errorf("delivery operation failed (%T)", err)
		return 0, nil, nil
	}
	if key != "" {
		hr.Header.Set("x-api-key", key)
	}
	if contentType != "" {
		hr.Header.Set("Content-Type", contentType)
	}
	res, err := noRedirect.Do(hr)
	if err != nil {
		q.t.Errorf("delivery operation failed (%T)", err)
		return 0, nil, nil
	}
	defer res.Body.Close()
	data, err := io.ReadAll(res.Body)
	if err != nil {
		q.t.Errorf("delivery operation failed (%T)", err)
	}
	return res.StatusCode, res.Header, data
}

// fetch follows one redirect the way a browser would, without API credentials.
func (q *storageQual) fetch(url string) (int, []byte) {
	status, header, data := q.call("GET", url, "", "", nil)
	if status == http.StatusFound {
		status, _, data = q.call("GET", header.Get("Location"), "", "", nil)
	}
	return status, data
}

func (q *storageQual) upload(tn *qualTenant, bucket uuid.UUID, folder, name string, content []byte) (int, uuid.UUID) {
	var body bytes.Buffer
	w := multipart.NewWriter(&body)
	_ = w.WriteField("bucket_id", bucket.String())
	_ = w.WriteField("path", folder)
	part, err := w.CreateFormFile("file", name)
	if err != nil {
		q.t.Errorf("delivery operation failed (%T)", err)
		return 0, uuid.Nil
	}
	_, _ = part.Write(content)
	_ = w.Close()
	status, _, data := q.call("POST", q.base+"/v1/storage/files/upload", tn.serverKey, w.FormDataContentType(), &body)
	var out struct {
		Data struct{ ID uuid.UUID } `json:"data"`
	}
	_ = json.Unmarshal(data, &out)
	return status, out.Data.ID
}

func (q *storageQual) token(tn *qualTenant, file uuid.UUID, body string) (int, string, uuid.UUID) {
	status, _, data := q.call("POST", q.base+"/v1/storage/files/"+file.String()+"/tokens", tn.serverKey,
		"application/json", strings.NewReader(body))
	var out struct {
		Data storagedto.AccessTokenResponse `json:"data"`
	}
	_ = json.Unmarshal(data, &out)
	return status, out.Data.SignedURL, out.Data.ID
}

func (q *storageQual) used(bucket uuid.UUID) (bytesUsed, files int64) {
	if err := q.e.db.QueryRow(`SELECT used_bytes, file_count FROM storage_buckets WHERE id=$1`, bucket).Scan(&bytesUsed, &files); err != nil {
		q.t.Fatalf("fixture operation failed (%T)", err)
	}
	return
}

func (q *storageQual) run() {
	t := q.t
	a, b := q.newTenant(), q.newTenant()
	bucketA, bucketB := q.bucket(a, "docs", 0), q.bucket(b, "docs", 0)
	content := []byte("project A confidential payload")

	status, fileA := q.upload(a, bucketA, "reports/2026", "same.txt", content)
	if status != http.StatusCreated {
		t.Fatalf("upload: %d", status)
	}
	if used, files := q.used(bucketA); used != int64(len(content)) || files != 1 {
		t.Errorf("usage after upload = %d bytes/%d files", used, files)
	}

	// Signed delivery.
	status, link, tokenID := q.token(a, fileA, `{"expires_in":120}`)
	if status != http.StatusCreated || !strings.HasPrefix(link, q.base+"/v1/storage/files/download?token=") {
		t.Fatalf("create token: %d (%d bytes)", status, len(link))
	}
	if status, data := q.fetch(link); status != http.StatusOK || !bytes.Equal(data, content) {
		t.Fatalf("signed download: %d (%d bytes)", status, len(data))
	}
	if status, _ := q.fetch(link + "x"); status != http.StatusNotFound {
		t.Errorf("altered token: %d", status)
	}
	if status, _, _ := q.call("DELETE", q.base+"/v1/storage/files/"+fileA.String(), "", "", nil); status != http.StatusUnauthorized {
		t.Errorf("delete without key: %d", status)
	}
	if err := q.svcs.RevokeAccessToken(context.Background(), tokenID, a.ProjectID); err != nil {
		t.Fatalf("fixture operation failed (%T)", err)
	}
	if status, _ := q.fetch(link); status != http.StatusNotFound {
		t.Errorf("revoked token: %d", status)
	}
	if _, denied, _ := q.token(a, fileA, `{"ip_whitelist":["203.0.113.9"]}`); true {
		if status, _ := q.fetch(denied); status != http.StatusNotFound {
			t.Errorf("token for another IP: %d", status)
		}
	}

	// Download limits hold under concurrency.
	_, limited, _ := q.token(a, fileA, `{"max_downloads":3}`)
	var wg sync.WaitGroup
	var mu sync.Mutex
	succeeded := 0
	for range 12 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if status, _ := q.fetch(limited); status == http.StatusOK {
				mu.Lock()
				succeeded++
				mu.Unlock()
			}
		}()
	}
	wg.Wait()
	if succeeded != 3 {
		t.Errorf("max_downloads=3 allowed %d concurrent downloads", succeeded)
	}

	// Expiry applies to the token and to the provider URL it handed out.
	_, short, _ := q.token(a, fileA, `{"expires_in":3}`)
	_, header, _ := q.call("GET", short, "", "", nil)
	time.Sleep(4 * time.Second)
	if status, _ := q.fetch(short); status != http.StatusNotFound {
		t.Errorf("expired token: %d", status)
	}
	if q.provider == "s3" {
		signed := header.Get("Location")
		if signed == "" {
			t.Fatal("s3 download did not redirect")
		}
		if status, _, _ := q.call("GET", signed, "", "", nil); status != http.StatusForbidden {
			t.Errorf("expired presigned URL: %d", status)
		}
		unsigned := strings.SplitN(signed, "?", 2)[0]
		if status, _, _ := q.call("GET", unsigned, "", "", nil); status != http.StatusForbidden {
			t.Errorf("unsigned object URL: %d", status)
		}
	}

	// Minting needs storage.manage: an ordinary write key is refused.
	if status, _, _ := q.call("POST", q.base+"/v1/storage/files/"+fileA.String()+"/tokens", a.WriteKey,
		"application/json", strings.NewReader(`{}`)); status != http.StatusForbidden && status != http.StatusUnauthorized {
		t.Errorf("ordinary write key minted a token: %d", status)
	}
	_, once, _ := q.token(a, fileA, `{"max_downloads":1}`)
	if status, _, _ := q.call("HEAD", once, "", "", nil); status != http.StatusMethodNotAllowed {
		t.Errorf("HEAD on a download link: %d", status)
	}
	if status, _ := q.fetch(once); status != http.StatusOK {
		t.Errorf("HEAD consumed the only download: %d", status)
	}

	// Cross-project isolation.
	if status, _, _ := q.call("GET", q.base+"/v1/storage/files/"+fileA.String(), b.serverKey, "", nil); status != http.StatusNotFound {
		t.Errorf("B read A's metadata: %d", status)
	}
	if status, _, _ := q.token(b, fileA, `{}`); status != http.StatusNotFound {
		t.Errorf("B minted a token for A's file: %d", status)
	}
	if status, _, _ := q.call("DELETE", q.base+"/v1/storage/files/"+fileA.String(), b.serverKey, "", nil); status != http.StatusNotFound {
		t.Errorf("B deleted A's file: %d", status)
	}
	if status, _ := q.upload(b, bucketA, "/", "x.txt", content); status != http.StatusNotFound {
		t.Errorf("B uploaded into A's bucket: %d", status)
	}

	// Equal names never overwrite, within or across projects.
	other := []byte("project B different payload")
	_, fileB := q.upload(b, bucketB, "reports/2026", "same.txt", other)
	_, fileA2 := q.upload(a, bucketA, "reports/2026", "same.txt", []byte("second version"))
	for _, c := range []struct {
		tn   *qualTenant
		file uuid.UUID
		want []byte
	}{{a, fileA, content}, {b, fileB, other}, {a, fileA2, []byte("second version")}} {
		_, url, _ := q.token(c.tn, c.file, `{}`)
		if _, data := q.fetch(url); !bytes.Equal(data, c.want) {
			t.Errorf("same-named object was overwritten: got %q want %q", data, c.want)
		}
	}

	// Traversal is refused and nothing is stored.
	before := q.objects()
	for _, folder := range []string{"../../escape", "a/../../b", `..\..\x`} {
		if status, _ := q.upload(a, bucketA, folder, "evil.txt", content); status != http.StatusBadRequest {
			t.Errorf("traversal path %q: %d", folder, status)
		}
	}
	if q.objects() != before {
		t.Error("traversal upload stored an object")
	}

	// Quota, sequential and concurrent.
	limitedBucket := q.bucket(a, "small", 100)
	payload := bytes.Repeat([]byte("q"), 30)
	accepted := 0
	for range 10 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if status, _ := q.upload(a, limitedBucket, "/", "q.bin", payload); status == http.StatusCreated {
				mu.Lock()
				accepted++
				mu.Unlock()
			}
		}()
	}
	wg.Wait()
	if used, files := q.used(limitedBucket); accepted != 3 || used != 90 || files != 3 {
		t.Errorf("concurrent quota: accepted %d, used %d, files %d", accepted, used, files)
	}

	// Tenant configuration cannot leave the operator's limits.
	if q.provider == "local" {
		if _, err := q.svcs.UpsertProviderConfig(context.Background(), a.ProjectID, storagedto.UpsertProviderConfigRequest{
			Provider: q.provider, IsEnabled: true, IsDefault: true, Config: map[string]any{"base_path": "/", "base_url": "http://unused.invalid"}}); err == nil || !strings.Contains(err.Error(), "storage destination still has objects") {
			t.Fatalf("live destination change: %T", err)
		}
		empty := q.newTenant()
		emptyBucket := q.bucket(empty, "empty", 10000)
		q.configure(empty, map[string]any{"base_path": "/", "base_url": "http://unused.invalid"})
		if status, _ := q.upload(empty, emptyBucket, "/", "host.txt", content); status == http.StatusCreated {
			t.Error("tenant chose a local base_path outside STORAGE_LOCAL_ROOT")
		}
	} else {
		t.Setenv("STORAGE_S3_ALLOW_PRIVATE_ENDPOINTS", "")
		if status, _ := q.upload(a, bucketA, "/", "ssrf.txt", content); status == http.StatusCreated {
			t.Error("tenant endpoint reached a private address without operator opt-in")
		}
		t.Setenv("STORAGE_S3_ALLOW_PRIVATE_ENDPOINTS", "true")
	}
	q.configure(a, q.config)

	// Provider failure leaves no usage or record behind, and recovers.
	broken := map[string]any{}
	for k, v := range q.config {
		broken[k] = v
	}
	if q.provider == "s3" {
		broken["secret_access_key"] = "wrong-secret-for-failure-drill"
	} else {
		blocker := filepath.Join(t.TempDir(), "not-a-directory")
		if err := os.WriteFile(blocker, nil, 0o600); err != nil {
			t.Fatalf("fixture operation failed (%T)", err)
		}
		broken["base_path"] = blocker
	}
	failureOwner, failureBucket := a, bucketA
	if q.provider == "local" {
		failureOwner = q.newTenant()
		failureBucket = q.bucket(failureOwner, "outage", 10000)
	}
	usedBefore, filesBefore := q.used(failureBucket)
	q.configure(failureOwner, broken)
	if status, _ := q.upload(failureOwner, failureBucket, "/", "fail.txt", content); status == http.StatusCreated {
		t.Error("upload succeeded against a broken provider")
	}
	if used, files := q.used(failureBucket); used != usedBefore || files != filesBefore {
		t.Errorf("failed upload changed usage: %d/%d -> %d/%d", usedBefore, filesBefore, used, files)
	}
	if q.provider == "s3" {
		if err := q.svcs.DeleteFile(context.Background(), fileA2, a.ProjectID, nil); err == nil {
			t.Error("delete reported success while the provider refused it")
		} else if _, err := q.svcs.GetFile(context.Background(), fileA2, a.ProjectID); err != nil {
			t.Error("record was lost although the object was not deleted")
		}
	}
	q.configure(failureOwner, q.config)
	if status, _ := q.upload(failureOwner, failureBucket, "/", "recovered.txt", content); status != http.StatusCreated {
		t.Errorf("upload after recovery: %d", status)
	}

	// Deletion removes the object, the usage and the access.
	_, gone, _ := q.token(a, fileA, `{}`)
	before = q.objects()
	usedBefore, _ = q.used(bucketA)
	if status, _, _ := q.call("DELETE", q.base+"/v1/storage/files/"+fileA.String(), a.serverKey, "", nil); status != http.StatusOK {
		t.Fatalf("delete: %d", status)
	}
	if q.objects() != before-1 {
		t.Errorf("object count after delete: %d, want %d", q.objects(), before-1)
	}
	if used, _ := q.used(bucketA); used != usedBefore-int64(len(content)) {
		t.Errorf("usage after delete: %d", used)
	}
	if status, _ := q.fetch(gone); status != http.StatusNotFound {
		t.Errorf("download after delete: %d", status)
	}

	q.recordingPlayback(a, b)
}

func (q *storageQual) recordingPlayback(a, b *qualTenant) {
	t := q.t
	ctx := context.Background()
	ffmpeg, err := exec.LookPath("ffmpeg")
	if err != nil {
		t.Fatal("ffmpeg is required for playback qualification")
	}
	work := t.TempDir()
	worker := filepath.Join(work, "media-worker")
	gomod, err := exec.Command("go", "env", "GOMOD").Output()
	if err != nil {
		t.Fatalf("fixture operation failed (%T)", err)
	}
	build := exec.Command("go", "build", "-o", worker, "./cmd/media-worker/")
	build.Dir = filepath.Dir(strings.TrimSpace(string(gomod)))
	if out, err := build.CombinedOutput(); err != nil {
		t.Fatalf("build worker: %v (%d bytes)", err, len(out))
	}
	projectDir := filepath.Join(work, "sources", a.ProjectID.String())
	if err := os.MkdirAll(projectDir, 0o700); err != nil {
		t.Fatalf("fixture operation failed (%T)", err)
	}
	source := filepath.Join(projectDir, "source.mp4")
	if out, err := exec.Command(ffmpeg, "-y", "-f", "lavfi", "-i", "testsrc=size=160x120:rate=10",
		"-f", "lavfi", "-i", "sine=frequency=440", "-t", "60", "-c:v", "libx264", "-preset", "ultrafast",
		"-g", "20", "-c:a", "aac", source).CombinedOutput(); err != nil {
		t.Fatalf("create source: %v (%d bytes)", err, len(out))
	}

	host := newUser(t, q.e, a.tenant, "Host")
	session := createLiveSession(t, q.e, a.tenant, host, nil)
	mustJoin(t, q.e, a.tenant, session.ID, host, nil)
	if _, err := q.e.svcs.SetConsent(ctx, session.ID, a.ProjectID, nil, nil, model.ConsentGranted, json.RawMessage(`["audio","video"]`)); err != nil {
		t.Fatalf("fixture operation failed (%T)", err)
	}
	job, err := q.e.svcs.CreateJob(ctx, &model.LiveProcessingJob{SessionID: session.ID, ProjectID: a.ProjectID,
		JobType: model.JobTypeRecordComposite, MaxRetries: 1,
		SourceRef: json.RawMessage(fmt.Sprintf(`{"type":"local_file","path":%q}`, source))})
	if err != nil {
		t.Fatalf("fixture operation failed (%T)", err)
	}
	run, cancel := context.WithTimeout(ctx, 60*time.Second)
	defer cancel()
	cmd := exec.CommandContext(run, worker)
	cmd.Env = []string{"PATH=" + os.Getenv("PATH"), "TMPDIR=" + work, "MEDIA_WORKER_POLL_MS=200",
		"MEDIA_WORKER_DATABASE_URL=" + q.workerDSN, "MEDIA_WORKER_ID=qualification-" + q.provider,
		"MEDIA_WORKER_SOURCE_ROOT=" + filepath.Join(work, "sources")}
	for _, name := range []string{"STORAGE_LOCAL_ROOT", "STORAGE_S3_ALLOW_PRIVATE_ENDPOINTS"} {
		cmd.Env = append(cmd.Env, name+"="+os.Getenv(name))
	}
	check := exec.CommandContext(run, worker, "--check")
	check.Env = cmd.Env
	if check.Run() != nil {
		t.Fatal("restricted media worker readiness")
	}
	var logs bytes.Buffer
	cmd.Stdout, cmd.Stderr = &logs, &logs
	if err := cmd.Start(); err != nil {
		t.Fatalf("fixture operation failed (%T)", err)
	}
	var result struct {
		StorageFileID uuid.UUID `json:"storage_file_id"`
		OutputRef     string    `json:"output_ref"`
	}
	for run.Err() == nil {
		j, err := q.e.svcs.ActiveRepository().GetJob(ctx, job.ID)
		if err == nil && j.State == model.JobStateDone {
			_ = json.Unmarshal(j.ResultRef, &result)
			break
		}
		time.Sleep(300 * time.Millisecond)
	}
	_ = cmd.Process.Signal(os.Interrupt)
	_ = cmd.Wait()
	if result.StorageFileID == uuid.Nil || result.OutputRef != "storage:"+result.StorageFileID.String() {
		t.Fatalf("recording was not stored through the Storage Engine (%d diagnostic bytes withheld)", logs.Len())
	}

	lease, err := q.e.svcs.IssueViewerLease(ctx, session.ID, a.ProjectID, nil, &job.ID, model.DeliveryHLS)
	if err != nil {
		t.Fatalf("fixture operation failed (%T)", err)
	}
	stream := q.e.base + "/v1/media/leases/" + lease.LeaseToken + "/stream"
	status, _, manifest := q.call("GET", stream, "", "", nil)
	segments := regexp.MustCompile(`(?m)^segments/[0-9a-f-]{36}$`).FindAllString(string(manifest), -1)
	if status != http.StatusOK || len(segments) < 2 || strings.Contains(string(manifest), "://") {
		t.Fatalf("playback manifest: %d (%d bytes)", status, len(manifest))
	}
	q.protocolClients(a, lease.LeaseToken)
	// A real player: decode every segment through the lease-gated routes.
	out, err := exec.Command(ffmpeg, "-v", "error", "-allowed_extensions", "ALL", "-extension_picky", "0",
		"-i", stream, "-f", "null", "-").CombinedOutput()
	if err != nil || len(bytes.TrimSpace(out)) != 0 {
		t.Fatalf("authorized playback failed: %v (%d diagnostic bytes withheld)", err, len(out))
	}
	segmentURL := strings.TrimSuffix(stream, "stream") + segments[0]
	if status, data := q.fetch(segmentURL); status != http.StatusOK || len(data) == 0 || data[0] != 0x47 {
		t.Errorf("segment access: %d, %d bytes", status, len(data))
	}

	// Who may obtain a lease on a recording through the API.
	outsider := newUser(t, q.e, a.tenant, "Outsider")
	leasePath := "/v1/media/sessions/" + session.ID.String() + "/leases"
	body := map[string]any{"job_id": job.ID}
	for _, c := range []struct {
		name, key, bearer string
		allowed           bool
	}{
		{"write key", a.WriteKey, "", false},
		{"non-participant", a.WriteKey, outsider.Token, false},
		{"participant", a.WriteKey, host.Token, true},
		{"trusted server", a.serverKey, "", true},
	} {
		res := do(t, q.e, req{Method: "POST", Path: leasePath, APIKey: c.key, Bearer: c.bearer, Body: body})
		if (res.Status == http.StatusCreated) != c.allowed {
			t.Errorf("%s recording lease: %d", c.name, res.Status)
		}
	}

	// Membership is rechecked: waiting cannot lease, and removal ends playback.
	res := do(t, q.e, req{Method: "POST", Path: leasePath, APIKey: a.WriteKey, Bearer: host.Token, Body: body})
	var member model.LiveViewerLease
	if err := json.Unmarshal(res.Data, &member); err != nil || member.LeaseToken == "" {
		t.Fatalf("participant lease: %d %v", res.Status, err)
	}
	memberStream := q.e.base + "/v1/media/leases/" + member.LeaseToken + "/stream"
	setStatus := func(status string) {
		mustExec(t, q.e, `UPDATE live_participants SET status=$1 WHERE session_id=$2 AND user_id=$3`, status, session.ID, host.ID)
	}
	if status, _ := q.fetch(memberStream); status != http.StatusOK {
		t.Errorf("member playback: %d", status)
	}
	setStatus("kicked")
	if status, _ := q.fetch(memberStream); status != http.StatusUnauthorized {
		t.Errorf("kicked participant still played: %d", status)
	}
	for _, state := range []string{"waiting", "left"} {
		setStatus(state)
		if status, _ := q.fetch(memberStream); status != http.StatusUnauthorized {
			t.Errorf("%s participant still played: %d", state, status)
		}
		if res := do(t, q.e, req{Method: "POST", Path: leasePath, APIKey: a.WriteKey, Bearer: host.Token, Body: body}); res.Status == http.StatusCreated {
			t.Errorf("%s participant obtained a recording lease", state)
		}
	}
	setStatus("joined")

	// A lease cannot reach other files or another project's recording.
	docs := q.bucket(a, "private-docs", 0)
	_, secret := q.upload(a, docs, "/", "secret.txt", []byte("not part of the recording"))
	if status, _ := q.fetch(strings.TrimSuffix(stream, "stream") + "segments/" + secret.String()); status == http.StatusOK {
		t.Error("lease reached a file outside the recording")
	}
	hostB := newUser(t, q.e, b.tenant, "Other")
	sessionB := createLiveSession(t, q.e, b.tenant, hostB, nil)
	forged, err := q.e.svcs.IssueViewerLease(ctx, sessionB.ID, b.ProjectID, nil, &job.ID, model.DeliveryHLS)
	if err == nil {
		if status, _ := q.fetch(q.e.base + "/v1/media/leases/" + forged.LeaseToken + "/stream"); status == http.StatusOK {
			t.Error("project B played project A's recording")
		}
	}

	if err := q.e.svcs.RevokeViewerLease(ctx, lease.LeaseToken); err != nil {
		t.Fatalf("fixture operation failed (%T)", err)
	}
	for _, url := range []string{stream, segmentURL} {
		if status, _ := q.fetch(url); status != http.StatusUnauthorized {
			t.Errorf("revoked lease still served %d", status)
		}
	}

	// A recording that exceeds quota fails whole and releases what it took.
	c := q.newTenant()
	full := q.bucket(c, "media-recordings", 2000)
	dir := t.TempDir()
	seg1, seg2 := filepath.Join(dir, "a.ts"), filepath.Join(dir, "b.ts")
	playlist := filepath.Join(dir, "output.m3u8")
	for file, size := range map[string]int{seg1: 1500, seg2: 1500, playlist: 10} {
		if err := os.WriteFile(file, make([]byte, size), 0o600); err != nil {
			t.Fatalf("fixture operation failed (%T)", err)
		}
	}
	before := q.objects()
	if _, err := mediaService.NewMediaStorageIntegration(q.svcs).UploadHLSOutput(ctx, c.ProjectID, uuid.New(), dir, playlist, []string{seg1, seg2}); err == nil {
		t.Fatal("recording over quota was stored")
	}
	if used, files := q.used(full); used != 0 || files != 0 || q.objects() != before {
		t.Errorf("partial recording left behind: %d bytes, %d files, %d extra objects", used, files, q.objects()-before)
	}
}
