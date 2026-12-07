package service

import (
	"context"
	"errors"
	"testing"

	"github.com/google/uuid"
	"superso.io/core/internal/modules/auth/model"
)

type memoryIdentityFields struct{ fields []model.IdentityField }

func (r *memoryIdentityFields) List(context.Context, uuid.UUID) ([]model.IdentityField, error) {
	return append([]model.IdentityField(nil), r.fields...), nil
}
func (r *memoryIdentityFields) Replace(_ context.Context, _ uuid.UUID, fields []model.IdentityField) error {
	r.fields = append([]model.IdentityField(nil), fields...)
	return nil
}

func TestIdentityMetadataSeparatesOwnerAndUserFields(t *testing.T) {
	ctx, project, owner := context.Background(), uuid.New(), uuid.New()
	repo := &memoryIdentityFields{}
	svc := NewIdentityService(repo, newProjectOwnershipChecker(templateOwnerRepo{}))
	fields := []model.IdentityField{
		{Key: "grade", Type: "number", Required: true, VisibleToUser: true, WritableByUser: true, MaxLength: 256},
		{Key: "risk_note", Type: "string", VisibleToUser: false, WritableByUser: false, MaxLength: 256},
	}
	if _, err := svc.ReplaceFields(ctx, project, owner, fields); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.ValidateCreate(ctx, project, nil, false); !errors.Is(err, ErrInvalidMetadata) {
		t.Fatalf("required field: %v", err)
	}
	if _, err := svc.ValidateCreate(ctx, project, map[string]interface{}{"grade": float64(4), "role": "admin"}, false); !errors.Is(err, ErrInvalidMetadata) {
		t.Fatalf("role injection: %v", err)
	}
	if _, err := svc.ValidatePatch(ctx, project, map[string]interface{}{"risk_note": "attacker"}, false); !errors.Is(err, ErrInvalidMetadata) {
		t.Fatalf("owner-only write: %v", err)
	}
	if _, err := svc.ValidatePatch(ctx, project, map[string]interface{}{"grade": "four"}, false); !errors.Is(err, ErrInvalidMetadata) {
		t.Fatalf("wrong type: %v", err)
	}
	if _, err := svc.ValidatePatch(ctx, project, map[string]interface{}{"risk_note": "owner"}, true); err != nil {
		t.Fatal(err)
	}
	visible, err := svc.Visible(ctx, project, map[string]interface{}{"grade": float64(4), "risk_note": "owner"})
	if err != nil || len(visible) != 1 || visible["grade"] != float64(4) {
		t.Fatalf("public projection: %v %v", visible, err)
	}
	if _, err := svc.ReplaceFields(ctx, project, owner, []model.IdentityField{{Key: "role", Type: "string"}}); !errors.Is(err, ErrInvalidIdentityFields) {
		t.Fatalf("reserved schema key: %v", err)
	}
}
