package routes

import (
	"bytes"
	"encoding/base64"
	"image"
	"image/jpeg"
	"image/png"
	"io"
	"math/rand"
	"testing"
)

func TestNormalizeWebsiteImage(t *testing.T) {
	var raster bytes.Buffer
	if err := png.Encode(&raster, image.NewRGBA(image.Rect(0, 0, 3, 2))); err != nil {
		t.Fatal(err)
	}
	original := append(raster.Bytes(), []byte("<script>trailing content</script>")...)
	request, err := normalizeWebsiteImage(original)
	if err != nil || request.MimeType != "image/png" {
		t.Fatal("valid PNG rejected")
	}
	content, err := io.ReadAll(request.Body)
	if err != nil || !bytes.Equal(content, original[:raster.Len()]) || request.Size != int64(len(content)) {
		t.Fatal("image was not normalized to its raster content")
	}
	for _, unsafe := range [][]byte{
		[]byte(`<svg xmlns="http://www.w3.org/2000/svg" onload="alert(1)"/>`),
		[]byte("<html><script>alert(1)</script></html>"),
		[]byte("\x89PNG\r\n\x1a\n"),
		[]byte("RIFF\x00\x00\x00\x00WEBP"),
	} {
		if _, err := normalizeWebsiteImage(unsafe); err != errWebsiteImageFormat {
			t.Fatal("unsafe or corrupt input accepted")
		}
	}
}

func TestNormalizeWebsiteImageFormatsAndLimits(t *testing.T) {
	webpFixture, err := base64.StdEncoding.DecodeString("UklGRiYAAABXRUJQVlA4IBoAAAAwAQCdASoCAAIAAgA0JaQAA3AA/uloPPCAAA==")
	if err != nil {
		t.Fatal(err)
	}
	var jpg bytes.Buffer
	if err := jpeg.Encode(&jpg, image.NewRGBA(image.Rect(0, 0, 16, 16)), nil); err != nil {
		t.Fatal(err)
	}
	for _, fixture := range []struct {
		data []byte
		mime string
	}{{jpg.Bytes(), "image/jpeg"}, {webpFixture, "image/png"}} {
		got, err := normalizeWebsiteImage(fixture.data)
		if err != nil || got.MimeType != fixture.mime {
			t.Fatalf("expected %s, got %s (%v)", fixture.mime, got.MimeType, err)
		}
	}

	jpg.Reset()
	if err := jpeg.Encode(&jpg, image.NewRGBA(image.Rect(0, 0, 2001, 2000)), nil); err != nil {
		t.Fatal(err)
	}
	if _, err := normalizeWebsiteImage(jpg.Bytes()); err != errWebsiteImageDimensions {
		t.Fatalf("expected dimension error, got %v", err)
	}

	// A valid compressed photo can grow past 2 MiB during sanitization.
	photo := image.NewRGBA(image.Rect(0, 0, 2000, 2000))
	rand.New(rand.NewSource(1)).Read(photo.Pix)
	for i := 3; i < len(photo.Pix); i += 4 {
		photo.Pix[i] = 255
	}
	jpg.Reset()
	if err := jpeg.Encode(&jpg, photo, &jpeg.Options{Quality: 60}); err != nil {
		t.Fatal(err)
	}
	got, err := normalizeWebsiteImage(jpg.Bytes())
	if jpg.Len() > websiteImageLimit || err != nil || got.Size <= websiteImageLimit {
		t.Fatalf("fixture should grow beyond input limit during normalization: %d -> %d (%v)", jpg.Len(), got.Size, err)
	}
}

func TestWebsiteCDNURL(t *testing.T) {
	if !websiteCDNURL("https://res.cloudinary.com/example/image/upload/branding.png", "example") {
		t.Fatal("configured Cloudinary URL rejected")
	}
	for _, url := range []string{
		"http://res.cloudinary.com/example/image/upload/branding.png",
		"https://res.cloudinary.com.evil.test/example/image/upload/branding.png",
		"https://res.cloudinary.com/other/image/upload/branding.png",
		"https://res.cloudinary.com/example/raw/upload/branding.svg",
		"https://res.cloudinary.com/example/image/upload/branding.png?token=secret",
	} {
		if websiteCDNURL(url, "example") {
			t.Fatalf("unexpected URL accepted: %q", url)
		}
	}
}

func TestFaviconNormalization(t *testing.T) {
	webpData, err := base64.StdEncoding.DecodeString("UklGRh4AAABXRUJQVlA4TBEAAAAvH8AHAAfQqFY1uf+BiOh/AAA=")
	if err != nil {
		t.Fatal(err)
	}
	normalized, err := normalizeFavicon(webpData)
	if err != nil {
		t.Fatal(err)
	}
	if cfg, err := png.DecodeConfig(bytes.NewReader(normalized)); err != nil || cfg.Width != 64 || cfg.Height != 64 {
		t.Fatal("WebP favicon was not converted to 64px PNG")
	}

	for _, size := range []int{16, 32, 48, 64, 180, 512, 1024} {
		img := image.NewNRGBA(image.Rect(0, 0, size, size))
		var b bytes.Buffer
		if err := png.Encode(&b, img); err != nil {
			t.Fatal(err)
		}
		out, err := normalizeFavicon(b.Bytes())
		if err != nil {
			t.Fatal(err)
		}
		cfg, err := png.DecodeConfig(bytes.NewReader(out))
		if err != nil || cfg.Width != 64 || cfg.Height != 64 {
			t.Fatal("favicon not normalized to 64px PNG")
		}
	}
	for _, bounds := range []image.Rectangle{image.Rect(0, 0, 32, 48), image.Rect(0, 0, 8, 8), image.Rect(0, 0, 1025, 1025)} {
		var b bytes.Buffer
		png.Encode(&b, image.NewNRGBA(bounds))
		if _, err := normalizeFavicon(b.Bytes()); err == nil {
			t.Fatal("invalid favicon dimensions accepted")
		}
	}
	for _, data := range [][]byte{[]byte("<svg/>"), {0, 0, 1, 0}, []byte("bad"), make([]byte, websiteImageLimit+1)} {
		if _, err := normalizeFavicon(data); err == nil {
			t.Fatal("unsupported favicon accepted")
		}
	}
}
