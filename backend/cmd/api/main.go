package main

import (
	"context"
	"fmt"
	"log/slog"
	"os"
	"os/signal"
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
	adminMigrations "superso.io/core/internal/modules/admin/migrations"
	adminRepository "superso.io/core/internal/modules/admin/repository"
	adminRoutes "superso.io/core/internal/modules/admin/routes"
	adminService "superso.io/core/internal/modules/admin/service"
	aiMigrations "superso.io/core/internal/modules/ai/migrations"
	aiRepository "superso.io/core/internal/modules/ai/repository"
	aiAdminRoutes "superso.io/core/internal/modules/ai/routes"
	sdkAIRoutes "superso.io/core/internal/modules/ai/sdk/routes"
	aiService "superso.io/core/internal/modules/ai/service"
	analyticsModel "superso.io/core/internal/modules/analytics/model"
	analyticsRepository "superso.io/core/internal/modules/analytics/repository"
	analyticsRoutes "superso.io/core/internal/modules/analytics/routes"
	analyticsService "superso.io/core/internal/modules/analytics/service"
	apiKeyHandler "superso.io/core/internal/modules/apikey/handler"
	apiKeyMigrations "superso.io/core/internal/modules/apikey/migrations"
	apiKeyRepository "superso.io/core/internal/modules/apikey/repository"
	apiKeyRoutes "superso.io/core/internal/modules/apikey/routes"
	apiKeyService "superso.io/core/internal/modules/apikey/service"
	authMigrations "superso.io/core/internal/modules/auth/migrations"
	authRepository "superso.io/core/internal/modules/auth/repository"
	authRoutes "superso.io/core/internal/modules/auth/routes"
	authService "superso.io/core/internal/modules/auth/service"
	dbMigrations "superso.io/core/internal/modules/database/migrations"
	dbRoutes "superso.io/core/internal/modules/database/routes"
	sdkDbRoutes "superso.io/core/internal/modules/database/sdk/routes"
	dbService "superso.io/core/internal/modules/database/service"
	extauthHandler "superso.io/core/internal/modules/extauth/handler"
	extauthMigrations "superso.io/core/internal/modules/extauth/migrations"
	extauthRepository "superso.io/core/internal/modules/extauth/repository"
	extauthRoutes "superso.io/core/internal/modules/extauth/routes"
	extauthService "superso.io/core/internal/modules/extauth/service"
	mediaAPI "superso.io/core/internal/modules/media/api"
	mediaEngine "superso.io/core/internal/modules/media/engine"
	mediaMigrations "superso.io/core/internal/modules/media/migrations"
	mediaService "superso.io/core/internal/modules/media/service"
	notificationMigrations "superso.io/core/internal/modules/notification/migrations"
	notificationRoutes "superso.io/core/internal/modules/notification/routes"
	sdkNotificationRoutes "superso.io/core/internal/modules/notification/sdk/routes"
	notificationService "superso.io/core/internal/modules/notification/service"
	paymentMigrations "superso.io/core/internal/modules/payment/migrations"
	paymentRepository "superso.io/core/internal/modules/payment/repository"
	paymentRoutes "superso.io/core/internal/modules/payment/routes"
	sdkPaymentRoutes "superso.io/core/internal/modules/payment/sdk/routes"
	paymentService "superso.io/core/internal/modules/payment/service"
	projectHandler "superso.io/core/internal/modules/project/handler"
	projectMigrations "superso.io/core/internal/modules/project/migrations"
	projectRepository "superso.io/core/internal/modules/project/repository"
	projectRoutes "superso.io/core/internal/modules/project/routes"
	projectService "superso.io/core/internal/modules/project/service"
	rtMigrations "superso.io/core/internal/modules/realtime/migrations"
	rtRoutes "superso.io/core/internal/modules/realtime/routes"
	sdkRtRoutes "superso.io/core/internal/modules/realtime/sdk/routes"
	rtService "superso.io/core/internal/modules/realtime/service"
	storageMigrations "superso.io/core/internal/modules/storage/migrations"
	storageCloudinary "superso.io/core/internal/modules/storage/provider/cloudinary"
	storageRoutes "superso.io/core/internal/modules/storage/routes"
	sdkStorageRoutes "superso.io/core/internal/modules/storage/sdk/routes"
	storageService "superso.io/core/internal/modules/storage/service"
	stripeMigrations "superso.io/core/internal/modules/stripe/migrations"
	stripeRepository "superso.io/core/internal/modules/stripe/repository"
	stripeAdminRoutes "superso.io/core/internal/modules/stripe/routes"
	sdkStripeRoutes "superso.io/core/internal/modules/stripe/sdk/routes"
	stripeService "superso.io/core/internal/modules/stripe/service"
	"superso.io/core/pkg/logger"
	"superso.io/core/pkg/policy"
	"superso.io/core/pkg/response"
	"superso.io/core/pkg/tokenkeys"
)

