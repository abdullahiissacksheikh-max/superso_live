// Package local is a stub implementing the storage Provider interface for
// local disk storage. Full implementation will be added in a future release.
package local

import (
	"context"
	"errors"

	storageprovider "superso.io/core/internal/modules/storage/provider"
)

var errNotImplemented = errors.New("local: provider not yet implemented; configure Cloudinary as your default provider")

// Config holds local disk storage settings.
type Config struct {
	BasePath     string
	BaseURL      string
	MaxDiskBytes int64
}

// Provider is the local disk stub implementation of storageprovider.Provider.
type Provider struct {
	cfg Config
}

// New creates a local provider stub from the given config.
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

func (p *Provider) Upload(_ context.Context, _ storageprovider.UploadRequest) (*storageprovider.UploadResult, error) {
	return nil, errNotImplemented
}

func (p *Provider) Delete(_ context.Context, _ string) error {
	return errNotImplemented
}

func (p *Provider) GetURL(_ string, _ ...string) string { return "" }

func (p *Provider) GenerateSignedURL(_ context.Context, _ string, _ storageprovider.SignedURLOptions) (string, error) {
	return "", errNotImplemented
}
