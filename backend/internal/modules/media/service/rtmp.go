package service

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"

	"github.com/google/uuid"
	mediaerr "superso.io/core/internal/modules/media/errors"
	"superso.io/core/internal/modules/media/model"
	"superso.io/core/internal/modules/media/repository"
)

// CreateRtmpSource generates a new stream key and registers the RTMP source.
// Returns the source and the plaintext key (only time it is visible).
func (s *MediaServices) CreateRtmpSource(ctx context.Context, sessionID, projectID uuid.UUID, name string) (*model.LiveRtmpSource, string, error) {
	if name == "" {
		return nil, "", mediaerr.New(mediaerr.CodeInvalidRequest, "name required")
	}
	plainKey, keyHash, keyPrefix, err := generateStreamKey()
	if err != nil {
		return nil, "", internal(err, "generate stream key")
	}
	src, err := s.store.CreateRtmpSource(ctx, &model.LiveRtmpSource{
		SessionID:       sessionID,
		ProjectID:       projectID,
		Name:            name,
		StreamKeyHash:   keyHash,
		StreamKeyPrefix: keyPrefix,
		State:           model.RtmpStateIdle,
	})
	if err != nil {
		if err == repository.ErrUniqueViolation {
			return nil, "", mediaerr.New(mediaerr.CodeConflict, "RTMP source name already exists in this session")
		}
		return nil, "", internal(err, "create rtmp source")
	}
	return src, plainKey, nil
}

// GetRtmpSource returns a single RTMP source, scoped to the project.
func (s *MediaServices) GetRtmpSource(ctx context.Context, id, projectID uuid.UUID) (*model.LiveRtmpSource, error) {
	src, err := s.store.GetRtmpSource(ctx, id)
	if err != nil {
		if err == repository.ErrNotFound {
			return nil, mediaerr.New(mediaerr.CodeNotFound, "RTMP source not found")
		}
		return nil, internal(err, "get rtmp source")
	}
	if src.ProjectID != projectID {
		return nil, mediaerr.New(mediaerr.CodeNotFound, "RTMP source not found")
	}
	return src, nil
}

func (s *MediaServices) sessionRtmpSource(ctx context.Context, id, sessionID, projectID uuid.UUID) (*model.LiveRtmpSource, error) {
	src, err := s.GetRtmpSource(ctx, id, projectID)
	if err == nil && src.SessionID != sessionID {
		return nil, mediaerr.New(mediaerr.CodeNotFound, "RTMP source not found")
	}
	return src, err
}

// ListRtmpSources returns all RTMP sources for a session.
func (s *MediaServices) ListRtmpSources(ctx context.Context, sessionID uuid.UUID) ([]*model.LiveRtmpSource, error) {
	sources, err := s.store.ListRtmpSources(ctx, sessionID)
	if err != nil {
		return nil, internal(err, "list rtmp sources")
	}
	return sources, nil
}

// RegenerateStreamKey replaces the stream key for a source that is not live.
func (s *MediaServices) RegenerateStreamKey(ctx context.Context, id, sessionID, projectID uuid.UUID) (*model.LiveRtmpSource, string, error) {
	src, err := s.sessionRtmpSource(ctx, id, sessionID, projectID)
	if err != nil {
		return nil, "", err
	}
	if src.State == model.RtmpStateLive || src.State == model.RtmpStateConnecting {
		return nil, "", mediaerr.New(mediaerr.CodeConflict, "cannot regenerate key while source is live")
	}
	plainKey, keyHash, keyPrefix, err := generateStreamKey()
	if err != nil {
		return nil, "", internal(err, "generate stream key")
	}
	updated, err := s.store.UpdateRtmpKeyHash(ctx, id, keyHash, keyPrefix)
	if err != nil {
		return nil, "", internal(err, "update rtmp key hash")
	}
	return updated, plainKey, nil
}

// DeleteRtmpSource removes an RTMP source that is not currently live.
func (s *MediaServices) DeleteRtmpSource(ctx context.Context, id, sessionID, projectID uuid.UUID) error {
	src, err := s.sessionRtmpSource(ctx, id, sessionID, projectID)
	if err != nil {
		return err
	}
	if src.State == model.RtmpStateLive || src.State == model.RtmpStateConnecting {
		return mediaerr.New(mediaerr.CodeConflict, "cannot delete a live RTMP source")
	}
	if err := s.store.DeleteRtmpSource(ctx, id); err != nil {
		if err == repository.ErrNotFound {
			return mediaerr.New(mediaerr.CodeNotFound, "RTMP source not found")
		}
		return internal(err, "delete rtmp source")
	}
	return nil
}

// HandleRtmpWebhook processes an ingest server publish/unpublish event.
func (s *MediaServices) HandleRtmpWebhook(ctx context.Context, keyHash, event string) error {
	src, err := s.store.GetRtmpSourceByKeyHash(ctx, keyHash)
	if err != nil {
		if err == repository.ErrNotFound {
			return mediaerr.New(mediaerr.CodeNotFound, "unknown stream key")
		}
		return internal(err, "rtmp webhook: get source")
	}
	var newState model.RtmpState
	switch event {
	case "publish":
		newState = model.RtmpStateLive
	case "publish_done", "unpublish":
		newState = model.RtmpStateEnded
	default:
		return mediaerr.New(mediaerr.CodeInvalidRequest, "unknown RTMP event: "+event)
	}
	updated, err := s.store.UpdateRtmpState(ctx, src.ID, newState)
	if err != nil {
		return internal(err, "rtmp webhook: update state")
	}
	evName := EvRtmpSourceLive
	if updated.State == model.RtmpStateEnded {
		evName = EvRtmpSourceEnded
	}
	s.emit(updated.ProjectID, updated.SessionID, evName, map[string]interface{}{
		"rtmp_source_id": updated.ID,
		"name":           updated.Name,
	})
	return nil
}

// HashStreamKey returns the SHA-256 hex hash of a plain stream key.
// Used by the RTMP webhook handler to accept plain keys from mediamtx.
func (s *MediaServices) HashStreamKey(plainKey string) string {
	h := sha256.Sum256([]byte(plainKey))
	return hex.EncodeToString(h[:])
}

// generateStreamKey creates a 32-byte random key, returns (plaintext, sha256hex, 8-char-prefix).
func generateStreamKey() (string, string, string, error) {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return "", "", "", err
	}
	plain := hex.EncodeToString(b) // 64-char hex
	h := sha256.Sum256([]byte(plain))
	hash := hex.EncodeToString(h[:])
	prefix := plain[:8]
	return plain, hash, prefix, nil
}
