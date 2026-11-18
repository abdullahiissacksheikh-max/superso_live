package routes

import (
	"bytes"
	"context"
	"errors"
	"image"
	"image/jpeg"
	"image/png"
	"io"
	"net/url"
	"strings"
	"time"

	"github.com/gofiber/fiber/v2"
	"golang.org/x/image/draw"
	"golang.org/x/image/webp"
	"superso.io/core/internal/database"
	"superso.io/core/internal/middleware"
	"superso.io/core/internal/modules/admin/websettings"
	storage "superso.io/core/internal/modules/storage/provider"
	"superso.io/core/pkg/response"
)

const websiteImageLimit = 2 << 20
const websitePixelLimit = 4_000_000
const websiteNormalizedImageLimit = 8 << 20

var (
	errWebsiteImageFormat     = errors.New("Choose a valid PNG, JPEG or WebP image. SVG is not accepted.")
	errWebsiteImageDimensions = errors.New("Choose an image up to 4096 pixels on each side and 4 megapixels total.")
	errWebsiteImageOutput     = errors.New("This image is too large after processing. Export a smaller copy and try again.")
)

// normalizeWebsiteImage accepts raster pixels only. Re-encoding strips
// metadata and trailing or embedded non-image content before provider upload.
func normalizeWebsiteImage(data []byte) (storage.UploadRequest, error) {
	var decode func(io.Reader) (image.Image, error)
	var config func(io.Reader) (image.Config, error)
	switch {
	case bytes.HasPrefix(data, []byte("\x89PNG\r\n\x1a\n")):
		decode, config = png.Decode, png.DecodeConfig
	case bytes.HasPrefix(data, []byte("\xff\xd8")):
		decode, config = jpeg.Decode, jpeg.DecodeConfig
	case len(data) >= 12 && string(data[:4]) == "RIFF" && string(data[8:12]) == "WEBP":
		decode, config = webp.Decode, webp.DecodeConfig
	default:
		return storage.UploadRequest{}, errWebsiteImageFormat
	}
	size, err := config(bytes.NewReader(data))
	if err != nil || size.Width <= 0 || size.Height <= 0 {
		return storage.UploadRequest{}, errWebsiteImageFormat
	}
	if size.Width > 4096 || size.Height > 4096 || size.Width*size.Height > websitePixelLimit {
		return storage.UploadRequest{}, errWebsiteImageDimensions
	}
	img, err := decode(bytes.NewReader(data))
	if err != nil {
		return storage.UploadRequest{}, errWebsiteImageFormat
	}
	var clean bytes.Buffer
	name, mime := "website.png", "image/png"
	if bytes.HasPrefix(data, []byte("\xff\xd8")) {
		name, mime = "website.jpg", "image/jpeg"
		err = jpeg.Encode(&clean, img, &jpeg.Options{Quality: 90})
	} else {
		err = png.Encode(&clean, img)
	}
	// WebP is encoded as PNG to preserve transparency and strip metadata.
	// Bound the generated payload separately from the original file limit.
	if err != nil || clean.Len() > websiteNormalizedImageLimit {
		return storage.UploadRequest{}, errWebsiteImageOutput
	}
	return storage.UploadRequest{
		FileName: name, MimeType: mime, Size: int64(clean.Len()), Body: &clean,
		Folder: "superso-website-branding", IsPublic: true,
	}, nil
}

func websiteCDNURL(value, cloudName string) bool {
	u, err := url.Parse(value)
	return err == nil && u.Scheme == "https" && u.Host == "res.cloudinary.com" &&
		u.User == nil && u.RawQuery == "" && u.Fragment == "" &&
		strings.HasPrefix(u.Path, "/"+cloudName+"/image/upload/")
}

