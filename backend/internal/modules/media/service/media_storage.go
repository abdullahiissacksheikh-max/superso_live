package service

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"log/slog"
	"os"
	"path/filepath"
	storageerrors "superso.io/core/internal/modules/storage/errors"
	"time"

	"github.com/google/uuid"
	"superso.io/core/internal/modules/media/engine"
	storagedto "superso.io/core/internal/modules/storage/dto"
	storagemodel "superso.io/core/internal/modules/storage/model"
	storageservice "superso.io/core/internal/modules/storage/service"
)

const (
	// mediaRecordingsBucketName is the canonical bucket name auto-provisioned
	// per project to hold HLS recording artifacts (segments + manifests).
	mediaRecordingsBucketName = "media-recordings"

	// mediaMaxFileSizeBytes is the per-file size limit for HLS artifacts (500 MB).
	mediaMaxFileSizeBytes = 4 << 30 // a captured video track of several hours

	fileRefPrefix    = "superso-file:"
	maxManifestBytes = 4 << 20
)

// MediaStorageIntegration wraps StorageServices to provide media-specific
// helpers: auto-provisioning of recording buckets and HLS artifact uploads.
type MediaStorageIntegration struct {
	storageSvcs *storageservice.StorageServices
}

// NewMediaStorageIntegration builds a media storage helper.
func NewMediaStorageIntegration(svcs *storageservice.StorageServices) *MediaStorageIntegration {
	return &MediaStorageIntegration{storageSvcs: svcs}
}

// EnsureRecordingBucket idempotently returns (or creates) the private
// "media-recordings" bucket for the given project. Creation uses the
// project's configured storage provider (s3 / cloudinary / local).
func (m *MediaStorageIntegration) EnsureRecordingBucket(ctx context.Context, projectID uuid.UUID) (*storagemodel.Bucket, error) {
	buckets, err := m.storageSvcs.ListBuckets(ctx, projectID)
	if err == nil {
		for _, b := range buckets {
			if b.Name == mediaRecordingsBucketName {
				// Buckets provisioned earlier had a limit too small for a
				// captured video track.
				if b.MaxFileSize < mediaMaxFileSizeBytes {
					limit := int64(mediaMaxFileSizeBytes)
					if updated, err := m.storageSvcs.UpdateBucket(ctx, b.ID, projectID, storagedto.UpdateBucketRequest{MaxFileSize: &limit}); err == nil {
						b.MaxFileSize = updated.MaxFileSize
					} else {
						slog.Warn("media: cannot raise the recording bucket's file limit", "bucket_id", b.ID, "error", err)
					}
				}
				var quota int64
				if b.QuotaBytes != nil {
					quota = *b.QuotaBytes
				}
				return &storagemodel.Bucket{
					ID:          b.ID,
					ProjectID:   b.ProjectID,
					Name:        b.Name,
					Visibility:  b.Visibility,
					MaxFileSize: b.MaxFileSize,
					QuotaBytes:  quota,
					Provider:    b.Provider,
					IsActive:    b.IsActive,
				}, nil
			}
		}
	}

	desc := "Auto-provisioned bucket for media recording artifacts (HLS segments and playlists)."
	bucket, createErr := m.storageSvcs.CreateBucket(ctx, projectID, storagedto.CreateBucketRequest{
		Name:        mediaRecordingsBucketName,
		Description: &desc,
		Visibility:  "private",
		MaxFileSize: mediaMaxFileSizeBytes,
		QuotaBytes:  nil, // unlimited — quota enforced at project level
		Provider:    "s3",
	})
	if createErr != nil {
		return nil, fmt.Errorf("media: auto-provision recording bucket for project %s: %w", projectID, createErr)
	}
	slog.Info("media: auto-provisioned recording bucket",
		"project", projectID, "bucket_id", bucket.ID)
	var quota int64
	if bucket.QuotaBytes != nil {
		quota = *bucket.QuotaBytes
	}
	return &storagemodel.Bucket{
		ID:          bucket.ID,
		ProjectID:   bucket.ProjectID,
		Name:        bucket.Name,
		Visibility:  bucket.Visibility,
		MaxFileSize: bucket.MaxFileSize,
		QuotaBytes:  quota,
		Provider:    bucket.Provider,
		IsActive:    bucket.IsActive,
	}, nil
}

// HLSUploadResult holds the storage file IDs and manifest URL returned after
// uploading HLS output via the Storage Engine.
type HLSUploadResult struct {
	ThumbnailFileID *uuid.UUID `json:"thumbnail_file_id,omitempty"`
	ManifestFileID  uuid.UUID  `json:"manifest_file_id"`
	SegmentCount    int        `json:"segment_count"`
}

