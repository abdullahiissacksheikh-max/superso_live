package nativeassembly

import (
	"context"
	"superso.io/core/internal/modules/functions/custody"
	"superso.io/core/internal/modules/functions/execution"
	"superso.io/core/internal/modules/functions/migrations"
	"superso.io/core/internal/modules/functions/supervisorproof"
	"superso.io/core/internal/modules/functions/triggerauthority"
	"superso.io/core/internal/modules/functions/triggers"
	"superso.io/core/internal/modules/functions/workerengine"
)

// Explicit profile opt-in never substitutes for reviewed stage registration.
// Management and the background sweep share one native admission graph.
func (s *Supervised) configureSchedules(ctx context.Context, policy *supervisorproof.Policy, id string, ring map[string][]byte) error {
	db := s.Config.Services.DB
	if db == nil || policy == nil || policy.DB != db || policy.Proof == nil || policy != s.Authority {
		return workerengine.ErrUnavailable
	}
	if err := migrations.CheckTriggerStage(ctx, db); err != nil {
		return err
	}
	keys, err := custody.NewTriggerMACKeys(id, ring, policy)
	if err != nil {
		return workerengine.ErrUnavailable
	}
	gateway := s.Gateway
	objects := &custody.Objects{Gateway: &gateway, ReceiptKeys: copyKeys(s.Config.Services.ReceiptKeys)}
	inputs := &custody.TriggerInputs{DB: db, Objects: objects, MAC: keys}
	exec := &execution.TriggerStore{DB: db, Authority: policy, Inputs: inputs}
	s.Config.triggerJobs = &custody.TriggerJobs{DB: db, Schedules: &triggerauthority.Checker{Producer: policy, Inputs: inputs}}
	s.Schedules = &triggers.Store{DB: db, Qualifier: policy, Admission: &triggers.NativeAdmission{DB: db, Executions: exec}}
	return nil
}

func (s *Supervised) configureHTTP(ctx context.Context, policy *supervisorproof.Policy, id string, ring map[string][]byte) error {
	db := s.Config.Services.DB
	if policy == nil || db == nil || policy.DB != db || s.Authority != policy || s.Schedules == nil || s.Config.triggerJobs == nil || s.Config.triggerJobs.DB != db {
		return workerengine.ErrUnavailable
	}
	if err := migrations.CheckHTTPStage(ctx, db); err != nil {
		return err
	}
	auth, err := custody.NewHTTPAuth(db, policy, policy)
	if err != nil {
		return err
	}
	gateway := s.Gateway
	objects := &custody.Objects{Gateway: &gateway, ReceiptKeys: copyKeys(s.Config.Services.ReceiptKeys)}
	ingress, err := custody.NewHTTPIngress(auth, objects, policy, id, ring)
	if err != nil {
		return err
	}
	s.Config.triggerJobs.HTTP = ingress
	return nil
}

func (s *Supervised) configureDocuments(ctx context.Context, policy *supervisorproof.Policy, id string, ring map[string][]byte) error {
	db := s.Config.Services.DB
	if !s.DocumentEvents || policy == nil || policy.Proof == nil || db == nil || policy.DB != db || s.Authority != policy || s.Schedules == nil || s.Schedules.Qualifier != policy || s.Config.triggerJobs == nil || s.Config.triggerJobs.DB != db {
		return workerengine.ErrUnavailable
	}
	native, ok := s.Schedules.Admission.(*triggers.NativeAdmission)
	if !ok || native == nil || native.DB != db || native.Documents != nil {
		return workerengine.ErrUnavailable
	}
	if err := migrations.CheckDocumentStage(ctx, db); err != nil {
		return err
	}
	gateway := s.Gateway
	objects := &custody.Objects{Gateway: &gateway, ReceiptKeys: copyKeys(s.Config.Services.ReceiptKeys)}
	ingress, err := custody.NewDocumentIngress(db, objects, policy, id, ring)
	if err != nil {
		return err
	}
	policy.DocumentEvents = true
	native.Documents = ingress
	s.Config.triggerJobs.Documents = ingress
	return nil
}
