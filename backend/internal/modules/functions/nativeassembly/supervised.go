package nativeassembly

import (
	"context"
	"superso.io/core/internal/modules/functions/migrations"
	"time"

	"github.com/gofiber/fiber/v2"
	"superso.io/core/internal/modules/functions/custody"
	"superso.io/core/internal/modules/functions/gatewayrpc"
	"superso.io/core/internal/modules/functions/supervisorproof"
	"superso.io/core/internal/modules/functions/triggers"
	"superso.io/core/internal/modules/functions/workerengine"
	"superso.io/core/internal/modules/functions/workerlogs"
	"superso.io/core/internal/modules/realtime/engine"
)

// Supervised pins one independent issuer, native DB, and gateway to the control
// and settlement planes. Control authority remains separate from the issuer.
type Supervised struct {
	LauncherEOF    bool
	HTTPTransport  HTTPTransport
	DocumentEvents bool
	policyReceipts *supervisorproof.Authority
	Config         RuntimeConfig
	Gateway        gatewayrpc.Client
	Authority      ControlAuthority
	Receipts       *supervisorproof.Authority
	Rate           int
	Address        string
	Interval       time.Duration
	Schedules      *triggers.Store
}

func (s Supervised) Install(ctx context.Context, hub *engine.Hub, owner, public fiber.Router, master string) (Jobs, error) {
	if s.Receipts == nil || s.Interval < time.Second || s.Interval > time.Minute {
		return Jobs{}, workerengine.ErrUnavailable
	}
	cfg := &s.Config.Services
	cfg.documentEvents = s.DocumentEvents
	if s.Config.triggerJobs != nil && s.Config.triggerJobs.HTTP != nil && (s.Schedules == nil || migrations.CheckHTTPStage(ctx, cfg.DB) != nil) {
		return Jobs{}, workerengine.ErrUnavailable
	}
	var ingress *custody.DocumentIngress
	if v := s.Config.triggerJobs; v != nil && v.Documents != nil {
		ingress = v.Documents
		p, ok := s.Authority.(*supervisorproof.Policy)
		if !ok || p == nil || !p.DocumentEvents || !s.DocumentEvents || s.Schedules == nil || s.Schedules.Qualifier != p || v.DB != cfg.DB || ingress.DocumentDatabase() != cfg.DB || migrations.CheckDocumentStage(ctx, cfg.DB) != nil {
			return Jobs{}, workerengine.ErrUnavailable
		}
	}
	if s.Schedules != nil {
		if n, ok := s.Schedules.Admission.(*triggers.NativeAdmission); !ok || n == nil || (ingress == nil && n.Documents != nil) || (ingress != nil && n.Documents != ingress) {
			return Jobs{}, workerengine.ErrUnavailable
		}
		if s.Schedules.DB != cfg.DB || s.Config.Cursors == nil || migrations.CheckTriggerStage(ctx, cfg.DB) != nil {
			return Jobs{}, workerengine.ErrUnavailable
		}
		plane := *s.Schedules
		plane.Cursors = s.Config.Cursors
		s.Schedules = &plane
		s.Config.triggerPlane = s.Schedules
	}
	cfg.Qualifications = s.Receipts
	cfg.Teardown = s.Receipts
	cfg.Metering = s.Receipts
	s.Gateway.ReceiptKeys = copyKeys(cfg.ReceiptKeys)
	if !validTLSCertificate(s.Gateway.TLS) {
		return Jobs{}, workerengine.ErrUnavailable
	}
	s.Gateway.TLS = copyTLS(s.Gateway.TLS)
	logs := &custody.Logs{DB: cfg.DB, Objects: &custody.Objects{Gateway: &s.Gateway, ReceiptKeys: copyKeys(cfg.ReceiptKeys)}}
	cfg.LogFinalization = &workerlogs.FlushVerifier{DB: cfg.DB, Receipts: s.Receipts, Custody: logs}
	if s.LauncherEOF {
		cfg.LogFinalization = &supervisorproof.LauncherLogs{DB: cfg.DB, Authority: s.Receipts, Custody: logs}
	}
	runtime, err := InstallPlatform(ctx, s.Authority, s.Config, s.Gateway, hub, s.Rate, owner, public, master)
	if err != nil {
		return Jobs{}, err
	}
	return Jobs{Preparations: s.Receipts, DocumentIngress: ingress, DocumentEvents: s.DocumentEvents, Runtime: runtime, Physical: s.Receipts, Queued: s.Receipts, Schedules: s.Schedules}, nil
}
