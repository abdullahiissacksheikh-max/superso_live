package service

import (
	"context"
	"errors"
	"testing"

	"github.com/google/uuid"
	"superso.io/core/internal/modules/database/model"
	"superso.io/core/internal/modules/database/repository"
)

type prog10RulesRepo struct {
	repository.RulesRepository
	defaultErr  error
	defaultRule *model.Rules
	existing    *model.Rules
	saves       int
	deploys     int
}

func (r *prog10RulesRepo) Get(_ context.Context, _ uuid.UUID, collection *string) (*model.Rules, error) {
	if collection != nil {
		return r.existing, nil
	}
	return r.defaultRule, r.defaultErr
}
func (r *prog10RulesRepo) ListAll(context.Context, uuid.UUID) ([]*model.Rules, error) {
	return nil, nil
}
func (r *prog10RulesRepo) Upsert(context.Context, uuid.UUID, *string, model.RuleSet) (*model.Rules, error) {
	r.saves++
	return &model.Rules{}, nil
}
func (r *prog10RulesRepo) Deploy(context.Context, uuid.UUID, *string, string) error {
	r.deploys++
	return nil
}

func TestPROG10DefaultLookupFailureCannotProvisionWeakerRules(t *testing.T) {
	lookupErr := errors.New("default rules unavailable")
	repo := &prog10RulesRepo{existing: &model.Rules{}, defaultErr: lookupErr}
	err := NewRulesService(repo).EnsureDefault(context.Background(), uuid.New(), "records", "test")
	if !errors.Is(err, lookupErr) {
		t.Fatalf("want lookup error, got %v", err)
	}
	if repo.saves != 0 || repo.deploys != 0 {
		t.Fatalf("failed lookup changed rules: saves=%d deploys=%d", repo.saves, repo.deploys)
	}
}
func TestPROG10InitializationPreservesConfiguredRules(t *testing.T) {
	for _, tc := range []struct {
		name              string
		existing, project *model.Rules
		wantSaves         int
	}{
		{"collection draft", &model.Rules{Version: 1}, &model.Rules{}, 0},
		{"collection deployed", &model.Rules{Version: 1, IsDeployed: true}, &model.Rules{}, 0},
		{"deployed project deny", &model.Rules{}, &model.Rules{Version: 1, IsDeployed: true, Rules: model.DefaultRuleSet}, 0},
		{"legacy unconfigured initialization", &model.Rules{}, &model.Rules{}, 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			repo := &prog10RulesRepo{existing: tc.existing, defaultRule: tc.project}
			if err := NewRulesService(repo).EnsureDefault(context.Background(), uuid.New(), "records", "test"); err != nil {
				t.Fatal(err)
			}
			if repo.saves != tc.wantSaves || repo.deploys != tc.wantSaves {
				t.Fatalf("saves=%d deploys=%d, want %d", repo.saves, repo.deploys, tc.wantSaves)
			}
		})
	}
}
