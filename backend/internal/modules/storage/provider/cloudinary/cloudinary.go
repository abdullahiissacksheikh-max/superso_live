// Package cloudinary implements the storage Provider interface using the
// Cloudinary REST API via stdlib net/http — no external SDK dependency.
package cloudinary

import (
	"bytes"
	"context"
	"crypto/sha1" // #nosec G505 -- Cloudinary's signature API requires SHA-1
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"net/url"
	"sort"
	"strconv"
	"strings"
	"time"

	storageprovider "superso.io/core/internal/modules/storage/provider"
)

const (
	apiBase    = "https://api.cloudinary.com/v1_1"
	httpTimeout = 120 * time.Second
)

// Config holds Cloudinary account credentials and upload defaults.
type Config struct {
	CloudName    string
	APIKey       string
	APISecret    string
	UploadPreset string // optional: unsigned preset name
	Folder       string // optional: default folder prefix
}

// Provider is the Cloudinary implementation of storageprovider.Provider.
type Provider struct {
	cfg    Config
	client *http.Client
}

// New creates an initialised Cloudinary provider from the given config.
func New(cfg Config) *Provider {
	return &Provider{
		cfg:    cfg,
		client: &http.Client{Timeout: httpTimeout},
	}
}

// ── Interface methods ─────────────────────────────────────────────────────────

func (p *Provider) Name() string { return "cloudinary" }

// hasSignedCreds reports whether this provider has full API credentials and
// can therefore perform signed requests (required for Delete and for
// signed-mode Upload).
func (p *Provider) hasSignedCreds() bool {
	return p.cfg.APIKey != "" && p.cfg.APISecret != ""
}

// IsConfigured reports whether uploads can proceed. Superso's Cloudinary
// integration supports two independent credential modes:
//
//   - Unsigned (the mode configured via the Providers page today): CloudName +
//     UploadPreset only. No API key or secret is ever collected or stored —
//     this is Cloudinary's recommended client-safe upload pattern.
//   - Signed (legacy/advanced): CloudName + APIKey + APISecret. Required for
//     Delete and GenerateSignedURL, and optional for Upload.
//
// A provider is "configured" for upload purposes if it has a cloud name and
// *either* an upload preset or full signed credentials.
func (p *Provider) IsConfigured() bool {
	if p.cfg.CloudName == "" {
		return false
	}
	return p.cfg.UploadPreset != "" || p.hasSignedCreds()
}

func (p *Provider) ValidateConfig() error {
	if p.cfg.CloudName == "" {
		return errors.New("cloudinary: cloud_name is required")
	}
	if p.cfg.UploadPreset == "" && !p.hasSignedCreds() {
		return errors.New("cloudinary: either upload_preset (unsigned uploads) or api_key + api_secret (signed uploads) is required")
	}
	return nil
}

