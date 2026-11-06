package routes

import (
	"bytes"
	"image"
	"image/png"
	"io"
	"testing"
)

func TestNormalizeWebsiteImage(t *testing.T) {
	var raster bytes.Buffer
	if err := png.Encode(&raster, image.NewRGBA(image.Rect(0, 0, 3, 2))); err != nil {
		t.Fatal(err)
	}
	original := append(raster.Bytes(), []byte("<script>trailing content</script>")...)
	request, ok := normalizeWebsiteImage(original)
	if !ok || request.MimeType != "image/png" {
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
		if _, ok := normalizeWebsiteImage(unsafe); ok {
			t.Fatal("unsafe or corrupt input accepted")
		}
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
