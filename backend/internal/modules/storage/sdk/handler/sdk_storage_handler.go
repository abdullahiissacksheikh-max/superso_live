// Package handler implements the SDK-facing HTTP handlers for the storage module.
//
// SDK handlers differ from admin handlers in one critical way:
// the project ID is resolved from the validated API key (c.Locals("project_id")),
// not from a :projectId URL path parameter. External applications never embed
// the project ID in the URL — it is implicitly scoped by the API key they present.
package sdkstoragehandler

import (
	"encoding/json"
	"errors"
	"log/slog"
	"strconv"
	"strings"
	"superso.io/core/internal/modules/storage/uploadhttp"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	extMiddleware "superso.io/core/internal/modules/extauth/middleware"
	storagedto "superso.io/core/internal/modules/storage/dto"
	storageerrors "superso.io/core/internal/modules/storage/errors"
	storageservice "superso.io/core/internal/modules/storage/service"
	"superso.io/core/pkg/response"
)

// SDKStorageHandler serves the public SDK REST API for the storage module.
type SDKStorageHandler struct {
	svcs *storageservice.StorageServices
}

func NewSDKStorageHandler(svcs *storageservice.StorageServices) *SDKStorageHandler {
	return &SDKStorageHandler{svcs: svcs}
}

// sdkProjectID extracts the project UUID set by the API key middleware.
func sdkProjectID(c *fiber.Ctx) uuid.UUID {
	return extMiddleware.GetProjectID(c)
}

func uploadOwner(c *fiber.Ctx) *string {
	if id, ok := c.Locals(extMiddleware.LocalUserID).(string); ok && id != "" {
		return &id
	}
	if key := extMiddleware.GetAPIKey(c); key != nil {
		v := "key:" + key.ID.String()
		return &v
	}
	return nil
}

// ── Buckets ───────────────────────────────────────────────────────────────────

// ListBuckets returns all active buckets for the project.
// GET /v1/storage/buckets
func (h *SDKStorageHandler) ListBuckets(c *fiber.Ctx) error {
	pid := sdkProjectID(c)
	buckets, err := h.svcs.ListBuckets(c.UserContext(), pid)
	if err != nil {
		return response.Error(c, fiber.StatusInternalServerError, "failed to list buckets")
	}
	// Filter to active buckets only for SDK
	active := make([]storagedto.BucketResponse, 0, len(buckets))
	for _, b := range buckets {
		if b.IsActive {
			active = append(active, b)
		}
	}
	return response.Success(c, fiber.StatusOK, "buckets loaded", active)
}

// CreateBucket creates a new bucket scoped to the project resolved from the API key.
// POST /v1/storage/buckets
func (h *SDKStorageHandler) CreateBucket(c *fiber.Ctx) error {
	pid := sdkProjectID(c)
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

// UpdateBucket updates bucket metadata.
// PATCH /v1/storage/buckets/:bucketId
func (h *SDKStorageHandler) UpdateBucket(c *fiber.Ctx) error {
	pid := sdkProjectID(c)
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

// DeleteBucket deletes a bucket and all its files.
// DELETE /v1/storage/buckets/:bucketId
func (h *SDKStorageHandler) DeleteBucket(c *fiber.Ctx) error {
	pid := sdkProjectID(c)
	id, err := uuid.Parse(c.Params("bucketId"))
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid bucket id")
	}
	if err := h.svcs.DeleteBucket(c.UserContext(), id, pid); err != nil {
		return response.Error(c, fiber.StatusNotFound, err.Error())
	}
	return response.Success(c, fiber.StatusOK, "bucket deleted", fiber.Map{"deleted": true})
}

// GetBucket returns a single bucket.
// GET /v1/storage/buckets/:bucketId
func (h *SDKStorageHandler) GetBucket(c *fiber.Ctx) error {
	pid := sdkProjectID(c)
	id, err := uuid.Parse(c.Params("bucketId"))
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid bucket id")
	}
	bucket, err := h.svcs.GetBucket(c.UserContext(), id, pid)
	if err != nil {
		return response.Error(c, fiber.StatusNotFound, "bucket not found")
	}
	return response.Success(c, fiber.StatusOK, "bucket loaded", bucket)
}

// ── Files ─────────────────────────────────────────────────────────────────────

