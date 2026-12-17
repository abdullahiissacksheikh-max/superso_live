package main

import (
	"context"
	"database/sql"
	"errors"
	"log/slog"
	"strconv"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"superso.io/core/internal/authz"
	"superso.io/core/internal/config"
	"superso.io/core/internal/dashboardmanagement"
	"superso.io/core/internal/database"
	"superso.io/core/internal/management"
	"superso.io/core/internal/managementauth"
	"superso.io/core/internal/managementcore"
	"superso.io/core/internal/middleware"
	dbrepo "superso.io/core/internal/modules/database/repository"
	dbservice "superso.io/core/internal/modules/database/service"
	"superso.io/core/pkg/tokenkeys"
)

// managementOwnerTx follows existing global-login-policy -> account -> project
// lock order; principal/grant locks are taken only afterwards by FenceGrantTx.
func managementOwnerTx(ctx context.Context, tx *sql.Tx, project, actor uuid.UUID, version int64) error {
	if actor == uuid.Nil || project == uuid.Nil {
		return errors.New("owner unavailable")
	}
	enabled := false
	e := tx.QueryRowContext(ctx, "SELECT enabled FROM admin_developer_login_policy WHERE singleton FOR SHARE").Scan(&enabled)
	if e != nil && !errors.Is(e, sql.ErrNoRows) {
		return e
	}
	var state middleware.AccountState
	e = tx.QueryRowContext(ctx, `SELECT role,status,session_version,deactivated_at IS NOT NULL,must_change_password FROM admins WHERE id=$1 FOR SHARE`, actor).Scan(&state.Role, &state.Status, &state.SessionVersion, &state.Deactivated, &state.MustChangePassword)
	if e != nil {
		return e
	}
	state.DeveloperLoginBlocked = !enabled
	if !middleware.AccountStateActive(state, version) {
		return errors.New("owner unavailable")
	}
	var owner uuid.UUID
	var status string
	var archived bool
	e = tx.QueryRowContext(ctx, "SELECT developer_id,status,is_archived FROM projects WHERE id=$1 FOR SHARE", project).Scan(&owner, &status, &archived)
	if e != nil {
		return e
	}
	if owner != actor || status != "active" || archived {
		return errors.New("project unavailable")
	}
	return nil
}
func managementOrigins(cfg *config.Config) (base, dashboard string, error error) {
	switch cfg.AppEnv {
	case "production":
		return "https://api.superso.live/v1", "https://superso.live", nil
	case "development":
		return "http://127.0.0.1:" + cfg.Port + "/v1", "http://localhost:5173", nil
	case "staging":
		return "http://127.0.0.1:" + cfg.Port + "/v1", "http://localhost:5174", nil
	default:
		return "", "", errors.New("management requires explicit known deployment stage")
	}
}
func registerManagement(app, api fiber.Router, db *database.DB, cfg *config.Config, svcs *dbservice.DatabaseServices, policies *authz.Store) (*management.Service, error) {
	base, dashboard, e := managementOrigins(cfg)
	if e != nil {
		return nil, e
	}
	currentOwner := func(ctx context.Context, p, a uuid.UUID, version int64) error {
		tx, e := db.BeginTx(ctx, nil)
		if e != nil {
			return e
		}
		defer tx.Rollback()
		return managementOwnerTx(ctx, tx, p, a, version)
	}
	identity, e := managementauth.New(db, managementauth.Options{Audience: "superso:management:" + cfg.AppEnv, HashKey: tokenkeys.Derive(cfg.JWTSecret, "management/grant-hash/v1/"+cfg.AppEnv), DashboardBaseURL: dashboard, JWTSecret: cfg.JWTSecret, CurrentOwner: currentOwner, CurrentOwnerTx: managementOwnerTx})
	if e != nil {
		return nil, e
	}
	adapter, e := managementcore.New(db, svcs.Rules, policies, base)
	if e != nil {
		return nil, e
	}
	coordinator := management.New(db, adapter, func(ctx context.Context, a management.Actor) error { return identity.CheckGrant(ctx, a.GrantID) })
	if e = coordinator.SetCursorKey(tokenkeys.Derive(cfg.JWTSecret, "management/cursor/v1/"+cfg.AppEnv)); e != nil {
		return nil, e
	}
	adapter.Cursor = coordinator
	adapter.Collections, e = managementcore.NewCollectionAdapter(svcs.Collection, dbrepo.NewCollectionRepository(db), coordinator)
	if e != nil {
		return nil, e
	}
	adapter.Indexes, e = managementcore.NewIndexAdapter(svcs.Index, dbrepo.NewIndexRepository(db), coordinator)
	if e != nil {
		return nil, e
	}
	prepared, e := managementcore.NewPreparedAdapter(adapter)
	if e != nil {
		return nil, e
	}
	if e = coordinator.SetPreparedAdapter(prepared); e != nil {
		return nil, e
	}
	adapter.Indexes.Service.SetPreparationAuthorizer(coordinator.AuthorizePreparation)
	if e = coordinator.SetCommitFence(func(ctx context.Context, tx *sql.Tx, a management.Actor) error {
		return identity.FenceGrantTx(ctx, tx, a.GrantID, a.ProjectID, a.ActorID, a.Scopes)
	}); e != nil {
		return nil, e
	}
	intents, e := dashboardmanagement.NewService(db.DB, identity, coordinator)
	if e != nil {
		return nil, e
	}
	if e = coordinator.SetDashboardIntentBindings(intents); e != nil {
		return nil, e
	}
	rules, ok := svcs.Rules.(dbservice.TransactionalRulesService)
	if !ok {
		return nil, errors.New("transactional rule adapter missing")
	}
	recordExternal := func(ctx context.Context, tx *sql.Tx, p uuid.UUID, apply func() error) error {
		details, ok := authz.MutationDetails(ctx)
		if !ok {
			return errors.New("configuration mutation attribution missing")
		}
		prefix := "dashboard."
		switch details.Actor {
		case "", "system:collection-init", "system:write-init":
			details.Actor = ""
			prefix = "system."
		}
		if err := dbrepo.GuardProjectIndexMaintenanceTx(ctx, tx, p); err != nil {
			return err
		}
		return coordinator.RecordExternalMutationTx(ctx, tx, p, details.Actor, prefix+details.Action, apply)
	}
	rules.SetMutationRecorder(recordExternal)
	policies.SetPolicyValidator(rules.ValidatePolicyTx)
	policies.SetMutationRecorder(recordExternal)
	legacyCollections, ok := svcs.Collection.(dbservice.LegacyCollectionMutationService)
	if !ok {
		return nil, errors.New("transactional collection mutation adapter missing")
	}
	legacyCollections.SetMutationRecorder(recordExternal)
	legacyIndexes, ok := svcs.Index.(dbservice.LegacyIndexService)
	if !ok {
		return nil, errors.New("transactional index mutation adapter missing")
	}
	legacyIndexes.SetMutationRecorder(recordExternal)
	projectIndexes, ok := svcs.Index.(dbservice.ProjectIndexMaintenanceService)
	if !ok {
		return nil, errors.New("project index maintenance adapter missing")
	}
	projectIndexes.SetProjectMaintenanceAudit(coordinator.RecordProjectIndexMaintenanceTx)
	identity.Register(app, api)
	management.Register(app, api, coordinator, management.HTTPAuth{Require: identity.RequireProject, Owner: identity.Owner, Subject: func(c *fiber.Ctx) (management.Actor, bool) {
		g, ok := managementauth.SubjectFrom(c)
		return management.Actor{GrantID: g.ID, ProjectID: g.ProjectID, ActorID: g.ActorID, PrincipalID: g.PrincipalID, Scopes: g.Scopes, ExpiresAt: g.ExpiresAt}, ok
	}})
	if e = dashboardmanagement.RegisterHTTP(api, intents, dashboardmanagement.HTTPAuth{
		Session: middleware.JWTProtected(cfg.JWTSecret), Owner: identity.Owner, Limit: identity.OwnerRateLimit,
	}); e != nil {
		return nil, e
	}
	return coordinator, nil
}

