//go:build linux || darwin

package workerbootstrap

import (
	"context"
	"database/sql"
	"net"
	"net/netip"
	"os"
	"time"

	"superso.io/core/internal/modules/functions/workerapi"
	"superso.io/core/internal/modules/functions/workerconfig"
)

// ControlTarget is public role metadata, not a credential or a signed
// activation decision. The authority must check this exact binding, including
// the actual DB target, role policy, candidate and configured private address.
type ControlTarget struct {
	Stage, CandidateManifestSHA256, ConfigSHA256 string
	DatabaseTargetRecord, RolePolicyRecord       string
	Address                                      netip.AddrPort
}

// ProtectedControlAuthority is an independently trusted verifier, typically
// using a protected activation record and online revocation state. It must
// honor cancellation. Trust is never derived from config fields themselves.
type ProtectedControlAuthority interface {
	CheckProtectedWorkerControl(context.Context, *sql.DB, ControlTarget) error
}

type boundAuthority struct {
	guard  ProtectedControlAuthority
	target ControlTarget
}

func (b boundAuthority) CheckWorkerControl(ctx context.Context, db *sql.DB) error {
	return b.guard.CheckProtectedWorkerControl(ctx, db, b.target)
}

type ProtectedControl struct {
	control *Control
	target  ControlTarget
}

// NewProtectedControl wires the explicit credential directory and config pin
// to native control construction. It requires a separately established DB and
// adapter set. It neither opens the DB nor loads the DB password, binds a port,
// migrates or activates the role. Replay material here is the single configured
// key. Key rotation and old-key recovery require separate approved custody.
func NewProtectedControl(ctx context.Context, root *os.Root, uid uint32, configFile, stage, configSHA, candidateManifestSHA string,
	guard ProtectedControlAuthority, deps ControlInputs, now time.Time) (*ProtectedControl, error) {
	if !validProtectedInputs(candidateManifestSHA, guard, deps) {
		return nil, workerapi.ErrUnavailable
	}
	var out *ProtectedControl
	err := workerconfig.UseControlMaterial(ctx, root, uid, configFile, stage, configSHA,
		func(config workerconfig.ControlConfig, cert, key, roots, replay []byte) error {
			ip, err := netip.ParseAddr(config.Listen.Address)
			if err != nil {
				return workerapi.ErrUnavailable
			}
			target := ControlTarget{Stage: stage, CandidateManifestSHA256: candidateManifestSHA, ConfigSHA256: configSHA,
				DatabaseTargetRecord: config.Database.ExpectedTargetRecord, RolePolicyRecord: config.Database.LeastPrivilegeRolePolicyRef,
				// #nosec G115 -- port is validated to 1024-65535 by the config loader
				Address: netip.AddrPortFrom(ip, uint16(config.Listen.Port))}
			deps.Authority = boundAuthority{guard: guard, target: target}
			deps.ServerCertificate, deps.ServerPrivateKey, deps.WorkerRoots = cert, key, roots
			deps.ActiveReplayKey = config.LeaseReplay.DedicatedKeyID
			deps.ReplayKeys = map[string][]byte{deps.ActiveReplayKey: replay}
			deps.PoolSlots = map[string]int{"build": config.PoolSlots.Build, "execution": config.PoolSlots.Execution, "readiness": config.PoolSlots.Readiness}
			control, err := NewControl(deps, now)
			if err != nil {
				return err
			}
			out = &ProtectedControl{control: control, target: target}
			return nil
		})
	if err != nil || out == nil {
		return nil, workerapi.ErrUnavailable
	}
	return out, nil
}

func validProtectedInputs(candidate string, guard ProtectedControlAuthority, deps ControlInputs) bool {
	return present(guard) && digest(candidate) && deps.DB != nil && deps.Authority == nil &&
		len(deps.ServerCertificate) == 0 && len(deps.ServerPrivateKey) == 0 && len(deps.WorkerRoots) == 0 &&
		deps.ActiveReplayKey == "" && len(deps.ReplayKeys) == 0 && len(deps.PoolSlots) == 0
}

// Run transfers a pre-bound listener and requires its exact configured address.
// The native control then checks the trusted authority before serving.
func (p *ProtectedControl) Run(ctx context.Context, l net.Listener, drain time.Duration) error {
	if !present(l) {
		return workerapi.ErrUnavailable
	}
	if p == nil || p.control == nil || !matchesControlAddress(p.target.Address, l.Addr()) {
		_ = l.Close()
		return workerapi.ErrUnavailable
	}
	return p.control.Run(ctx, l, drain)
}

func matchesControlAddress(expected netip.AddrPort, actual net.Addr) bool {
	if !expected.IsValid() {
		return false
	}
	got, ok := actual.(*net.TCPAddr)
	return ok && got != nil && got.Port == int(expected.Port()) && got.Zone == "" && got.AddrPort() == expected
}
