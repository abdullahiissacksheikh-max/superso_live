package storagehandler

import (
	"errors"
	"strconv"
	"superso.io/core/internal/modules/storage/uploadhttp"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	storagedto "superso.io/core/internal/modules/storage/dto"
	storageerrors "superso.io/core/internal/modules/storage/errors"
	storageservice "superso.io/core/internal/modules/storage/service"
	"superso.io/core/pkg/response"
)

// StorageHandler groups all admin-facing storage HTTP handlers.
type StorageHandler struct {
	svcs *storageservice.StorageServices
}

func NewStorageHandler(svcs *storageservice.StorageServices) *StorageHandler {
	return &StorageHandler{svcs: svcs}
}

// ── Helpers ───────────────────────────────────────────────────────────────────

// extractAdminID returns the authenticated admin's ID from the JWT claims
// stashed in Fiber locals by middleware.JWTProtected (internal/middleware/auth.go
// — see "c.Locals(\"admin_id\", claims.AdminID)"), and whether one was present.
//
// Previously this looked up "user_id", a key JWTProtected never sets, so it
// always returned uuid.Nil (00000000-0000-0000-0000-000000000000) — a
// syntactically valid UUID but not a real admin row. Passing that as
// storage_files.uploaded_by / storage_access_tokens.created_by violates their
// FK constraints (both REFERENCES admins(id)), since no admin has the
// all-zero ID. Callers must check ok and pass nil — not a pointer to Nil —
// when no admin is present, so the column persists as SQL NULL, which both
// FKs explicitly allow (ON DELETE SET NULL, no NOT NULL constraint).
func extractAdminID(c *fiber.Ctx) (uuid.UUID, bool) {
	if v, ok := c.Locals("admin_id").(uuid.UUID); ok && v != uuid.Nil {
		return v, true
	}
	return uuid.Nil, false
}

// adminIDPtr returns a pointer to the authenticated admin's ID, or nil when
// no admin is present. Passing this straight through to the service/repository
// layer means the *uuid.UUID arg is nil — and database/sql converts a nil
// pointer arg to SQL NULL — rather than a pointer to uuid.Nil, which would
// serialize as the literal all-zero UUID and fail the admins(id) FK.
func adminIDPtr(c *fiber.Ctx) *uuid.UUID {
	if id, ok := extractAdminID(c); ok {
		return &id
	}
	return nil
}

func projectID(c *fiber.Ctx) (uuid.UUID, error) {
	return uuid.Parse(c.Params("projectId"))
}

func paginationParams(c *fiber.Ctx) (int, int) {
	limit, _ := strconv.Atoi(c.Query("limit", "20"))
	offset, _ := strconv.Atoi(c.Query("offset", "0"))
	if limit <= 0 || limit > 100 {
		limit = 20
	}
	if offset < 0 {
		offset = 0
	}
	return limit, offset
}

// ── Overview ──────────────────────────────────────────────────────────────────

func (h *StorageHandler) GetOverview(c *fiber.Ctx) error {
	pid, err := projectID(c)
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid project id")
	}
	overview, err := h.svcs.GetOverview(c.UserContext(), pid)
	if err != nil {
		return response.Error(c, fiber.StatusInternalServerError, err.Error())
	}
	return response.Success(c, fiber.StatusOK, "storage overview", overview)
}

// ── Buckets ───────────────────────────────────────────────────────────────────

func (h *StorageHandler) CreateBucket(c *fiber.Ctx) error {
	pid, err := projectID(c)
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid project id")
	}
	var req storagedto.CreateBucketRequest
	if err := c.BodyParser(&req); err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid request body")
	}
	if req.Name == "" {
		return response.Error(c, fiber.StatusBadRequest, "bucket name is required")
	}
	bucket, err := h.svcs.CreateBucket(c.UserContext(), pid, req)
	if err != nil {
		if err == storageerrors.ErrBucketNameTaken {
			return response.Error(c, fiber.StatusConflict, err.Error())
		}
		return response.Error(c, fiber.StatusInternalServerError, err.Error())
	}
	return response.Success(c, fiber.StatusCreated, "bucket created", bucket)
}

