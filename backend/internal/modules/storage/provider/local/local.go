// Package local implements the storage Provider interface using the local filesystem.
// It is designed for development and integration testing where S3/Cloudinary is unavailable.
package local

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"time"

	storageprovider "superso.io/core/internal/modules/storage/provider"
)

// Config holds local disk storage settings.
type Config struct {
	BasePath     string
	BaseURL      string
	MaxDiskBytes int64
}

// Provider is the local disk implementation of storageprovider.Provider.
type Provider struct {
	cfg Config
}

// New creates a local provider from the given config.
func New(cfg Config) *Provider {
	return &Provider{cfg: cfg}
}

func (p *Provider) Name() string { return "local" }

func (p *Provider) IsConfigured() bool {
	return p.cfg.BasePath != "" && p.cfg.BaseURL != ""
}

func (p *Provider) ValidateConfig() error {
	if p.cfg.BasePath == "" {
		return errors.New("local: base_path is required")
	}
	if p.cfg.BaseURL == "" {
		return errors.New("local: base_url is required")
	}
	return nil
}

func (p *Provider) Upload(_ context.Context, req storageprovider.UploadRequest) (*storageprovider.UploadResult, error) {
	if err := p.ValidateConfig(); err != nil {
		return nil, err
	}

	// Build a unique key: folder/filename to avoid collisions.
	folder := strings.Trim(req.Folder, "/")
	name := sanitizeFilename(req.FileName)
	if name == "" {
		name = fmt.Sprintf("file-%d", time.Now().UnixNano())
	}
	var key string
	if folder != "" {
		key = folder + "/" + name
	} else {
		key = name
	}

	dest, err := p.resolve(key)
	if err != nil {
		return nil, err
	}
	if err := os.MkdirAll(filepath.Dir(dest), 0o750); err != nil {
		return nil, fmt.Errorf("local: mkdir: %w", err)
	}
	f, err := os.OpenFile(dest, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, 0o600) // #nosec G304 -- dest is confined to BasePath by resolve
	if err != nil {
		return nil, fmt.Errorf("local: create: %w", err)
	}
	written, err := io.Copy(f, req.Body)
	if closeErr := f.Close(); err == nil {
		err = closeErr
	}
	if err != nil {
		_ = os.Remove(dest)
		return nil, fmt.Errorf("local: write: %w", err)
	}

	fileURL := strings.TrimRight(p.cfg.BaseURL, "/") + "/" + url.PathEscape(key)
	return &storageprovider.UploadResult{
		ProviderID:  key,
		ProviderURL: fileURL,
		CDNURL:      fileURL,
		Bytes:       written,
	}, nil
}

func (p *Provider) Delete(_ context.Context, providerID string) error {
	if p.cfg.BasePath == "" {
		return errors.New("local: base_path is required")
	}
	dest, err := p.resolve(providerID)
	if err != nil {
		return err
	}
	if err := os.Remove(dest); err != nil && !os.IsNotExist(err) {
		return fmt.Errorf("local: delete: %w", err)
	}
	return nil
}

func (p *Provider) GetURL(providerID string, _ ...string) string {
	if p.cfg.BaseURL == "" {
		return ""
	}
	return strings.TrimRight(p.cfg.BaseURL, "/") + "/" + url.PathEscape(providerID)
}

func (p *Provider) GenerateSignedURL(_ context.Context, providerID string, opts storageprovider.SignedURLOptions) (string, error) {
	// Local provider returns a plain URL — no signing capability.
	return p.GetURL(providerID), nil
}

// Open streams a stored object.
func (p *Provider) Open(_ context.Context, providerID string) (io.ReadCloser, error) {
	dest, err := p.resolve(providerID)
	if err != nil {
		return nil, err
	}
	return os.Open(dest) // #nosec G304 -- dest is confined to BasePath by resolve
}

// resolve maps an object key to a path inside BasePath, refusing escapes.
func (p *Provider) resolve(key string) (string, error) {
	rel := filepath.FromSlash(key)
	if p.cfg.BasePath == "" || !filepath.IsLocal(rel) {
		return "", errors.New("local: object key escapes base_path")
	}
	return filepath.Join(p.cfg.BasePath, rel), nil
}

func sanitizeFilename(name string) string {
	name = filepath.Base(name)
	var sb strings.Builder
	for _, r := range name {
		if r == '/' || r == '\\' || r == ':' || r == '*' || r == '?' || r == '"' || r == '<' || r == '>' || r == '|' {
			sb.WriteRune('_')
		} else {
			sb.WriteRune(r)
		}
	}
	return sb.String()
}