// UploadHLSOutput uploads a completed HLS output directory through the
// Storage Engine into the project's private recording bucket.
//
// All .ts segments are uploaded first; the m3u8 manifest is rewritten to
// reference their file IDs, then uploaded last. No provider URL is stored:
// playback resolves the references under a validated viewer lease. A partial
// upload is removed so it does not keep consuming quota.
func (m *MediaStorageIntegration) UploadHLSOutput(
	ctx context.Context,
	projectID uuid.UUID,
	jobID uuid.UUID,
	outputDir string,
	m3u8Path string,
	segments []string,
) (result *HLSUploadResult, err error) {
	bucket, err := m.EnsureRecordingBucket(ctx, projectID)
	if err != nil {
		return nil, err
	}

	if err := m.storageSvcs.CheckReadable(ctx, projectID, bucket.Provider); err != nil {
		return nil, fmt.Errorf("media: recording storage: %w", err)
	}

	folder := fmt.Sprintf("hls/%s", jobID)
	segmentRefs := make(map[string]string, len(segments))
	var uploaded []uuid.UUID
	defer func() {
		if err == nil {
			return
		}
		for _, id := range uploaded {
			if delErr := m.storageSvcs.DeleteFile(context.WithoutCancel(ctx), id, projectID, nil); delErr != nil {
				slog.Warn("media: partial HLS upload left behind", "job_id", jobID, "file_id", id, "error", delErr)
			}
		}
	}()

	for _, seg := range segments {
		name := filepath.Base(seg)
		data, readErr := os.ReadFile(seg) // #nosec G304 -- segment paths are produced by the worker's own FFmpeg run
		if readErr != nil {
			return nil, fmt.Errorf("media: read segment %s: %w", name, readErr)
		}

		fileResp, uploadErr := m.storageSvcs.UploadFile(
			ctx,
			projectID,
			storagedto.UploadFileRequest{
				BucketID: bucket.ID,
				Path:     folder,
				IsPublic: false,
			},
			name,
			"video/mp2t",
			int64(len(data)),
			bytes.NewReader(data),
			nil, // actorID — nil for system operations
		)
		if uploadErr != nil {
			return nil, fmt.Errorf("media: upload segment %s: %w", name, uploadErr)
		}
		segmentRefs[name] = fileRefPrefix + fileResp.ID.String()
		uploaded = append(uploaded, fileResp.ID)
		slog.Debug("media: segment uploaded via Storage Engine",
			"job_id", jobID, "segment", name, "file_id", fileResp.ID)
	}

	var poster *uuid.UUID
	if outputDir != "" {
		data, readErr := os.ReadFile(filepath.Join(outputDir, "poster.jpg"))
		if readErr == nil {
			file, uploadErr := m.storageSvcs.UploadFile(ctx, projectID, storagedto.UploadFileRequest{BucketID: bucket.ID, Path: folder, IsPublic: false}, "poster.jpg", "image/jpeg", int64(len(data)), bytes.NewReader(data), nil)
			if uploadErr != nil {
				return nil, fmt.Errorf("media: upload thumbnail: %w", uploadErr)
			}
			uploaded = append(uploaded, file.ID)
			poster = &file.ID
		} else if !os.IsNotExist(readErr) {
			return nil, readErr
		}
	}
	// Rewrite the manifest to reference private file IDs and upload it last.
	m3u8Data, err := os.ReadFile(m3u8Path) // #nosec G304 -- playlist path is produced by the worker's own FFmpeg run
	if err != nil {
		return nil, fmt.Errorf("media: read m3u8: %w", err)
	}
	rewritten := rewriteM3U8(m3u8Data, segmentRefs)

	manifestResp, err := m.storageSvcs.UploadFile(
		ctx,
		projectID,
		storagedto.UploadFileRequest{
			BucketID: bucket.ID,
			Path:     folder,
			IsPublic: false,
		},
		"output.m3u8",
		"application/x-mpegURL",
		int64(len(rewritten)),
		bytes.NewReader(rewritten),
		nil, // actorID — nil for system operations
	)
	if err != nil {
		return nil, fmt.Errorf("media: upload m3u8: %w", err)
	}

	slog.Info("media: HLS upload complete via Storage Engine",
		"job_id", jobID, "manifest_file_id", manifestResp.ID, "segments", len(segments))

	return &HLSUploadResult{
		ManifestFileID:  manifestResp.ID,
		ThumbnailFileID: poster,
		SegmentCount:    len(segments),
	}, nil
}

// CheckRecordingStorage reports whether the project can hold and play back
// recordings.
func (m *MediaStorageIntegration) CheckRecordingStorage(ctx context.Context, projectID uuid.UUID) error {
	bucket, err := m.EnsureRecordingBucket(ctx, projectID)
	if err != nil {
		return err
	}
	return m.storageSvcs.CheckReadable(ctx, projectID, bucket.Provider)
}

