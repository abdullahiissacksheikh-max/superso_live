package nativeassembly

import (
	"context"
	"crypto/ed25519"
	"database/sql"
	"github.com/gofiber/fiber/v2"
	"net"
	"superso.io/core/internal/database"
	airepo "superso.io/core/internal/modules/ai/repository"
	ai "superso.io/core/internal/modules/ai/service"
	apikey "superso.io/core/internal/modules/apikey/repository"
	auth "superso.io/core/internal/modules/extauth/middleware"
	"superso.io/core/internal/modules/functions/application"
	"superso.io/core/internal/modules/functions/buildplane"
	"superso.io/core/internal/modules/functions/buildpolicy"
	"superso.io/core/internal/modules/functions/control"
	"superso.io/core/internal/modules/functions/cursor"
	"superso.io/core/internal/modules/functions/custody"
	"superso.io/core/internal/modules/functions/deployments"
	"superso.io/core/internal/modules/functions/launch"
	"superso.io/core/internal/modules/functions/logs"
	"superso.io/core/internal/modules/functions/management"
	"superso.io/core/internal/modules/functions/persistence"
	"superso.io/core/internal/modules/functions/triggers"
	"superso.io/core/internal/modules/functions/workerapi"
	"superso.io/core/internal/modules/functions/workerengine"
	"superso.io/core/internal/modules/realtime/engine"
	realtime "superso.io/core/internal/modules/realtime/service"
	storage "superso.io/core/internal/modules/storage/service"
	"superso.io/core/pkg/response"
	"time"
)

// Platform binds only the native database and the existing realtime hub.
// The gateway owns provider configuration and accounting. Its master key is
// never forwarded to the pool or used to sign Functions receipts.
func BindPlatform(c *Config, hub *engine.Hub, master string, rate int) error {
	if c == nil || c.DB == nil || hub == nil || master == "" || rate < 1 || rate > 1000 {
		return workerengine.ErrUnavailable
	}
	db := &database.DB{DB: c.DB}
	c.AI = ai.New(airepo.New(db), master)
	c.Realtime = &realtime.FunctionsPublisher{DB: c.DB, Hub: hub}
	c.RealtimeMaxPerSecond = rate
	c.Storage = storage.NewStorageServices(db)
	if err := applyStorageGate(c); err != nil {
		return err
	}
	return nil
}

type RuntimeConfig struct {
	BuildBootAuthority   ed25519.PublicKey
	BuildPolicyApprovals []buildpolicy.Detached
	triggerJobs          *custody.TriggerJobs
	triggerPlane         *triggers.Store
	Services             Config
	AssignmentPolicy     custody.AssignmentArtifactPolicy
	AssignmentKeyID      string
	AssignmentKey        ed25519.PrivateKey
	Activation           persistence.ActivationValidator
	Deployments          *deployments.Store
	Secrets              management.Custody
	Grants               management.GrantValidator
	Cursors              *cursor.Signer
}
type Runtime struct {
	graph   *Assembly
	owner   *control.Store
	manager *management.Store
}

