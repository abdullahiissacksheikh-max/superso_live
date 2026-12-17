package tests

import (
	"context"
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/http/httputil"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync/atomic"
	"syscall"
	"testing"
	"time"

	"github.com/google/uuid"
)

func TestBrowserSDKInterop(t *testing.T) {
	native := os.Getenv("MEDIA_NATIVE_INTEROP") == "1"
	if native && os.Getenv("MEDIA_BROWSER_INTEROP") != "1" {
		t.Fatal("native subscriber requires MEDIA_BROWSER_INTEROP=1")
	}
	if os.Getenv("MEDIA_BROWSER_INTEROP") == "1" && os.Getenv("MEDIA_TEST_DATABASE_URL") == "" {
		t.Fatal("browser interop requires a disposable MEDIA_TEST_DATABASE_URL")
	}
	if os.Getenv("MEDIA_BROWSER_INTEROP") != "1" {
		t.Skip("set MEDIA_BROWSER_INTEROP=1 with Chrome and frontend dependencies")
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
	build := exec.CommandContext(ctx, "node", "../backend/internal/modules/media/tests/browser/build.mjs", dir)
	build.Dir = "../../../../../frontend"
	build.Env = []string{"HOME=" + t.TempDir(), "PATH=" + os.Getenv("PATH")}
	if err := build.Run(); err != nil {
		t.Fatal("interop build", err)
	}
	e := getEnv(t)
	a := newTenant(t, e)

	key := insertKey(t, e, a, `["read","write"]`)
	host := newUser(t, e, a, "host")
	alice := newUser(t, e, a, "Alice")
	bob := newUser(t, e, a, "Bob")
	sess := createLiveSession(t, e, a, host, nil)
	mustJoin(t, e, a, sess.ID, host, nil)
	issuer := memberFixture(t)
	pair := regionalPair(t, e, sess.ID)
	var started atomic.Bool
	nativeDone := make(chan int, 1)
	fixture := map[string]string{"issuer": issuer, "project": a.ProjectID.String(), "session": sess.ID.String(), "key": key, "alice": alice.Token, "bob": bob.Token}
	var token string
	if native {
		token = newUser(t, e, a, "Dart").Token
		for _, kind := range []string{"audio", "video", "back-audio", "back-video"} {
			raw := make([]byte, 32)
			if _, err := rand.Read(raw); err != nil {
				t.Fatal("entropy")
			}
			fixture[kind] = base64.StdEncoding.EncodeToString(raw)
		}
	}
	target, err := url.Parse(pair.entry)
	if err != nil || target.Hostname() != "127.0.0.1" {
		t.Fatal("loopback required")
	}
	proxy := httputil.NewSingleHostReverseProxy(target)
	proxy.ModifyResponse = func(r *http.Response) error { t.Logf("interop status %d", r.StatusCode); return nil }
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
		if c, err := r.Cookie("qa"); err != nil || c.Value != nonce[1:] || (r.Header.Get("Sec-Fetch-Site") != "same-origin" && !(r.URL.Path == "/v1/media/signal" && r.Header.Get("Origin") == "http://"+addr)) {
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

		case r.URL.Path == "/fixture" && r.Method == "POST":
			w.Header().Set("Cache-Control", "no-store")
			json.NewEncoder(w).Encode(fixture)
		case native && r.URL.Path == "/native" && r.Method == "POST" && started.CompareAndSwap(false, true):
			var input struct {
				Sender uuid.UUID
				Pin    string
			}
			if json.NewDecoder(http.MaxBytesReader(w, r.Body, 512)).Decode(&input) != nil {
				w.WriteHeader(400)
				return
			}
			cfg := map[string]string{"sender": input.Sender.String(), "pin": input.Pin, "origin": pair.entry, "token": token}
			for _, k := range []string{"issuer", "project", "session", "key", "audio", "video", "back-audio", "back-video"} {
				cfg[k] = fixture[k]
			}
			ready := make(chan map[string]string, 1)
			go func() { nativeDone <- nativeSubscriber(ctx, cfg, ready) }()
			select {
			case peer := <-ready:
				w.Header().Set("Cache-Control", "no-store")
				json.NewEncoder(w).Encode(peer)
			case code := <-nativeDone:
				t.Logf("native join stage %d", code)
				w.WriteHeader(400)
			case <-ctx.Done():
				w.WriteHeader(408)
			}
		case strings.HasPrefix(r.URL.Path, "/v1/media/"):
			r.Header.Del("Cookie")
			proxy.ServeHTTP(w, r)
		default:
			http.NotFound(w, r)
		}
	})
	srv.Start()
	defer srv.Close()
	cmd := exec.CommandContext(ctx, chrome, "--headless=new", "--use-mock-keychain", "--no-default-browser-check", "--user-data-dir="+t.TempDir(), "--disable-background-networking", "--no-first-run", "--disable-sync", "--disable-component-update", "--disable-extensions", "--host-resolver-rules=MAP * ~NOTFOUND, EXCLUDE 127.0.0.1", "--autoplay-policy=no-user-gesture-required", "--allow-loopback-in-peer-connection", srv.URL+nonce)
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
		if result == "0" && native {
			select {
			case code := <-nativeDone:
				if code != 0 {
					t.Fatalf("native subscriber stage %d", code)
				}
				if pair.signal.Load() < 4 {
					t.Fatal("native handoff missing")
				}
				t.Log("Dart and Chrome verified signed peers and exchanged encrypted Opus and VP8 over both directions")
			case <-ctx.Done():
				t.Fatal("native subscriber timeout")
			}
		}
		if result == "0" && (pair.http.Load() < 2 || pair.signal.Load() < 2) {
			t.Fatal("required owner handoff missing")
		}
		if result != "0" {
			if native {
				select {
				case status := <-nativeDone:
					t.Logf("native status %d", status)
				default:
				}
			}
			t.Fatalf("browser failed at step %.3s", result)
		}
	case <-ctx.Done():
		t.Fatal("interop did not report")
	}
}
