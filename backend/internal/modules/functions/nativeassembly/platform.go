package nativeassembly

import (
	"context"
	"database/sql"
	"github.com/gofiber/fiber/v2"
	"superso.io/core/internal/modules/functions/gatewayrpc"
	"superso.io/core/internal/modules/functions/workerengine"
	"superso.io/core/internal/modules/realtime/engine"
)

// InstallPlatform is the composition entry for the integration lead's existing
// Core process. It creates no DB, starts no migrations, and must replace both
// legacy registrations before Fiber begins serving. Private routes are owned
// separately by Jobs.RunControl.
func InstallPlatform(ctx context.Context, authority ControlAuthority, c RuntimeConfig, objects gatewayrpc.Client, hub *engine.Hub, rate int, owner, public fiber.Router, master string) (*Runtime, error) {
	db := c.Services.DB
	if ctx == nil || ctx.Err() != nil || db == nil || missing(authority) || !validKeys(c.Services.ReceiptKeys) || !validTLSCertificate(objects.TLS) || authority.CheckWorkerControl(ctx, db) != nil {
		return nil, workerengine.ErrUnavailable
	}
	for _, v := range []any{objects.Policy, objects.KeyPolicy, objects.Quota} {
		if missing(v) {
			return nil, workerengine.ErrUnavailable
		}
		if d, ok := v.(interface{ Database() *sql.DB }); ok && d.Database() != db {
			return nil, workerengine.ErrUnavailable
		}
	}
	objects.ReceiptKeys = copyKeys(c.Services.ReceiptKeys)
	objects.TLS = copyTLS(objects.TLS)
	if !objects.Configured() {
		return nil, workerengine.ErrUnavailable
	}
	c.Services.Gateway = &objects
	if e := BindPlatform(&c.Services, hub, master, rate); e != nil {
		return nil, e
	}
	runtime, e := Assemble(c)
	if e != nil {
		return nil, e
	}
	if ctx.Err() != nil || authority.CheckWorkerControl(ctx, db) != nil {
		return nil, workerengine.ErrUnavailable
	}
	if e = runtime.Mount(owner, public, master); e != nil {
		return nil, e
	}
	return runtime, nil
}
