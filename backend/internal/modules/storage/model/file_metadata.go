package storagemodel

import "github.com/google/uuid"

// FileMetadata is a bounded native read projection. Ancestry is retained for
// internal authorization; provider configuration and arbitrary metadata are never
// loaded by this read. API-specific callers must project their approved fields.
type FileMetadata struct {
	ID, ProjectID, BucketID uuid.UUID
	Name, MIMEType          string
	SizeBytes               int64
}