func RegisterWebsiteAssetRoutes(router fiber.Router, db *database.DB, secret, cloudName string, provider storage.Provider) {
	router.Post("/admin/website-settings/assets", middleware.JWTProtected(secret), middleware.SuperAdminOnly, func(c *fiber.Ctx) error {
		c.Set(fiber.HeaderCacheControl, "no-store")
		file, err := c.FormFile("file")
		if err != nil || file.Size <= 0 {
			return response.CodedError(c, fiber.StatusBadRequest, "WEBSITE_IMAGE_INVALID_MULTIPART", "Choose a PNG, JPEG or WebP image.")
		}
		if file.Size > websiteImageLimit {
			return response.CodedError(c, fiber.StatusRequestEntityTooLarge, "WEBSITE_IMAGE_TOO_LARGE", "Images must be 2 MiB or smaller.")
		}
		body, err := file.Open()
		if err != nil {
			return response.CodedError(c, fiber.StatusBadRequest, "WEBSITE_IMAGE_READ_FAILED", "Could not read the image.")
		}
		defer body.Close()
		data, err := io.ReadAll(io.LimitReader(body, websiteImageLimit+1))
		if err != nil || len(data) > websiteImageLimit {
			return response.CodedError(c, fiber.StatusBadRequest, "WEBSITE_IMAGE_READ_FAILED", "Could not read the image.")
		}
		purpose := c.Query("purpose")
		if purpose != "" && purpose != "favicon" {
			return response.Error(c, 422, "invalid image purpose")
		}
		if purpose == "favicon" {
			var e error
			data, e = normalizeFavicon(data)
			if e != nil {
				return response.CodedError(c, 422, "WEBSITE_FAVICON_INVALID", e.Error())
			}
		}
		request, err := normalizeWebsiteImage(data)
		if err != nil {
			return response.CodedError(c, fiber.StatusUnprocessableEntity, "WEBSITE_IMAGE_INVALID", err.Error())
		}
		if !provider.IsConfigured() {
			return response.CodedError(c, fiber.StatusServiceUnavailable, "WEBSITE_IMAGE_STORAGE_UNCONFIGURED", "Website image storage is not configured.")
		}
		uploadContext, cancel := context.WithTimeout(c.UserContext(), 30*time.Second)
		defer cancel()
		result, err := provider.Upload(uploadContext, request)
		if errors.Is(uploadContext.Err(), context.DeadlineExceeded) {
			return response.CodedError(c, fiber.StatusGatewayTimeout, "WEBSITE_IMAGE_STORAGE_TIMEOUT", "Image storage took too long to respond. Try again.")
		}
		if err != nil || result == nil || !websiteCDNURL(result.CDNURL, cloudName) {
			return response.CodedError(c, fiber.StatusBadGateway, "WEBSITE_IMAGE_STORAGE_FAILED", "Image storage could not accept the upload. Try again, or contact the platform operator if it persists.")
		}
		if purpose == "favicon" {
			result.CDNURL = strings.Replace(result.CDNURL, "/image/upload/", "/image/upload/"+websettings.FaviconTransform, 1)
		}
		var id string
		err = db.QueryRowContext(c.UserContext(),
			"INSERT INTO website_login_assets (url) VALUES ($1) RETURNING id", result.CDNURL,
		).Scan(&id)
		if err != nil {
			return response.CodedError(c, fiber.StatusInternalServerError, "WEBSITE_IMAGE_SAVE_FAILED", "Could not save the image reference.")
		}
		return response.Success(c, fiber.StatusCreated, "Image uploaded", fiber.Map{"id": id, "url": result.CDNURL})
	})
}

// A dedicated purpose on the existing authorized raster pipeline. Normalize
// before provider upload so small browser-compatible PNGs are always available.
func normalizeFavicon(data []byte) ([]byte, error) {
	if len(data) > websiteImageLimit {
		return nil, errors.New("favicon must be 2 MiB or smaller")
	}
	pngFile := bytes.HasPrefix(data, []byte("\x89PNG\r\n\x1a\n"))
	webpFile := len(data) >= 12 && string(data[:4]) == "RIFF" && string(data[8:12]) == "WEBP"
	if !pngFile && !webpFile {
		return nil, errors.New("choose a square PNG or WebP favicon; ICO and SVG are not supported")
	}
	cfg, _, err := image.DecodeConfig(bytes.NewReader(data))
	if err != nil || cfg.Width != cfg.Height || cfg.Width < 16 || cfg.Width > 1024 {
		return nil, errors.New("favicon must be square, from 16 to 1024 pixels per side")
	}
	img, _, err := image.Decode(bytes.NewReader(data))
	if err != nil {
		return nil, errors.New("could not decode favicon")
	}
	out := image.NewNRGBA(image.Rect(0, 0, 64, 64))
	draw.CatmullRom.Scale(out, out.Bounds(), img, img.Bounds(), draw.Src, nil)
	var b bytes.Buffer
	if err = png.Encode(&b, out); err != nil {
		return nil, errors.New("could not prepare favicon")
	}
	return b.Bytes(), nil
}
