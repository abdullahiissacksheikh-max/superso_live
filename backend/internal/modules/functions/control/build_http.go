package control

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"mime"
	"mime/multipart"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"github.com/valyala/fasthttp"
	"superso.io/core/internal/middleware"
	"superso.io/core/internal/modules/functions/artifact"
	"superso.io/core/internal/modules/functions/buildplane"
	fnruntime "superso.io/core/internal/modules/functions/runtime"
	"superso.io/core/pkg/response"
)

// BuildService has no compiler or subprocess entry point. The native Store
// requires qualified custody and build-policy attestations; absent hooks deny.
type BuildService interface {
	UploadSource(context.Context, buildplane.Principal, uuid.UUID, uuid.UUID, fnruntime.SourceManifest, []byte, string) (buildplane.Source, error)
	ValidateSource(context.Context, buildplane.Principal, uuid.UUID, uuid.UUID, uuid.UUID) (buildplane.Validation, error)
	CreateBuild(context.Context, buildplane.Principal, uuid.UUID, uuid.UUID, uuid.UUID) (buildplane.Build, error)
	CancelBuild(context.Context, buildplane.Principal, uuid.UUID, uuid.UUID, uuid.UUID, string) (buildplane.Build, error)
	RetryBuild(context.Context, buildplane.Principal, uuid.UUID, uuid.UUID, uuid.UUID, bool) (buildplane.Build, error)
	DownloadSource(context.Context, buildplane.Principal, uuid.UUID, uuid.UUID) ([]byte, string, error)
}

const sourceWireLimit = artifact.MaxSourceBytes + (128 << 10)

