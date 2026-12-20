package main

import (
	"context"
	"fmt"
	"log/slog"
	"os"
	"os/signal"
	"strconv"
	"superso.io/core/internal/authz"
	paymentHandler "superso.io/core/internal/modules/payment/handler"
	paymentOrderResolver "superso.io/core/internal/modules/payment/orderresolver"
	rtEngine "superso.io/core/internal/modules/realtime/engine"
	securityRoutes "superso.io/core/internal/modules/security"
	"sync"
	"syscall"
	"time"

	"github.com/gofiber/fiber/v2"
	fiberrecover "github.com/gofiber/fiber/v2/middleware/recover"
	"github.com/google/uuid"
	"superso.io/core/internal/config"
	"superso.io/core/internal/database"
	"superso.io/core/internal/middleware"
	"superso.io/core/internal/migrations"
	adminHandler "superso.io/core/internal/modules/admin/handler"
	adminRepository "superso.io/core/internal/modules/admin/repository"
	adminRoutes "superso.io/core/internal/modules/admin/routes"
	adminService "superso.io/core/internal/modules/admin/service"
	aiRepository "superso.io/core/internal/modules/ai/repository"
	aiAdminRoutes "superso.io/core/internal/modules/ai/routes"
	sdkAIRoutes "superso.io/core/internal/modules/ai/sdk/routes"
	aiService "superso.io/core/internal/modules/ai/service"
	analyticsModel "superso.io/core/internal/modules/analytics/model"
	analyticsRepository "superso.io/core/internal/modules/analytics/repository"
	analyticsRoutes "superso.io/core/internal/modules/analytics/routes"
	analyticsService "superso.io/core/internal/modules/analytics/service"
	apiKeyHandler "superso.io/core/internal/modules/apikey/handler"
	apiKeyRepository "superso.io/core/internal/modules/apikey/repository"
	apiKeyRoutes "superso.io/core/internal/modules/apikey/routes"
	apiKeyService "superso.io/core/internal/modules/apikey/service"
	authRepository "superso.io/core/internal/modules/auth/repository"
	authRoutes "superso.io/core/internal/modules/auth/routes"
	authService "superso.io/core/internal/modules/auth/service"
	dbRoutes "superso.io/core/internal/modules/database/routes"
	sdkDbRoutes "superso.io/core/internal/modules/database/sdk/routes"
	dbService "superso.io/core/internal/modules/database/service"
	extauthHandler "superso.io/core/internal/modules/extauth/handler"
	extauthMiddleware "superso.io/core/internal/modules/extauth/middleware"
	extauthRepository "superso.io/core/internal/modules/extauth/repository"
	extauthRoutes "superso.io/core/internal/modules/extauth/routes"
	extauthService "superso.io/core/internal/modules/extauth/service"
	functionsApplication "superso.io/core/internal/modules/functions/application"
	functionsBuild "superso.io/core/internal/modules/functions/buildplane"
	functionsControl "superso.io/core/internal/modules/functions/control"
	functionsCursor "superso.io/core/internal/modules/functions/cursor"
	functionsExecution "superso.io/core/internal/modules/functions/execution"
	functionsManagement "superso.io/core/internal/modules/functions/management"

	functionsNativeAuth "superso.io/core/internal/modules/functions/nativeauth"
	"superso.io/core/internal/modules/functions/orchestration"
	functionsWaiter "superso.io/core/internal/modules/functions/waiter"
	mediaAPI "superso.io/core/internal/modules/media/api"
	mediaEngine "superso.io/core/internal/modules/media/engine"
	mediaService "superso.io/core/internal/modules/media/service"
	notificationRoutes "superso.io/core/internal/modules/notification/routes"
	sdkNotificationRoutes "superso.io/core/internal/modules/notification/sdk/routes"
	notificationService "superso.io/core/internal/modules/notification/service"
	paymentRepository "superso.io/core/internal/modules/payment/repository"
	paymentRoutes "superso.io/core/internal/modules/payment/routes"
	sdkPaymentRoutes "superso.io/core/internal/modules/payment/sdk/routes"
	paymentService "superso.io/core/internal/modules/payment/service"
	projectHandler "superso.io/core/internal/modules/project/handler"
	projectRepository "superso.io/core/internal/modules/project/repository"
	projectRoutes "superso.io/core/internal/modules/project/routes"
	projectService "superso.io/core/internal/modules/project/service"
	rtRoutes "superso.io/core/internal/modules/realtime/routes"
	sdkRtRoutes "superso.io/core/internal/modules/realtime/sdk/routes"
	rtService "superso.io/core/internal/modules/realtime/service"
	storageCloudinary "superso.io/core/internal/modules/storage/provider/cloudinary"
	storageRoutes "superso.io/core/internal/modules/storage/routes"
	sdkStorageRoutes "superso.io/core/internal/modules/storage/sdk/routes"
	storageService "superso.io/core/internal/modules/storage/service"
	stripeRepository "superso.io/core/internal/modules/stripe/repository"
	stripeAdminRoutes "superso.io/core/internal/modules/stripe/routes"
	sdkStripeRoutes "superso.io/core/internal/modules/stripe/sdk/routes"
	stripeService "superso.io/core/internal/modules/stripe/service"
	"superso.io/core/pkg/logger"
	"superso.io/core/pkg/policy"
	"superso.io/core/pkg/response"
	"superso.io/core/pkg/tokenkeys"
)

