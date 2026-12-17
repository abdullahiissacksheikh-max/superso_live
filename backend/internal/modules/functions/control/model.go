// Package control implements tenant-owned Functions metadata. It never executes code.
package control

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"regexp"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/google/uuid"
)

var (
	ErrNotFound           = errors.New("functions resource not found")
	ErrConflict           = errors.New("functions state conflict")
	ErrInvalid            = errors.New("invalid functions request")
	ErrRuntimeUnsupported = errors.New("functions runtime unsupported")
	ErrUnavailable        = errors.New("functions capability unavailable")
	namePattern           = regexp.MustCompile(`^[a-z][a-z0-9-]{0,62}$`)
	runtimePattern        = regexp.MustCompile(`^[a-z][a-z0-9.-]{2,79}$`)
)

type Function struct {
	ID                 uuid.UUID  `json:"id"`
	ProjectID          uuid.UUID  `json:"project_id"`
	Environment        string     `json:"environment"`
	Name               string     `json:"name"`
	Description        string     `json:"description"`
	RuntimeID          string     `json:"runtime_id"`
	Enabled            bool       `json:"enabled"`
	State              string     `json:"state"`
	Generation         int64      `json:"generation"`
	ActiveDeploymentID *uuid.UUID `json:"active_deployment_id"`
	CreatedAt          time.Time  `json:"created_at"`
	UpdatedAt          time.Time  `json:"updated_at"`
}

type Runtime struct {
	ID               string          `json:"id"`
	Language         string          `json:"language"`
	ToolchainVersion string          `json:"toolchain_version"`
	ImageDigest      string          `json:"image_digest"`
	AdapterDigest    string          `json:"adapter_digest"`
	OS               string          `json:"os"`
	Arch             string          `json:"arch"`
	Protocol         string          `json:"protocol"`
	Status           string          `json:"status"`
	Capabilities     json.RawMessage `json:"capabilities"`
	Family           string          `json:"family"`
}

type Create struct {
	Name        string `json:"name"`
	Description string `json:"description,omitempty"`
	RuntimeID   string `json:"runtime_id"`
}

func (r Create) Validate() error {
	if !namePattern.MatchString(r.Name) || !utf8.ValidString(r.Description) || strings.ContainsRune(r.Description, 0) || utf8.RuneCountInString(r.Description) > 500 || !runtimePattern.MatchString(r.RuntimeID) {
		return ErrInvalid
	}
	return nil
}

// Principal comes only from the verified dashboard identity, never request JSON.
type Principal struct{ ProjectID, DeveloperID uuid.UUID }

func (p Principal) valid() bool { return p.ProjectID != uuid.Nil && p.DeveloperID != uuid.Nil }
func actorHash(p Principal) string {
	h := sha256.Sum256([]byte("dashboard:" + p.DeveloperID.String()))
	return hex.EncodeToString(h[:])
}
func requestHash(b []byte) string { h := sha256.Sum256(b); return hex.EncodeToString(h[:]) }

type PageInfo struct {
	NextCursor *string `json:"next_cursor"`
	HasMore    bool    `json:"has_more"`
}
type FunctionPage struct {
	Items []Function `json:"items"`
	Page  PageInfo   `json:"page"`
}
type RuntimePage struct {
	Items []Runtime `json:"items"`
	Page  PageInfo  `json:"page"`
}
