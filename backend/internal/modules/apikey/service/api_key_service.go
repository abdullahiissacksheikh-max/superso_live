package service

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"fmt"
	"log/slog"
	"strings"
	"time"

	"github.com/google/uuid"
	apiKeyDTO "superso.io/core/internal/modules/apikey/dto"
	apiKeyErrors "superso.io/core/internal/modules/apikey/errors"
	"superso.io/core/internal/modules/apikey/model"
	apiKeyRepo "superso.io/core/internal/modules/apikey/repository"
	apiKeyValidator "superso.io/core/internal/modules/apikey/validator"
	projectModel "superso.io/core/internal/modules/project/model"
	projectRepo "superso.io/core/internal/modules/project/repository"
)

// APIKeyService defines all business operations for the apikey domain.
type APIKeyService interface {
	Copy(ctx context.Context, id, projectID, developerID uuid.UUID) (string, error)
	Create(ctx context.Context, projectID, developerID uuid.UUID, req *apiKeyDTO.CreateAPIKeyRequest) (*apiKeyDTO.CreateAPIKeyResponse, error)
	GetByID(ctx context.Context, id, projectID, developerID uuid.UUID) (*apiKeyDTO.APIKeyResponse, error)
	List(ctx context.Context, projectID, developerID uuid.UUID, params apiKeyRepo.ListParams) ([]*apiKeyDTO.APIKeyResponse, error)
	Update(ctx context.Context, id, projectID, developerID uuid.UUID, req *apiKeyDTO.UpdateAPIKeyRequest) (*apiKeyDTO.APIKeyResponse, error)
	Rotate(ctx context.Context, id, projectID, developerID uuid.UUID) (*apiKeyDTO.RotateAPIKeyResponse, error)
	SetActive(ctx context.Context, id, projectID, developerID uuid.UUID, isActive bool) (*apiKeyDTO.APIKeyResponse, error)
	Delete(ctx context.Context, id, projectID, developerID uuid.UUID) error
}

type apiKeyService struct {
	repo        apiKeyRepo.APIKeyRepository
	projectRepo projectRepo.ProjectRepository
	cipher      *SecretCipher
}

// NewAPIKeyService constructs an APIKeyService.
// projectRepo is used solely for ownership validation and prefix determination.
func NewAPIKeyService(repo apiKeyRepo.APIKeyRepository, pRepo projectRepo.ProjectRepository, ciphers ...*SecretCipher) APIKeyService {
	var cipher *SecretCipher
	if len(ciphers) > 0 {
		cipher = ciphers[0]
	}
	return &apiKeyService{repo: repo, projectRepo: pRepo, cipher: cipher}
}

// ── Key generation ────────────────────────────────────────────────────────────

// generateKey returns a cryptographically secure plaintext key and its SHA-256 hash.
// The key format is: <prefix><48 base64url chars>.
// The plaintext is encrypted before persistence; authentication uses the hash.
func generateKey(prefix string) (plainKey, keyHash string, err error) {
	// 36 random bytes → 48 base64url chars (no padding).
	b := make([]byte, 36)
	if _, err = rand.Read(b); err != nil {
		return "", "", fmt.Errorf("generateKey: failed to read random bytes: %w", err)
	}
	randomPart := base64.RawURLEncoding.EncodeToString(b)
	plainKey = prefix + randomPart
	keyHash = hashKey(plainKey)
	return plainKey, keyHash, nil
}

// hashKey returns the hex-encoded SHA-256 hash of a plaintext key.
// SHA-256 is appropriate here because the key is already a high-entropy
// random token — bcrypt's slow hashing is unnecessary.
func hashKey(plainKey string) string {
	h := sha256.Sum256([]byte(plainKey))
	return hex.EncodeToString(h[:])
}

// keyPrefix returns the environment-specific prefix for a project.
func keyPrefix(env projectModel.ProjectEnvironment) string {
	if env == projectModel.EnvironmentProduction {
		return "superso_live_"
	}
	return "superso_dev_"
}

// ── Expiration helper ─────────────────────────────────────────────────────────

// resolveExpiration converts an ExpiresIn option and optional custom date
// into a concrete *time.Time. Returns nil for "never".
func resolveExpiration(expiresIn string, expiresAtStr *string) (*time.Time, error) {
	switch expiresIn {
	case "30d":
		t := time.Now().UTC().AddDate(0, 0, 30)
		return &t, nil
	case "90d":
		t := time.Now().UTC().AddDate(0, 0, 90)
		return &t, nil
	case "custom":
		t, err := time.Parse(time.RFC3339, strings.TrimSpace(*expiresAtStr))
		if err != nil {
			return nil, apiKeyErrors.ErrInvalidExpiration
		}
		ut := t.UTC()
		return &ut, nil
	default: // "never"
		return nil, nil
	}
}

// ── Ownership guard ───────────────────────────────────────────────────────────

