// Package dto contains all Data Transfer Objects for the database module.
package dto

// CreateCollectionRequest is sent when creating a new collection.
type CreateCollectionRequest struct {
	Name     string `json:"name"`
	Path     string `json:"path"`      // optional; defaults to name if omitted
	ParentPath *string `json:"parent_path,omitempty"` // for subcollections
}

// RenameCollectionRequest renames an existing collection.
type RenameCollectionRequest struct {
	NewName string `json:"new_name"`
}

// CollectionResponse is the API response shape for a collection.
type CollectionResponse struct {
	ID            string  `json:"id"`
	Path          string  `json:"path"`
	Name          string  `json:"name"`
	ParentPath    *string `json:"parent_path,omitempty"`
	DocumentCount int64   `json:"document_count"`
	SizeBytes     int64   `json:"size_bytes"`
	CreatedAt     string  `json:"created_at"`
	UpdatedAt     string  `json:"updated_at"`
}
