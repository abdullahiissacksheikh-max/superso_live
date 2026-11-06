package routes

import (
	"bytes"
	"image"
	"image/jpeg"
	"image/png"
	"io"
	"net/url"
	"strings"

	"github.com/gofiber/fiber/v2"
	"golang.org/x/image/webp"
	"superso.io/core/internal/database"
	"superso.io/core/internal/middleware"
	storage "superso.io/core/internal/modules/storage/provider"
	"superso.io/core/pkg/response"
)

const websiteImageLimit = 2 << 20
const websitePixelLimit = 4_000_000

// normalizeWebsiteImage accepts raster pixels only. Re-encoding strips
// metadata and trailing or embedded non-image content before provider upload.
func normalizeWebsiteImage(data []byte) (storage.UploadRequest, bool) {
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
		return storage.UploadRequest{}, false
	}
	size, err := config(bytes.NewReader(data))
	if err != nil || size.Width <= 0 || size.Height <= 0 || size.Width > 4096 || size.Height > 4096 ||
		size.Width*size.Height > websitePixelLimit {
		return storage.UploadRequest{}, false
	}
	img, err := decode(bytes.NewReader(data))
	if err != nil {
		return storage.UploadRequest{}, false
	}
	var clean bytes.Buffer
	name, mime := "website.png", "image/png"
	if bytes.HasPrefix(data, []byte("\xff\xd8")) {
		name, mime = "website.jpg", "image/jpeg"
		err = jpeg.Encode(&clean, img, &jpeg.Options{Quality: 90})
	} else {
		err = png.Encode(&clean, img)
	}
	if err != nil || clean.Len() > websiteImageLimit {
		return storage.UploadRequest{}, false
	}
	return storage.UploadRequest{
		FileName: name, MimeType: mime, Size: int64(clean.Len()), Body: &clean,
		Folder: "superso-website-branding", IsPublic: true,
	}, true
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
			return response.Error(c, fiber.StatusBadRequest, "Choose a PNG, JPEG or WebP image.")
		}
		if file.Size > websiteImageLimit {
			return response.Error(c, fiber.StatusRequestEntityTooLarge, "Images must be 2 MB or smaller.")
		}
		body, err := file.Open()
		if err != nil {
			return response.Error(c, fiber.StatusBadRequest, "Could not read the image.")
		}
		defer body.Close()
		data, err := io.ReadAll(io.LimitReader(body, websiteImageLimit+1))
		if err != nil || len(data) > websiteImageLimit {
			return response.Error(c, fiber.StatusBadRequest, "Could not read the image.")
		}
		request, ok := normalizeWebsiteImage(data)
		if !ok {
			return response.Error(c, fiber.StatusUnprocessableEntity, "Use a valid PNG, JPEG or WebP image within the size limits. SVG is not accepted.")
		}
		if !provider.IsConfigured() {
			return response.Error(c, fiber.StatusServiceUnavailable, "Website image storage is not configured.")
		}
		result, err := provider.Upload(c.UserContext(), request)
		if err != nil || result == nil || !websiteCDNURL(result.CDNURL, cloudName) {
			return response.Error(c, fiber.StatusBadGateway, "Website image upload failed.")
		}
		var id string
		err = db.QueryRowContext(c.UserContext(),
			"INSERT INTO website_login_assets (url) VALUES ($1) RETURNING id", result.CDNURL,
		).Scan(&id)
		if err != nil {
			return response.Error(c, fiber.StatusInternalServerError, "Could not save the image reference.")
		}
		return response.Success(c, fiber.StatusCreated, "Image uploaded", fiber.Map{"id": id, "url": result.CDNURL})
	})
}