// SourceRequestBudget preserves every other route's existing body budget. The
// configured server must disable eager multipart parsing so an unauthenticated
// upload cannot spill source bytes to a host temp file. Handlers parse in memory
// only after the native JWT/owner limiter and enforce each part independently.
func SourceRequestBudget(h *fasthttp.RequestHeader) fasthttp.RequestConfig {
	if string(h.Method()) != "POST" {
		return fasthttp.RequestConfig{}
	}
	path := strings.Split(string(h.RequestURI()), "?")[0]
	parts := strings.Split(path, "/")
	if len(parts) != 8 || parts[0] != "" || parts[1] != "api" || parts[2] != "v1" || parts[3] != "projects" || parts[5] != "functions" || parts[7] != "sources" {
		return fasthttp.RequestConfig{}
	}
	p, e := uuid.Parse(parts[4])
	f, err := uuid.Parse(parts[6])
	if e != nil || err != nil || p == uuid.Nil || f == uuid.Nil {
		return fasthttp.RequestConfig{}
	}
	return fasthttp.RequestConfig{MaxRequestBodySize: sourceWireLimit, ReadTimeout: 30 * time.Second}
}
func registerBuild(router fiber.Router, service BuildService) {
	base := "/projects/:projectId/functions/:functionId"
	router.Post(base+"/sources", func(c *fiber.Ctx) error { return buildRequest(c, service, "upload") })
	router.Post(base+"/sources/:sourceId/validate", func(c *fiber.Ctx) error { return buildRequest(c, service, "validate") })
	router.Post(base+"/builds", func(c *fiber.Ctx) error { return buildRequest(c, service, "create") })
	router.Post(base+"/builds/:buildId/cancel", func(c *fiber.Ctx) error { return buildRequest(c, service, "cancel") })
	router.Post(base+"/builds/:buildId/retry", func(c *fiber.Ctx) error { return buildRequest(c, service, "retry") })
	router.Get(base+"/sources/:sourceId/content", func(c *fiber.Ctx) error { return buildRequest(c, service, "download") })
}
func buildError(c *fiber.Ctx, e error) error {
	switch {
	case errors.Is(e, buildplane.ErrRate):
		var limit *buildplane.RateError
		if !errors.As(e, &limit) || limit.RetryAfterSeconds < 1 || limit.RetryAfterSeconds > 60 {
			return httpError(c, ErrUnavailable)
		}
		c.Set("Retry-After", strconv.Itoa(limit.RetryAfterSeconds))
		return response.AuthError(c, 429, "RATE_LIMITED", "Functions build rate exhausted", limit.RetryAfterSeconds, nil)
	case errors.Is(e, buildplane.ErrInvalid):
		e = ErrInvalid
	case errors.Is(e, buildplane.ErrNotFound):
		e = ErrNotFound
	case errors.Is(e, buildplane.ErrConflict):
		e = ErrConflict
	case errors.Is(e, buildplane.ErrRuntimeUnsupported):
		e = ErrRuntimeUnsupported
	case errors.Is(e, buildplane.ErrQuota):
		// Capacity may require operator action or deletion; this is a minimum
		// retry delay, never a promise that quota will be available after 60s.
		c.Set("Retry-After", "60")
		return response.AuthError(c, 429, "QUOTA_EXCEEDED", "Functions build or storage quota exceeded", 60, nil)
	}
	return mutationError(c, e)
}
func buildRequest(c *fiber.Ctx, service BuildService, operation string) error {
	p, e := principal(c)
	if e != nil {
		return buildError(c, e)
	}
	fid, e := paramID(c, "functionId")
	if e != nil {
		return buildError(c, e)
	}
	if len(c.Context().URI().QueryString()) != 0 {
		return buildError(c, ErrInvalid)
	}
	principal := buildplane.Principal{ProjectID: p.ProjectID, DeveloperID: p.DeveloperID}
	var target, key uuid.UUID
	switch operation {
	case "validate", "download":
		target, e = paramID(c, "sourceId")
	case "cancel", "retry":
		target, e = paramID(c, "buildId")
	}
	if e != nil {
		return buildError(c, e)
	}
	if service == nil {
		return buildError(c, ErrUnavailable)
	}
	if operation == "download" {
		if len(c.Body()) != 0 {
			return buildError(c, ErrInvalid)
		}
		data, digest, err := service.DownloadSource(c.UserContext(), principal, fid, target)
		if err != nil {
			return buildError(c, err)
		}
		defer clear(data)
		sum := sha256.Sum256(data)
		if len(data) == 0 || len(data) > artifact.MaxSourceBytes || hex.EncodeToString(sum[:]) != digest {
			return buildError(c, ErrUnavailable)
		}
		c.Set("Content-Type", "application/octet-stream")
		c.Set("X-Content-SHA256", digest)
		c.Set("Content-Disposition", `attachment; filename="source.zip"`)
		c.Set("X-Content-Type-Options", "nosniff")
		return c.Send(append([]byte(nil), data...))
	}
	if operation == "upload" {
		if !middleware.BrowserOriginAllowed(c, false) {
			return mutationError(c, errOrigin)
		}
		key, e = uuid.Parse(c.Get("Idempotency-Key"))
		if e != nil || key == uuid.Nil {
			return buildError(c, ErrInvalid)
		}
		if len(c.Body()) > sourceWireLimit {
			return mutationError(c, errPayload)
		}
		archive, manifest, digest, err := parseSourceUpload(c.Get("Content-Type"), c.Body())
		if err != nil {
			if errors.Is(err, errMedia) {
				return response.CodedError(c, 415, "UNSUPPORTED_MEDIA_TYPE", "Multipart source upload required")
			}
			return buildError(c, err)
		}
		defer clear(archive)
		v, err := service.UploadSource(c.UserContext(), principal, fid, key, manifest, archive, digest)
		if err != nil {
			return buildError(c, err)
		}
		return response.Success(c, 201, "Source uploaded", v)
	}
	key, e = managementMutation(c, operation != "validate")
	if e != nil {
		return mutationError(c, e)
	}
	switch operation {
	case "validate":
		if len(c.Body()) != 0 {
			return buildError(c, ErrInvalid)
		}
		v, err := service.ValidateSource(c.UserContext(), principal, fid, target, key)
		if err != nil {
			return buildError(c, err)
		}
		return response.Success(c, 200, "Source validated", v)
	case "create":
		var req struct {
			SourceID uuid.UUID `json:"source_id"`
		}
		if exactBuildFields(c, []string{"source_id"}, &req) != nil || req.SourceID == uuid.Nil {
			return buildError(c, ErrInvalid)
		}
		v, err := service.CreateBuild(c.UserContext(), principal, fid, req.SourceID, key)
		if err != nil {
			return buildError(c, err)
		}
		return c.Status(202).JSON(response.Response{Success: true, Message: "Build accepted", Data: v})
	case "cancel":
		var req struct {
			Reason string `json:"reason"`
		}
		if exactBuildFields(c, []string{"reason"}, &req) != nil || utf8.RuneCountInString(req.Reason) > 200 {
			return buildError(c, ErrInvalid)
		}
		v, err := service.CancelBuild(c.UserContext(), principal, fid, target, key, req.Reason)
		if err != nil {
			return buildError(c, err)
		}
		return c.Status(202).JSON(response.Response{Success: true, Message: "Build cancellation requested", Data: v})
	case "retry":
		var req struct {
			Acknowledge bool `json:"acknowledge_duplicate_risk"`
		}
		if exactBuildFields(c, []string{"acknowledge_duplicate_risk"}, &req) != nil {
			return buildError(c, ErrInvalid)
		}
		v, err := service.RetryBuild(c.UserContext(), principal, fid, target, key, req.Acknowledge)
		if err != nil {
			return buildError(c, err)
		}
		return c.Status(202).JSON(response.Response{Success: true, Message: "Build retry accepted", Data: v})
	}
	return buildError(c, ErrInvalid)
}
func exactBuildFields(c *fiber.Ctx, keys []string, v any) error {
	var fields map[string]json.RawMessage
	if json.Unmarshal(c.Body(), &fields) != nil || len(fields) != len(keys) {
		return ErrInvalid
	}
	for _, key := range keys {
		if _, ok := fields[key]; !ok {
			return ErrInvalid
		}
	}
	return strictFields(c, keys, v)
}
func parseSourceUpload(contentType string, body []byte) ([]byte, fnruntime.SourceManifest, string, error) {
	var manifest fnruntime.SourceManifest
	media, params, e := mime.ParseMediaType(contentType)
	if e != nil || media != "multipart/form-data" || params["boundary"] == "" {
		return nil, manifest, "", errMedia
	}
	if len(body) > sourceWireLimit {
		return nil, manifest, "", errPayload
	}
	reader := multipart.NewReader(bytes.NewReader(body), params["boundary"])
	seen := map[string]bool{}
	var archive []byte
	digest := ""
	failure := func(err error) ([]byte, fnruntime.SourceManifest, string, error) {
		clear(archive)
		return nil, manifest, "", err
	}
	for {
		part, err := reader.NextRawPart()
		if err == io.EOF {
			break
		}
		if err != nil {
			return failure(ErrInvalid)
		}
		name := part.FormName()
		if seen[name] || (name != "archive" && name != "manifest" && name != "sha256") || len(part.Header.Values("Content-Disposition")) != 1 || part.Header.Get("Content-Transfer-Encoding") != "" {
			part.Close()
			return failure(ErrInvalid)
		}
		seen[name] = true
		limit := int64(64 << 10)
		if name == "archive" {
			limit = artifact.MaxSourceBytes
		}
		if name == "sha256" {
			limit = 64
		}
		data, err := io.ReadAll(io.LimitReader(part, limit+1))
		part.Close()
		if err != nil || int64(len(data)) > limit {
			clear(data)
			return failure(errPayload)
		}
		switch name {
		case "archive":
			if len(data) == 0 {
				clear(data)
				return failure(ErrInvalid)
			}
			archive = data
		case "sha256":
			digest = string(data)
			clear(data)
		case "manifest":
			typ, _, err := mime.ParseMediaType(part.Header.Get("Content-Type"))
			if err != nil || typ != "application/json" || fnruntime.ValidateJSON(data, 64<<10) != nil {
				clear(data)
				return failure(ErrInvalid)
			}
			var fields map[string]json.RawMessage
			err = json.Unmarshal(data, &fields)
			if err != nil || len(fields) != 5 {
				clear(data)
				return failure(ErrInvalid)
			}
			for _, key := range []string{"runtime_id", "entry_point", "dependency_manifest", "lockfile", "protocol"} {
				raw, ok := fields[key]
				if !ok || bytes.Equal(raw, []byte("null")) {
					clear(data)
					return failure(ErrInvalid)
				}
			}
			dec := json.NewDecoder(bytes.NewReader(data))
			dec.DisallowUnknownFields()
			err = dec.Decode(&manifest)
			clear(data)
			if err != nil {
				return failure(ErrInvalid)
			}
		}
	}
	if len(seen) != 3 {
		return failure(ErrInvalid)
	}
	sum := sha256.Sum256(archive)
	if digest != hex.EncodeToString(sum[:]) {
		return failure(ErrInvalid)
	}
	return archive, manifest, digest, nil
}