// mustOwnProject verifies that the project exists and belongs to developerID.
// Returns the project on success, or a domain error.
func (s *apiKeyService) mustOwnProject(ctx context.Context, projectID, developerID uuid.UUID) (*projectModel.Project, error) {
	proj, err := s.projectRepo.FindByID(ctx, projectID, developerID)
	if err != nil {
		// Translate project domain errors to apikey domain errors so the handler
		// sees only apikey errors.
		return nil, apiKeyErrors.ErrProjectNotFound
	}
	// FindByID already enforces developer_id ownership; this is belt-and-suspenders.
	if proj.DeveloperID != developerID {
		return nil, apiKeyErrors.ErrNotProjectOwner
	}
	return proj, nil
}

// ── Service methods ───────────────────────────────────────────────────────────

func (s *apiKeyService) Create(ctx context.Context, projectID, developerID uuid.UUID, req *apiKeyDTO.CreateAPIKeyRequest) (*apiKeyDTO.CreateAPIKeyResponse, error) {
	// Ownership + environment
	proj, err := s.mustOwnProject(ctx, projectID, developerID)
	if err != nil {
		return nil, err
	}

	if terr := apiKeyValidator.ValidateTrustedServer(req.TrustedServer, req.AllowedDomains, req.AllowedIPs); terr != nil {
		return nil, terr
	}

	prefix := keyPrefix(proj.Environment)

	// Generate key — never log or store the plaintext
	plainKey, keyHash, err := generateKey(prefix)
	if err != nil {
		return nil, fmt.Errorf("service.Create: %w", err)
	}

	// Resolve expiration
	expiresAt, err := resolveExpiration(req.ExpiresIn, req.ExpiresAt)
	if err != nil {
		return nil, err
	}

	now := time.Now().UTC()
	k := &model.APIKey{
		ID:             uuid.New(),
		ProjectID:      projectID,
		Name:           strings.TrimSpace(req.Name),
		Description:    strings.TrimSpace(req.Description),
		CreatedBy:      developerID,
		KeyPrefix:      prefix,
		KeyHash:        keyHash,
		Permissions:    req.Permissions,
		AllowedDomains: req.AllowedDomains,
		AllowedIPs:     req.AllowedIPs,
		ExpiresAt:      expiresAt,
		IsActive:       true,
		TrustedServer:  req.TrustedServer,
		CreatedAt:      now,
		UpdatedAt:      now,
	}

	encrypted, err := s.cipher.encrypt(k.ID, projectID, keyHash, plainKey)
	if err != nil {
		return nil, err
	}
	k.EncryptedSecret = encrypted
	created, err := s.repo.Create(ctx, k)
	if err != nil {
		return nil, fmt.Errorf("service.Create: %w", err)
	}

	if created.TrustedServer {
		slog.Info("apikey: trusted_server enabled", "key_id", created.ID, "project_id", projectID, "actor_admin_id", developerID, "operation", "create")
	}

	resp := apiKeyDTO.ToAPIKeyResponse(created)
	return &apiKeyDTO.CreateAPIKeyResponse{
		APIKey:   resp,
		PlainKey: plainKey, // returned only in this immediate operation
	}, nil
}

func (s *apiKeyService) GetByID(ctx context.Context, id, projectID, developerID uuid.UUID) (*apiKeyDTO.APIKeyResponse, error) {
	if _, err := s.mustOwnProject(ctx, projectID, developerID); err != nil {
		return nil, err
	}
	k, err := s.repo.FindByID(ctx, id, projectID)
	if err != nil {
		return nil, err
	}
	resp := apiKeyDTO.ToAPIKeyResponse(k)
	return &resp, nil
}

func (s *apiKeyService) List(ctx context.Context, projectID, developerID uuid.UUID, params apiKeyRepo.ListParams) ([]*apiKeyDTO.APIKeyResponse, error) {
	if _, err := s.mustOwnProject(ctx, projectID, developerID); err != nil {
		return nil, err
	}
	keys, err := s.repo.FindAllByProject(ctx, projectID, params)
	if err != nil {
		return nil, err
	}

	responses := make([]*apiKeyDTO.APIKeyResponse, len(keys))
	for i, k := range keys {
		r := apiKeyDTO.ToAPIKeyResponse(k)
		responses[i] = &r
	}
	return responses, nil
}