// StoreTracks uploads captured tracks into the recording bucket.
func (m *MediaStorageIntegration) StoreTracks(ctx context.Context, projectID, captureID uuid.UUID, tracks []engine.RecordedTrack) (*RecordingTracksSource, error) {
	bucket, err := m.EnsureRecordingBucket(ctx, projectID)
	if err != nil {
		return nil, err
	}
	folder := "captures/" + captureID.String()
	source := &RecordingTracksSource{Type: "tracks", CaptureID: captureID}
	for _, track := range tracks {
		f, err := os.Open(track.Path) // #nosec G304 -- path created by the recorder
		if err != nil {
			return nil, err
		}
		info, err := f.Stat()
		if err != nil {
			f.Close()
			return nil, err
		}
		stored, err := m.storageSvcs.UploadFile(ctx, projectID,
			storagedto.UploadFileRequest{BucketID: bucket.ID, Path: folder},
			filepath.Base(track.Path), "video/x-matroska", info.Size(), f, nil)
		f.Close()
		if err != nil {
			return nil, fmt.Errorf("media: upload %s track: %w", track.Kind, err)
		}
		source.Tracks = append(source.Tracks, RecordingTrack{FileID: stored.ID, ParticipantID: track.ParticipantID,
			Kind: track.Kind, Source: track.Source, OffsetMS: track.Offset.Milliseconds()})
	}
	return source, nil
}

// rewriteM3U8 replaces bare segment filenames with stored file references.
func rewriteM3U8(data []byte, segmentRefs map[string]string) []byte {
	var out bytes.Buffer
	for _, raw := range bytes.Split(data, []byte("\n")) {
		if ref, ok := segmentRefs[filepath.Base(string(raw))]; ok {
			out.WriteString(ref + "\n")
		} else {
			out.Write(raw)
			out.WriteByte('\n')
		}
	}
	return out.Bytes()
}

// PlaybackManifest returns a recording's manifest with segment references
// turned into URIs relative to the lease's stream URL. The caller must have
// validated the lease.
func (m *MediaStorageIntegration) PlaybackManifest(ctx context.Context, projectID, manifestID uuid.UUID) ([]byte, error) {
	file, body, err := m.storageSvcs.ReadFile(ctx, projectID, manifestID)
	if err != nil {
		return nil, err
	}
	defer body.Close()
	if file.MimeType != "application/x-mpegURL" {
		return nil, storageerrors.ErrFileNotFound
	}
	data, err := io.ReadAll(io.LimitReader(body, maxManifestBytes+1))
	if err != nil {
		return nil, fmt.Errorf("media: read manifest: %w", err)
	}
	if len(data) > maxManifestBytes {
		return nil, fmt.Errorf("media: manifest exceeds %d bytes", maxManifestBytes)
	}
	return bytes.ReplaceAll(data, []byte(fileRefPrefix), []byte("segments/")), nil
}

// PlaybackSegment resolves one segment of a recording. Only files stored
// beside the manifest qualify, so a lease cannot reach other project files.
func (m *MediaStorageIntegration) PlaybackSegment(ctx context.Context, projectID, manifestID, segmentID uuid.UUID, ttl time.Duration) (*storageservice.Delivery, error) {
	manifest, err := m.storageSvcs.GetFile(ctx, manifestID, projectID)
	if err != nil {
		return nil, err
	}
	segment, err := m.storageSvcs.GetFile(ctx, segmentID, projectID)
	if err != nil {
		return nil, err
	}
	if segment.BucketID != manifest.BucketID || segment.Path != manifest.Path || segment.MimeType != "video/mp2t" {
		return nil, storageerrors.ErrFileNotFound
	}
	return m.storageSvcs.DeliverFile(ctx, projectID, segmentID, ttl)
}

// PlaybackThumbnail serves only the JPEG from this job's private HLS folder.
func (m *MediaStorageIntegration) PlaybackThumbnail(ctx context.Context, project, job, manifestID, posterID uuid.UUID) ([]byte, error) {
	manifest, err := m.storageSvcs.GetFile(ctx, manifestID, project)
	if err != nil || manifest.Path != "hls/"+job.String() || manifest.MimeType != "application/x-mpegURL" {
		return nil, storageerrors.ErrFileNotFound
	}
	poster, body, err := m.storageSvcs.ReadFile(ctx, project, posterID)
	if err != nil {
		return nil, err
	}
	defer body.Close()
	if poster.BucketID != manifest.BucketID || poster.Path != manifest.Path || poster.MimeType != "image/jpeg" {
		return nil, storageerrors.ErrFileNotFound
	}
	data, err := io.ReadAll(io.LimitReader(body, 1<<20+1))
	if err != nil || len(data) > 1<<20 {
		return nil, storageerrors.ErrFileNotFound
	}
	return data, nil
}
