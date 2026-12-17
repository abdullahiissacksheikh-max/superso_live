package storageservice

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"io"
	"path"
	"runtime"
	"strings"
	"time"

	"github.com/google/uuid"
	storageerrors "superso.io/core/internal/modules/storage/errors"
	storagemodel "superso.io/core/internal/modules/storage/model"
	storageprovider "superso.io/core/internal/modules/storage/provider"
)

// DownloadPath is the public route that redeems an access token.
const DownloadPath = "/v1/storage/files/download"

// maxPresignTTL bounds how long a redirect target stays usable after the
// caller's authorization was checked.
const maxPresignTTL = 5 * time.Minute

// Delivery says how to hand a private file to an already-authorized caller:
// redirect to RedirectURL, or stream Body (the caller must close it).
type Delivery struct {
	File        *storagemodel.File
	RedirectURL string
	Body        io.ReadCloser
}

// RedeemAccessToken counts one download and returns the file behind the token.
// Every rejection is the same error so the endpoint reveals nothing about why.
func (s *StorageServices) RedeemAccessToken(ctx context.Context, token, clientIP string) (*Delivery, error) {
	if token == "" {
		return nil, storageerrors.ErrAccessTokenNotFound
	}
	t, err := s.repo.ConsumeAccessToken(ctx, token, clientIP)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, storageerrors.ErrAccessTokenNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("StorageServices.RedeemAccessToken: %w", err)
	}
	return s.DeliverFile(ctx, t.ProjectID, t.FileID, time.Until(t.ExpiresAt))
}

// DeliverFile resolves a project's file for delivery. Authorization is the
// caller's responsibility; ttl bounds any signed URL that is issued.
func (s *StorageServices) DeliverFile(ctx context.Context, projectID, fileID uuid.UUID, ttl time.Duration) (*Delivery, error) {
	f, provider, err := s.fileProvider(ctx, projectID, fileID)
	if err != nil {
		return nil, err
	}
	// The local provider has no server in front of it, so the API streams.
	if opener, ok := provider.(storageprovider.Opener); ok && provider.Name() == "local" {
		body, err := opener.Open(ctx, f.ProviderID)
		if err != nil {
			return nil, fmt.Errorf("StorageServices.DeliverFile open: %w", err)
		}
		// On sandboxed Darwin, sendfile may be denied even when both
		// endpoints are authorized. Expose only Read and Close so Fiber
		// copies in bounded chunks without forwarding file descriptors.
		if runtime.GOOS == "darwin" {
			body = struct{ io.ReadCloser }{body}
		}
		return &Delivery{File: f, Body: body}, nil
	}
	if ttl <= 0 || ttl > maxPresignTTL {
		ttl = maxPresignTTL
	}
	url, err := provider.GenerateSignedURL(ctx, f.ProviderID, storageprovider.SignedURLOptions{Expiry: max(ttl, time.Second)})
	if err != nil {
		return nil, fmt.Errorf("StorageServices.DeliverFile sign: %w", err)
	}
	return &Delivery{File: f, RedirectURL: url}, nil
}

// CheckReadable reports whether files stored through a bucket assigned to
// providerName can be read back by the API.
func (s *StorageServices) CheckReadable(ctx context.Context, projectID uuid.UUID, providerName string) error {
	provider, err := s.loadProvider(ctx, projectID, providerName)
	if err != nil {
		return err
	}
	if _, ok := provider.(storageprovider.Opener); !ok {
		return storageerrors.ErrProviderNotReadable
	}
	return nil
}

// ReadFile streams a project's file for server-side processing.
func (s *StorageServices) ReadFile(ctx context.Context, projectID, fileID uuid.UUID) (*storagemodel.File, io.ReadCloser, error) {
	f, provider, err := s.fileProvider(ctx, projectID, fileID)
	if err != nil {
		return nil, nil, err
	}
	opener, ok := provider.(storageprovider.Opener)
	if !ok {
		return nil, nil, fmt.Errorf("storage: provider %s cannot be read server-side", provider.Name())
	}
	body, err := opener.Open(ctx, f.ProviderID)
	if err != nil {
		return nil, nil, fmt.Errorf("StorageServices.ReadFile: %w", err)
	}
	return f, body, nil
}

func (s *StorageServices) fileProvider(ctx context.Context, projectID, fileID uuid.UUID) (*storagemodel.File, storageprovider.Provider, error) {
	f, err := s.repo.GetFileByID(ctx, fileID, projectID)
	if err != nil {
		return nil, nil, storageerrors.ErrFileNotFound
	}
	provider, err := s.loadProvider(ctx, projectID, f.Provider)
	if err != nil {
		return nil, nil, err
	}
	if provider.Name() != f.Provider {
		return nil, nil, storageerrors.ErrProviderNotConfigured
	}
	return f, provider, nil
}

// cleanObjectPath normalises a caller-supplied folder, refusing traversal.
func cleanObjectPath(p string) (string, bool) {
	if strings.Contains(p, `\`) {
		return "", false
	}
	for _, part := range strings.Split(p, "/") {
		if part == ".." {
			return "", false
		}
	}
	return strings.TrimPrefix(path.Clean("/"+p), "/"), true
}
