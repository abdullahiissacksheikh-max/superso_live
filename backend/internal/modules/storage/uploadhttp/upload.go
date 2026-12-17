// Package uploadhttp shares the wire contract across the authenticated routers.
package uploadhttp

import (
	"encoding/base64"
	"encoding/json"
	"errors"
	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"strconv"
	fault "superso.io/core/internal/modules/storage/errors"
	service "superso.io/core/internal/modules/storage/service"
	"superso.io/core/pkg/response"
)

func Failure(c *fiber.Ctx, err error) error {
	switch err {
	case fault.ErrBucketNotFound, fault.ErrUploadNotFound:
		return response.Error(c, 404, "upload session or bucket not found")
	case fault.ErrUploadExpired:
		return response.Error(c, 410, err.Error())
	case fault.ErrBucketInactive, fault.ErrBucketQuotaExceeded, service.ErrUploadConflict:
		return response.Error(c, 409, err.Error())
	case fault.ErrFileSizeExceeded:
		return response.Error(c, 413, err.Error())
	case fault.ErrInvalidChunkIndex, fault.ErrChunkSizeMismatch, fault.ErrFileTypeNotAllowed, fault.ErrInvalidPath, service.ErrResumableProvider:
		return response.Error(c, 400, err.Error())
	}
	if errors.Is(err, fault.ErrProviderUploadFailed) || errors.Is(err, fault.ErrProviderNotConfigured) {
		return response.Error(c, 503, "upload destination unavailable")
	}
	return response.Error(c, 500, "upload operation failed")
}
func Handle(c *fiber.Ctx, s *service.StorageServices, pid uuid.UUID, actor *string, action service.UploadAction) error {
	id, err := uuid.Parse(c.Params("uploadId"))
	if err != nil {
		return response.Error(c, 400, "invalid upload id")
	}
	var part struct {
		Data string `json:"data"`
	}
	var data []byte
	index := 0
	if action == service.UploadPart {
		index, err = strconv.Atoi(c.Params("index"))
		if err != nil || len(c.Get("Content-Encoding")) > 0 || json.Unmarshal(c.BodyRaw(), &part) != nil || len(part.Data) == 0 {
			return response.Error(c, 400, "expected part index and base64 data")
		}
		data, err = base64.StdEncoding.Strict().DecodeString(part.Data)
		if err != nil || len(data) == 0 {
			return response.Error(c, 400, "invalid base64 part")
		}
	}
	upload, err := s.ChangeUpload(c.UserContext(), pid, id, actor, action, index, data)
	if err != nil {
		return Failure(c, err)
	}
	return response.Success(c, 200, "upload session", upload)
}