func (h *StorageHandler) ListBuckets(c *fiber.Ctx) error {
	pid, err := projectID(c)
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid project id")
	}
	buckets, err := h.svcs.ListBuckets(c.UserContext(), pid)
	if err != nil {
		return response.Error(c, fiber.StatusInternalServerError, err.Error())
	}
	return response.Success(c, fiber.StatusOK, "buckets loaded", buckets)
}

func (h *StorageHandler) GetBucket(c *fiber.Ctx) error {
	pid, err := projectID(c)
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid project id")
	}
	id, err := uuid.Parse(c.Params("bucketId"))
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid bucket id")
	}
	bucket, err := h.svcs.GetBucket(c.UserContext(), id, pid)
	if err != nil {
		return response.Error(c, fiber.StatusNotFound, err.Error())
	}
	return response.Success(c, fiber.StatusOK, "bucket loaded", bucket)
}

func (h *StorageHandler) UpdateBucket(c *fiber.Ctx) error {
	pid, err := projectID(c)
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid project id")
	}
	id, err := uuid.Parse(c.Params("bucketId"))
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid bucket id")
	}
	var req storagedto.UpdateBucketRequest
	if err := c.BodyParser(&req); err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid request body")
	}
	bucket, err := h.svcs.UpdateBucket(c.UserContext(), id, pid, req)
	if err != nil {
		if err == storageerrors.ErrBucketNotFound {
			return response.Error(c, fiber.StatusNotFound, err.Error())
		}
		return response.Error(c, fiber.StatusInternalServerError, err.Error())
	}
	return response.Success(c, fiber.StatusOK, "bucket updated", bucket)
}

func (h *StorageHandler) DeleteBucket(c *fiber.Ctx) error {
	pid, err := projectID(c)
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid project id")
	}
	id, err := uuid.Parse(c.Params("bucketId"))
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid bucket id")
	}
	if err := h.svcs.DeleteBucket(c.UserContext(), id, pid); err != nil {
		return response.Error(c, fiber.StatusNotFound, err.Error())
	}
	return response.Success(c, fiber.StatusOK, "bucket deleted", fiber.Map{"deleted": true})
}

// ── Files ─────────────────────────────────────────────────────────────────────

func (h *StorageHandler) UploadFile(c *fiber.Ctx) error {
	pid, err := projectID(c)
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid project id")
	}

	bucketIDStr := c.FormValue("bucket_id")
	bucketID, err := uuid.Parse(bucketIDStr)
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "bucket_id is required")
	}

	fileHeader, err := c.FormFile("file")
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "file is required")
	}

	f, err := fileHeader.Open()
	if err != nil {
		return response.Error(c, fiber.StatusInternalServerError, "could not open uploaded file")
	}
	defer f.Close()

	req := storagedto.UploadFileRequest{
		BucketID: bucketID,
		Path:     c.FormValue("path", "/"),
		IsPublic: c.FormValue("is_public") == "true",
	}

	mimeType := fileHeader.Header.Get("Content-Type")
	if mimeType == "" {
		mimeType = "application/octet-stream"
	}

	uploaderID := adminIDPtr(c)

	file, err := h.svcs.UploadFile(c.UserContext(), pid, req,
		fileHeader.Filename, mimeType, fileHeader.Size, f, uploaderID)
	if err != nil {
		switch err {
		case storageerrors.ErrBucketNotFound:
			return response.Error(c, fiber.StatusNotFound, err.Error())
		case storageerrors.ErrFileSizeExceeded, storageerrors.ErrFileTypeNotAllowed,
			storageerrors.ErrBucketQuotaExceeded, storageerrors.ErrBucketInactive:
			return response.Error(c, fiber.StatusBadRequest, err.Error())
		case storageerrors.ErrProviderNotConfigured, storageerrors.ErrProviderNotEnabled:
			return response.Error(c, fiber.StatusBadRequest, err.Error())
		default:
			return response.Error(c, fiber.StatusInternalServerError, err.Error())
		}
	}
	return response.Success(c, fiber.StatusCreated, "file uploaded", file)
}

