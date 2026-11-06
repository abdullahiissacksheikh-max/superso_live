// Package model contains all domain models for the database module.
package model

import (
	"time"

	"github.com/google/uuid"
)

// Collection represents a named group of documents within a project.
// Top-level collections have no ParentPath. Subcollections carry the
// full parent document path as ParentPath (e.g. "users/abc123").
type Collection struct {
	ID            uuid.UUID `json:"id"`
	ProjectID     uuid.UUID `json:"project_id"`
	Path          string    `json:"path"`           // e.g. "users" or "users/abc/posts"
	Name          string    `json:"name"`           // last segment of path
	ParentPath    *string   `json:"parent_path"`    // nil for top-level
	DocumentCount int64     `json:"document_count"`
	SizeBytes     int64     `json:"size_bytes"`
	IsDeleted     bool      `json:"is_deleted"`
	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"updated_at"`
}
