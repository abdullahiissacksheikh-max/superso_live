package tests

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"net/http/httputil"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/google/uuid"
	"superso.io/core/internal/modules/media/model"
	mediaService "superso.io/core/internal/modules/media/service"
	storagedto "superso.io/core/internal/modules/storage/dto"
	storageservice "superso.io/core/internal/modules/storage/service"
)

func TestMediaDashboard(t *testing.T) {
	if os.Getenv("MEDIA_TEST_CLIENTS") != "1" {
		t.Skip("run local/qualify-final-media.py with Chrome and frontend dependencies")
	}
	chrome := "/Applications/Google Chrome.app/Contents/MacOS/Google Chrome"
	for _, name := range []string{"chrome-headless-shell", "chromium", "google-chrome", "chromium-browser"} {
		if path, err := exec.LookPath(name); err == nil {
			chrome = path
			break
		}
	}
	ctx, cancel := context.WithTimeout(context.Background(), 55*time.Second)
	defer cancel()
	dir := t.TempDir()
	build := exec.CommandContext(ctx, "node", "tests/media/build.mjs", dir)
	build.Dir = "../../../../../frontend"
	build.Env = []string{"HOME=" + t.TempDir(), "PATH=" + os.Getenv("PATH")}
	if err := build.Run(); err != nil {
		t.Fatal("dashboard build", err)
	}
	e := getEnv(t)
	a := newTenant(t, e)
	host := newUser(t, e, a, "host")
	sess := createLiveSession(t, e, a, host, nil)
	j := mustJoin(t, e, a, sess.ID, host, nil)
	root := t.TempDir()
	t.Setenv("STORAGE_LOCAL_ROOT", root)
	files := storageservice.NewStorageServices(e.db)
	if _, err := files.UpsertProviderConfig(ctx, a.ProjectID, storagedto.UpsertProviderConfigRequest{Provider: "local", IsEnabled: true, IsDefault: true, Config: map[string]any{"base_path": root, "base_url": "http://unused.invalid"}}); err != nil {
		t.Fatal(err)
	}
	e.svcs.SetRecordingStorage(mediaService.NewMediaStorageIntegration(files))
	if _, err := e.svcs.SetConsent(ctx, sess.ID, a.ProjectID, &j.Participant.ID, &host.ID, model.ConsentGranted, []byte(`["audio"]`)); err != nil {
		t.Fatal(err)
	}
	if _, _, err := e.svcs.CreateRtmpSource(ctx, sess.ID, a.ProjectID, "qa-source"); err != nil {
		t.Fatal(err)
	}
	if _, err := e.svcs.RequestAIJob(ctx, sess.ID, a.ProjectID, "summary", ""); err != nil {
		t.Fatal(err)
	}
	if _, err := e.svcs.DialOut(ctx, sess.ID, a.ProjectID, "+12025550123", "", "internal"); err != nil {
		t.Fatal(err)
	}
	audio := filepath.Join(dir, "a.ogg")
	if err := exec.CommandContext(ctx, "ffmpeg", "-loglevel", "error", "-f", "lavfi", "-i", "sine=frequency=440:sample_rate=48000", "-t", "20", "-c:a", "libopus", "-page_duration", "20000", audio).Run(); err != nil {
		t.Fatal(err)
	}
	pub := dialSignal(t, e, a, sess.ID, "publisher", j.Token)
	publishEncoded(t, pub, "", audio)

	// Inject the synthetic admin token only on this fixture's server-side hop.
	target, _ := url.Parse(e.base)
	proxy := httputil.NewSingleHostReverseProxy(target)
	// Real stop succeeds but its acknowledgement is lost. The UI must
	// reconcile actual state without hiding the command failure.
	proxy.ModifyResponse = func(r *http.Response) error {
		if r.StatusCode == 200 && strings.HasSuffix(r.Request.URL.Path, "/recording/stop") {
			_ = r.Body.Close()
			r.StatusCode = 502
			r.Header.Del("Content-Length")
			r.ContentLength = -1
			r.Body = io.NopCloser(strings.NewReader(`{"success":false,"error":{"message":"Lost acknowledgement"}}`))
		}
		return nil
	}
	prefix := adm(a, "/sessions/%s/", sess.ID)
	done := make(chan string, 1)
	nonce := "/" + uuid.NewString()
	srv := httptest.NewUnstartedServer(nil)
	addr := srv.Listener.Addr().String()
	srv.Config.Handler = http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Host != addr {
			http.NotFound(w, r)
			return
		}
		if r.URL.Path == nonce {
			http.SetCookie(w, &http.Cookie{Name: "qa", Value: nonce[1:], HttpOnly: true, SameSite: http.SameSiteStrictMode, Path: "/"})
			w.Header().Set("Content-Type", "text/html")
			fmt.Fprint(w, `<div id="root"></div><script>window.onerror=()=>fetch('/done/E',{method:'POST'})</script><script src="/qa.js"></script>`)
			return
		}
		if c, err := r.Cookie("qa"); err != nil || c.Value != nonce[1:] || r.Header.Get("Sec-Fetch-Site") != "same-origin" {
			http.NotFound(w, r)
			return
		}
		switch {
		case r.URL.Path == "/qa.js":
			http.ServeFile(w, r, filepath.Join(dir, "qa.js"))
		case strings.HasPrefix(r.URL.Path, "/done/") && r.Method == "POST":
			select {
			case done <- strings.TrimPrefix(r.URL.Path, "/done/"):
			default:
			}
		case strings.HasPrefix(r.URL.Path, prefix) && !strings.Contains(r.URL.Path, ".."):
			r.Header.Del("Cookie")
			r.Header.Set("Authorization", "Bearer "+a.AdminJWT)
			proxy.ServeHTTP(w, r)
		default:
			http.NotFound(w, r)
		}
	})
	srv.Start()
	defer srv.Close()
	cmd := exec.CommandContext(ctx, chrome, "--headless=new", "--use-mock-keychain", "--no-default-browser-check", "--user-data-dir="+t.TempDir(), "--disable-background-networking", "--no-first-run", "--disable-sync", "--disable-component-update", "--disable-extensions", "--host-resolver-rules=MAP * ~NOTFOUND, EXCLUDE 127.0.0.1", srv.URL+nonce+"#"+a.ProjectID.String()+"/"+sess.ID.String())
	cmd.Env = build.Env
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	exited := make(chan error, 1)
	go func() { exited <- cmd.Wait() }()
	defer func() {
		_ = cmd.Process.Signal(syscall.SIGTERM)
		select {
		case <-exited:
		case <-time.After(5 * time.Second):
			cancel()
			<-exited
		}
	}()

	select {
	case err := <-exited:
		exited <- err
		t.Fatalf("browser exited early %v", err)
	case result := <-done:
		if result != "0" {
			t.Fatalf("browser failed at step %.1s", result)
		}
	case <-ctx.Done():
		t.Fatal("dashboard did not report")
	}
}