func (h *StorageHandler) ListFiles(c *fiber.Ctx) error {
	pid, err := projectID(c)
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid project id")
	}
	bucketID, err := uuid.Parse(c.Params("bucketId"))
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid bucket id")
	}
	limit, offset := paginationParams(c)
	files, total, err := h.svcs.ListFiles(c.UserContext(), pid, bucketID, limit, offset)
	if err != nil {
		return response.Error(c, fiber.StatusInternalServerError, err.Error())
	}
	return response.Success(c, fiber.StatusOK, "files loaded", fiber.Map{
		"files": files, "total": total, "limit": limit, "offset": offset,
	})
}

func (h *StorageHandler) GetFile(c *fiber.Ctx) error {
	pid, err := projectID(c)
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid project id")
	}
	id, err := uuid.Parse(c.Params("fileId"))
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid file id")
	}
	file, err := h.svcs.GetFile(c.UserContext(), id, pid)
	if err != nil {
		return response.Error(c, fiber.StatusNotFound, err.Error())
	}
	return response.Success(c, fiber.StatusOK, "file loaded", file)
}

func (h *StorageHandler) UpdateFile(c *fiber.Ctx) error {
	pid, err := projectID(c)
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid project id")
	}
	id, err := uuid.Parse(c.Params("fileId"))
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid file id")
	}
	var req storagedto.UpdateFileRequest
	if err := c.BodyParser(&req); err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid request body")
	}
	file, err := h.svcs.UpdateFile(c.UserContext(), id, pid, req)
	if err != nil {
		if err == storageerrors.ErrFileNotFound {
			return response.Error(c, fiber.StatusNotFound, err.Error())
		}
		return response.Error(c, fiber.StatusInternalServerError, err.Error())
	}
	return response.Success(c, fiber.StatusOK, "file updated", file)
}

func (h *StorageHandler) DeleteFile(c *fiber.Ctx) error {
	pid, err := projectID(c)
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid project id")
	}
	id, err := uuid.Parse(c.Params("fileId"))
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid file id")
	}
	if err := h.svcs.DeleteFile(c.UserContext(), id, pid, adminIDPtr(c)); err != nil {
		return response.Error(c, fiber.StatusNotFound, err.Error())
	}
	return response.Success(c, fiber.StatusOK, "file deleted", fiber.Map{"deleted": true})
}

// ── Uploads ───────────────────────────────────────────────────────────────────

func (h *StorageHandler) InitiateUpload(c *fiber.Ctx) error {
	pid, err := projectID(c)
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid project id")
	}
	var req storagedto.InitiateUploadRequest
	if err := c.BodyParser(&req); err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid request body")
	}
	if req.FileName == "" || req.TotalSize <= 0 {
		return response.Error(c, fiber.StatusBadRequest, "file_name and total_size are required")
	}
	upload, err := h.svcs.InitiateUpload(c.UserContext(), pid, req, nil)
	if err != nil {
		return uploadhttp.Failure(c, err)
	}
	return response.Success(c, fiber.StatusCreated, "upload initiated", upload)
}

func (h *StorageHandler) ListUploads(c *fiber.Ctx) error {
	pid, err := projectID(c)
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid project id")
	}
	limit, offset := paginationParams(c)
	status := c.Query("status")
	uploads, total, err := h.svcs.ListUploads(c.UserContext(), pid, status, limit, offset)
	if err != nil {
		return response.Error(c, fiber.StatusInternalServerError, err.Error())
	}
	return response.Success(c, fiber.StatusOK, "uploads loaded", fiber.Map{"uploads": uploads, "total": total})
}