// Upload sends a multipart upload request to the Cloudinary Upload API.
// It automatically detects the resource type from the MIME type.
func (p *Provider) Upload(ctx context.Context, req storageprovider.UploadRequest) (*storageprovider.UploadResult, error) {
	if !p.IsConfigured() {
		return nil, errors.New("cloudinary: provider not configured")
	}

	resourceType := mimeToResourceType(req.MimeType)
	endpoint := fmt.Sprintf("%s/%s/%s/upload", apiBase, p.cfg.CloudName, resourceType)

	// Determine folder. Cloudinary uses the "folder" param as a prefix when it
	// auto-generates public_id (whenever we don't pass an explicit public_id,
	// which we never do). A folder value of "/" — the default logical path for
	// uploads with no explicit sub-path — must NOT be sent as-is: Cloudinary
	// rejects any public_id/folder that begins with a slash, e.g.
	// "cloudinary: upload failed (400): public_id (/y43t0h0fzjcdezq4hmyp) is
	// invalid". normalizeFolderKey trims leading/trailing slashes and collapses
	// duplicates so "/" becomes "" (root — no folder param sent at all).
	folder := normalizeFolderKey(p.cfg.Folder)
	if reqFolder := normalizeFolderKey(req.Folder); reqFolder != "" {
		if folder != "" {
			folder = folder + "/" + reqFolder
		} else {
			folder = reqFolder
		}
	}

	// Resolve the effective upload preset — a per-request override (if the
	// caller supplied one) always wins over the project-level default.
	preset := p.cfg.UploadPreset
	if req.UploadPreset != "" {
		preset = req.UploadPreset
	}

	params := map[string]string{}
	if folder != "" {
		params["folder"] = folder
	}
	if len(req.Tags) > 0 {
		params["tags"] = strings.Join(req.Tags, ",")
	}

	if p.hasSignedCreds() {
		// Signed upload: api_key + timestamp + HMAC-SHA1 signature over every
		// other param. Full control over access_mode.
		timestamp := strconv.FormatInt(time.Now().Unix(), 10)
		params["timestamp"] = timestamp
		params["api_key"] = p.cfg.APIKey
		if req.IsPublic {
			params["access_mode"] = "public"
		} else {
			params["access_mode"] = "authenticated"
		}
		if preset != "" {
			params["upload_preset"] = preset
		}
		params["signature"] = p.sign(params)
	} else {
		// Unsigned upload (the default configuration in the Superso Dashboard):
		// only upload_preset and a small set of preset-allowed overrides may be
		// sent. api_key, timestamp, and signature MUST be omitted — Cloudinary
		// rejects unsigned requests that include them. Public/private visibility
		// is governed by how the upload preset itself is configured in the
		// Cloudinary Dashboard, since access_mode cannot be overridden here.
		params["upload_preset"] = preset
	}

	// Build multipart body
	var body bytes.Buffer
	mw := multipart.NewWriter(&body)

	// Write params as form fields
	for k, v := range params {
		if err := mw.WriteField(k, v); err != nil {
			return nil, fmt.Errorf("cloudinary: write field %s: %w", k, err)
		}
	}

	// Write file content
	fw, err := mw.CreateFormFile("file", req.FileName)
	if err != nil {
		return nil, fmt.Errorf("cloudinary: create form file: %w", err)
	}
	if _, err := io.Copy(fw, req.Body); err != nil {
		return nil, fmt.Errorf("cloudinary: copy file body: %w", err)
	}
	if err := mw.Close(); err != nil {
		return nil, fmt.Errorf("cloudinary: close multipart writer: %w", err)
	}

	// Send request
	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, &body)
	if err != nil {
		return nil, fmt.Errorf("cloudinary: build request: %w", err)
	}
	httpReq.Header.Set("Content-Type", mw.FormDataContentType())

	resp, err := p.client.Do(httpReq)
	if err != nil {
		return nil, fmt.Errorf("cloudinary: http request: %w", err)
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("cloudinary: read response: %w", err)
	}

	if resp.StatusCode >= 400 {
		var apiErr cloudinaryError
		if jsonErr := json.Unmarshal(respBody, &apiErr); jsonErr == nil && apiErr.Error.Message != "" {
			return nil, fmt.Errorf("cloudinary: upload failed (%d): %s", resp.StatusCode, apiErr.Error.Message)
		}
		return nil, fmt.Errorf("cloudinary: upload failed with status %d", resp.StatusCode)
	}

	var ur cloudinaryUploadResponse
	if err := json.Unmarshal(respBody, &ur); err != nil {
		return nil, fmt.Errorf("cloudinary: decode response: %w", err)
	}

	result := &storageprovider.UploadResult{
		ProviderID:  ur.PublicID,
		ProviderURL: ur.SecureURL,
		CDNURL:      ur.SecureURL,
		Width:       ur.Width,
		Height:      ur.Height,
		Format:      ur.Format,
		Bytes:       int64(ur.Bytes),
	}

	// Generate thumbnail for images and videos
	if resourceType == "image" && ur.PublicID != "" {
		result.ThumbnailURL = p.thumbnailURL(ur.PublicID, resourceType, 300, 300)
	} else if resourceType == "video" && ur.PublicID != "" {
		result.ThumbnailURL = p.thumbnailURL(ur.PublicID, "video", 320, 180)
		result.DurationSecs = ur.Duration
	}

	return result, nil
}

// Delete removes an asset from Cloudinary using the Destroy API.
//
// The Destroy API always requires a signed request — there is no unsigned
// deletion endpoint in Cloudinary's public API, by design (anyone who could
// delete assets unsigned could delete anyone's assets). Projects configured
// only with an unsigned upload preset (cloud_name + upload_preset, no
// api_key/api_secret) cannot call this method; callers should treat that as
// non-fatal, since the local database record can still be removed.
func (p *Provider) Delete(ctx context.Context, providerID string) error {
	if !p.hasSignedCreds() {
		return errors.New("cloudinary: delete requires api_key and api_secret (Cloudinary's Destroy API cannot be called unsigned) — remove the asset directly from the Cloudinary Dashboard, or configure signed credentials for this project")
	}

	resourceType := "image" // default; Cloudinary requires resource_type on destroy
	endpoint := fmt.Sprintf("%s/%s/%s/destroy", apiBase, p.cfg.CloudName, resourceType)

	timestamp := strconv.FormatInt(time.Now().Unix(), 10)
	params := map[string]string{
		"public_id": providerID,
		"timestamp": timestamp,
		"api_key":   p.cfg.APIKey,
	}
	sig := p.sign(params)

	formData := url.Values{}
	for k, v := range params {
		formData.Set(k, v)
	}
	formData.Set("signature", sig)

	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint,
		strings.NewReader(formData.Encode()))
	if err != nil {
		return fmt.Errorf("cloudinary: build delete request: %w", err)
	}
	httpReq.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	resp, err := p.client.Do(httpReq)
	if err != nil {
		return fmt.Errorf("cloudinary: delete request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 400 {
		body, _ := io.ReadAll(resp.Body)
		var apiErr cloudinaryError
		if json.Unmarshal(body, &apiErr) == nil && apiErr.Error.Message != "" {
			return fmt.Errorf("cloudinary: delete failed (%d): %s", resp.StatusCode, apiErr.Error.Message)
		}
		return fmt.Errorf("cloudinary: delete failed with status %d", resp.StatusCode)
	}

	return nil
}