// Assemble creates one coherent native graph. Never mount its private listener
// on the public Fiber router. No DB connection, migration or server is started.
func Assemble(c RuntimeConfig) (*Runtime, error) {
	cfg := c.Services
	if cfg.DB == nil || missing(cfg.AI) || missing(cfg.Storage) || missing(cfg.Realtime) || cfg.Realtime.RealtimeDatabase() != cfg.DB || cfg.RealtimeMaxPerSecond < 1 || cfg.RealtimeMaxPerSecond > 1000 || c.Cursors == nil || missing(c.Secrets) || c.Grants == nil || c.Deployments == nil || c.Deployments.DB != cfg.DB || missing(c.Deployments.Validator) || !validKeys(c.Deployments.ProfileKeys) || !digest(c.Deployments.AdmissionPolicySHA256) || c.Activation == nil || len(c.AssignmentKey) != ed25519.PrivateKeySize || len(c.AssignmentKeyID) < 1 || len(c.AssignmentKeyID) > 80 {
		return nil, workerengine.ErrUnavailable
	}
	buildConfigured := cfg.PoolSlots["build"] > 0 || c.BuildBootAuthority != nil || c.BuildPolicyApprovals != nil
	if buildConfigured || cfg.VerifierKeys != nil {
		// Direct assembly must enforce the private profile's key separation too.
		issuers := map[string]ed25519.PublicKey{"assignment": c.AssignmentKey.Public().(ed25519.PublicKey)}
		if buildConfigured {
			issuers["boot"] = c.BuildBootAuthority
		}
		if !buildplane.IndependentVerifiers(cfg.VerifierKeys, issuers, c.Deployments.ProfileKeys) {
			return nil, workerengine.ErrUnavailable
		}
	}
	var signatures map[string][]byte
	if buildConfigured {
		var err error
		signatures, err = buildpolicy.Approvals(c.BuildBootAuthority, c.BuildPolicyApprovals, time.Now())
		if err != nil || c.AssignmentKey.Public().(ed25519.PublicKey).Equal(c.BuildBootAuthority) {
			return nil, workerengine.ErrUnavailable
		}
	}
	enable, e := control.NewNativeEnableValidator(c.Activation)
	if e != nil {
		return nil, e
	}
	resolver, e := custody.NewAssignments(cfg.DB, &custody.Objects{Gateway: cfg.Gateway, ReceiptKeys: copyKeys(cfg.ReceiptKeys)}, copyKeys(cfg.ArtifactKeys), c.AssignmentPolicy)
	if e != nil {
		return nil, e
	}
	cfg.Assignments = resolver
	graph, e := New(cfg)
	if e != nil {
		return nil, e
	}
	if c.triggerPlane != nil {
		if c.triggerJobs == nil || c.triggerJobs.DB != cfg.DB || c.triggerJobs.Schedules == nil {
			return nil, workerengine.ErrUnavailable
		}
		graph.Engine.TriggerVerifier = c.triggerJobs
	}
	graph.Private.Launch = &launch.Issuer{BuildBootAuthority: append(ed25519.PublicKey(nil), c.BuildBootAuthority...), BuildPolicySignatures: signatures, Engine: graph.Engine, KeyID: c.AssignmentKeyID, Key: append(ed25519.PrivateKey(nil), c.AssignmentKey...)}
	graph.Server, e = workerapi.New(graph.Private)
	if e != nil {
		return nil, e
	}
	owner := &control.Store{TriggerPlane: c.triggerPlane, DB: cfg.DB, Cursors: c.Cursors, EnableValidator: enable, ActivationValidator: c.Activation, DeploymentPlane: c.Deployments, LogPlane: &logs.Store{DB: cfg.DB, Cursors: c.Cursors, Reader: graph.LogCustody}, ExecutionPlane: graph.Owner}
	return &Runtime{graph: graph, owner: owner, manager: &management.Store{DB: cfg.DB, Cursors: c.Cursors, Custody: c.Secrets, ValidateGrants: c.Grants}}, nil
}

// Mount replaces both database-only registrations, once, on the existing
// /api/v1 owner and /v1 application groups. JWT and API keys remain separate.
func (r *Runtime) Mount(owner, public fiber.Router, master string) error {
	if r == nil || r.graph == nil || r.owner == nil || r.manager == nil || master == "" || missing(owner) || missing(public) {
		return workerengine.ErrUnavailable
	}
	repo := apikey.NewAPIKeyRepository(&database.DB{DB: r.owner.DB})
	read, invoke := auth.APIKeyMiddleware(repo, "functions:read-execution"), auth.APIKeyMiddleware(repo, "functions:invoke")
	control.RegisterOwner(owner, control.Handler{Service: r.owner}, control.ManagementHandler{Store: r.manager}, master, r.graph.Buildplane)
	public.Use("/functions", control.NoStore, func(c *fiber.Ctx) error {
		if len(c.Context().Request.Header.Peek("Content-Encoding")) != 0 {
			return response.CodedError(c, 415, "UNSUPPORTED_MEDIA_TYPE", "Encoded Functions request bodies are not supported")
		}
		if len(c.Context().QueryArgs().QueryString()) != 0 {
			return response.CodedError(c, 400, "VALIDATION_ERROR", "Functions query parameters are not accepted")
		}
		if c.Method() == fiber.MethodGet || c.Method() == fiber.MethodHead {
			return read(c)
		}
		return invoke(c)
	}, auth.OptionalUserAuthMiddleware(master))
	application.Register(public, r.graph.Application)
	return nil
}

// ControlAuthority rechecks operator approval and stage DB identity at start.
type ControlAuthority interface {
	CheckWorkerControl(context.Context, *sql.DB) error
}

func (r *Runtime) Serve(ctx context.Context, l net.Listener, authority ControlAuthority) error {
	if missing(l) {
		return workerapi.ErrUnavailable
	}
	if r == nil || r.graph == nil || missing(authority) || ctx == nil || ctx.Err() != nil || authority.CheckWorkerControl(ctx, r.graph.Engine.DB) != nil {
		l.Close()
		return workerapi.ErrUnavailable
	}
	return workerapi.RunControl(ctx, l, r.graph.Private, 10*time.Second)
}