// UploadFile accepts a multipart/form-data upload from an SDK client.
// POST /v1/storage/files/upload
//
// bucket_id is read from the multipart form fields — never from a JSON
// body. This handler explicitly parses the multipart form (via
// c.MultipartForm()) up front so parse errors and the actual set of field
// names received can be logged distinctly from "the field was empty",
// which made prior "bucket_id is required" reports impossible to diagnose
// from the server side alone.
//
// Required: file, bucket_id.
// Optional: path (defaults to "/"), visibility ("public"|"private"),
// is_public ("true"|"false" — legacy alias for visibility), metadata (a
// JSON object encoded as a string form field), tags (comma-separated).
//
// bucket_id aliases are accepted for backward compatibility with older or
// non-conforming SDK clients that used a different field name. Resolution
// priority: bucket_id, then bucketId, then bucket.
func (h *SDKStorageHandler) UploadFile(c *fiber.Ctx) error {
	pid := sdkProjectID(c)
	contentType := c.Get("Content-Type")

	// ── Gate 1: Content-Type must be multipart/form-data ─────────────────────
	// This endpoint accepts ONLY multipart/form-data. Reject anything else
	// (application/json, x-www-form-urlencoded, missing header, etc.)
	// immediately, with a message that names the actual problem. Without this
	// gate, a JSON request falls through to an empty multipart form and used
	// to surface as the misleading "bucket_id is required" — indistinguishable
	// from a genuinely missing field on a correctly-formed multipart request.
	mediaType := contentType
	if i := strings.IndexByte(mediaType, ';'); i >= 0 {
		mediaType = mediaType[:i] // strip "; boundary=..." / "; charset=..."
	}
	mediaType = strings.TrimSpace(strings.ToLower(mediaType))
	if mediaType != "multipart/form-data" {
		slog.Warn("[storage sdk] upload rejected — wrong Content-Type",
			"project_id", pid,
			"content_type", contentType,
		)
		return response.Error(c, fiber.StatusUnsupportedMediaType,
			"Expected multipart/form-data. Received "+firstNonEmpty(contentType, "(no Content-Type header)")+".")
	}

	// ── Gate 2: the multipart body itself must parse ─────────────────────────
	// Content-Type can claim multipart/form-data while the body is still
	// malformed (missing/bad boundary, truncated body). Surface that
	// distinctly from "field missing" too.
	form, mpErr := c.MultipartForm()
	var formKeys []string
	var boundary string
	if idx := strings.Index(contentType, "boundary="); idx != -1 {
		boundary = contentType[idx+len("boundary="):]
	}
	if mpErr == nil && form != nil {
		for k := range form.Value {
			formKeys = append(formKeys, k)
		}
	}
	if mpErr != nil {
		slog.Warn("[storage sdk] upload rejected — multipart body failed to parse",
			"project_id", pid,
			"content_type", contentType,
			"boundary", boundary,
			"parse_error", mpErr,
		)
		return response.Error(c, fiber.StatusBadRequest, "invalid multipart/form-data body: "+mpErr.Error())
	}

	// Resolve bucket_id, falling back to legacy aliases.
	bucketIDStr, bucketIDSource := "", ""
	for _, candidate := range []string{"bucket_id", "bucketId", "bucket"} {
		if v := c.FormValue(candidate); v != "" {
			bucketIDStr, bucketIDSource = v, candidate
			break
		}
	}

	slog.Debug("[storage sdk] upload request received",
		"project_id", pid,
		"content_type", contentType,
		"boundary", boundary,
		"form_keys", formKeys,
		"bucket_id_value", bucketIDStr,
		"bucket_id_source", bucketIDSource,
		"path", c.FormValue("path", "/"),
	)

	bucketID, err := uuid.Parse(bucketIDStr)
	if err != nil {
		slog.Warn("[storage sdk] upload rejected — bucket_id missing or invalid on a validly-parsed multipart form",
			"project_id", pid,
			"content_type", contentType,
			"form_keys", formKeys,
			"bucket_id_value", bucketIDStr,
			"parse_error", err,
		)
		return response.Error(c, fiber.StatusBadRequest, "bucket_id is required")
	}

	fileHeader, err := c.FormFile("file")
	if err != nil {
		slog.Warn("[storage sdk] upload rejected — file field missing",
			"project_id", pid,
			"content_type", contentType,
			"form_keys", formKeys,
			"error", err,
		)
		return response.Error(c, fiber.StatusBadRequest, "file field is required")
	}

	slog.Debug("[storage sdk] resolved upload fields",
		"project_id", pid,
		"bucket_id", bucketID,
		"filename", fileHeader.Filename,
		"size_bytes", fileHeader.Size,
	)

	f, err := fileHeader.Open()
	if err != nil {
		return response.Error(c, fiber.StatusInternalServerError, "could not open uploaded file")
	}
	defer f.Close()

	// visibility is the documented field name; is_public is kept as a legacy
	// alias so existing callers are unaffected.
	isPublic := c.FormValue("is_public") == "true"
	if v := c.FormValue("visibility"); v != "" {
		isPublic = v == "public"
	}

	var tags []string
	if v := c.FormValue("tags"); v != "" {
		for _, t := range splitAndTrim(v, ",") {
			if t != "" {
				tags = append(tags, t)
			}
		}
	}

	var metadata map[string]interface{}
	if v := c.FormValue("metadata"); v != "" {
		if err := json.Unmarshal([]byte(v), &metadata); err != nil {
			return response.Error(c, fiber.StatusBadRequest, "metadata must be a valid JSON object")
		}
	}

	req := storagedto.UploadFileRequest{
		BucketID: bucketID,
		Path:     c.FormValue("path", "/"),
		Tags:     tags,
		Metadata: metadata,
		IsPublic: isPublic,
	}

	mimeType := fileHeader.Header.Get("Content-Type")
	if mimeType == "" {
		mimeType = "application/octet-stream"
	}

	file, err := h.svcs.UploadFile(c.UserContext(), pid, req,
		fileHeader.Filename, mimeType, fileHeader.Size, f, nil)
	if err != nil {
		slog.Warn("[storage sdk] upload failed after provider/persistence step",
			"project_id", pid, "bucket_id", bucketID, "filename", fileHeader.Filename, "error", err,
		)
		switch err {
		case storageerrors.ErrBucketNotFound:
			return response.Error(c, fiber.StatusNotFound, err.Error())
		case storageerrors.ErrFileSizeExceeded, storageerrors.ErrFileTypeNotAllowed,
			storageerrors.ErrBucketQuotaExceeded, storageerrors.ErrBucketInactive,
			storageerrors.ErrInvalidPath:
			return response.Error(c, fiber.StatusBadRequest, err.Error())
		case storageerrors.ErrProviderNotConfigured, storageerrors.ErrProviderNotEnabled:
			return response.Error(c, fiber.StatusBadRequest, "storage provider not configured")
		default:
			return response.Error(c, fiber.StatusInternalServerError, "upload failed")
		}
	}
	slog.Debug("[storage sdk] upload succeeded — Cloudinary + database persistence complete",
		"project_id", pid, "bucket_id", bucketID, "filename", fileHeader.Filename,
	)
	return response.Success(c, fiber.StatusCreated, "file uploaded", file)
}

