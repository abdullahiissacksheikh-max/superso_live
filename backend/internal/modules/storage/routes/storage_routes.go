// Package routes registers all admin dashboard REST API routes for the storage module.
//
// All routes are mounted under:
//
//	/api/v1/projects/:projectId/storage/
//
// Route table:
//
//	GET    /overview                                    — project storage overview
//	GET    /buckets                                     — list buckets
//	POST   /buckets                                     — create bucket
//	GET    /buckets/:bucketId                           — get bucket
//	PATCH  /buckets/:bucketId                           — update bucket
//	DELETE /buckets/:bucketId                           — delete bucket
//	GET    /buckets/:bucketId/files                     — list files in bucket
//	POST   /files/upload                                — upload file (multipart)
//	GET    /files/:fileId                               — get file metadata
//	PATCH  /files/:fileId                               — update file metadata
//	DELETE /files/:fileId                               — delete file
//	GET    /files/:fileId/tokens                        — list access tokens for file
//	POST   /files/:fileId/tokens                        — create signed URL token
//	DELETE /files/:fileId/tokens/:tokenId               — revoke access token
//	POST   /uploads/initiate                            — initiate chunked upload
//	GET    /uploads                                     — list upload sessions
//	GET    /uploads/:uploadId                           — get upload session status
//	GET    /providers                                   — list provider configs
//	PUT    /providers                                   — upsert provider config
//	GET    /usage                                       — usage summary (?days=30)
//	GET    /logs                                        — activity audit log
//	GET    /webhooks                                    — list webhooks
//	POST   /webhooks                                    — create webhook
//	GET    /webhooks/:webhookId                         — get webhook
//	PATCH  /webhooks/:webhookId                         — update webhook
//	DELETE /webhooks/:webhookId                         — delete webhook
package storageroutes

import (
	"github.com/gofiber/fiber/v2"
	"superso.io/core/internal/middleware"
	storagehandler "superso.io/core/internal/modules/storage/handler"
	storageservice "superso.io/core/internal/modules/storage/service"
)

func RegisterStorageRoutes(api fiber.Router, svcs *storageservice.StorageServices, jwtSecret string) {
	h := storagehandler.NewStorageHandler(svcs)

	s := api.Group("/projects/:projectId/storage")
	s.Use(middleware.JWTProtected(jwtSecret))

	// Overview
	s.Get("/overview", h.GetOverview)

	// Buckets
	s.Get("/buckets", h.ListBuckets)
	s.Post("/buckets", h.CreateBucket)
	s.Get("/buckets/:bucketId", h.GetBucket)
	s.Patch("/buckets/:bucketId", h.UpdateBucket)
	s.Delete("/buckets/:bucketId", h.DeleteBucket)

	// Files inside a bucket
	s.Get("/buckets/:bucketId/files", h.ListFiles)

	// Files — direct operations
	s.Post("/files/upload", h.UploadFile)
	s.Get("/files/:fileId", h.GetFile)
	s.Patch("/files/:fileId", h.UpdateFile)
	s.Delete("/files/:fileId", h.DeleteFile)

	// Signed URL / access tokens per file
	s.Get("/files/:fileId/tokens", h.ListAccessTokens)
	s.Post("/files/:fileId/tokens", h.CreateAccessToken)
	s.Delete("/files/:fileId/tokens/:tokenId", h.RevokeAccessToken)

	// Uploads
	s.Post("/uploads/initiate", h.InitiateUpload)
	s.Get("/uploads", h.ListUploads)
	s.Get("/uploads/:uploadId", h.GetUpload)
	s.Put("/uploads/:uploadId/parts/:index", h.Upload(storageservice.UploadPart))
	s.Post("/uploads/:uploadId/complete", h.Upload(storageservice.UploadComplete))
	s.Delete("/uploads/:uploadId", h.Upload(storageservice.UploadAbort))

	// Provider configuration
	s.Get("/providers", h.ListProviderConfigs)
	s.Put("/providers", h.UpsertProviderConfig)

	// Usage & analytics
	s.Get("/usage", h.GetUsage)

	// Audit logs
	s.Get("/logs", h.ListActivityLogs)

	// Webhooks
	s.Get("/webhooks", h.ListWebhooks)
	s.Post("/webhooks", h.CreateWebhook)
	s.Get("/webhooks/:webhookId", h.GetWebhook)
	s.Patch("/webhooks/:webhookId", h.UpdateWebhook)
	s.Delete("/webhooks/:webhookId", h.DeleteWebhook)
}
