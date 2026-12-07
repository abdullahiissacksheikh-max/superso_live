package service

import (
	"context"
	"encoding/json"
	"strings"
	"testing"

	"github.com/google/uuid"
	authModel "superso.io/core/internal/modules/auth/model"
)

type visibleOnlyIdentity struct{}

func (visibleOnlyIdentity) GetFields(context.Context, uuid.UUID, uuid.UUID) ([]authModel.IdentityField, error) {
	return nil, nil
}
func (visibleOnlyIdentity) ReplaceFields(context.Context, uuid.UUID, uuid.UUID, []authModel.IdentityField) ([]authModel.IdentityField, error) {
	return nil, nil
}
func (visibleOnlyIdentity) ValidateCreate(_ context.Context, _ uuid.UUID, supplied map[string]interface{}, _ bool) (map[string]interface{}, error) {
	return supplied, nil
}
func (visibleOnlyIdentity) ValidatePatch(_ context.Context, _ uuid.UUID, supplied map[string]interface{}, _ bool) (map[string]interface{}, error) {
	return supplied, nil
}
func (visibleOnlyIdentity) Visible(_ context.Context, _ uuid.UUID, stored map[string]interface{}) (map[string]interface{}, error) {
	return map[string]interface{}{"grade": stored["grade"]}, nil
}

func TestPublicProfileOmitsOwnerOnlyMetadata(t *testing.T) {
	user := &authModel.AuthUser{ID: uuid.New(), ProjectID: uuid.New(), Role: "student", Metadata: map[string]interface{}{"grade": float64(4), "risk_note": "owner-only"}}
	public := publicIdentity(context.Background(), visibleOnlyIdentity{}, user)
	encoded, err := json.Marshal(public)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(encoded), "risk_note") || !strings.Contains(string(encoded), "grade") {
		t.Fatalf("public projection: %s", encoded)
	}
	admin, err := json.Marshal(adminIdentity(user))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(admin), "risk_note") {
		t.Fatalf("owner projection: %s", admin)
	}
	if len(user.PublicMetadata) != 0 {
		t.Fatal("projection mutated repository user")
	}
}