// splitAndTrim splits s on sep and trims whitespace from each resulting piece.
func splitAndTrim(s, sep string) []string {
	raw := strings.Split(s, sep)
	out := make([]string, len(raw))
	for i, v := range raw {
		out[i] = strings.TrimSpace(v)
	}
	return out
}

// firstNonEmpty returns s if non-empty, otherwise fallback.
func firstNonEmpty(s, fallback string) string {
	if s == "" {
		return fallback
	}
	return s
}

// ListFiles returns files in a bucket with pagination.
// GET /v1/storage/buckets/:bucketId/files
func (h *SDKStorageHandler) ListFiles(c *fiber.Ctx) error {
	pid := sdkProjectID(c)
	bucketID, err := uuid.Parse(c.Params("bucketId"))
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid bucket id")
	}
	limit, _ := strconv.Atoi(c.Query("limit", "20"))
	offset, _ := strconv.Atoi(c.Query("offset", "0"))
	if limit <= 0 || limit > 100 {
		limit = 20
	}
	files, total, err := h.svcs.ListFiles(c.UserContext(), pid, bucketID, limit, offset)
	if err != nil {
		return response.Error(c, fiber.StatusInternalServerError, "failed to list files")
	}
	return response.Success(c, fiber.StatusOK, "files loaded", fiber.Map{
		"files": files, "total": total, "limit": limit, "offset": offset,
	})
}

// GetFile returns metadata for a single file.
// GET /v1/storage/files/:fileId
func (h *SDKStorageHandler) GetFile(c *fiber.Ctx) error {
	pid := sdkProjectID(c)
	id, err := uuid.Parse(c.Params("fileId"))
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid file id")
	}
	file, err := h.svcs.GetFile(c.UserContext(), id, pid)
	if err != nil {
		return response.Error(c, fiber.StatusNotFound, "file not found")
	}
	return response.Success(c, fiber.StatusOK, "file loaded", file)
}

// DeleteFile soft-deletes a file and removes it from the provider.
// DELETE /v1/storage/files/:fileId
func (h *SDKStorageHandler) DeleteFile(c *fiber.Ctx) error {
	pid := sdkProjectID(c)
	id, err := uuid.Parse(c.Params("fileId"))
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid file id")
	}
	if err := h.svcs.DeleteFile(c.UserContext(), id, pid, nil); err != nil {
		return response.Error(c, fiber.StatusNotFound, "file not found")
	}
	return response.Success(c, fiber.StatusOK, "file deleted", fiber.Map{"deleted": true})
}

