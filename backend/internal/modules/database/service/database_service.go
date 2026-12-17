// Package service contains all business logic for the database module.
// Each service is independently testable and injected via DatabaseServices.
package service

import (
	"context"
	"database/sql"
	"github.com/google/uuid"
	"superso.io/core/internal/authz"
	"superso.io/core/internal/database"
	"superso.io/core/internal/modules/database/repository"
)

// DatabaseServices is the DI container for the entire database module.
// Constructed once in main.go and distributed to handlers.
type DatabaseServices struct {
	Collection   CollectionService
	Document     DocumentService
	Query        QueryService
	Index        IndexService
	Rules        RulesService
	Usage        UsageService
	Settings     SettingsService
	Overview     OverviewService
	Audit        AuditService
	SavedQuery   SavedQueryService
	QueryHistory QueryHistoryService
	// Roles reads role documents for the policy evaluator (ARCH-08).
	Roles *RoleSource
}

// NewDatabaseServices wires all database services together.
func NewDatabaseServices(db *database.DB) *DatabaseServices {
	collRepo := repository.NewCollectionRepository(db)
	docRepo := repository.NewDocumentRepository(db)
	queryRepo := repository.NewQueryRepository(db)
	indexRepo := repository.NewIndexRepository(db)
	rulesRepo := repository.NewRulesRepository(db)
	auditRepo := repository.NewAuditRepository(db)
	usageRepo := repository.NewUsageRepository(db)
	settingsRepo := repository.NewSettingsRepository(db)
	savedQueryRepo := repository.NewSavedQueryRepository(db)
	queryHistoryRepo := repository.NewQueryHistoryRepository(db)

	auditSvc := NewAuditService(auditRepo)
	usageSvc := NewUsageService(usageRepo, settingsRepo)
	rulesSvc := NewRulesService(rulesRepo)
	// ARCH-08: role lookups and service policies for rule evaluation and
	// role-source protection.
	roleSource := NewRoleSource(docRepo)
	if rs, ok := rulesSvc.(*rulesService); ok {
		rs.SetRoleSource(roleSource)
		rs.SetDocuments(docRepo)
		rs.SetPolicyLister(authz.NewStore(db).Expressions)
	}
	// rulesSvc must exist before collSvc: CollectionService.Create calls
	// RulesService.EnsureDefault to auto-provision a collection's default
	// security rules as part of the collection-initialization lifecycle.
	collSvc := NewCollectionService(collRepo, rulesSvc, auditSvc, usageSvc)
	docSvc := NewDocumentService(docRepo, collRepo, settingsRepo, auditSvc, usageSvc)
	docSvc.(TransactionalDocumentService).SetCollectionInitializer(func(ctx context.Context, tx *sql.Tx, p uuid.UUID, path string, around func(func() error) error) error {
		return rulesSvc.(TransactionalRulesService).EnsureDefaultAroundTx(ctx, tx, p, path, "system:write-init", around)
	})
	querySvc := NewQueryService(queryRepo, indexRepo, collRepo, auditSvc, usageSvc)
	indexSvc := NewIndexService(indexRepo)
	settingsSvc := NewSettingsServiceImpl(settingsRepo)
	overviewSvc := NewOverviewService(collRepo, docRepo, indexRepo, usageRepo)
	savedQuerySvc := NewSavedQueryService(savedQueryRepo)
	queryHistorySvc := NewQueryHistoryService(queryHistoryRepo)

	return &DatabaseServices{
		Collection:   collSvc,
		Document:     docSvc,
		Query:        querySvc,
		Index:        indexSvc,
		Rules:        rulesSvc,
		Usage:        usageSvc,
		Settings:     settingsSvc,
		Overview:     overviewSvc,
		Audit:        auditSvc,
		SavedQuery:   savedQuerySvc,
		QueryHistory: queryHistorySvc,
		Roles:        roleSource,
	}
}

// SetRealtimeNotifier wires the realtime database-event bridge into the
// document AND collection services. Must be called once, after both
// `NewDatabaseServices` and the realtime module's services have been
// constructed (realtime is constructed second in backend/cmd/api/main.go,
// so this cannot be done via constructor injection without reordering — a
// setter mirrors the existing `mediaSvcs.SetHub(rtSvcs.Hub())` wiring
// pattern used for the same cross-module dependency shape). Safe to never
// call — document/collection writes still succeed; they simply publish no
// realtime event.
func (s *DatabaseServices) SetRealtimeNotifier(n RealtimeNotifier) {
	s.Document.SetRealtimeNotifier(n)
	s.Collection.SetRealtimeNotifier(n)
}
