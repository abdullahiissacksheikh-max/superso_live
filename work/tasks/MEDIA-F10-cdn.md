# MEDIA-F10-cdn — CDN Token Signing

**Status**: done  
**Date**: 2026-12-15

## Scope

Add HMAC-SHA256 signed URL generation and verification for viewer leases (CDN delivery).

## Implementation

Added to `backend/internal/modules/media/service/viewer_lease.go`:

- `SignViewerURL(baseURL string, lease *model.LiveViewerLease) string`  
  Produces `<base>?token=<lease_token>&expires=<unix_ts>&sig=<hmac_hex>` when `MEDIA_CDN_SIGNING_SECRET` is set.  
  Falls back to `<base>?token=<lease_token>` in unsigned/dev mode.

- `VerifyViewerURL(rawURL string) (bool, error)`  
  Validates HMAC-SHA256 signature and expiry. Returns true in unsigned mode.

## Configuration

- `MEDIA_CDN_SIGNING_SECRET` — hex-encoded HMAC key (32+ bytes recommended)
- If unset: unsigned mode (suitable for development)
- If set: all viewer URLs are signed and verified

## Infra gates

- CDN subscription (Bunny.net Stream or Mux) needed for actual HLS delivery
- CDN edge must validate `sig` param against the same secret (CDN edge configuration, not code)

## Evidence

- `TestCDNTokenSigning` in `tests/coverage_test.go` — PASS
- Full test suite: 471/471 PASS
