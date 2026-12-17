package service

import (
	"context"
	"encoding/base64"
	"errors"
	"strings"
	"superso.io/core/internal/modules/media/repository"

	"github.com/google/uuid"
	mediaerr "superso.io/core/internal/modules/media/errors"
	"superso.io/core/internal/modules/media/model"
)

var validE2EEAlgorithms = map[string]bool{"x25519": true, "p-256": true}

// AnnounceE2EEKey stores a participant's public key for E2EE key agreement.
// The server never stores private keys; this is a zero-knowledge relay.
func (s *MediaServices) AnnounceE2EEKey(ctx context.Context, projectID, sessionID, participantID uuid.UUID, epoch int, publicKey, algorithm string) (*model.E2EEKey, error) {
	lock := &s.recordingLocks[sessionID[0]%64]
	lock.Lock()
	defer lock.Unlock()
	if _, err := s.localEpoch(ctx, sessionID); err != nil {
		return nil, err
	}
	if s.hasSessionBridge(sessionID) || s.sfu.Pushing(sessionID) {
		return nil, mediaerr.New(mediaerr.CodeConflict, "disconnect external media before enabling encryption")
	}
	if len(s.sfu.SessionRecorders(sessionID)) > 0 {
		return nil, mediaerr.New(mediaerr.CodeConflict, "stop recording before enabling encryption")
	}
	if algorithm == "" {
		algorithm = "x25519"
	}
	if !validE2EEAlgorithms[strings.ToLower(algorithm)] {
		return nil, mediaerr.New(mediaerr.CodeValidationFailed, "algorithm must be x25519 or p-256")
	}
	if strings.TrimSpace(publicKey) == "" {
		return nil, mediaerr.New(mediaerr.CodeValidationFailed, "public_key is required")
	}
	if _, err := base64.StdEncoding.DecodeString(publicKey); err != nil {
		if _, err2 := base64.RawStdEncoding.DecodeString(publicKey); err2 != nil {
			if _, urlErr := base64.RawURLEncoding.DecodeString(publicKey); urlErr != nil {
				return nil, mediaerr.New(mediaerr.CodeValidationFailed, "public_key must be valid base64 or base64url")
			}
		}
	}
	if epoch < 0 {
		return nil, mediaerr.New(mediaerr.CodeValidationFailed, "epoch must be >= 0")
	}
	key := &model.E2EEKey{
		SessionID:     sessionID,
		ParticipantID: participantID,
		Epoch:         epoch,
		PublicKey:     publicKey,
		Algorithm:     strings.ToLower(algorithm),
	}
	var out *model.E2EEKey
	var err error
	if s.issuer != nil {
		if !memberPublicKey(key) || epoch > 2147483647 {
			return nil, mediaerr.New(mediaerr.CodeValidationFailed, "valid ECDH SPKI and epoch required")
		}
		out, err = s.store.BindMemberKey(ctx, projectID, key)
		if errors.Is(err, repository.ErrNotFound) {
			return nil, mediaerr.New(mediaerr.CodeForbidden, "authenticated active membership required")
		}
		if errors.Is(err, repository.ErrUniqueViolation) {
			return nil, mediaerr.New(mediaerr.CodeConflict, "use a newer epoch for a changed key")
		}
	} else {
		out, err = s.store.AnnounceE2EEKey(ctx, key)
	}
	if err != nil {
		return nil, internal(err, "announce e2ee key")
	}
	evName := EvE2EEKeyAnnounced
	if epoch > 0 {
		evName = EvE2EEEpochChanged
	}
	s.emit(projectID, out.SessionID, evName, map[string]interface{}{
		"participant_id": participantID, "epoch": epoch, "algorithm": algorithm,
	})
	return out, nil
}

// ListE2EEKeys returns all announced public keys for a session.
func (s *MediaServices) ListE2EEKeys(ctx context.Context, sessionID uuid.UUID) ([]*model.E2EEKey, error) {
	keys, err := s.store.ListE2EEKeys(ctx, sessionID)
	if err != nil {
		return nil, internal(err, "list e2ee keys")
	}
	return keys, nil
}
