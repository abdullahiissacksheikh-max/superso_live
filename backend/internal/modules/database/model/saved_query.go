package model

import (
	"time"

	"github.com/google/uuid"
)

// SavedQueryBody is the reusable, structured part of a saved query — the
// same shape a developer would otherwise re-enter into the Query Engine
// dashboard screen each time (docs/database.md §11's Query Object, minus
// `collection` — stored as its own top-level SavedQuery.Collection field —
// and minus pagination cursors/`explain`, which are per-run diagnostics, not
// something meaningful to "save").
type SavedQueryBody struct {
	Where    []QueryFilter  `json:"where,omitempty"`
	OrderBy  []QueryOrderBy `json:"order_by,omitempty"`
	Limit    int            `json:"limit,omitempty"`
	Select   []string       `json:"select,omitempty"`
	Distinct string         `json:"distinct,omitempty"`
}

// SavedQuery is a developer-named, reusable query definition scoped to a
// project. Saved queries are an admin-dashboard-only concept — there is no
// SDK/REST surface for external applications to save or run one; the
// dashboard's Query Engine screen loads a saved query's Body back into its
// own filter/sort builder and executes it through the existing
// POST /database/query endpoint like any other query.
type SavedQuery struct {
	ID         uuid.UUID      `json:"id"`
	ProjectID  uuid.UUID      `json:"project_id"`
	Name       string         `json:"name"`
	Collection string         `json:"collection"`
	Body       SavedQueryBody `json:"query"`
	IsFavorite bool           `json:"is_favorite"`
	CreatedBy  *string        `json:"created_by,omitempty"`
	CreatedAt  time.Time      `json:"created_at"`
	UpdatedAt  time.Time      `json:"updated_at"`
}
