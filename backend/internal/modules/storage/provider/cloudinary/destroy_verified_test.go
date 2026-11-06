package cloudinary

import (
	"context"
	"io"
	"net/http"
	"strings"
	"testing"
)

type fakeRT struct {
	status int
	body   string
	path   string
}

func (f *fakeRT) RoundTrip(r *http.Request) (*http.Response, error) {
	f.path = r.URL.Path
	return &http.Response{StatusCode: f.status, Body: io.NopCloser(strings.NewReader(f.body)), Header: http.Header{}}, nil
}

func provider(rt http.RoundTripper, signed bool) *Provider {
	cfg := Config{CloudName: "demo"}
	if signed {
		cfg.APIKey, cfg.APISecret = "k", "s"
	}
	return &Provider{cfg: cfg, client: &http.Client{Transport: rt}}
}

func TestDestroyVerifiedChecksResultAndResourceType(t *testing.T) {
	for _, c := range []struct {
		mime, wantType, body string
		status               int
		ok                   bool
	}{
		{"image/png", "image", `{"result":"ok"}`, 200, true},
		{"video/mp4", "video", `{"result":"ok"}`, 200, true},
		{"audio/mpeg", "video", `{"result":"not found"}`, 200, true},
		{"application/pdf", "raw", `{"result":"ok"}`, 200, true},
		{"image/png", "image", `{"result":"error"}`, 200, false},
		{"image/png", "image", `not json`, 200, false},
		{"image/png", "image", `{"error":{"message":"Invalid Signature"}}`, 401, false},
	} {
		rt := &fakeRT{status: c.status, body: c.body}
		err := provider(rt, true).DestroyVerified(context.Background(), "folder/x", c.mime)
		if (err == nil) != c.ok {
			t.Errorf("%s %s: err=%v", c.mime, c.body, err)
		}
		if !strings.HasSuffix(rt.path, "/demo/"+c.wantType+"/destroy") {
			t.Errorf("%s: path %s", c.mime, rt.path)
		}
	}
	if err := provider(&fakeRT{status: 200, body: `{"result":"ok"}`}, false).DestroyVerified(context.Background(), "x", "image/png"); err == nil {
		t.Error("unsigned credentials must fail")
	}
}