func requireRuntimeAudience() {
	_, migration := os.LookupEnv("MIGRATION_DATABASE_URL")
	_, index := os.LookupEnv("SUPERSO_INDEX_WORKER_DSN")
	_, media := os.LookupEnv("MEDIA_WORKER_DATABASE_URL")
	if migration || index || media {
		os.Stderr.WriteString("fatal: privileged database credential forbidden at runtime\n")
		os.Exit(1)
	}
}
func main() {
	requireRuntimeAudience()
	args := os.Args[1:]
	requestLimited := len(args) == 1 && args[0] == "--owner-access"
	projectAPI := len(args) == 1 && args[0] == "--owner-project-api"
	projectsOnly := projectAPI || len(args) == 1 && args[0] == "--owner-projects"
	if requestLimited || projectsOnly {
		args = nil
	}
	preflight, modeErr := startupMode(args)
	if modeErr != nil {
		os.Stderr.WriteString("fatal: unsupported startup arguments\n")
		os.Exit(2)
	}
	// ── Configuration ────────────────────────────────────────────────────────
	cfg, err := config.Load()
	requireRuntimeAudience()
	if err != nil {
		if preflight {
			os.Stderr.WriteString("fatal: stage preflight configuration unavailable\n")
		} else {
			os.Stderr.WriteString("fatal: " + err.Error() + "\n")
		}
		os.Exit(1)
	}
	limited := false
	if !projectsOnly {
		limited, err = limitedServiceMode(requestLimited)
	}
	if err != nil || projectsOnly && !ownerProjectsProfile(projectAPI) {
		os.Stderr.WriteString("fatal: invalid limited service configuration\n")
		os.Exit(1)
	}
	nativeFunctions, err := functionsMode(os.Getenv("FUNCTIONS_NATIVE_RUNTIME_ENABLED"), functionsControlEnabled(), linkedFunctions)
	if err != nil {
		os.Stderr.WriteString("fatal: native Functions dependencies unavailable\n")
		os.Exit(1)
	}
	if nativeFunctions {
		if err := validateNativeProfile(cfg.AppEnv, cfg.DatabaseURL); err != nil {
			os.Stderr.WriteString("fatal: invalid native Functions stage profile\n")
			os.Exit(1)
		}
	}
	if preflight {
		if err := writeStagePreflight(cfg, os.Stdout); err != nil {
			os.Stderr.WriteString(preflightFailureMessage(err))
			os.Exit(1)
		}
		return
	}
	workers, err := workerPolicy(cfg.AppEnv, os.Getenv("SUPERSO_BACKGROUND_WORKERS"))
	if err != nil {
		os.Stderr.WriteString("fatal: invalid background worker configuration\n")
		os.Exit(1)
	}
	// ── Logging ──────────────────────────────────────────────────────────────
	logger.Init(cfg.AppEnv)
	slog.Info("starting", "app", cfg.AppName, "env", cfg.AppEnv, "port", cfg.Port)

	// ── JWT Secret Verification ───────────────────────────────────────────────
	// Log the secret length at startup so secret-rotation problems are immediately
	// visible in logs. Never log the actual secret value.
	slog.Info("jwt configured",
		"secret_length", len(cfg.JWTSecret),
		"note", "all admin modules use this single secret for signing and validation",
	)

	// ── Token legacy acceptance (ARCH-14) ────────────────────────────────────
	tokenkeys.SetLegacyPolicy(cfg.TokenLegacy)
	legacy := tokenkeys.CurrentLegacyPolicy()
	slog.Info("token legacy acceptance",
		"cutoff", legacy.Cutoff.Format(time.RFC3339),
		"until", func() string {
			if legacy.Until.IsZero() {
				return "natural expiry"
			}
			return legacy.Until.Format(time.RFC3339)
		}(),
	)

	// ── Database ─────────────────────────────────────────────────────────────
	db, err := database.Connect(cfg.DatabaseURL)
	if err != nil {
		slog.Error("database readiness failed: unable to connect to PostgreSQL")
		os.Exit(1)
	}
	defer db.Close()
	slog.Info("database connected")

	// ── Migrations ───────────────────────────────────────────────────────────

	// Verify before installing any services. Only cmd/migrate may apply DDL.
	functionsEnabled := functionsControlEnabled()
	allMigrations := startupMigrations(functionsEnabled)
	ownerSetupDigest := os.Getenv("SUPER_ADMIN_SETUP_SHA256")
	checkSchema := func(ctx context.Context) error {
		if projectAPI {
			return migrations.CheckOwnerProjectAPIRuntime(ctx, db.DB, cfg.AppEnv, allMigrations)
		}
		if projectsOnly {
			return migrations.CheckOwnerProjectsRuntime(ctx, db.DB, cfg.AppEnv, allMigrations)
		}
		if limited {
			return migrations.CheckOwnerRuntime(ctx, db.DB, cfg.AppEnv, allMigrations, ownerSetupDigest != "")
		}
		return migrations.CheckRuntime(ctx, db.DB, cfg.AppEnv, false, allMigrations)
	}
	if err := checkSchema(context.Background()); err != nil {
		slog.Error("database schema or runtime grants unavailable")
		os.Exit(1)
	}
	profile, e := prepareNativeFunctions(nativeFunctions, db.DB, cfg.AppEnv)
	if e != nil {
		slog.Error("Functions provider binding unavailable")
		os.Exit(1)
	}

	var functionCursors *functionsCursor.Signer
	if functionsEnabled {
		functionCursors, err = functionsCursor.New([]byte(cfg.JWTSecret))
		if err != nil {
			slog.Error("Functions cursor signer unavailable")
			os.Exit(1)
		}

	}

	// ── Fiber ────────────────────────────────────────────────────────────────
	app := fiber.New(fiber.Config{
		AppName:                      cfg.AppName,
		DisablePreParseMultipartForm: functionsEnabled || limited || projectsOnly,
		DisableStartupMessage:        cfg.AppEnv == "production",
		// Client IP for API key "Allowed IPs": a forwarding header is honoured
		// only from configured trusted proxies (TRUSTED_PROXIES); otherwise
		// c.IP() is the TCP peer. Unset = previous behaviour.
		EnableTrustedProxyCheck: len(cfg.Proxy.TrustedProxies) > 0,
		TrustedProxies:          cfg.Proxy.TrustedProxies,
		ProxyHeader:             proxyHeader(cfg),
		ErrorHandler: func(c *fiber.Ctx, err error) error {
			code := fiber.StatusInternalServerError
			if e, ok := err.(*fiber.Error); ok {
				code = e.Code
			}
			return response.Error(c, code, err.Error())
		},
	})

	if functionsEnabled {
		app.Server().HeaderReceived = functionsControl.SourceRequestBudget
	}

	// ── Global Middleware ─────────────────────────────────────────────────────
	app.Use(logger.RequestCompletion())
	app.Use(fiberrecover.New(fiberrecover.Config{
		EnableStackTrace: cfg.AppEnv != "production",
	}))

	if projectAPI {
		app.Use(ownerProjectAPISurface)
	} else if projectsOnly {
		app.Use(ownerProjectsSurface)
	} else if limited {
		app.Use(limitedSurface)
	}

	// Temporary /v1/v1 payment/stripe alias for supersosdk 0.5.2 (ARCH-06).
	app.Use(legacyV1V1Alias())

	middleware.ConfigureBrowserOrigins(dashboardOrigins)
	// Dashboard routes: credentialed, fixed origins. SDK routes (/v1): any
	// well-formed origin, no credentials; per-key Allowed Domains decide.
	app.Use(corsMiddleware())

	// ── Health Check ─────────────────────────────────────────────────────────
	app.Get("/health", func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{"status": "ok", "app": cfg.AppName})
	})
	app.Get("/ready", databaseReadiness(checkSchema))

	// ── Dependency Injection ─────────────────────────────────────────────────
	// Admin module
	aRepo := adminRepository.NewAdminRepository(db)
	if limited || projectsOnly {
		aRepo = ownerLoginPolicy{aRepo}
	}
	middleware.ConfigureAccountLookup(func(ctx context.Context, id uuid.UUID) (middleware.AccountState, error) {
		// Read the account version and global gate in the same snapshot, so a
		// concurrent OFF/ON cycle cannot pair a stale version with a fresh gate.
		var state middleware.AccountState
		err := db.QueryRowContext(ctx, `SELECT role, email, status, session_version,
			deactivated_at IS NOT NULL, must_change_password,
			role <> 'super_admin' AND NOT COALESCE(
				(SELECT enabled FROM admin_developer_login_policy WHERE singleton), FALSE)
			FROM admins WHERE id=$1`, id).Scan(&state.Role, &state.Email, &state.Status,
			&state.SessionVersion, &state.Deactivated, &state.MustChangePassword, &state.DeveloperLoginBlocked)
		if (limited || projectsOnly) && state.Role != "super_admin" {
			state.DeveloperLoginBlocked = true
		}
		return state, err
	})
	aSvc := adminService.NewAdminService(aRepo, cfg.JWTSecret)
	aHandler := adminHandler.NewAdminHandler(aSvc)

	// Project module
	pRepo := projectRepository.NewProjectRepository(db)
	pSvc := projectService.NewProjectService(pRepo)
	pHandler := projectHandler.NewProjectHandler(pSvc)

	akCipher, err := apiKeyService.NewSecretCipher(cfg.APIKeyEncryptionKey)
	if err != nil || projectAPI && akCipher == nil {
		slog.Error("invalid API key encryption configuration")
		os.Exit(1)
	}
	api := app.Group("/api/v1")
	registerOwner := func() {
		if err := adminHandler.RegisterOwnerSetup(api, db, ownerSetupDigest); err != nil {
			slog.Error("invalid owner setup configuration", "error", err)
			os.Exit(1)
		}
		adminRoutes.RegisterAdminRoutes(api, aHandler, cfg.JWTSecret)
		if !limited && !projectsOnly {
			adminRoutes.RegisterDeveloperRoutes(api, db, cfg.JWTSecret)
		}
		adminRoutes.RegisterWebsiteSettingsRoutes(api, db, cfg.JWTSecret)
	}
	if limited {
		// Never construct provider services, Media listeners, project lifecycle
		// hooks, background workers or SDK entrypoints in this profile.
		registerOwner()
		api.Get("/projects", middleware.JWTProtected(cfg.JWTSecret), pHandler.List)
		if err := serveLimited(app, cfg.Port); err != nil {
			slog.Error("limited service stopped unexpectedly")
			os.Exit(1)
		}
		return
	}

	// Database module — document store backed by PostgreSQL JSONB
	dbSvcs := dbService.NewDatabaseServices(db)
	if nativeFunctions && profile.DocumentEvents {
		if err := dbSvcs.EnableDocumentCreatedEvents(orchestration.DocumentCreatedProducer{MaxBacklog: 1000, MaxFanout: 32}); err != nil {
			slog.Error("database event producer unavailable")
			os.Exit(1)
		}
	}
	managedCollections, ok := dbSvcs.Collection.(dbService.ManagedCollectionService)
	if !ok {
		slog.Error("managed collection service unavailable")
		os.Exit(1)
	}
	dbSvcs.Roles.SetCollectionGuard(managedCollections.Guard)

	// Project policy checker (ARCH-08): named service policies evaluated with
	// role documents read from the project's own collections.
	authzStore := authz.NewStore(db)
	authz.SetDefault(&authz.Checker{Store: authzStore, Roles: dbSvcs.Roles})

	wireProjectLifecycle := func(drains []projectService.LifecycleStep, storageEnabled bool, storageSvcs *storageService.StorageServices) {
		projectIndexes, projectIndexesOK := dbSvcs.Index.(dbService.ProjectIndexMaintenanceService)
		if !projectIndexesOK {
			slog.Error("project index lifecycle unavailable")
			os.Exit(1)
		}
		retireIndexes := projectService.LifecycleStep{Name: "database index artifacts", Run: projectIndexes.CleanupProjectIndexes}
		functionsLifecycle := functionsControl.Lifecycle{DB: db.DB}
		archiveFunctions := projectService.LifecycleStep{Name: "functions authority", Run: functionsLifecycle.RevokeProject}
		deleteFunctions := projectService.LifecycleStep{Name: "functions internal drain and erasure", Run: functionsLifecycle.DeleteProject}

		pSvc.SetLifecycleSteps(
			append([]projectService.LifecycleStep{archiveFunctions}, drains...),
			append(append([]projectService.LifecycleStep{deleteFunctions}, drains...),
				retireIndexes,
				projectService.LifecycleStep{Name: "stored objects", External: true, Run: func(ctx context.Context, pid uuid.UUID) error {
					if !storageEnabled {
						return requireEmptyStorage(ctx, db.DB, pid)
					}
					res, err := storageSvcs.PurgeProjectObjects(ctx, pid)
					if err != nil {
						return err
					}
					if res.Failed > 0 {
						return fmt.Errorf("%d stored object(s) could not be removed from the storage provider (%s); %d removed",
							res.Failed, res.FirstError, res.Deleted)
					}
					return nil
				}},
			),
		)

	}
	protectProjects := func() {
		// ARCH-13: tenant isolation for every project-scoped dashboard route.
		// Registered before all module routers so none of them can be reached
		// for a project the signed-in developer does not own.
		api.Use("/projects/:projectId", middleware.JWTProtected(cfg.JWTSecret), middleware.ProjectOwner(func(ctx context.Context, pid, developerID uuid.UUID) error {
			// FindByID refuses a project of another developer.
			_, err := pRepo.FindByID(ctx, pid, developerID)
			return err
		}), projectMaintenanceMutationGuard(db))

	}
	if projectsOnly {
		// No hub or media listener exists here. Refuse teardown of a project
		// with any Media state, leaving cleanup to a qualified full deployment.
		mediaFence := projectService.LifecycleStep{Name: "media sessions", Run: func(ctx context.Context, pid uuid.UUID) error {
			var empty bool
			if e := db.QueryRowContext(ctx, "SELECT NOT EXISTS (SELECT FROM public.live_sessions WHERE project_id=$1)", pid).Scan(&empty); e != nil || !empty {
				return fmt.Errorf("media cleanup unavailable")
			}
			return nil
		}}
		wireProjectLifecycle([]projectService.LifecycleStep{mediaFence}, false, nil)
		protectProjects()
		adminRoutes.RegisterAdminRoutes(api, aHandler, cfg.JWTSecret)
		adminRoutes.RegisterWebsiteSettingsRoutes(api, db, cfg.JWTSecret)
		projectRoutes.RegisterProjectRoutes(api, pHandler, cfg.JWTSecret)
		if projectAPI {
			keyRepo := apiKeyRepository.NewAPIKeyRepository(db)
			keyHandler := apiKeyHandler.NewAPIKeyHandler(apiKeyService.NewAPIKeyService(keyRepo, pRepo, akCipher))
			apiKeyRoutes.RegisterAPIKeyRoutes(api, keyHandler, cfg.JWTSecret)
			sdkDbRoutes.RegisterCollectionReads(app, dbService.NewDatabaseServices(db), keyRepo, cfg.JWTSecret)
		}
		if err := serveLimited(app, cfg.Port); err != nil {
			slog.Error("owner project service stopped unexpectedly")
			os.Exit(1)
		}
		return
	}

	// API Key module — shares pRepo for project ownership validation
	akRepo := apiKeyRepository.NewAPIKeyRepository(db)
	akSvc := apiKeyService.NewAPIKeyService(akRepo, pRepo, akCipher)
	akHandler := apiKeyHandler.NewAPIKeyHandler(akSvc)

	// External Auth module — build shared repos first (reused by auth + extauth)
	extUserRepo := authRepository.NewUserRepository(db)
	extTemplateRepo := authRepository.NewTemplateRepository(db)
	extSettingsRepo := authRepository.NewSettingsRepository(db)
	extOTPRepo := extauthRepository.NewOTPRepository(db)
	extSessionRepo := extauthRepository.NewSessionRepository(db)
	extDeviceRepo := authRepository.NewDeviceRepository(db)
	extActivityRepo := authRepository.NewActivityRepository(db)

	// Auth module — shares pRepo for project ownership validation
	// sessionRepo is passed so UserTrackingService can list/revoke sessions for the admin dashboard.
	// Encryption key is derived from JWTSecret (no additional env var required)
	authSvcs := authService.NewAuthServices(db, pRepo, extSessionRepo, cfg.JWTSecret)
	// Dashboard shows the callback URL this server actually uses (or none).
	authSvcs.Provider.SetOAuthCallbackBase(os.Getenv("OAUTH_CALLBACK_BASE_URL"))

	// Policy Engine — the single authority for all auth policy decisions.
	// Repos are cheap wrappers over the shared DB connection.
	otpPolicyRepo := authRepository.NewOTPPolicyRepository(db)
	secPolicyRepo := authRepository.NewSecurityPolicyRepository(db)
	notifPolicyRepo := authRepository.NewNotificationPolicyRepository(db)
	policyEngine := policy.New(
		otpPolicyRepo,
		secPolicyRepo,
		notifPolicyRepo,
		extSessionRepo,
		extOTPRepo,
	)

	// Realtime module — WebSocket hub + settings/usage/audit persistence
	rtSvcs := rtService.NewRealtimeServices(db)

	// Wire the database → realtime event bridge now that both services
	// exist. Every document create/update/patch/delete/restore publishes to
	// `database:<collection>` and `database:<collection>/<docId>` (docs/realtime.md
	// §8/§14) so SDK subscribers actually receive change events — this was
	// previously never wired up, which is the root cause of reported
	// "Realtime timeout" symptoms (subscribers waited forever for events that
	// were never published).
	dbSvcs.SetRealtimeNotifier(rtSvcs)
	managedIndexes, indexesOK := dbSvcs.Index.(dbService.ManagedIndexService)
	managedDocuments, documentsOK := dbSvcs.Document.(dbService.TransactionalDocumentService)
	if !indexesOK || !documentsOK {
		slog.Error("native infrastructure services unavailable")
		os.Exit(1)
	}
	managedIndexes.SetTTLDeleter(managedDocuments.DeleteExpiredTx)
	// database:* realtime channels use the collection's read rules, the same
	// check as the database REST API (ARCH-04 / A0b). Fail closed on error.
	rtSvcs.Hub().SetDatabaseReadAuthorizer(func(ctx context.Context, projectID uuid.UUID, collection, operation string, userID *string) bool {
		ok, err := dbSvcs.Rules.Evaluate(ctx, projectID, collection, operation, userID)
		return err == nil && ok
	})
	// Ownership-based read rules: a signed-in subscriber receives only the
	// documents the rule allows them, evaluated per event (F7).
	dbExpressions := &exprCache{m: map[string]exprEntry{}}
	rtSvcs.Hub().SetDatabaseCollectionStateGuard(collectionRealtimeState(db, dbExpressions))
	rtSvcs.Hub().SetDatabaseFilterAuthorizer(dbRealtimeFilter{rules: dbSvcs.Rules, cache: dbExpressions})

	// Media Engine — Pion SFU + sessions/participants/voice/breakout/waiting room.
	// Participant tokens are signed with a key derived from the JWT secret.
	mediaSvcs, err := mediaService.NewMediaServices(db, cfg.JWTSecret, mediaEngine.NetworkConfig{
		PublicIPs: cfg.Media.PublicIPs, UDPPortMin: cfg.Media.UDPPortMin, UDPPortMax: cfg.Media.UDPPortMax,
		IncludeLoopback: cfg.Media.IncludeLoopback,
	})
	if err != nil {
		slog.Error("media engine init failed", "error", err)
		os.Exit(1)
	}
	if err := mediaSvcs.ConfigureNode(context.Background()); err != nil {
		slog.Error("media node configuration failed", "error", err)
		os.Exit(1)
	}
	// SFU state is process memory: nothing can still be connected after a
	// (re)start, so stale `joined` participants and open tracks are closed.
	if workers.Enabled("media_sweeper") && !mediaSvcs.Clustered() {
		if err := mediaSvcs.Reconcile(context.Background()); err != nil {
			slog.Error("media startup reconciliation failed", "error", err)
		}
	}
	// media.* Realtime channels: only admitted participants (or any member of
	// public sessions) may subscribe (F02 — room-scoped subscription filtering).
	rtSvcs.Hub().SetMediaChannelAuthorizer(mediaSvcs.MediaChannelAllowed)
	// Storage Engine — enterprise file storage with provider-agnostic architecture
	storageEnabled, gateErr := config.StorageEnabled(cfg.AppEnv)
	if gateErr != nil {
		slog.Error("invalid storage gate")
		os.Exit(1)
	}
	var storageSvcs *storageService.StorageServices
	if storageEnabled {
		storageSvcs = storageService.NewStorageServices(db)
	}

	// Notification Engine — shares auth_integrations for provider credentials (no duplication).
	// A separate IntegrationRepository instance is created here; both point to the same table.
	notifIntegRepo := authRepository.NewIntegrationRepository(db)
	notifSvcs := notificationService.NewNotificationServices(db, notifIntegRepo, cfg.JWTSecret)

	extAuthSvcs := extauthService.NewExtAuthServices(
		extUserRepo,
		extTemplateRepo,
		extSettingsRepo,
		extOTPRepo,
		extSessionRepo,
		authSvcs.MessageLog,
		extDeviceRepo,
		extActivityRepo,
		cfg.JWTSecret,
		policyEngine,
		authSvcs.Webhook, // WebhookService — fires HMAC-signed events to registered endpoints
		notifIntegRepo,   // IntegrationRepository — resolves each template's delivery integration,
		// falling back to the project's enabled integration for that channel
		// when a template has none of its own assigned (see pkg/event.resolveIntegration).
		authRepository.NewProviderRepository(db),
		authSvcs.Identity,
	)

	// ── Project lifecycle (archive / delete) ─────────────────────────────────
	// Cross-module cleanup a project's archive/deletion needs, wired here so
	// the project module imports no other service. Every step is idempotent.
	disconnectRealtime := projectService.LifecycleStep{
		Name: "realtime connections",
		Run: func(_ context.Context, pid uuid.UUID) error {
			hub := rtSvcs.Hub()
			for _, cl := range hub.ListConnections(pid) {
				hub.DisconnectClient(pid, cl.ID)
			}
			return nil
		},
	}
	endMedia := projectService.LifecycleStep{Name: "media sessions", Run: mediaSvcs.EndAllForProject}
	wireProjectLifecycle([]projectService.LifecycleStep{disconnectRealtime, endMedia}, storageEnabled, storageSvcs)
	// ── Routes ────────────────────────────────────────────────────────────────
	api.Use("/projects/:projectId/functions", functionsControl.NoStore)
	protectProjects()
	registerOwner()
	if storageEnabled {
		websiteCloud := os.Getenv("WEBSITE_CLOUDINARY_CLOUD_NAME")
		adminRoutes.RegisterWebsiteAssetRoutes(api, db, cfg.JWTSecret, websiteCloud, storageCloudinary.New(storageCloudinary.Config{
			CloudName: websiteCloud, UploadPreset: os.Getenv("WEBSITE_CLOUDINARY_UPLOAD_PRESET"),
			APIKey: os.Getenv("WEBSITE_CLOUDINARY_API_KEY"), APISecret: os.Getenv("WEBSITE_CLOUDINARY_API_SECRET"),
		}))
	}
	projectRoutes.RegisterProjectRoutes(api, pHandler, cfg.JWTSecret)
	workerCtx, workerCancel := context.WithCancel(context.Background())
	defer workerCancel()
	var functionsDone <-chan error
	if nativeFunctions {
		functionsDone, err = runNativeFunctions(workerCtx, profile, db.DB, functionCursors, rtSvcs.Hub(), api, app.Group("/v1"), cfg.JWTSecret)
		if err != nil {
			slog.Error("Functions worker control unavailable")
			os.Exit(1)
		}
	} else if functionsEnabled {
		functionsControl.RegisterOwner(api, functionsControl.Handler{Service: &functionsControl.Store{DB: db.DB, Cursors: functionCursors}}, functionsControl.ManagementHandler{Store: &functionsManagement.Store{DB: db.DB, Cursors: functionCursors}}, cfg.JWTSecret, &functionsBuild.Store{DB: db.DB})
	}

	apiKeyRoutes.RegisterAPIKeyRoutes(api, akHandler, cfg.JWTSecret)
	authRoutes.RegisterAuthRoutes(api, authSvcs, cfg.JWTSecret)
	dbRoutes.RegisterDatabaseRoutes(api, dbSvcs, cfg.JWTSecret)

	// External Auth API — routes at /v1/* (no /api prefix — public BaaS endpoints)
	// OAuth stays disabled until OAUTH_CALLBACK_BASE_URL names this server.
	oauthHandler := extauthHandler.NewOAuthHandler(extauthHandler.OAuthDeps{
		DB: db, Providers: authRepository.NewProviderRepository(db), Integrations: authRepository.NewIntegrationRepository(db),
		Identity: authSvcs.Identity, Sessions: extAuthSvcs.Session, Tracking: extAuthSvcs.Tracking,
		MasterSecret: cfg.JWTSecret, CallbackBase: os.Getenv("OAUTH_CALLBACK_BASE_URL"),
	})
	extauthRoutes.RegisterExtAuthRoutes(app, extAuthSvcs, akRepo, authRepository.NewProviderRepository(db), cfg.JWTSecret, oauthHandler)

	// Application Functions reuse native API-key/user authentication. No input,
	// result, waiter or runtime qualifier is silently substituted: invocation
	// remains unavailable until independently qualified adapters are configured.
	if functionsEnabled && !nativeFunctions {
		publicFunctions := app.Group("/v1")
		invokeKey := extauthMiddleware.APIKeyMiddleware(akRepo, "functions:invoke")
		readKey := extauthMiddleware.APIKeyMiddleware(akRepo, "functions:read-execution")
		publicFunctions.Use("/functions", functionsControl.NoStore, func(c *fiber.Ctx) error {
			if len(c.Context().Request.Header.Peek("Content-Encoding")) != 0 {
				return response.CodedError(c, 415, "UNSUPPORTED_MEDIA_TYPE", "Encoded Functions request bodies are not supported")
			}
			if len(c.Context().QueryArgs().QueryString()) != 0 {
				return response.CodedError(c, 400, "VALIDATION_ERROR", "Functions query parameters are not accepted")
			}
			return c.Next()
		}, func(c *fiber.Ctx) error {
			if c.Method() == fiber.MethodGet || c.Method() == fiber.MethodHead {
				return readKey(c)
			}
			return invokeKey(c)
		}, extauthMiddleware.OptionalUserAuthMiddleware(cfg.JWTSecret))
		functionExecutions := &functionsExecution.Store{DB: db.DB, Authority: functionsNativeAuth.Authority{}}
		functionsApplication.Register(publicFunctions, functionsApplication.Handler{
			Service: functionExecutions,
			Waiter:  functionsWaiter.Polling{Service: functionExecutions},
			Actors:  functionsNativeAuth.Resolver{DB: db.DB},
		})
	}

	// Public Database SDK API — routes at /v1/database/* (API key + optional user JWT)
	sdkDbRoutes.RegisterSDKDatabaseRoutes(app, dbSvcs, akRepo, cfg.JWTSecret)

	// Admin Realtime API — routes at /api/v1/projects/:projectId/realtime/*
	rtRoutes.RegisterRealtimeRoutes(api, rtSvcs, cfg.JWTSecret)

	// Public Realtime SDK API — WebSocket at /v1/realtime, REST at /v1/realtime/*
	sdkRtRoutes.RegisterSDKRealtimeRoutes(app, rtSvcs, akRepo, cfg.JWTSecret)

	// Wire realtime Hub into the media service so participant join/leave events
	// are broadcast in real time to dashboard clients subscribed to media.* channels.
	mediaSvcs.SetHub(rtSvcs.Hub())

	// Wire the Authentication module as Media's identity source of truth. Media
	// stores only `user_id` for a participant; display name and email are
	// resolved from Auth on join/reconnect and override anything the client
	// supplied, so an authenticated participant can never be recorded under a
	// client-chosen name or as a Guest. Same injection pattern as the
	// notification module's shared auth integration repository above.
	mediaSvcs.SetUserDirectory(mediaService.NewAuthUserDirectory(extUserRepo))

	// Media lifecycle sweeper: ends live sessions whose host never returned,
	// whose project max duration elapsed, or whose expires_at passed. The
	// deadlines are persisted, so a restarted instance reconciles correctly.
	// Stopped in the graceful-shutdown block below.
	mediaSweeper := mediaService.NewSweeper(mediaSvcs, 30*time.Second)
	if workers.Enabled("media_sweeper") {
		mediaSweeper.Start()
	}

	// Admin Media API — /api/v1/projects/:projectId/media/* (admin JWT + project owner)
	mediaAPI.RegisterAdminRoutes(api, mediaSvcs, pRepo, cfg.JWTSecret)

	// SDK Media API — /v1/media/* (API key) + WebSocket signaling at /v1/media/signal
	mediaAPI.RegisterSDKRoutes(app, mediaSvcs, akRepo, cfg.JWTSecret)

	if storageEnabled {
		// Wire realtime Hub into the storage service so file events are broadcast
		// to dashboard clients subscribed to storage.* channels.
		storageSvcs.SetHub(rtSvcs.Hub())
		mediaSvcs.SetRecordingStorage(mediaService.NewMediaStorageIntegration(storageSvcs))

		// Admin Storage API — routes at /api/v1/projects/:projectId/storage/*
		storageRoutes.RegisterStorageRoutes(api, storageSvcs, cfg.JWTSecret)

		// SDK Storage API — REST endpoints at /v1/storage/*
		sdkStorageRoutes.RegisterSDKStorageRoutes(app, storageSvcs, akRepo, cfg.JWTSecret)

	}
	// Wire realtime Hub into the notification service so in-app notifications are
	// broadcast in real time to clients subscribed to notifications.* channels.
	notifSvcs.SetHub(rtSvcs.Hub())
	mediaSvcs.SetCallQueue(notifSvcs, os.Getenv("MEDIA_CALL_PUSH_ENABLED") == "true")

	// Admin Notification API — routes at /api/v1/projects/:projectId/notifications/*
	notificationRoutes.RegisterNotificationRoutes(api, notifSvcs, cfg.JWTSecret)

	// SDK Notification API — REST endpoints at /v1/notifications/*
	// Authentication: X-API-Key only — no Admin JWT required.
	sdkNotificationRoutes.RegisterSDKNotificationRoutes(app, notifSvcs, akRepo, cfg.JWTSecret)

	// Payment Gateways module — WaafiPay
	pmtRepo := paymentRepository.New(db)
	pmtSvc := paymentService.New(pmtRepo, cfg.JWTSecret)

	// Stripe Gateway module — second payment gateway
	stripeRepo := stripeRepository.New(db)
	stripeSvc := stripeService.New(stripeRepo, cfg.JWTSecret)

	// Admin Payment API — routes at /api/v1/projects/:projectId/payment/*
	paymentRoutes.RegisterPaymentAdminRoutes(api, pmtSvc, cfg.JWTSecret)

	// Owner API for project policies and enforcement modes (ARCH-08).
	securityRoutes.RegisterRoutes(api, authzStore, pRepo, dbSvcs.Rules, cfg.JWTSecret)
	managementCoordinator, err := registerManagement(app, api, db, cfg, dbSvcs, authzStore)
	if err != nil {
		slog.Error("management configuration unavailable")
		os.Exit(1)
	}

	// Analytics — read-only, cross-service aggregation over the existing
	// per-service event tables (owns no tables). Admin JWT + project ownership.
	analyticsSvc := analyticsService.New(analyticsRepository.New(db), analyticsModel.DefaultSources())
	analyticsRoutes.RegisterAnalyticsRoutes(api, analyticsSvc, pRepo, cfg.JWTSecret)

	// SDK Payment API — external app endpoints at /v1/payment/*
	// stripeSvc is passed so GET /v1/payment/gateway can discover Stripe gateways.
	// Trusted payment amounts from protected order documents (ARCH-07, T1).
	paymentHandler.SetOrderResolver(paymentOrderResolver.New(dbSvcs))
	sdkPaymentRoutes.RegisterPaymentSDKRoutes(app, pmtSvc, akRepo, stripeSvc, cfg.JWTSecret)

	// Stripe Gateway — Admin API at /api/v1/projects/:projectId/stripe/*
	stripeAdminRoutes.RegisterStripeAdminRoutes(api, stripeSvc, cfg.JWTSecret)

	// Stripe Gateway — SDK API at /v1/stripe/*
	sdkStripeRoutes.RegisterStripeSDKRoutes(app, stripeSvc, akRepo, cfg.JWTSecret)

	// AI Gateway module
	aiRepo := aiRepository.New(db)
	aiSvc := aiService.New(aiRepo, cfg.JWTSecret)

	// Admin AI API — routes at /api/v1/projects/:projectId/ai/*
	aiAdminRoutes.RegisterAIAdminRoutes(api, aiSvc, cfg.JWTSecret)

	// SDK AI API — external app endpoints at /v1/ai/*
	sdkAIRoutes.RegisterAISDKRoutes(app, aiSvc, akRepo, cfg.JWTSecret)

	// Wire AI Gateway into Media services for per-project AI processing.
	mediaSvcs.SetAIService(aiSvc)

	// Start background workers — both stop when the server shuts down.
	uploadWorkerDone := make(chan struct{})
	go func() {
		defer close(uploadWorkerDone)
		if storageEnabled && workers.Enabled("infrastructure") {
			storageSvcs.RunUploadExpiry(workerCtx)
		}
	}()
	mediaNodeDone := make(chan struct{})
	go func() { defer close(mediaNodeDone); mediaSvcs.RunNode(workerCtx) }()
	mediaJobs, err := startMediaMaintenance(workerCtx, workers, mediaSvcs.RecoverCaptures,
		mediaSvcs.RunCaptureRetention, mediaSvcs.RunWorkerEvents, mediaSvcs.RunCallInviteSweeper,
		mediaSvcs.RunStageGrantSweeper, mediaSvcs.RunViewerLeaseSweeper)
	if err != nil {
		slog.Error("media capture recovery incomplete", "error", err)
		os.Exit(1)
	}
	managementWorkerDone := make(chan struct{})
	go func() {
		defer close(managementWorkerDone)
		if workers.Enabled("management") {
			runManagementWorker(workerCtx, managementCoordinator)
		}
	}()
	infrastructureWorkerDone := make(chan struct{})
	go func() {
		defer close(infrastructureWorkerDone)
		if workers.Enabled("infrastructure") {
			runInfrastructureWorker(workerCtx, db, managedIndexes, managedDocuments, databaseOutboxPublisher(rtSvcs.Hub()))
		}
	}()
	// Queue worker: delivers future-scheduled one-time notifications.
	if workers.Enabled("notification_queue") {
		notifSvcs.StartQueueWorker(workerCtx)
	}
	// Schedule runner: executes recurring and once-off cron-based schedules,
	// generates Engine Context (schedule.*, time.*, meta.*, trigger.*, system.*),
	// merges with application-supplied runtime context, and renders templates.
	if workers.Enabled("notification_schedule") {
		notifSvcs.StartScheduleRunner(workerCtx)
	}

	// ── Graceful Shutdown ─────────────────────────────────────────────────────
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)

	ownerListener, err := mediaAPI.PrepareOwnerListener(app, mediaSvcs)
	if err != nil {
		slog.Error("media private listener unavailable")
		os.Exit(1)
	}
	serverFailed := make(chan struct{})
	go func() {
		if err := app.Listen(os.Getenv("BIND_ADDRESS") + ":" + cfg.Port); err != nil {
			slog.Error("server error", "error", err)
			close(serverFailed)
		}
	}()

	slog.Info("server listening", "port", cfg.Port)
	failure := false
	select {
	case <-quit:
	case <-ownerListener.Done:
		failure = true
		slog.Error("media private listener stopped unexpectedly")
	case <-serverFailed:
		failure = true
	case <-functionsDone:
		failure = true
		slog.Error("Functions control stopped unexpectedly")
	}

	slog.Info("shutting down gracefully…")
	// Leave a recovery margin before the 300 s service stop deadline.
	drain, stopDrain := context.WithTimeout(context.Background(), 270*time.Second)
	defer stopDrain()
	watchdog := time.AfterFunc(275*time.Second, func() { slog.Error("server drain deadline exceeded"); os.Exit(1) })
	defer watchdog.Stop()
	mediaSvcs.BeginShutdown()
	if err := ownerListener.Shutdown(drain); err != nil {
		slog.Error("media private listener drain failed")
		failure = true
	}
	workerCancel() // stop background work and wait for management transaction rollback.
	if functionsDone != nil {
		select {
		case e := <-functionsDone:
			if e != nil {
				slog.Error("Functions control drain failed")
				failure = true
			}
		case <-time.After(20 * time.Second):
			slog.Error("Functions control drain timeout")
			os.Exit(1)
		}
	}
	if err := waitMediaJobs(drain, mediaJobs); err != nil {
		slog.Error("media job drain timeout")
		os.Exit(1)
	}
	<-mediaNodeDone
	<-managementWorkerDone
	<-infrastructureWorkerDone
	<-uploadWorkerDone
	// Stop the media lifecycle sweeper BEFORE closing the HTTP server, and
	// wait for any in-flight sweep to finish, so shutdown can never interrupt
	// a session mid-transition (which would leave ended_reason unset).
	if workers.Enabled("media_sweeper") {
		mediaSweeper.Stop()
		// The normal server reconciles live sessions on shutdown. An explicitly
		// paused nonproduction acceptance instance must not mutate other sessions.
		if !mediaSvcs.Clustered() {
			mediaSvcs.EndAllForShutdown(drain)
		}
	}
	if err := app.ShutdownWithContext(drain); err != nil {
		slog.Error("shutdown error", "error", err)
		os.Exit(1)
	}
	mediaSvcs.StopNode(drain)
	if drain.Err() != nil {
		failure = true
	}
	slog.Info("server stopped")
	if failure {
		os.Exit(1)
	}
}