// ── Uploads ───────────────────────────────────────────────────────────────────

// InitiateUpload starts a resumable chunked upload session.
// POST /v1/storage/uploads
func (h *SDKStorageHandler) InitiateUpload(c *fiber.Ctx) error {
	pid := sdkProjectID(c)
	var req storagedto.InitiateUploadRequest
	if err := c.BodyParser(&req); err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid request body")
	}
	if req.FileName == "" || req.TotalSize <= 0 {
		return response.Error(c, fiber.StatusBadRequest, "file_name and total_size are required")
	}
	userID := uploadOwner(c)
	if userID == nil {
		return response.Error(c, 401, "upload identity required")
	}
	upload, err := h.svcs.InitiateUpload(c.UserContext(), pid, req, userID)
	if err != nil {
		return uploadhttp.Failure(c, err)
	}
	return response.Success(c, fiber.StatusCreated, "upload initiated", upload)
}

// CreateFileToken creates a time-limited signed-URL access token for a private file.
// POST /v1/storage/files/:fileId/tokens
func (h *SDKStorageHandler) CreateFileToken(c *fiber.Ctx) error {
	pid := sdkProjectID(c)
	fileID, err := uuid.Parse(c.Params("fileId"))
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid file id")
	}
	var req storagedto.CreateAccessTokenRequest
	if err := c.BodyParser(&req); err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid request body")
	}
	req.FileID = fileID
	if req.ExpiresIn <= 0 {
		req.ExpiresIn = 3600
	}
	const maxExpiresIn = 7 * 24 * 60 * 60 // 7 days
	if req.ExpiresIn > maxExpiresIn {
		req.ExpiresIn = maxExpiresIn
	}
	token, err := h.svcs.CreateAccessToken(c.UserContext(), pid, req, nil)
	if errors.Is(err, storageerrors.ErrFileNotFound) {
		return response.Error(c, fiber.StatusNotFound, err.Error())
	}
	if err != nil {
		slog.Error("storage: create access token failed", "project", pid, "error", err)
		return response.Error(c, fiber.StatusInternalServerError, "could not create access token")
	}
	token.SignedURL = c.BaseURL() + token.SignedURL
	return response.Success(c, fiber.StatusCreated, "token created", token)
}

// DownloadByToken redeems an access token. The token is the only credential,
// so the route takes no API key.
// GET /v1/storage/files/download?token=…
func (h *SDKStorageHandler) DownloadByToken(c *fiber.Ctx) error {
	// Fiber also routes HEAD here; a link preview must not spend a download.
	if c.Method() != fiber.MethodGet {
		return c.SendStatus(fiber.StatusMethodNotAllowed)
	}
	d, err := h.svcs.RedeemAccessToken(c.UserContext(), c.Query("token"), c.IP())
	if errors.Is(err, storageerrors.ErrAccessTokenNotFound) || errors.Is(err, storageerrors.ErrFileNotFound) {
		return response.Error(c, fiber.StatusNotFound, "download link is invalid or no longer available")
	}
	if err != nil {
		slog.Error("storage: token download failed", "error", err)
		return response.Error(c, fiber.StatusBadGateway, "file is temporarily unavailable")
	}
	return SendDelivery(c, d)
}

// SendDelivery writes an authorized file delivery to the client.
func SendDelivery(c *fiber.Ctx, d *storageservice.Delivery) error {
	c.Set("Cache-Control", "private, no-store")
	c.Set("Referrer-Policy", "no-referrer")
	if d.Body == nil {
		return c.Redirect(d.RedirectURL, fiber.StatusFound)
	}
	// Uploaded content is untrusted: never let it render in the API's origin.
	c.Set("X-Content-Type-Options", "nosniff")
	c.Set("Content-Security-Policy", "sandbox; default-src 'none'")
	c.Attachment(d.File.Name)
	c.Set("Content-Type", d.File.MimeType)
	return c.SendStream(d.Body, int(d.File.SizeBytes))
}

func (h *SDKStorageHandler) Upload(action storageservice.UploadAction) fiber.Handler {
	return func(c *fiber.Ctx) error {
		pid := sdkProjectID(c)
		actor := uploadOwner(c)
		if actor == nil {
			return response.Error(c, 401, "upload identity required")
		}
		return uploadhttp.Handle(c, h.svcs, pid, actor, action)
	}
}
