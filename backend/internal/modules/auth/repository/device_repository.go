package repository

import (
	"context"
	"database/sql"
	"fmt"

	"github.com/google/uuid"
	"superso.io/core/internal/database"
	"superso.io/core/internal/modules/auth/model"
)

// DeviceRepository manages authenticated devices per user/project.
type DeviceRepository interface {
	// Upsert creates or updates the device entry keyed on fingerprint when
	// available, otherwise on (user_id, project_id, user_agent).
	// On conflict it updates enrichment fields, bumps last_seen_at, and
	// increments login_count. Returns the final stored row.
	Upsert(ctx context.Context, d *model.AuthDevice) (*model.AuthDevice, error)

	// ListByUser returns all devices for a user within a project, newest first.
	ListByUser(ctx context.Context, userID, projectID uuid.UUID) ([]*model.AuthDevice, error)

	// UpdateLastSeen bumps last_seen_at and last_ip for the given device.
	// Best-effort — errors are logged by the caller, not propagated.
	UpdateLastSeen(ctx context.Context, userID, projectID uuid.UUID, userAgent, ip string) error

	// ExistsByFingerprint returns true when a device with the given fingerprint
	// already exists for this user+project combination. Used to detect new devices.
	ExistsByFingerprint(ctx context.Context, userID, projectID uuid.UUID, fingerprint string) (bool, error)

	// TrustDevice marks a device as trusted and records the timestamp.
	TrustDevice(ctx context.Context, deviceID, userID, projectID uuid.UUID) error

	// UntrustDevice removes trusted status from a device.
	UntrustDevice(ctx context.Context, deviceID, userID, projectID uuid.UUID) error

	// GetLastKnownLocation returns the country and last_seen_at of the most
	// recently active device for this user (excluding the current one identified
	// by fingerprint). Used for impossible-travel detection.
	GetLastKnownLocation(ctx context.Context, userID, projectID uuid.UUID, excludeFingerprint string) (country string, lastSeen sql.NullTime, err error)

	// FindByID returns a single device record owned by userID in projectID.
	FindByID(ctx context.Context, deviceID, userID, projectID uuid.UUID) (*model.AuthDevice, error)

	// FindStatusByFingerprint checks whether a device with the given fingerprint
	// exists and whether it is trusted. Used for synchronous new-device detection
	// in the login flow (lightweight — no geo, no UA parsing).
	// Returns (exists, trusted, err). If the device does not exist, trusted is false.
	FindStatusByFingerprint(ctx context.Context, userID, projectID uuid.UUID, fingerprint string) (exists bool, trusted bool, err error)
}

type deviceRepository struct{ db *database.DB }

// NewDeviceRepository constructs a PostgreSQL-backed DeviceRepository.
func NewDeviceRepository(db *database.DB) DeviceRepository {
	return &deviceRepository{db: db}
}

// deviceColumns is the canonical SELECT column list matching scanDevice.
// Column order must exactly match the Scan() call in scanDevice.
const deviceColumns = `
	id, user_id, project_id,
	device_name, device_type,
	browser, browser_version,
	os, os_version,
	user_agent,
	platform, app_version, sdk_version,
	last_ip, country, city, timezone_name,
	region, asn, isp,
	is_emulator, trusted, trusted_at,
	fingerprint, login_count, is_new_device,
	first_seen_at, last_seen_at`

// scanDevice reads a device row from a generic scanner (sql.Row or sql.Rows).
func scanDevice(row interface{ Scan(...any) error }) (*model.AuthDevice, error) {
	d := &model.AuthDevice{}
	var (
		browserVer, osVer                    sql.NullString
		platform, appVer, sdkVer             sql.NullString
		lastIP, country, city, timezone      sql.NullString
		region, asn, isp                     sql.NullString
		trustedAt                            sql.NullTime
		fingerprint                          sql.NullString
	)
	err := row.Scan(
		&d.ID, &d.UserID, &d.ProjectID,
		&d.DeviceName, &d.DeviceType,
		&d.Browser, &browserVer,
		&d.OS, &osVer,
		&d.UserAgent,
		&platform, &appVer, &sdkVer,
		&lastIP, &country, &city, &timezone,
		&region, &asn, &isp,
		&d.IsEmulator, &d.Trusted, &trustedAt,
		&fingerprint, &d.LoginCount, &d.IsNewDevice,
		&d.FirstSeenAt, &d.LastSeenAt,
	)
	if err != nil {
		return nil, err
	}
	d.BrowserVersion = nullToPtr(browserVer)
	d.OSVersion = nullToPtr(osVer)
	d.Platform = nullToPtr(platform)
	d.AppVersion = nullToPtr(appVer)
	d.SDKVersion = nullToPtr(sdkVer)
	d.LastIP = nullToPtr(lastIP)
	d.Country = nullToPtr(country)
	d.City = nullToPtr(city)
	d.Timezone = nullToPtr(timezone)
	d.Region = nullToPtr(region)
	d.ASN = nullToPtr(asn)
	d.ISP = nullToPtr(isp)
	d.Fingerprint = nullToPtr(fingerprint)
	if trustedAt.Valid {
		t := trustedAt.Time
		d.TrustedAt = &t
	}
	return d, nil
}

