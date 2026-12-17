package model

import (
	"errors"
	"time"

	"github.com/google/uuid"
)

// RuleAccess represents a single access control expression for a collection.
// It can be a boolean (allow/deny all) or a string expression.
// Examples:
//
//	true          → allow all
//	false         → deny all
//	"auth"        → allow only authenticated users
//	"owner"       → allow only the document owner (request.auth.uid == resource.data.user_id)
//	"admin"       → allow only users with role=="admin"
type RuleAccess interface{}

// Rules defines the complete security policy for one collection (or the project default).
var (
	ErrRuleNotFound        = errors.New("rule not found")
	ErrRuleVersionConflict = errors.New("rule version conflict")
	ErrDefaultRuleRequired = errors.New("default rule cannot be deleted")
)

// RuleRevision is an immutable rule snapshot; rollback appends a new revision.
type RuleRevision struct {
	ProjectID uuid.UUID `json:"project_id"`
	ScopeKey  string    `json:"scope_key"`
	Revision  int       `json:"revision"`
	Rules     RuleSet   `json:"rules"`
	ActorID   string    `json:"actor_id"`
	Source    string    `json:"source"`
	CreatedAt time.Time `json:"created_at"`
}

// RuleEvent is immutable deployment/configuration history. Revision identifies
// referenced immutable content; a delete event has no replacement content.
type RuleEvent struct {
	ID           uuid.UUID
	HeadRevision int64
	Revision     *int
	Event        string
	ActorID      string
	CreatedAt    time.Time
}

type Rules struct {
	HeadRevision int64      `json:"head_revision,string"`
	LiveRevision *int       `json:"live_revision,omitempty"`
	LiveRules    *RuleSet   `json:"live_rules,omitempty"`
	IsDeleted    bool       `json:"is_deleted"`
	ID           uuid.UUID  `json:"id"`
	ProjectID    uuid.UUID  `json:"project_id"`
	Collection   *string    `json:"collection"` // nil = project default
	Rules        RuleSet    `json:"rules"`
	Version      int        `json:"version"`
	IsDeployed   bool       `json:"is_deployed"`
	DeployedAt   *time.Time `json:"deployed_at,omitempty"`
	DeployedBy   *string    `json:"deployed_by,omitempty"`
	CreatedAt    time.Time  `json:"created_at"`
	UpdatedAt    time.Time  `json:"updated_at"`
}

// RuleSet is the full set of access rules for a collection.
type RuleSet struct {
	Read   interface{} `json:"read"`  // bool | string | map
	Write  interface{} `json:"write"` // bool | string | map
	Create interface{} `json:"create,omitempty"`
	Update interface{} `json:"update,omitempty"`
	Delete interface{} `json:"delete,omitempty"`
	List   interface{} `json:"list,omitempty"`
}

// DefaultRuleSet is the project default — deny everything.
var DefaultRuleSet = RuleSet{
	Read:  false,
	Write: false,
}

// PublicRuleSet allows everyone to read and write.
var PublicRuleSet = RuleSet{
	Read:  true,
	Write: true,
}

// AuthRuleSet allows only authenticated users to read and write.
var AuthRuleSet = RuleSet{
	Read:  "auth",
	Write: "auth",
}
