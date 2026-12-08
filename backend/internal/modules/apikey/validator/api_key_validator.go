package validator

import (
	"strings"
	"time"

	"superso.io/core/internal/modules/apikey/dto"
	"superso.io/core/internal/modules/apikey/policy"
)

// validPermissions is the complete set of supported permission values.
var validPermissions = map[string]bool{
	"read":        true,
	"write":       true,
	"delete":      true,
	"users:admin": true,
	// ARCH-07: exact server scope for merchant-side payment mutations.
	"payments:server": true,
}

// validExpiresIn is the complete set of supported expiration options.
var validExpiresIn = map[string]bool{
	"never":  true,
	"30d":    true,
	"90d":    true,
	"custom": true,
}

// ExpiresInKeep (update only) leaves the key's current expires_at unchanged.
// It is also the meaning of an omitted expires_in on update, so editing a
// key's metadata can never silently change (or clear) its expiry.
const ExpiresInKeep = "keep"

// normalizeLists validates and canonicalises permissions, allowed domains and
// allowed IPs in place (shared by create and update).
func normalizeLists(perms, domains, ips *[]string, errs ValidationErrors) {
	*perms = policy.NormalizePermissions(*perms)
	if len(*perms) == 0 {
		errs["permissions"] = "at least one permission is required"
	} else {
		for _, p := range *perms {
			if !validPermissions[p] {
				errs["permissions"] = "invalid permission: " + p
				break
			}
		}
	}
	if d, err := policy.NormalizeDomains(*domains); err != nil {
		errs["allowed_domains"] = err.Error()
	} else {
		*domains = d
	}
	if i, err := policy.NormalizeIPs(*ips); err != nil {
		errs["allowed_ips"] = err.Error()
	} else {
		*ips = i
	}
}

// ValidationErrors maps field names to error messages.
type ValidationErrors map[string]string

func (v ValidationErrors) HasErrors() bool {
	return len(v) > 0
}

// ValidateCreate validates a CreateAPIKeyRequest.
// Returns nil when the request is valid.
func ValidateCreate(req *dto.CreateAPIKeyRequest) ValidationErrors {
	errs := make(ValidationErrors)

	req.Name = strings.TrimSpace(req.Name)
	if req.Name == "" {
		errs["name"] = "name is required"
	} else if len(req.Name) > 100 {
		errs["name"] = "name must be 100 characters or fewer"
	}

	if len(req.Description) > 500 {
		errs["description"] = "description must be 500 characters or fewer"
	}

	normalizeLists(&req.Permissions, &req.AllowedDomains, &req.AllowedIPs, errs)

	req.ExpiresIn = strings.TrimSpace(req.ExpiresIn)
	if req.ExpiresIn == "" {
		req.ExpiresIn = "never"
	}
	if !validExpiresIn[req.ExpiresIn] {
		errs["expires_in"] = "must be one of: never, 30d, 90d, custom"
	} else if req.ExpiresIn == "custom" {
		if req.ExpiresAt == nil || strings.TrimSpace(*req.ExpiresAt) == "" {
			errs["expires_at"] = "expires_at is required when expires_in is custom"
		} else {
			t, err := time.Parse(time.RFC3339, strings.TrimSpace(*req.ExpiresAt))
			if err != nil {
				errs["expires_at"] = "expires_at must be a valid RFC 3339 date-time"
			} else if t.UTC().Before(time.Now().UTC()) {
				errs["expires_at"] = "expires_at must be in the future"
			}
		}
	}

	if len(errs) == 0 {
		return nil
	}
	return errs
}

// ValidateUpdate validates an UpdateAPIKeyRequest.
// Returns nil when the request is valid.
func ValidateUpdate(req *dto.UpdateAPIKeyRequest) ValidationErrors {
	errs := make(ValidationErrors)

	req.Name = strings.TrimSpace(req.Name)
	if req.Name == "" {
		errs["name"] = "name is required"
	} else if len(req.Name) > 100 {
		errs["name"] = "name must be 100 characters or fewer"
	}

	if len(req.Description) > 500 {
		errs["description"] = "description must be 500 characters or fewer"
	}

	normalizeLists(&req.Permissions, &req.AllowedDomains, &req.AllowedIPs, errs)

	req.ExpiresIn = strings.TrimSpace(req.ExpiresIn)
	if req.ExpiresIn == "" {
		req.ExpiresIn = ExpiresInKeep
	}
	if req.ExpiresIn != ExpiresInKeep && !validExpiresIn[req.ExpiresIn] {
		errs["expires_in"] = "must be one of: keep, never, 30d, 90d, custom"
	} else if req.ExpiresIn == "custom" {
		if req.ExpiresAt == nil || strings.TrimSpace(*req.ExpiresAt) == "" {
			errs["expires_at"] = "expires_at is required when expires_in is custom"
		} else {
			t, err := time.Parse(time.RFC3339, strings.TrimSpace(*req.ExpiresAt))
			if err != nil {
				errs["expires_at"] = "expires_at must be a valid RFC 3339 date-time"
			} else if t.UTC().Before(time.Now().UTC()) {
				errs["expires_at"] = "expires_at must be in the future"
			}
		}
	}

	if len(errs) == 0 {
		return nil
	}
	return errs
}