// nullToPtr converts sql.NullString to *string (nil when not valid).
func nullToPtr(ns sql.NullString) *string {
	if !ns.Valid {
		return nil
	}
	s := ns.String
	return &s
}

// strOrNil converts a Go string to interface{}: nil if empty, the value otherwise.
func strOrNil(s string) interface{} {
	if s == "" {
		return nil
	}
	return s
}

// ptrOrNil passes a *string through: nil stays nil (pgx maps to NULL).
func ptrOrNil(p *string) interface{} {
	if p == nil {
		return nil
	}
	return *p
}

func (r *deviceRepository) Upsert(ctx context.Context, d *model.AuthDevice) (*model.AuthDevice, error) {
	query := `
		INSERT INTO auth_devices (
			user_id, project_id,
			device_name, device_type,
			browser, browser_version,
			os, os_version,
			user_agent,
			platform, app_version, sdk_version,
			last_ip, country, city, timezone_name,
			region, asn, isp,
			is_emulator, trusted,
			fingerprint, login_count, is_new_device,
			first_seen_at, last_seen_at
		) VALUES (
			$1,  $2,
			$3,  $4,
			$5,  $6,
			$7,  $8,
			$9,
			$10, $11, $12,
			$13, $14, $15, $16,
			$17, $18, $19,
			$20, $21,
			$22, 1, $23,
			NOW(), NOW()
		)
		ON CONFLICT (user_id, project_id, user_agent)
		DO UPDATE SET
			last_seen_at    = NOW(),
			login_count     = auth_devices.login_count + 1,
			is_new_device   = FALSE,
			device_name     = EXCLUDED.device_name,
			browser         = EXCLUDED.browser,
			browser_version = EXCLUDED.browser_version,
			os              = EXCLUDED.os,
			os_version      = EXCLUDED.os_version,
			platform        = COALESCE(EXCLUDED.platform,   auth_devices.platform),
			app_version     = COALESCE(EXCLUDED.app_version, auth_devices.app_version),
			sdk_version     = COALESCE(EXCLUDED.sdk_version, auth_devices.sdk_version),
			last_ip         = COALESCE(EXCLUDED.last_ip,    auth_devices.last_ip),
			country         = COALESCE(EXCLUDED.country,    auth_devices.country),
			city            = COALESCE(EXCLUDED.city,       auth_devices.city),
			timezone_name   = COALESCE(EXCLUDED.timezone_name, auth_devices.timezone_name),
			region          = COALESCE(EXCLUDED.region,     auth_devices.region),
			asn             = COALESCE(EXCLUDED.asn,        auth_devices.asn),
			isp             = COALESCE(EXCLUDED.isp,        auth_devices.isp),
			is_emulator     = EXCLUDED.is_emulator,
			fingerprint     = COALESCE(EXCLUDED.fingerprint, auth_devices.fingerprint)
		RETURNING ` + deviceColumns

	out, err := scanDevice(r.db.QueryRowContext(ctx, query,
		d.UserID, d.ProjectID,
		d.DeviceName, d.DeviceType,
		d.Browser, ptrOrNil(d.BrowserVersion),
		d.OS, ptrOrNil(d.OSVersion),
		d.UserAgent,
		ptrOrNil(d.Platform), ptrOrNil(d.AppVersion), ptrOrNil(d.SDKVersion),
		ptrOrNil(d.LastIP), ptrOrNil(d.Country), ptrOrNil(d.City), ptrOrNil(d.Timezone),
		ptrOrNil(d.Region), ptrOrNil(d.ASN), ptrOrNil(d.ISP),
		d.IsEmulator, d.Trusted,
		ptrOrNil(d.Fingerprint), d.IsNewDevice,
	))
	if err != nil {
		return nil, fmt.Errorf("deviceRepository.Upsert: %w", err)
	}
	return out, nil
}

