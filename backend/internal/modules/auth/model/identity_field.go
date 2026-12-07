package model

// IdentityField defines one project-owned custom profile field. Its value is
// stored in auth_users.metadata and never affects platform authorization.
type IdentityField struct {
	Key           string      `json:"key"`
	Type          string      `json:"type"` // string, number, boolean
	Required      bool        `json:"required"`
	DefaultValue  interface{} `json:"default_value,omitempty"`
	VisibleToUser bool        `json:"visible_to_user"`
	WritableByUser bool       `json:"writable_by_user"`
	MaxLength     int         `json:"max_length"`
}
