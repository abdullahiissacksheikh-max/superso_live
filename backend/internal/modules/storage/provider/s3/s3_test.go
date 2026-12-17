package s3

import (
	"context"
	"io"
	"strings"
	"testing"
	"time"

	storageprovider "superso.io/core/internal/modules/storage/provider"
)

func TestIsConfigured(t *testing.T) {
	for _, tc := range []struct {
		name string
		cfg  Config
		want bool
	}{
		{"empty", Config{}, false},
		{"no_region", Config{Bucket: "b", AccessKeyID: "k", SecretAccessKey: "s"}, false},
		{"no_bucket", Config{Region: "eu-central-1", AccessKeyID: "k", SecretAccessKey: "s"}, false},
		{"no_key", Config{Region: "eu-central-1", Bucket: "b", SecretAccessKey: "s"}, false},
		{"complete", Config{Region: "eu-central-1", Bucket: "b", AccessKeyID: "k", SecretAccessKey: "s"}, true},
		{"with_endpoint", Config{Region: "auto", Bucket: "b", AccessKeyID: "k", SecretAccessKey: "s", Endpoint: "https://eu2.contabostorage.com"}, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			p := New(tc.cfg)
			if got := p.IsConfigured(); got != tc.want {
				t.Errorf("IsConfigured()=%v want %v", got, tc.want)
			}
		})
	}
}

func TestValidateConfig(t *testing.T) {
	p := New(Config{})
	if err := p.ValidateConfig(); err == nil {
		t.Error("empty config should fail validation")
	}
	p2 := New(Config{Region: "eu-central-1", Bucket: "b", AccessKeyID: "k", SecretAccessKey: "s"})
	if err := p2.ValidateConfig(); err != nil {
		t.Errorf("valid config failed: %v", err)
	}
}

func TestObjectKey(t *testing.T) {
	for _, tc := range []struct{ folder, name, want string }{
		{"", "file.ts", "file.ts"},
		{"hls/job-123", "seg0.ts", "hls/job-123/seg0.ts"},
		{"/hls/", "/seg0.ts", "hls/seg0.ts"},
		{"folder", "name", "folder/name"},
	} {
		got := objectKey(tc.folder, tc.name)
		if got != tc.want {
			t.Errorf("objectKey(%q,%q)=%q want %q", tc.folder, tc.name, got, tc.want)
		}
	}
}

func TestObjectURL(t *testing.T) {
	t.Run("aws_standard", func(t *testing.T) {
		p := New(Config{Region: "us-east-1", Bucket: "my-bucket", AccessKeyID: "k", SecretAccessKey: "s"})
		url := p.objectURL("folder/file.ts")
		if !strings.Contains(url, "my-bucket") || !strings.Contains(url, "us-east-1") {
			t.Errorf("AWS URL missing bucket/region: %s", url)
		}
	})
	t.Run("contabo_path_style", func(t *testing.T) {
		p := New(Config{Region: "auto", Bucket: "superso-dev", AccessKeyID: "k", SecretAccessKey: "s",
			Endpoint: "https://eu2.contabostorage.com", UsePathStyle: true})
		url := p.objectURL("hls/seg0.ts")
		want := "https://eu2.contabostorage.com/superso-dev/hls/seg0.ts"
		if url != want {
			t.Errorf("path-style URL=%q want %q", url, want)
		}
	})
}

func TestGetURL(t *testing.T) {
	p := New(Config{Region: "eu-central-1", Bucket: "b", AccessKeyID: "k", SecretAccessKey: "s",
		Endpoint: "https://eu2.contabostorage.com", UsePathStyle: true})
	url := p.GetURL("folder/file.ts")
	if url == "" {
		t.Error("GetURL returned empty string")
	}
	if p.GetURL("") != "" {
		t.Error("GetURL('') should return empty string")
	}
}

func TestSignedURLExpiry(t *testing.T) {
	p1 := New(Config{Region: "r", Bucket: "b", AccessKeyID: "k", SecretAccessKey: "s"})
	if p1.signedURLExpiry() != time.Hour {
		t.Errorf("default expiry should be 1h, got %v", p1.signedURLExpiry())
	}
	p2 := New(Config{Region: "r", Bucket: "b", AccessKeyID: "k", SecretAccessKey: "s", SignedURLExpiry: 30 * time.Minute})
	if p2.signedURLExpiry() != 30*time.Minute {
		t.Errorf("custom expiry should be 30m, got %v", p2.signedURLExpiry())
	}
}

func TestUploadNotInitialised(t *testing.T) {
	p := &Provider{}
	_, err := p.Upload(context.Background(), storageprovider.UploadRequest{
		FileName: "f.ts", MimeType: "video/mp2t", Size: 4, Body: strings.NewReader("test"),
	})
	if err == nil || !strings.Contains(err.Error(), "not initialised") {
		t.Errorf("expected not-initialised error, got %v", err)
	}
}

func TestDeleteNotInitialised(t *testing.T) {
	p := &Provider{}
	if err := p.Delete(context.Background(), "key"); err == nil || !strings.Contains(err.Error(), "not initialised") {
		t.Errorf("expected not-initialised error, got %v", err)
	}
}

func TestGenerateSignedURLNotInitialised(t *testing.T) {
	p := &Provider{}
	_, err := p.GenerateSignedURL(context.Background(), "key", storageprovider.SignedURLOptions{})
	if err == nil || !strings.Contains(err.Error(), "not initialised") {
		t.Errorf("expected not-initialised error, got %v", err)
	}
}

func TestReadAll(t *testing.T) {
	body := "hello world"
	buf, n, err := readAll(strings.NewReader(body), 11)
	if err != nil {
		t.Fatal(err)
	}
	if string(buf) != body || n != int64(len(body)) {
		t.Errorf("readAll=%q (%d) want %q (%d)", buf, n, body, len(body))
	}
}

func TestReadAllNilBody(t *testing.T) {
	_, _, err := readAll(nil, 0)
	if err == nil {
		t.Error("readAll(nil) should error")
	}
}

func TestFormatFromMIME(t *testing.T) {
	for _, tc := range []struct{ mime, want string }{
		{"video/mp4", "mp4"},
		{"image/jpeg", "jpeg"},
		{"application/x-mpegURL", "x-mpegURL"},
		{"video/mp2t; codecs=h264", "mp2t"},
		{"", ""},
		{"nosubtype", ""},
	} {
		got := formatFromMIME(tc.mime)
		if got != tc.want {
			t.Errorf("formatFromMIME(%q)=%q want %q", tc.mime, got, tc.want)
		}
	}
}

func TestName(t *testing.T) {
	p := New(Config{})
	if p.Name() != "s3" {
		t.Errorf("Name()=%q want 's3'", p.Name())
	}
}

func TestReadAllEmpty(t *testing.T) {
	buf, n, err := readAll(strings.NewReader(""), 0)
	if err != nil {
		t.Fatal(err)
	}
	if n != 0 || len(buf) != 0 {
		t.Error("empty body should produce empty buf")
	}
}

func TestUploadResultFields(t *testing.T) {
	// verify that readAll correctly passes body size as Size in a normal read
	body := "seg data"
	_, n, err := readAll(io.NopCloser(strings.NewReader(body)), 0)
	if err != nil || n != int64(len(body)) {
		t.Errorf("readAll size mismatch: n=%d err=%v", n, err)
	}
}