func (h *StorageHandler) GetUpload(c *fiber.Ctx) error {
	pid, err := projectID(c)
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid project id")
	}
	id, err := uuid.Parse(c.Params("uploadId"))
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid upload id")
	}
	upload, err := h.svcs.GetUpload(c.UserContext(), id, pid)
	if err != nil {
		return response.Error(c, fiber.StatusNotFound, err.Error())
	}
	return response.Success(c, fiber.StatusOK, "upload loaded", upload)
}

// ── Provider Configs ──────────────────────────────────────────────────────────

func (h *StorageHandler) ListProviderConfigs(c *fiber.Ctx) error {
	pid, err := projectID(c)
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid project id")
	}
	configs, err := h.svcs.ListProviderConfigs(c.UserContext(), pid)
	if err != nil {
		return response.Error(c, fiber.StatusInternalServerError, err.Error())
	}
	return response.Success(c, fiber.StatusOK, "provider configs loaded", configs)
}

func (h *StorageHandler) UpsertProviderConfig(c *fiber.Ctx) error {
	pid, err := projectID(c)
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid project id")
	}
	var req storagedto.UpsertProviderConfigRequest
	if err := c.BodyParser(&req); err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid request body")
	}
	if req.Provider == "" {
		return response.Error(c, fiber.StatusBadRequest, "provider is required")
	}
	config, err := h.svcs.UpsertProviderConfig(c.UserContext(), pid, req)
	if errors.Is(err, storageerrors.ErrProviderSecretRequired) {
		return response.CodedError(c, fiber.StatusBadRequest, "VALIDATION_ERROR", err.Error())
	}
	if err != nil {
		return response.Error(c, fiber.StatusInternalServerError, err.Error())
	}
	return response.Success(c, fiber.StatusOK, "provider config saved", config)
}

// ── Access Tokens ─────────────────────────────────────────────────────────────

func (h *StorageHandler) CreateAccessToken(c *fiber.Ctx) error {
	pid, err := projectID(c)
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid project id")
	}
	var req storagedto.CreateAccessTokenRequest
	if err := c.BodyParser(&req); err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid request body")
	}
	token, err := h.svcs.CreateAccessToken(c.UserContext(), pid, req, adminIDPtr(c))
	if err != nil {
		if err == storageerrors.ErrFileNotFound {
			return response.Error(c, fiber.StatusNotFound, err.Error())
		}
		return response.Error(c, fiber.StatusInternalServerError, err.Error())
	}
	token.SignedURL = c.BaseURL() + token.SignedURL
	return response.Success(c, fiber.StatusCreated, "access token created", token)
}

func (h *StorageHandler) ListAccessTokens(c *fiber.Ctx) error {
	pid, err := projectID(c)
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid project id")
	}
	fileID, err := uuid.Parse(c.Params("fileId"))
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid file id")
	}
	tokens, err := h.svcs.ListAccessTokens(c.UserContext(), pid, fileID)
	if err != nil {
		return response.Error(c, fiber.StatusInternalServerError, err.Error())
	}
	return response.Success(c, fiber.StatusOK, "access tokens loaded", tokens)
}

func (h *StorageHandler) RevokeAccessToken(c *fiber.Ctx) error {
	pid, err := projectID(c)
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid project id")
	}
	id, err := uuid.Parse(c.Params("tokenId"))
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid token id")
	}
	if err := h.svcs.RevokeAccessToken(c.UserContext(), id, pid); err != nil {
		return response.Error(c, fiber.StatusInternalServerError, err.Error())
	}
	return response.Success(c, fiber.StatusOK, "access token revoked", fiber.Map{"revoked": true})
}

// ── Usage & Analytics ─────────────────────────────────────────────────────────

func (h *StorageHandler) GetUsage(c *fiber.Ctx) error {
	pid, err := projectID(c)
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid project id")
	}
	days, _ := strconv.Atoi(c.Query("days", "30"))
	summary, err := h.svcs.GetUsageSummary(c.UserContext(), pid, days)
	if err != nil {
		return response.Error(c, fiber.StatusInternalServerError, err.Error())
	}
	return response.Success(c, fiber.StatusOK, "usage loaded", summary)
}