func main() {
	// ── Configuration ────────────────────────────────────────────────────────
	cfg, err := config.Load()
	if err != nil {
		os.Stderr.WriteString("fatal: " + err.Error() + "\n")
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
		if cfg.AppEnv == "production" {
			slog.Error("database readiness failed: unable to connect to PostgreSQL")
		} else {
			slog.Error("database connection failed", "error", err)
		}
		os.Exit(1)
	}
	defer db.Close()
	slog.Info("database connected")

	// ── Migrations ───────────────────────────────────────────────────────────
	// Dependency order: admin → project → apikey → auth (FK chain).
	allMigrations := make([]migrations.Migration, 0)
	allMigrations = append(allMigrations, adminMigrations.All...)
	allMigrations = append(allMigrations, projectMigrations.All...)
	allMigrations = append(allMigrations, apiKeyMigrations.All...)
	// auth_005+ alter auth_otps, which extauth_004 creates: on a fresh
	// database extauth must be applied between auth_004 and auth_005. The
	// runner skips applied migrations, so existing databases are unaffected.
	allMigrations = append(allMigrations, authMigrations.All[:4]...)
	allMigrations = append(allMigrations, extauthMigrations.All...)
	allMigrations = append(allMigrations, authMigrations.All[4:]...)
	allMigrations = append(allMigrations, dbMigrations.All...)
	allMigrations = append(allMigrations, rtMigrations.All...)
	allMigrations = append(allMigrations, mediaMigrations.All...)
	allMigrations = append(allMigrations, storageMigrations.All...)
	allMigrations = append(allMigrations, notificationMigrations.All...)
	allMigrations = append(allMigrations, paymentMigrations.All...)
	allMigrations = append(allMigrations, stripeMigrations.All...)
	allMigrations = append(allMigrations, aiMigrations.All...)
	// Project policies and enforcement modes (ARCH-08); needs projects.
	allMigrations = append(allMigrations, authz.Migrations...)

	runner := migrations.NewRunner(db)
	if err := runner.Run(context.Background(), allMigrations); err != nil {
		slog.Error("migration failed", "error", err)
		os.Exit(1)
	}
	slog.Info("all migrations applied")

	// ── Fiber ────────────────────────────────────────────────────────────────
	app := fiber.New(fiber.Config{
		AppName:               cfg.AppName,
		DisableStartupMessage: cfg.AppEnv == "production",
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

	// ── Global Middleware ─────────────────────────────────────────────────────
	app.Use(fiberrecover.New(fiberrecover.Config{
		EnableStackTrace: cfg.AppEnv != "production",
	}))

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
	app.Get("/ready", databaseReadiness(db.PingContext))

	// ── Dependency Injection ─────────────────────────────────────────────────
	// Admin module
	aRepo := adminRepository.NewAdminRepository(db)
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
		return state, err
	})
	aSvc := adminService.NewAdminService(aRepo, cfg.JWTSecret)
	aHandler := adminHandler.NewAdminHandler(aSvc)

	// Project module
	pRepo := projectRepository.NewProjectRepository(db)
	pSvc := projectService.NewProjectService(pRepo)
	pHandler := projectHandler.NewProjectHandler(pSvc)

	// API Key module — shares pRepo for project ownership validation
	akRepo := apiKeyRepository.NewAPIKeyRepository(db)
	akCipher, err := apiKeyService.NewSecretCipher(cfg.APIKeyEncryptionKey)
	if err != nil {
		slog.Error("invalid API key encryption configuration")
		os.Exit(1)
	}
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

	// Database module — document store backed by PostgreSQL JSONB
	dbSvcs := dbService.NewDatabaseServices(db)
	// Project policy checker (ARCH-08): named service policies evaluated with
	// role documents read from the project's own collections.
	authzStore := authz.NewStore(db)
	authz.SetDefault(&authz.Checker{Store: authzStore, Roles: dbSvcs.Roles})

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
	// database:* realtime channels use the collection's read rules, the same
	// check as the database REST API (ARCH-04 / A0b). Fail closed on error.
	rtSvcs.Hub().SetDatabaseReadAuthorizer(func(ctx context.Context, projectID uuid.UUID, collection, operation string, userID *string) bool {
		ok, err := dbSvcs.Rules.Evaluate(ctx, projectID, collection, operation, userID)
		return err == nil && ok
	})
	// Ownership-based read rules: a signed-in subscriber receives only the
	// documents the rule allows them, evaluated per event (F7).
	rtSvcs.Hub().SetDatabaseFilterAuthorizer(dbRealtimeFilter{rules: dbSvcs.Rules, cache: &exprCache{m: map[string]exprEntry{}}})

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
	// SFU state is process memory: nothing can still be connected after a
	// (re)start, so stale `joined` participants and open tracks are closed.
	if err := mediaSvcs.Reconcile(context.Background()); err != nil {
		slog.Error("media startup reconciliation failed", "error", err)
	}

	// Storage Engine — enterprise file storage with provider-agnostic architecture
	storageSvcs := storageService.NewStorageServices(db)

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
	pSvc.SetLifecycleSteps(
		[]projectService.LifecycleStep{disconnectRealtime, endMedia},
		[]projectService.LifecycleStep{
			disconnectRealtime,
			endMedia,
			{Name: "stored objects", External: true, Run: func(ctx context.Context, pid uuid.UUID) error {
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
		},
	)

	// ── Routes ────────────────────────────────────────────────────────────────
	api := app.Group("/api/v1")
	// ARCH-13: tenant isolation for every project-scoped dashboard route.
	// Registered before all module routers so none of them can be reached
	// for a project the signed-in developer does not own.
	api.Use("/projects/:projectId", middleware.JWTProtected(cfg.JWTSecret), middleware.ProjectOwner(func(ctx context.Context, pid, developerID uuid.UUID) error {
		// FindByID refuses a project of another developer.
		_, err := pRepo.FindByID(ctx, pid, developerID)
		return err
	}))
	if err := adminHandler.RegisterOwnerSetup(api, db, os.Getenv("SUPER_ADMIN_SETUP_SHA256")); err != nil {
		slog.Error("invalid owner setup configuration", "error", err)
		os.Exit(1)
	}
	adminRoutes.RegisterAdminRoutes(api, aHandler, cfg.JWTSecret)
	adminRoutes.RegisterDeveloperRoutes(api, db, cfg.JWTSecret)
	adminRoutes.RegisterWebsiteSettingsRoutes(api, db, cfg.JWTSecret)
	websiteCloud := os.Getenv("WEBSITE_CLOUDINARY_CLOUD_NAME")
	adminRoutes.RegisterWebsiteAssetRoutes(api, db, cfg.JWTSecret, websiteCloud, storageCloudinary.New(storageCloudinary.Config{
		CloudName: websiteCloud, UploadPreset: os.Getenv("WEBSITE_CLOUDINARY_UPLOAD_PRESET"),
		APIKey: os.Getenv("WEBSITE_CLOUDINARY_API_KEY"), APISecret: os.Getenv("WEBSITE_CLOUDINARY_API_SECRET"),
	}))
	projectRoutes.RegisterProjectRoutes(api, pHandler, cfg.JWTSecret)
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
	mediaSweeper.Start()

	// Admin Media API — /api/v1/projects/:projectId/media/* (admin JWT + project owner)
	mediaAPI.RegisterAdminRoutes(api, mediaSvcs, pRepo, cfg.JWTSecret)

	// SDK Media API — /v1/media/* (API key) + WebSocket signaling at /v1/media/signal
	mediaAPI.RegisterSDKRoutes(app, mediaSvcs, akRepo, cfg.JWTSecret)

	// Wire realtime Hub into the storage service so file events are broadcast
	// to dashboard clients subscribed to storage.* channels.
	storageSvcs.SetHub(rtSvcs.Hub())

	// Admin Storage API — routes at /api/v1/projects/:projectId/storage/*
	storageRoutes.RegisterStorageRoutes(api, storageSvcs, cfg.JWTSecret)

	// SDK Storage API — REST endpoints at /v1/storage/*
	sdkStorageRoutes.RegisterSDKStorageRoutes(app, storageSvcs, akRepo, cfg.JWTSecret)

	// Wire realtime Hub into the notification service so in-app notifications are
	// broadcast in real time to clients subscribed to notifications.* channels.
	notifSvcs.SetHub(rtSvcs.Hub())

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

	// Start background workers — both stop when the server shuts down.
	workerCtx, workerCancel := context.WithCancel(context.Background())
	// Queue worker: delivers future-scheduled one-time notifications.
	notifSvcs.StartQueueWorker(workerCtx)
	// Schedule runner: executes recurring and once-off cron-based schedules,
	// generates Engine Context (schedule.*, time.*, meta.*, trigger.*, system.*),
	// merges with application-supplied runtime context, and renders templates.
	notifSvcs.StartScheduleRunner(workerCtx)

	// ── Graceful Shutdown ─────────────────────────────────────────────────────
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)

	go func() {
		if err := app.Listen(os.Getenv("BIND_ADDRESS") + ":" + cfg.Port); err != nil {
			slog.Error("server error", "error", err)
		}
	}()

	slog.Info("server listening", "port", cfg.Port)
	<-quit

	slog.Info("shutting down gracefully…")
	workerCancel() // stop the notification queue worker
	// Stop the media lifecycle sweeper BEFORE closing the HTTP server, and
	// wait for any in-flight sweep to finish, so shutdown can never interrupt
	// a session mid-transition (which would leave ended_reason unset).
	mediaSweeper.Stop()
	// End live Media sessions so no row is left `live` without an SFU room.
	mediaSvcs.EndAllForShutdown(context.Background())
	if err := app.Shutdown(); err != nil {
		slog.Error("shutdown error", "error", err)
		os.Exit(1)
	}
	slog.Info("server stopped")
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
	mu sync.Mutex
	m  map[string]exprEntry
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
	key, now := projectID.String()+"|"+collection, time.Now()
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
