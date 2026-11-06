package service

import (
	"context"
	"log/slog"
	"time"

	"github.com/google/uuid"
	authRepo "superso.io/core/internal/modules/auth/repository"
)

// impossibleTravelWindow is the maximum time gap between logins from different
// countries to be flagged. If a user logs in from Country A and then Country B
// within this window, it's physically impossible and is flagged as suspicious.
const impossibleTravelWindow = 90 * time.Minute

// SecurityService detects suspicious authentication patterns.
type SecurityService interface {
	// DetectImpossibleTravel checks whether the current login from currentCountry
	// is geographically impossible given the user's most recent known location and
	// the elapsed time. Returns true when impossible travel is detected.
	//
	// The check is best-effort: if no prior location data exists, or the lookup
	// fails, it returns false (never blocks login).
	DetectImpossibleTravel(ctx context.Context, userID, projectID uuid.UUID, currentCountry, currentFingerprint string) bool
}

type securityService struct {
	deviceRepo authRepo.DeviceRepository
}

// NewSecurityService constructs a SecurityService backed by the device repository.
func NewSecurityService(deviceRepo authRepo.DeviceRepository) SecurityService {
	return &securityService{deviceRepo: deviceRepo}
}

func (s *securityService) DetectImpossibleTravel(ctx context.Context, userID, projectID uuid.UUID, currentCountry, currentFingerprint string) bool {
	if currentCountry == "" {
		// No current location — can't determine travel.
		return false
	}

	lastCountry, lastSeen, err := s.deviceRepo.GetLastKnownLocation(ctx, userID, projectID, currentFingerprint)
	if err != nil {
		slog.Warn("security: GetLastKnownLocation failed", "user_id", userID, "error", err)
		return false
	}
	if lastCountry == "" || !lastSeen.Valid {
		// No prior location data — first login or no geo data available.
		return false
	}

	// Same country — definitely not impossible travel.
	if lastCountry == currentCountry {
		return false
	}

	// Different country — check if it happened within the impossible-travel window.
	timeSinceLast := time.Since(lastSeen.Time)
	if timeSinceLast <= impossibleTravelWindow {
		slog.Warn("security: impossible travel detected",
			"user_id", userID,
			"last_country", lastCountry,
			"current_country", currentCountry,
			"elapsed", timeSinceLast.Round(time.Second),
		)
		return true
	}
	return false
}
