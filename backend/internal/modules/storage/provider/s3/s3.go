// Package s3 is a stub implementing the storage Provider interface for AWS S3.
// Full S3 signing and request logic will be implemented in a future release.
package s3

import (
	"context"
	"errors"

	storageprovider "superso.io/core/internal/modules/storage/provider"
)

var errNotImplemented = errors.New("s3: provider not yet implemented; configure Cloudinary as your default provider")

// Config holds S3 connection credentials.
type Config struct {
	Region          string
	Bucket          string
	AccessKeyID     string
	SecretAccessKey string
	Endpoint        string // for S3-compatible providers (MinIO, etc.)
}

// Provider is the S3 stub implementation of storageprovider.Provider.
type Provider struct {
	cfg Config
}

// New creates an S3 provider stub from the given config.
func New(cfg Config) *Provider {
	return &Provider{cfg: cfg}
}

func (p *Provider) Name() string { return "s3" }

func (p *Provider) IsConfigured() bool {
	return p.cfg.Region != "" && p.cfg.Bucket != "" &&
		p.cfg.AccessKeyID != "" && p.cfg.SecretAccessKey != ""
}

func (p *Provider) ValidateConfig() error {
	if p.cfg.Region == "" {
		return errors.New("s3: region is required")
	}
	if p.cfg.Bucket == "" {
		return errors.New("s3: bucket is required")
	}
	if p.cfg.AccessKeyID == "" {
		return errors.New("s3: access_key_id is required")
	}
	if p.cfg.SecretAccessKey == "" {
		return errors.New("s3: secret_access_key is required")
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
