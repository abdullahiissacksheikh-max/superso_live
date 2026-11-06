package dto

// CreateSavedQueryRequest saves a new named query definition.
type CreateSavedQueryRequest struct {
	Name       string        `json:"name"`
	Collection string        `json:"collection"`
	Where      []WhereClause `json:"where,omitempty"`
	OrderBy    []OrderClause `json:"order_by,omitempty"`
	Limit      int           `json:"limit,omitempty"`
	Select     []string      `json:"select,omitempty"`
	Distinct   string        `json:"distinct,omitempty"`
}

// RenameSavedQueryRequest renames an existing saved query. The query
// definition itself (collection/where/order_by/...) is immutable through
// this endpoint — delete and re-save to change it.
type RenameSavedQueryRequest struct {
	Name string `json:"name"`
}

// SetFavoriteRequest toggles a saved query's favorite flag.
type SetFavoriteRequest struct {
	IsFavorite bool `json:"is_favorite"`
}

// DuplicateSavedQueryRequest clones an existing saved query under a new name.
type DuplicateSavedQueryRequest struct {
	Name string `json:"name"`
}

// SavedQueryResponse is the API response shape for a saved query.
type SavedQueryResponse struct {
	ID         string        `json:"id"`
	Name       string        `json:"name"`
	Collection string        `json:"collection"`
	Where      []WhereClause `json:"where,omitempty"`
	OrderBy    []OrderClause `json:"order_by,omitempty"`
	Limit      int           `json:"limit,omitempty"`
	Select     []string      `json:"select,omitempty"`
	Distinct   string        `json:"distinct,omitempty"`
	IsFavorite bool          `json:"is_favorite"`
	CreatedBy  *string       `json:"created_by,omitempty"`
	CreatedAt  string        `json:"created_at"`
	UpdatedAt  string        `json:"updated_at"`
}
