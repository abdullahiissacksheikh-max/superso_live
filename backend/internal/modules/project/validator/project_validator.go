package validator

import (
	"strings"
	"time"

	"superso.io/core/internal/modules/project/dto"
)

// ValidationError represents a single field-level validation failure.
type ValidationError struct {
	Field   string `json:"field"`
	Message string `json:"message"`
}

// ValidationErrors is a slice of ValidationError.
type ValidationErrors []ValidationError

func (v ValidationErrors) Error() string {
	msgs := make([]string, len(v))
	for i, e := range v {
		msgs[i] = e.Field + ": " + e.Message
	}
	return strings.Join(msgs, "; ")
}

// ── Allowed values ────────────────────────────────────────────────────────────

var validEnvironments = map[string]bool{
	"development": true,
	"production":  true,
}

var validStatuses = map[string]bool{
	"active":    true,
	"suspended": true,
	"archived":  true,
}

var validColors = map[string]bool{
	"blue": true, "purple": true, "green": true, "orange": true,
	"red": true, "pink": true, "gray": true,
}

var validRegions = map[string]bool{
	"us": true, "europe": true, "asia": true, "africa": true,
}

// ── Shared helpers ────────────────────────────────────────────────────────────

func validateName(name string, errs *ValidationErrors) {
	n := strings.TrimSpace(name)
	if n == "" {
		*errs = append(*errs, ValidationError{Field: "name", Message: "project name is required"})
	} else if len(n) > 100 {
		*errs = append(*errs, ValidationError{Field: "name", Message: "project name must be at most 100 characters"})
	}
}

func validateEnvironment(env string, errs *ValidationErrors) {
	if !validEnvironments[strings.TrimSpace(env)] {
		*errs = append(*errs, ValidationError{Field: "environment", Message: "environment must be development or production"})
	}
}

func validateRegion(region string, errs *ValidationErrors) {
	if !validRegions[strings.TrimSpace(region)] {
		*errs = append(*errs, ValidationError{Field: "region", Message: "region must be one of: us, europe, asia, africa"})
	}
}

func validateTimezone(tz string, errs *ValidationErrors) {
	tz = strings.TrimSpace(tz)
	if tz == "" {
		*errs = append(*errs, ValidationError{Field: "timezone", Message: "timezone is required"})
		return
	}
	if _, err := time.LoadLocation(tz); err != nil {
		*errs = append(*errs, ValidationError{Field: "timezone", Message: "timezone must be a valid IANA timezone (e.g. UTC, Europe/London)"})
	}
}

func validateColor(color string, errs *ValidationErrors) {
	if !validColors[strings.TrimSpace(color)] {
		*errs = append(*errs, ValidationError{Field: "color", Message: "color must be one of: blue, purple, green, orange, red, pink, gray"})
	}
}

func validateDescription(desc string, errs *ValidationErrors) {
	if len(strings.TrimSpace(desc)) > 500 {
		*errs = append(*errs, ValidationError{Field: "description", Message: "description must be at most 500 characters"})
	}
}

// ── Exported validators ───────────────────────────────────────────────────────

// ValidateCreate validates the create project request.
func ValidateCreate(req *dto.CreateProjectRequest) ValidationErrors {
	var errs ValidationErrors
	validateName(req.Name, &errs)
	validateDescription(req.Description, &errs)
	validateEnvironment(req.Environment, &errs)
	validateRegion(req.Region, &errs)
	validateTimezone(req.Timezone, &errs)
	validateColor(req.Color, &errs)
	return errs
}

// ValidateUpdate validates the update project request.
func ValidateUpdate(req *dto.UpdateProjectRequest) ValidationErrors {
	var errs ValidationErrors
	validateName(req.Name, &errs)
	validateDescription(req.Description, &errs)
	validateEnvironment(req.Environment, &errs)
	validateRegion(req.Region, &errs)
	validateTimezone(req.Timezone, &errs)
	validateColor(req.Color, &errs)

	if !validStatuses[strings.TrimSpace(req.Status)] {
		errs = append(errs, ValidationError{Field: "status", Message: "status must be one of: active, suspended, archived"})
	}
	return errs
}