// GetURL returns the secure delivery URL for a stored asset.
// Optional opts[0] may be a Cloudinary transformation string (e.g. "w_400,h_300,c_fill").
func (p *Provider) GetURL(providerID string, opts ...string) string {
	if p.cfg.CloudName == "" || providerID == "" {
		return ""
	}
	transform := ""
	if len(opts) > 0 && opts[0] != "" {
		transform = opts[0] + "/"
	}
	return fmt.Sprintf("https://res.cloudinary.com/%s/image/upload/%s%s",
		p.cfg.CloudName, transform, providerID)
}

// GenerateSignedURL creates a time-limited signed URL for an authenticated asset.
//
// Signing requires api_secret regardless of whether Upload is running in
// signed or unsigned mode — a project configured with only an unsigned
// upload preset cannot mint signed URLs.
func (p *Provider) GenerateSignedURL(ctx context.Context, providerID string, opts storageprovider.SignedURLOptions) (string, error) {
	if p.cfg.CloudName == "" || p.cfg.APISecret == "" {
		return "", errors.New("cloudinary: signed URLs require cloud_name and api_secret — this project is configured for unsigned uploads only")
	}

	expiry := time.Now().Add(opts.Expiry).Unix()
	transform := opts.Transformations

	// Build the string to sign
	toSign := fmt.Sprintf("public_id=%s&timestamp=%d", providerID, expiry)
	if transform != "" {
		toSign = transform + "/" + toSign
	}
	toSign += p.cfg.APISecret

	h := sha1.New() // #nosec G401 -- Cloudinary's signature API requires SHA-1
	h.Write([]byte(toSign))
	sig := fmt.Sprintf("%x", h.Sum(nil))

	var sb strings.Builder
	sb.WriteString(fmt.Sprintf("https://res.cloudinary.com/%s/image/upload/", p.cfg.CloudName))
	if transform != "" {
		sb.WriteString(transform + "/")
	}
	sb.WriteString(fmt.Sprintf("s--%s--/", sig[:8]))
	sb.WriteString(fmt.Sprintf("e_%d/", expiry))
	sb.WriteString(providerID)

	return sb.String(), nil
}

// ── Internal helpers ──────────────────────────────────────────────────────────

// normalizeFolderKey cleans a folder/path segment before it is sent to
// Cloudinary as the "folder" upload parameter. Cloudinary uses this value as
// a literal prefix when auto-generating public_id, and rejects any
// public_id (and therefore any folder prefix) that begins with a slash or
// contains empty segments from doubled slashes.
//
//	"/"           → ""              (root path — no folder, not a bug)
//	"/uuid"       → "uuid"
//	"//bucket/x"  → "bucket/x"
//	"bucket//x/"  → "bucket/x"
//	"avatars"     → "avatars"
func normalizeFolderKey(s string) string {
	if s == "" {
		return ""
	}
	for strings.Contains(s, "//") {
		s = strings.ReplaceAll(s, "//", "/")
	}
	return strings.Trim(s, "/")
}

// sign produces a Cloudinary API signature over all params except api_key.
func (p *Provider) sign(params map[string]string) string {
	// Collect keys, excluding api_key and file
	keys := make([]string, 0, len(params))
	for k := range params {
		if k == "api_key" || k == "file" || k == "signature" {
			continue
		}
		keys = append(keys, k)
	}
	sort.Strings(keys)

	var parts []string
	for _, k := range keys {
		parts = append(parts, k+"="+params[k])
	}
	payload := strings.Join(parts, "&") + p.cfg.APISecret

	h := sha1.New() // #nosec G401 -- Cloudinary's signature API requires SHA-1
	h.Write([]byte(payload))
	return fmt.Sprintf("%x", h.Sum(nil))
}

// thumbnailURL returns a Cloudinary fill-crop thumbnail URL.
func (p *Provider) thumbnailURL(publicID, resourceType string, w, h int) string {
	return fmt.Sprintf("https://res.cloudinary.com/%s/%s/upload/w_%d,h_%d,c_fill/%s",
		p.cfg.CloudName, resourceType, w, h, publicID)
}

// mimeToResourceType maps a MIME type to one of Cloudinary's resource_type values.
func mimeToResourceType(mime string) string {
	switch {
	case strings.HasPrefix(mime, "image/"):
		return "image"
	case strings.HasPrefix(mime, "video/"):
		return "video"
	case strings.HasPrefix(mime, "audio/"):
		return "video" // Cloudinary treats audio under "video"
	default:
		return "raw"
	}
}

// ── Cloudinary API response shapes ───────────────────────────────────────────

type cloudinaryUploadResponse struct {
	PublicID    string  `json:"public_id"`
	SecureURL   string  `json:"secure_url"`
	URL         string  `json:"url"`
	Width       int     `json:"width"`
	Height      int     `json:"height"`
	Format      string  `json:"format"`
	Bytes       int     `json:"bytes"`
	Duration    float64 `json:"duration"`
	ResourceType string `json:"resource_type"`
}

type cloudinaryError struct {
	Error struct {
		Message string `json:"message"`
	} `json:"error"`
}