func (s *apiKeyService) Update(ctx context.Context, id, projectID, developerID uuid.UUID, req *apiKeyDTO.UpdateAPIKeyRequest) (*apiKeyDTO.APIKeyResponse, error) {
	if _, err := s.mustOwnProject(ctx, projectID, developerID); err != nil {
		return nil, err
	}

	current, err := s.repo.FindByID(ctx, id, projectID)
	if err != nil {
		return nil, err
	}

	// "keep" (or an omitted expires_in) preserves the current expiry, so a
	// metadata edit can never extend, clear or revive an expired key.
	var expiresAt *time.Time
	if req.ExpiresIn == apiKeyValidator.ExpiresInKeep || req.ExpiresIn == "" {
		expiresAt = current.ExpiresAt
	} else {
		expiresAt, err = resolveExpiration(req.ExpiresIn, req.ExpiresAt)
		if err != nil {
			return nil, err
		}
	}

	// ARCH-08: an omitted trusted_server keeps the current value; the
	// effective configuration is re-validated on every edit of a trusted
	// key, so its IP/domain restrictions cannot be loosened later.
	trusted := current.TrustedServer
	if req.TrustedServer != nil {
		trusted = *req.TrustedServer
	}
	if terr := apiKeyValidator.ValidateTrustedServer(trusted, req.AllowedDomains, req.AllowedIPs); terr != nil {
		return nil, terr
	}

	name, desc := strings.TrimSpace(req.Name), strings.TrimSpace(req.Description)
	var k *model.APIKey
	if guarded, ok := s.repo.(apiKeyRepo.ConditionalUpdater); ok {
		k, err = guarded.CompareAndUpdate(ctx, *current, model.APIKey{
			Name: name, Description: desc, Permissions: req.Permissions,
			AllowedDomains: req.AllowedDomains, AllowedIPs: req.AllowedIPs, ExpiresAt: expiresAt, TrustedServer: trusted,
		})
	} else if trusted != current.TrustedServer {
		updater, ok := s.repo.(apiKeyRepo.TrustedServerUpdater)
		if !ok {
			return nil, fmt.Errorf("service.Update: repository cannot store trusted_server")
		}
		k, err = updater.UpdateWithTrusted(ctx, id, projectID, name, desc,
			req.Permissions, req.AllowedDomains, req.AllowedIPs, expiresAt, trusted)
	} else {
		k, err = s.repo.Update(ctx, id, projectID, name, desc,
			req.Permissions, req.AllowedDomains, req.AllowedIPs, expiresAt)
	}
	if err != nil {
		return nil, err
	}
	if trusted != current.TrustedServer {
		slog.Info("apikey: trusted_server toggled", "key_id", id, "project_id", projectID,
			"actor_admin_id", developerID, "trusted_server", trusted, "operation", "update")
	}

	resp := apiKeyDTO.ToAPIKeyResponse(k)
	return &resp, nil
}

func (s *apiKeyService) Rotate(ctx context.Context, id, projectID, developerID uuid.UUID) (*apiKeyDTO.RotateAPIKeyResponse, error) {
	proj, err := s.mustOwnProject(ctx, projectID, developerID)
	if err != nil {
		return nil, err
	}

	// Confirm the key exists in this project before rotating.
	if _, err := s.repo.FindByID(ctx, id, projectID); err != nil {
		return nil, err
	}

	prefix := keyPrefix(proj.Environment)
	plainKey, keyHash, err := generateKey(prefix)
	if err != nil {
		return nil, fmt.Errorf("service.Rotate: %w", err)
	}

	encrypted, err := s.cipher.encrypt(id, projectID, keyHash, plainKey)
	if err != nil {
		return nil, err
	}
	rotated, err := s.repo.Rotate(ctx, id, projectID, prefix, keyHash, encrypted)
	if err != nil {
		return nil, err
	}

	resp := apiKeyDTO.ToAPIKeyResponse(rotated)
	return &apiKeyDTO.RotateAPIKeyResponse{
		APIKey:   resp,
		PlainKey: plainKey, // returned only in this immediate operation
	}, nil
}

func (s *apiKeyService) SetActive(ctx context.Context, id, projectID, developerID uuid.UUID, isActive bool) (*apiKeyDTO.APIKeyResponse, error) {
	if _, err := s.mustOwnProject(ctx, projectID, developerID); err != nil {
		return nil, err
	}

	k, err := s.repo.SetActive(ctx, id, projectID, isActive)
	if err != nil {
		return nil, err
	}

	resp := apiKeyDTO.ToAPIKeyResponse(k)
	return &resp, nil
}

func (s *apiKeyService) Delete(ctx context.Context, id, projectID, developerID uuid.UUID) error {
	if _, err := s.mustOwnProject(ctx, projectID, developerID); err != nil {
		return err
	}
	return s.repo.Delete(ctx, id, projectID)
}

// Copy releases a secret only after validating project ownership. Legacy hashes
// are irrecoverable and require an explicit, one-time rotation by the owner.
func (s *apiKeyService) Copy(ctx context.Context, id, projectID, developerID uuid.UUID) (string, error) {
	if _, err := s.mustOwnProject(ctx, projectID, developerID); err != nil {
		return "", err
	}
	hash, encrypted, err := s.repo.FindSecret(ctx, id, projectID)
	if err != nil {
		return "", err
	}
	if len(encrypted) == 0 {
		return "", apiKeyErrors.ErrLegacySecret
	}
	return s.cipher.decrypt(id, projectID, hash, encrypted)
}
