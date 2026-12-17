package routes

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"

	"github.com/gofiber/fiber/v2"
	"superso.io/core/internal/database"
	"superso.io/core/internal/middleware"
	"superso.io/core/internal/modules/admin/websettings"
	"superso.io/core/pkg/response"
)

func RegisterWebsiteSettingsRoutes(router fiber.Router, db *database.DB, secret string) {
	repo := websettings.Repository{DB: db}
	router.Get("/website-settings/login", func(c *fiber.Ctx) error {
		c.Set(fiber.HeaderCacheControl, "no-store")
		result, e := repo.Public(c.UserContext())
		if e != nil {
			return response.Error(c, 503, "login presentation temporarily unavailable")
		}
		return response.Success(c, 200, "", result)
	})
	admin := router.Group("/admin/website-settings", middleware.JWTProtected(secret), middleware.SuperAdminOnly)
	admin.Get("/", func(c *fiber.Ctx) error {
		c.Set(fiber.HeaderCacheControl, "no-store")
		w, e := repo.Get(c.UserContext())
		if e != nil {
			return response.Error(c, 503, "website settings temporarily unavailable")
		}
		return response.Success(c, 200, "", w)
	})
	admin.Put("/", websiteSettingsMutation(repo, websettings.Save))
	admin.Post("/publish", websiteSettingsMutation(repo, websettings.Publish))
	admin.Post("/discard", websiteSettingsMutation(repo, websettings.Discard))
	admin.Post("/restore", websiteSettingsMutation(repo, websettings.Restore))
}

func websiteSettingsMutation(repo websettings.Repository, operation websettings.Operation) fiber.Handler {
	return func(c *fiber.Ctx) error {
		c.Set(fiber.HeaderCacheControl, "no-store")
		if len(c.Body()) > 128*1024 {
			return response.Error(c, 413, "settings request exceeds the size limit")
		}
		var req struct {
			Settings *websettings.Settings `json:"settings"`
			Revision int64                 `json:"revision"`
		}
		decoder := json.NewDecoder(bytes.NewReader(c.Body()))
		decoder.DisallowUnknownFields()
		if decoder.Decode(&req) != nil || decoder.Decode(new(any)) != io.EOF || req.Revision < 1 {
			return response.Error(c, 400, "invalid settings request or revision")
		}
		if operation == websettings.Save || operation == websettings.Publish {
			if req.Settings == nil {
				return response.Error(c, 400, "settings are required")
			}
			if e := req.Settings.Validate(); e != nil {
				return response.Error(c, 422, e.Error())
			}
		} else if req.Settings != nil {
			return response.Error(c, 400, "this operation does not accept settings")
		}
		w, e := repo.Update(c.UserContext(), operation, req.Revision, req.Settings)
		switch {
		case errors.Is(e, websettings.ErrRevision), errors.Is(e, websettings.ErrNoPrevious):
			return response.CodedError(c, 409, "SETTINGS_CONFLICT", e.Error())
		case errors.Is(e, websettings.ErrUnknownAsset):
			return response.CodedError(c, 422, "UNKNOWN_WEBSITE_ASSET", e.Error())
		case e != nil:
			return response.Error(c, 503, "could not update website settings")
		}
		return response.Success(c, 200, "", w)
	}
}