// proxyHeader returns the trusted forwarding header, or "" when no trusted
// proxies are configured (so no header is ever read).
func proxyHeader(cfg *config.Config) string {
	if len(cfg.Proxy.TrustedProxies) == 0 {
		return ""
	}
	return cfg.Proxy.Header
}

// dbRealtimeFilter adapts the database rules service to the realtime hub's
// per-document authorizer (F7). The read expression is cached for a short
// TTL so a broadcast costs one rule load per collection, not one per
// subscriber (closure review M2); rule changes apply within exprTTL, the
// same bound as the hub's decision cache.
type dbRealtimeFilter struct {
	rules interface {
		Scope(ctx context.Context, projectID uuid.UUID, collection, userID string) (authz.Scope, error)
		Expr(ctx context.Context, projectID uuid.UUID, collection, operation string) (*authz.Expr, error)
		AllowExpr(ctx context.Context, projectID uuid.UUID, e *authz.Expr, userID string, res *authz.Resource) (bool, error)
	}
	cache *exprCache
}

type exprCache struct {
	mu          sync.Mutex
	m           map[string]exprEntry
	generations map[uuid.UUID]string
}

type exprEntry struct {
	e       *authz.Expr
	expires time.Time
}

const exprTTL = 5 * time.Second

func (f dbRealtimeFilter) Filterable(ctx context.Context, projectID uuid.UUID, collection, userID string) bool {
	sc, err := f.rules.Scope(ctx, projectID, collection, userID)
	return err == nil && !sc.Deny()
}

