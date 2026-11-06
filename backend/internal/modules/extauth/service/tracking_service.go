package service

import (
	"context"
	"encoding/json"
	"log/slog"
	"time"

	"github.com/google/uuid"
	authModel "superso.io/core/internal/modules/auth/model"
	authRepo "superso.io/core/internal/modules/auth/repository"
	"superso.io/core/pkg/fingerprint"
	"superso.io/core/pkg/geo"
	"superso.io/core/pkg/ua"
)

// DeviceHints carries optional supplementary device metadata extracted from
// HTTP request headers. All fields are optional — pass zero value if unavailable.
type DeviceHints struct {
	// IP is the client IP address, used for geolocation.
	IP string
	// AppVersion is the caller's application version (X-App-Version header).
	AppVersion string
	// SDKVersion is the auth SDK version used by the client (X-SDK-Version header).
	SDKVersion string
	// DeviceModel is the raw device model identifier (X-Device-Model header),
	// e.g. "iPhone17,1". Used to resolve a more accurate device name.
	DeviceModel string
	// Platform is the caller's platform identifier (X-Platform header),
	// e.g. "flutter_ios", "flutter_android", "web". Overrides UA-detected platform.
	Platform string
	// AcceptLang is the Accept-Language header value, used to stabilise the fingerprint.
	AcceptLang string
}

// DeviceInspection is the result of a synchronous device check performed before
// the login alert is dispatched. It carries parsed device info (browser, OS, etc.)
// and security flags (IsNewDevice, IsTrusted) so callers don't need to import
// the ua package directly.
type DeviceInspection struct {
	IsNewDevice    bool
	IsTrusted      bool
	Fingerprint    string
	Browser        string
	BrowserVersion string
	OS             string
	OSVersion      string
	DeviceType     string
	DeviceName     string
	Platform       string
	IsEmulator     bool
}

// TrackingService records device and activity information for authentication
// events. All methods are best-effort: errors are logged but never propagated
// to the caller. Callers MUST use context.Background()-derived contexts
// (never Fiber's c.Context()) to avoid use-after-free when called from goroutines.
type TrackingService interface {
	// InspectDevice performs a lightweight synchronous check: it parses the UA,
	// generates a fingerprint, and checks the device repository to determine
	// whether this device has been seen before and whether it is trusted.
	// This must be called synchronously in the login flow (before alert dispatch).
	// No geo lookup is performed here — that happens in RecordDevice.
	InspectDevice(ctx context.Context, userID, projectID uuid.UUID, userAgent string, hints DeviceHints) DeviceInspection

	// RecordDevice upserts a device entry for the given user. Best-effort.
	// Must be called from a goroutine using context.Background().
	RecordDevice(ctx context.Context, userID, projectID uuid.UUID, userAgent string, hints DeviceHints)

	// UpdateDeviceActivity bumps last_seen_at and last_ip for a device.
	// Called after every authenticated request via DeviceActivityMiddleware.
	UpdateDeviceActivity(ctx context.Context, userID, projectID uuid.UUID, userAgent, ip string)

	// RecordActivity appends an audit-log entry. Best-effort.
	RecordActivity(ctx context.Context, userID, projectID uuid.UUID, event authModel.EventType, ip, userAgent string, meta map[string]string)
}

type trackingService struct {
	deviceRepo   authRepo.DeviceRepository
	activityRepo authRepo.ActivityRepository
}

// NewTrackingService constructs a TrackingService.
func NewTrackingService(deviceRepo authRepo.DeviceRepository, activityRepo authRepo.ActivityRepository) TrackingService {
	return &trackingService{
		deviceRepo:   deviceRepo,
		activityRepo: activityRepo,
	}
}

// buildFingerprint parses a UA string + hints and returns a stable fingerprint.
// The Accept-Language header is included for locale stability.
func buildFingerprint(parsed ua.Info, hints DeviceHints) string {
	// Derive SDK major version only (e.g. "2.3.1" → "2") for stability.
	sdkMajor := sdkMajorVersion(hints.SDKVersion)
	return fingerprint.Generate(
		parsed.Browser,
		parsed.OS,
		parsed.DeviceType,
		parsed.Platform,
		sdkMajor,
		hints.AcceptLang,
	)
}

// sdkMajorVersion extracts only the major component of a semver string.
// "2.3.1" → "2", "10" → "10", "" → "".
func sdkMajorVersion(v string) string {
	for i, c := range v {
		if c == '.' {
			return v[:i]
		}
	}
	return v
}