func (r *deviceRepository) ListByUser(ctx context.Context, userID, projectID uuid.UUID) ([]*model.AuthDevice, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT `+deviceColumns+`
		FROM auth_devices
		WHERE user_id = $1 AND project_id = $2
		ORDER BY last_seen_at DESC`, userID, projectID,
	)
	if err != nil {
		return nil, fmt.Errorf("deviceRepository.ListByUser: %w", err)
	}
	defer rows.Close()

	var devices []*model.AuthDevice
	for rows.Next() {
		d, err := scanDevice(rows)
		if err != nil {
			return nil, fmt.Errorf("deviceRepository.ListByUser scan: %w", err)
		}
		devices = append(devices, d)
	}
	return devices, rows.Err()
}

func (r *deviceRepository) UpdateLastSeen(ctx context.Context, userID, projectID uuid.UUID, userAgent, ip string) error {
	_, err := r.db.ExecContext(ctx, `
		UPDATE auth_devices
		SET last_seen_at = NOW(),
		    last_ip      = COALESCE($4, last_ip)
		WHERE user_id = $1 AND project_id = $2 AND user_agent = $3`,
		userID, projectID, userAgent, strOrNil(ip),
	)
	if err != nil {
		return fmt.Errorf("deviceRepository.UpdateLastSeen: %w", err)
	}
	return nil
}

func (r *deviceRepository) ExistsByFingerprint(ctx context.Context, userID, projectID uuid.UUID, fingerprint string) (bool, error) {
	if fingerprint == "" {
		return false, nil
	}
	var exists bool
	err := r.db.QueryRowContext(ctx, `
		SELECT EXISTS(
			SELECT 1 FROM auth_devices
			WHERE user_id = $1 AND project_id = $2 AND fingerprint = $3
		)`, userID, projectID, fingerprint,
	).Scan(&exists)
	if err != nil {
		return false, fmt.Errorf("deviceRepository.ExistsByFingerprint: %w", err)
	}
	return exists, nil
}

func (r *deviceRepository) TrustDevice(ctx context.Context, deviceID, userID, projectID uuid.UUID) error {
	_, err := r.db.ExecContext(ctx, `
		UPDATE auth_devices
		SET trusted = TRUE, trusted_at = NOW()
		WHERE id = $1 AND user_id = $2 AND project_id = $3`,
		deviceID, userID, projectID,
	)
	if err != nil {
		return fmt.Errorf("deviceRepository.TrustDevice: %w", err)
	}
	return nil
}

func (r *deviceRepository) UntrustDevice(ctx context.Context, deviceID, userID, projectID uuid.UUID) error {
	_, err := r.db.ExecContext(ctx, `
		UPDATE auth_devices
		SET trusted = FALSE, trusted_at = NULL
		WHERE id = $1 AND user_id = $2 AND project_id = $3`,
		deviceID, userID, projectID,
	)
	if err != nil {
		return fmt.Errorf("deviceRepository.UntrustDevice: %w", err)
	}
	return nil
}

func (r *deviceRepository) GetLastKnownLocation(ctx context.Context, userID, projectID uuid.UUID, excludeFingerprint string) (string, sql.NullTime, error) {
	var country sql.NullString
	var lastSeen sql.NullTime

	query := `
		SELECT country, last_seen_at
		FROM auth_devices
		WHERE user_id = $1 AND project_id = $2
		  AND country IS NOT NULL`

	args := []interface{}{userID, projectID}

	if excludeFingerprint != "" {
		query += ` AND (fingerprint IS NULL OR fingerprint != $3)`
		args = append(args, excludeFingerprint)
	}

	query += ` ORDER BY last_seen_at DESC LIMIT 1`

	err := r.db.QueryRowContext(ctx, query, args...).Scan(&country, &lastSeen)
	if err == sql.ErrNoRows {
		return "", sql.NullTime{}, nil
	}
	if err != nil {
		return "", sql.NullTime{}, fmt.Errorf("deviceRepository.GetLastKnownLocation: %w", err)
	}
	return country.String, lastSeen, nil
}

func (r *deviceRepository) FindStatusByFingerprint(ctx context.Context, userID, projectID uuid.UUID, fingerprint string) (bool, bool, error) {
	if fingerprint == "" {
		return false, false, nil
	}
	var trusted bool
	err := r.db.QueryRowContext(ctx, `
		SELECT trusted FROM auth_devices
		WHERE user_id = $1 AND project_id = $2 AND fingerprint = $3
		LIMIT 1`, userID, projectID, fingerprint,
	).Scan(&trusted)
	if err == sql.ErrNoRows {
		return false, false, nil
	}
	if err != nil {
		return false, false, fmt.Errorf("deviceRepository.FindStatusByFingerprint: %w", err)
	}
	return true, trusted, nil
}

func (r *deviceRepository) FindByID(ctx context.Context, deviceID, userID, projectID uuid.UUID) (*model.AuthDevice, error) {
	out, err := scanDevice(r.db.QueryRowContext(ctx, `
		SELECT `+deviceColumns+`
		FROM auth_devices
		WHERE id = $1 AND user_id = $2 AND project_id = $3`,
		deviceID, userID, projectID,
	))
	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("deviceRepository.FindByID: not found")
	}
	if err != nil {
		return nil, fmt.Errorf("deviceRepository.FindByID: %w", err)
	}
	return out, nil
}