func (f dbRealtimeFilter) readExpr(ctx context.Context, projectID uuid.UUID, collection string) (*authz.Expr, error) {
	f.cache.mu.Lock()
	generation := f.cache.generations[projectID]
	f.cache.mu.Unlock()
	key, now := projectID.String()+"|"+collection+"|"+generation, time.Now()
	f.cache.mu.Lock()
	if en, ok := f.cache.m[key]; ok && now.Before(en.expires) {
		f.cache.mu.Unlock()
		return en.e, nil
	}
	f.cache.mu.Unlock()
	e, err := f.rules.Expr(ctx, projectID, collection, "read")
	if err != nil {
		return nil, err
	}
	f.cache.mu.Lock()
	if len(f.cache.m) > 10000 {
		f.cache.m = map[string]exprEntry{}
	}
	f.cache.m[key] = exprEntry{e: e, expires: now.Add(exprTTL)}
	f.cache.mu.Unlock()
	return e, nil
}

func (f dbRealtimeFilter) Doc(ctx context.Context, projectID uuid.UUID, collection, userID string, doc rtEngine.DocResource) bool {
	e, err := f.readExpr(ctx, projectID, collection)
	if err != nil {
		return false
	}
	ok, err := f.rules.AllowExpr(ctx, projectID, e, userID, &authz.Resource{CreatedBy: doc.CreatedBy, Data: doc.Data})
	return err == nil && ok
}

func (c *exprCache) setGeneration(project uuid.UUID, version string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.generations == nil {
		c.generations = map[uuid.UUID]string{}
	}
	numeric, e := strconv.ParseUint(version, 10, 63)
	if e != nil || numeric == 0 {
		return
	}
	previous, known := c.generations[project]
	old, _ := strconv.ParseUint(previous, 10, 63)
	if known && numeric < old {
		return
	}
	if !known && len(c.generations) >= 10000 {
		return
	}
	c.generations[project] = version
}