func (t *trackingService) InspectDevice(ctx context.Context, userID, projectID uuid.UUID, userAgent string, hints DeviceHints) DeviceInspection {
	if userAgent == "" {
		return DeviceInspection{IsNewDevice: true}
	}

	parsed := ua.Parse(userAgent)

	// Resolve platform: header hint overrides UA detection.
	platform := parsed.Platform
	if hints.Platform != "" {
		platform = hints.Platform
	}

	fp := buildFingerprint(parsed, hints)

	// Synchronous DB lookup — cheap, no geo.
	rctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()

	exists, trusted, err := t.deviceRepo.FindStatusByFingerprint(rctx, userID, projectID, fp)
	if err != nil {
		slog.Warn("trackingService.InspectDevice: lookup failed", "user_id", userID, "error", err)
		// On error: assume new device (safer — better to send an alert than to miss one).
		exists = false
		trusted = false
	}

	return DeviceInspection{
		IsNewDevice:    !exists,
		IsTrusted:      trusted,
		Fingerprint:    fp,
		Browser:        parsed.Browser,
		BrowserVersion: parsed.BrowserVersion,
		OS:             parsed.OS,
		OSVersion:      parsed.OSVersion,
		DeviceType:     parsed.DeviceType,
		DeviceName:     parsed.DeviceName,
		Platform:       platform,
		IsEmulator:     parsed.IsEmulator,
	}
}

func (t *trackingService) RecordDevice(ctx context.Context, userID, projectID uuid.UUID, userAgent string, hints DeviceHints) {
	if userAgent == "" {
		return
	}

	parsed := ua.Parse(userAgent)

	// Resolve platform: header hint overrides UA detection.
	platform := parsed.Platform
	if hints.Platform != "" {
		platform = hints.Platform
	}

	fp := buildFingerprint(parsed, hints)

	// Geo lookup — best-effort, 3s budget.
	var location geo.GeoInfo
	if hints.IP != "" {
		geoCtx, geoCancel := context.WithTimeout(ctx, 3*time.Second)
		location = geo.Lookup(geoCtx, hints.IP)
		geoCancel()
	}

	strPtr := func(s string) *string {
		if s == "" {
			return nil
		}
		return &s
	}

	d := &authModel.AuthDevice{
		UserID:         userID,
		ProjectID:      projectID,
		DeviceName:     parsed.DeviceName,
		DeviceType:     parsed.DeviceType,
		Browser:        parsed.Browser,
		BrowserVersion: strPtr(parsed.BrowserVersion),
		OS:             parsed.OS,
		OSVersion:      strPtr(parsed.OSVersion),
		UserAgent:      userAgent,
		Platform:       strPtr(platform),
		AppVersion:     strPtr(hints.AppVersion),
		SDKVersion:     strPtr(hints.SDKVersion),
		LastIP:         strPtr(hints.IP),
		Country:        strPtr(location.Country),
		City:           strPtr(location.City),
		Timezone:       strPtr(location.Timezone),
		Region:         strPtr(location.Region),
		ASN:            strPtr(location.ASN),
		ISP:            strPtr(location.ISP),
		IsEmulator:     parsed.IsEmulator,
		Trusted:        false,
		Fingerprint:    strPtr(fp),
		IsNewDevice:    true, // Upsert ON CONFLICT sets this to FALSE on second login.
	}

	rctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	if _, err := t.deviceRepo.Upsert(rctx, d); err != nil {
		slog.Warn("trackingService.RecordDevice: upsert failed",
			"user_id", userID, "error", err)
	}
}

func (t *trackingService) UpdateDeviceActivity(ctx context.Context, userID, projectID uuid.UUID, userAgent, ip string) {
	if userAgent == "" {
		return
	}

	rctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	if err := t.deviceRepo.UpdateLastSeen(rctx, userID, projectID, userAgent, ip); err != nil {
		slog.Warn("trackingService.UpdateDeviceActivity: failed",
			"user_id", userID, "error", err)
	}
}

func (t *trackingService) RecordActivity(
	ctx context.Context,
	userID, projectID uuid.UUID,
	event authModel.EventType,
	ip, userAgent string,
	meta map[string]string,
) {
	a := &authModel.AuthActivity{
		UserID:    userID,
		ProjectID: projectID,
		EventType: event,
		IPAddress: ip,
		UserAgent: userAgent,
	}

	if len(meta) > 0 {
		raw, err := json.Marshal(meta)
		if err == nil {
			a.Metadata = raw
		}
	}

	rctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	if err := t.activityRepo.Create(rctx, a); err != nil {
		slog.Warn("trackingService.RecordActivity: insert failed",
			"user_id", userID, "event", event, "error", err)
	}
}
