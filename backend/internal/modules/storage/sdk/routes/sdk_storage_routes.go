// Package routes registers the SDK-facing storage routes.
//
// Route table — API-key protected:
//
//	POST   /v1/storage/buckets                          — create bucket (write key)
//	GET    /v1/storage/buckets                          — list active buckets (read key)
//	GET    /v1/storage/buckets/:bucketId                — get bucket (read key)
//	PATCH  /v1/storage/buckets/:bucketId                — update bucket (write key)
//	DELETE /v1/storage/buckets/:bucketId                — delete bucket (delete key)
//	GET    /v1/storage/buckets/:bucketId/files          — list files in bucket (read key)
//	POST   /v1/storage/files/upload                     — upload file (multipart, write key)
//	GET    /v1/storage/files/:fileId                    — get file metadata (read key)
//	DELETE /v1/storage/files/:fileId                    — delete file (write key)
//	POST   /v1/storage/files/:fileId/tokens             — create access token (storage.manage)
//	GET    /v1/storage/files/download?token=…           — redeem access token (no key)
//	POST   /v1/storage/uploads                          — initiate chunked upload (write key)
//	GET    /v1/storage/uploads/:uploadId                — get upload session status (read key)
//
// ARCH-08 (workstream C, ARCH-F06): bucket create/update/delete need the
// project's "storage.manage" policy (default false); file upload, chunked
// upload initiation and file delete need "storage.write" (default "auth":
// a signed-in user). Trusted server keys pass both. A valid end-user access
// token, when sent, is validated for the key's project and is the policy
// subject; an invalid token is 401. Read routes are unchanged.
package sdkstorageroutes

import (
	"github.com/gofiber/fiber/v2"
	"superso.io/core/internal/authz"
	apiKeyRepo "superso.io/core/internal/modules/apikey/repository"
	extMiddleware "superso.io/core/internal/modules/extauth/middleware"
	sdkStorageHandler "superso.io/core/internal/modules/storage/sdk/handler"
	storageservice "superso.io/core/internal/modules/storage/service"
)

// RegisterSDKStorageRoutes mounts all SDK storage routes on the Fiber app.
func RegisterSDKStorageRoutes(
	app *fiber.App,
	svcs *storageservice.StorageServices,
	akRepo apiKeyRepo.APIKeyRepository,
	jwtSecret string,
) {
	h := sdkStorageHandler.NewSDKStorageHandler(svcs)

	readKey := func() fiber.Handler { return extMiddleware.APIKeyMiddleware(akRepo, "read") }
	writeKey := func() fiber.Handler { return extMiddleware.APIKeyMiddleware(akRepo, "write") }
	deleteKey := func() fiber.Handler { return extMiddleware.APIKeyMiddleware(akRepo, "delete") }
	user := extMiddleware.OptionalUserAuthMiddleware(jwtSecret)
	manage := extMiddleware.RequirePolicy(authz.PolicyStorageManage)
	write := extMiddleware.RequirePolicy(authz.PolicyStorageWrite)

	s := app.Group("/v1/storage")

	// Buckets — management (write/delete) + read
	s.Post("/buckets", writeKey(), user, manage, h.CreateBucket)
	s.Get("/buckets", readKey(), h.ListBuckets)
	s.Get("/buckets/:bucketId", readKey(), h.GetBucket)
	s.Patch("/buckets/:bucketId", writeKey(), user, manage, h.UpdateBucket)
	s.Delete("/buckets/:bucketId", deleteKey(), user, manage, h.DeleteBucket)
	s.Get("/buckets/:bucketId/files", readKey(), h.ListFiles)

	// Files — literal routes must come before :fileId param routes
	s.Post("/files/upload", writeKey(), user, write, h.UploadFile)
	// The access token is the credential: no API key, so the URL can be shared.
	s.Get("/files/download", h.DownloadByToken)
	s.Get("/files/:fileId", readKey(), h.GetFile)
	// A token grants read access to any file it names, and SDK uploads record no
	// owner, so minting one is a management action, not an ordinary write.
	s.Post("/files/:fileId/tokens", writeKey(), user, manage, h.CreateFileToken)
	s.Delete("/files/:fileId", writeKey(), user, write, h.DeleteFile)

	// Chunked uploads
	s.Post("/uploads", writeKey(), user, write, h.InitiateUpload)
	s.Get("/uploads/:uploadId", readKey(), user, h.Upload(storageservice.UploadStatus))
	s.Put("/uploads/:uploadId/parts/:index", writeKey(), user, write, h.Upload(storageservice.UploadPart))
	s.Post("/uploads/:uploadId/complete", writeKey(), user, write, h.Upload(storageservice.UploadComplete))
	s.Delete("/uploads/:uploadId", writeKey(), user, write, h.Upload(storageservice.UploadAbort))
}