// ── Activity Logs ─────────────────────────────────────────────────────────────

func (h *StorageHandler) ListActivityLogs(c *fiber.Ctx) error {
	pid, err := projectID(c)
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid project id")
	}
	limit, offset := paginationParams(c)
	logs, total, err := h.svcs.ListActivityLogs(c.UserContext(), pid, limit, offset)
	if err != nil {
		return response.Error(c, fiber.StatusInternalServerError, err.Error())
	}
	return response.Success(c, fiber.StatusOK, "activity logs loaded", fiber.Map{"logs": logs, "total": total})
}

// ── Webhooks ──────────────────────────────────────────────────────────────────

func (h *StorageHandler) CreateWebhook(c *fiber.Ctx) error {
	pid, err := projectID(c)
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid project id")
	}
	var req storagedto.CreateWebhookRequest
	if err := c.BodyParser(&req); err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid request body")
	}
	if req.Name == "" || req.URL == "" {
		return response.Error(c, fiber.StatusBadRequest, "name and url are required")
	}
	webhook, err := h.svcs.CreateWebhook(c.UserContext(), pid, req)
	if err != nil {
		return response.Error(c, fiber.StatusInternalServerError, err.Error())
	}
	return response.Success(c, fiber.StatusCreated, "webhook created", webhook)
}

func (h *StorageHandler) ListWebhooks(c *fiber.Ctx) error {
	pid, err := projectID(c)
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid project id")
	}
	webhooks, err := h.svcs.ListWebhooks(c.UserContext(), pid)
	if err != nil {
		return response.Error(c, fiber.StatusInternalServerError, err.Error())
	}
	return response.Success(c, fiber.StatusOK, "webhooks loaded", webhooks)
}

func (h *StorageHandler) GetWebhook(c *fiber.Ctx) error {
	pid, err := projectID(c)
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid project id")
	}
	id, err := uuid.Parse(c.Params("webhookId"))
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid webhook id")
	}
	webhook, err := h.svcs.GetWebhook(c.UserContext(), id, pid)
	if err != nil {
		return response.Error(c, fiber.StatusNotFound, err.Error())
	}
	return response.Success(c, fiber.StatusOK, "webhook loaded", webhook)
}

func (h *StorageHandler) UpdateWebhook(c *fiber.Ctx) error {
	pid, err := projectID(c)
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid project id")
	}
	id, err := uuid.Parse(c.Params("webhookId"))
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid webhook id")
	}
	var req storagedto.UpdateWebhookRequest
	if err := c.BodyParser(&req); err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid request body")
	}
	webhook, err := h.svcs.UpdateWebhook(c.UserContext(), id, pid, req)
	if err != nil {
		if err == storageerrors.ErrWebhookNotFound {
			return response.Error(c, fiber.StatusNotFound, err.Error())
		}
		return response.Error(c, fiber.StatusInternalServerError, err.Error())
	}
	return response.Success(c, fiber.StatusOK, "webhook updated", webhook)
}

func (h *StorageHandler) DeleteWebhook(c *fiber.Ctx) error {
	pid, err := projectID(c)
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid project id")
	}
	id, err := uuid.Parse(c.Params("webhookId"))
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid webhook id")
	}
	if err := h.svcs.DeleteWebhook(c.UserContext(), id, pid); err != nil {
		return response.Error(c, fiber.StatusNotFound, err.Error())
	}
	return response.Success(c, fiber.StatusOK, "webhook deleted", fiber.Map{"deleted": true})
}

func (h *StorageHandler) Upload(action storageservice.UploadAction) fiber.Handler {
	return func(c *fiber.Ctx) error {
		pid, err := projectID(c)
		if err != nil {
			return response.Error(c, 400, "invalid project")
		}
		var actor *string
		return uploadhttp.Handle(c, h.svcs, pid, actor, action)
	}
}