// State guard uses the authoritative module SQL fence in one short transaction;
// generation changes also invalidate per-document expression caching on restore.
func collectionRealtimeState(db *database.DB, cache *exprCache) func(context.Context, uuid.UUID, string) (string, error) {
	return func(ctx context.Context, p uuid.UUID, path string) (string, error) {
		tx, e := db.BeginTx(ctx, nil)
		if e != nil {
			return "", e
		}
		defer tx.Rollback()
		if e = dbrepo.GuardCollectionTx(ctx, tx, p, path); e != nil {
			return "", e
		}
		var revision int64
		if e = tx.QueryRowContext(ctx, "SELECT version FROM db_collection_project_fences WHERE project_id=$1", p).Scan(&revision); e != nil {
			return "", e
		}
		if e = tx.Commit(); e != nil {
			return "", e
		}
		v := strconv.FormatInt(revision, 10)
		cache.setGeneration(p, v)
		return v, nil
	}
}

type managementWorkerRunner interface {
	RunOnce(context.Context) (bool, error)
}

func runManagementWorker(ctx context.Context, s managementWorkerRunner) {
	runManagementWorkerLoop(ctx, s, time.Second, func() {
		// Database/provider errors may contain SQL parameters or credentials. Log a
		// fixed event only; operation records contain the safe public error code.
		slog.Error("management worker iteration failed", "code", "MANAGEMENT_WORKER_FAILED")
	})
}

func runManagementWorkerLoop(ctx context.Context, s managementWorkerRunner, interval time.Duration, report func()) {
	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			if ctx.Err() != nil {
				return
			}
			if _, err := s.RunOnce(ctx); err != nil && ctx.Err() == nil {
				report()
			}
		}
	}
}
