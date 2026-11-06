package model

import (
	"time"

	"github.com/google/uuid"
)

// ProjectEnvironment is the deployment environment of a project.
type ProjectEnvironment string

// ProjectStatus is the lifecycle state of a project.
type ProjectStatus string

// ProjectColor is the accent color chosen for the project.
type ProjectColor string

// ProjectRegion is the primary data-residency region for the project.
type ProjectRegion string

const (
	EnvironmentDevelopment ProjectEnvironment = "development"
	EnvironmentProduction  ProjectEnvironment = "production"
)

const (
	StatusActive    ProjectStatus = "active"
	StatusSuspended ProjectStatus = "suspended"
	StatusArchived  ProjectStatus = "archived"
)

const (
	ColorBlue   ProjectColor = "blue"
	ColorPurple ProjectColor = "purple"
	ColorGreen  ProjectColor = "green"
	ColorOrange ProjectColor = "orange"
	ColorRed    ProjectColor = "red"
	ColorPink   ProjectColor = "pink"
	ColorGray   ProjectColor = "gray"
)

const (
	RegionUS     ProjectRegion = "us"
	RegionEurope ProjectRegion = "europe"
	RegionAsia   ProjectRegion = "asia"
	RegionAfrica ProjectRegion = "africa"
)

// Project is the domain model for a developer project.
type Project struct {
	ID             uuid.UUID          `json:"id"`
	DeveloperID    uuid.UUID          `json:"developer_id"`
	Name           string             `json:"name"`
	Slug           string             `json:"slug"`
	Description    string             `json:"description"`
	Environment    ProjectEnvironment `json:"environment"`
	Status         ProjectStatus      `json:"status"`
	LogoURL        *string            `json:"logo_url"`
	Color          ProjectColor       `json:"color"`
	Region         ProjectRegion      `json:"region"`
	Timezone       string             `json:"timezone"`
	IsArchived     bool               `json:"is_archived"`
	LastActivityAt *time.Time         `json:"last_activity_at"`
	CreatedAt      time.Time          `json:"created_at"`
	UpdatedAt      time.Time          `json:"updated_at"`
}
