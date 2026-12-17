package service

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"log/slog"
	"net/url"
	"os"
	"strconv"
	"time"

	"github.com/google/uuid"
	mediaerr "superso.io/core/internal/modules/media/errors"
	"superso.io/core/internal/modules/media/model"
	"superso.io/core/internal/modules/media/repository"
)

// ── F10 Viewer leases ─────────────────────────────────────────────────────────

// IssueViewerLease creates a 30-second access token for a packaged stream.
// The token is embedded in CDN manifest URLs; callers must renew before expiry.
func (s *MediaServices) IssueViewerLease(ctx context.Context,
	sessionID, projectID uuid.UUID,
	participantID *uuid.UUID,
	jobID *uuid.UUID,
	deliveryType model.DeliveryType,
) (*model.LiveViewerLease, error) {
	return s.store.CreateViewerLease(ctx, &model.LiveViewerLease{
		SessionID:     sessionID,
		ProjectID:     projectID,
		ParticipantID: participantID,
		DeliveryType:  deliveryType,
		JobID:         jobID,
	})
}

// RenewViewerLease extends an active lease by 30 seconds.
func (s *MediaServices) RenewViewerLease(ctx context.Context, leaseToken string) (*model.LiveViewerLease, error) {
	lease, err := s.store.RenewViewerLease(ctx, leaseToken)
	if err != nil {
		if err == repository.ErrNotFound {
			return nil, mediaerr.New(mediaerr.CodeNotFound, "lease not found or already expired")
		}
		return nil, internal(err, "renew viewer lease")
	}
	return lease, nil
}

// RevokeViewerLease immediately invalidates a lease.
func (s *MediaServices) RevokeViewerLease(ctx context.Context, leaseToken string) error {
	if err := s.store.RevokeViewerLease(ctx, leaseToken); err != nil {
		if err == repository.ErrNotFound {
			return mediaerr.New(mediaerr.CodeNotFound, "lease not found or already revoked")
		}
		return internal(err, "revoke viewer lease")
	}
	return nil
}

// SignViewerURL produces an HMAC-SHA256 signed delivery URL for a viewer lease.
// The URL format is: <base>?token=<lease_token>&expires=<unix_ts>&sig=<hmac_hex>
// If MEDIA_CDN_SIGNING_SECRET is not set, returns the base URL with the token only (unsigned).
func (s *MediaServices) SignViewerURL(baseURL string, lease *model.LiveViewerLease) string {
	secret := os.Getenv("MEDIA_CDN_SIGNING_SECRET")
	expires := lease.ExpiresAt.Unix()
	if secret == "" {
		return fmt.Sprintf("%s?token=%s", baseURL, lease.LeaseToken)
	}
	payload := fmt.Sprintf("token=%s&expires=%d", lease.LeaseToken, expires)
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write([]byte(payload))
	sig := hex.EncodeToString(mac.Sum(nil))
	return fmt.Sprintf("%s?%s&sig=%s", baseURL, payload, sig)
}

// VerifyViewerURL validates a signed viewer URL.
// Returns true if the URL signature is valid and not expired.
// Also returns true if MEDIA_CDN_SIGNING_SECRET is not set (unsigned mode).
func (s *MediaServices) VerifyViewerURL(rawURL string) (bool, error) {
	u, err := url.Parse(rawURL)
	if err != nil {
		return false, err
	}
	q := u.Query()
	secret := os.Getenv("MEDIA_CDN_SIGNING_SECRET")
	if secret == "" {
		return true, nil
	}
	token := q.Get("token")
	expiresStr := q.Get("expires")
	sig := q.Get("sig")
	if token == "" || expiresStr == "" || sig == "" {
		return false, nil
	}
	expires, err := strconv.ParseInt(expiresStr, 10, 64)
	if err != nil {
		return false, nil
	}
	if time.Unix(expires, 0).Before(time.Now()) {
		return false, nil
	}
	payload := fmt.Sprintf("token=%s&expires=%d", token, expires)
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write([]byte(payload))
	expected := hex.EncodeToString(mac.Sum(nil))
	return hmac.Equal([]byte(sig), []byte(expected)), nil
}

// GetViewerLeaseByToken returns an active, non-expired lease by its token.
// Returns CodeUnauthorized if the lease is not found, expired or revoked.
func (s *MediaServices) GetViewerLeaseByToken(ctx context.Context, token string) (*model.LiveViewerLease, error) {
	lease, err := s.store.GetViewerLeaseByToken(ctx, token)
	if err != nil {
		if err == repository.ErrNotFound {
			return nil, mediaerr.New(mediaerr.CodeUnauthorized, "lease not found, expired or revoked")
		}
		return nil, internal(err, "get viewer lease by token")
	}
	// Guard against leases that the sweeper hasn't expired yet.
	if lease.ExpiresAt.Before(time.Now()) {
		return nil, mediaerr.New(mediaerr.CodeUnauthorized, "lease expired")
	}
	return lease, nil
}

// RunViewerLeaseSweeper joins the API worker lifecycle.
func (s *MediaServices) RunViewerLeaseSweeper(ctx context.Context) {
	runExpiry(ctx, 30*time.Second, s.sweepViewerLeases)
}

func (s *MediaServices) sweepViewerLeases(ctx context.Context) {
	n, err := s.store.ExpireViewerLeases(ctx)
	if err != nil {
		if ctx.Err() == nil {
			slog.Warn("media: viewer lease sweeper error", "error", err)
		}
		return
	}
	if n > 0 {
		slog.Info("media: viewer lease sweeper expired leases", "count", n)
	}
}
