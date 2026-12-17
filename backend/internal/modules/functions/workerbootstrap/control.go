// Package workerbootstrap assembles private worker services from protected,
// separately qualified inputs. It has no environment or migration fallback.
package workerbootstrap

import (
	"context"
	"crypto/ed25519"
	"database/sql"
	"encoding/hex"
	"net"
	"reflect"
	"regexp"
	"sync/atomic"
	"time"

	"superso.io/core/internal/modules/functions/artifactclosure"
	"superso.io/core/internal/modules/functions/broker"
	"superso.io/core/internal/modules/functions/brokercap"
	"superso.io/core/internal/modules/functions/custody"
	"superso.io/core/internal/modules/functions/workerapi"
	"superso.io/core/internal/modules/functions/workerengine"
	"superso.io/core/internal/modules/functions/workerlogs"
	"superso.io/core/internal/modules/functions/workerobjects"
	"superso.io/core/internal/modules/functions/workersecrets"
)

// ControlAuthority must verify the current signed operator activation and exact
// stage database identity with the same DB handle that will serve requests.
// This interface has no default implementation that can authorize startup.
type ControlAuthority interface {
	CheckWorkerControl(context.Context, *sql.DB) error
}

type ControlInputs struct {
	DB        *sql.DB
	Authority ControlAuthority

	ServerName                                       string
	ServerCertificate, ServerPrivateKey, WorkerRoots []byte
	ActiveReplayKey                                  string
	ReplayKeys                                       map[string][]byte
	Objects                                          *custody.Objects
	ArtifactKeys                                     map[string]ed25519.PublicKey
	ArtifactPolicy                                   custody.AssignmentArtifactPolicy

	Qualifications                                workerengine.Qualifications
	Successes                                     workerengine.Successes
	Teardown                                      workerengine.Teardown
	Metering                                      workerengine.Metering
	LogFinalization                               workerengine.LogFinalization
	BrokerCapabilities                            brokercap.Verifier
	BuildPolicyKeys, ReadinessKeys                map[string]ed25519.PublicKey
	BuildAdmissionPolicyHash, ReadinessPolicyHash string
	PoolSlots                                     map[string]int

	Logs      workerlogs.Service
	Sources   workerobjects.Service
	Secrets   workersecrets.Service
	Artifacts artifactclosure.Service
	Broker    broker.Service
}

type Control struct{ state *controlState }
type controlState struct {
	db        *sql.DB
	authority ControlAuthority
	options   workerapi.Options
	started   atomic.Bool
}

// NewControl only constructs dependencies. It never opens or queries a
// database, loads credentials, qualifies an adapter or starts a listener.
func NewControl(c ControlInputs, now time.Time) (*Control, error) {
	for _, required := range []any{c.DB, c.Authority, c.Objects, c.ArtifactPolicy,
		c.Qualifications, c.Successes, c.Teardown, c.Metering, c.LogFinalization,
		c.BrokerCapabilities, c.Logs, c.Sources, c.Secrets, c.Artifacts, c.Broker} {
		if !present(required) {
			return nil, workerapi.ErrUnavailable
		}
	}
	slots, ok := controlSlots(c.PoolSlots)
	if !ok || !digest(c.BuildAdmissionPolicyHash) || !digest(c.ReadinessPolicyHash) {
		return nil, workerapi.ErrUnavailable
	}
	if !validReplayKeys(c.ActiveReplayKey, c.ReplayKeys) {
		return nil, workerapi.ErrUnavailable
	}
	cipher, err := workerengine.NewAESReplayCipher(c.ActiveReplayKey, c.ReplayKeys)
	if err != nil {
		return nil, workerapi.ErrUnavailable
	}
	tlsConfig, err := workerapi.NewControlTLS(c.ServerCertificate, c.ServerPrivateKey, c.WorkerRoots, c.ServerName, now)
	if err != nil {
		return nil, workerapi.ErrUnavailable
	}

	objectKeys, ok := copyKeySet(c.Objects.ReceiptKeys)
	if !ok {
		return nil, workerapi.ErrUnavailable
	}
	artifactKeys, ok := copyKeySet(c.ArtifactKeys)
	if !ok {
		return nil, workerapi.ErrUnavailable
	}
	buildKeys, ok := copyKeySet(c.BuildPolicyKeys)
	if !ok {
		return nil, workerapi.ErrUnavailable
	}
	readinessKeys, ok := copyKeySet(c.ReadinessKeys)
	if !ok {
		return nil, workerapi.ErrUnavailable
	}

	objectStore := &custody.Objects{Gateway: c.Objects.Gateway, ReceiptKeys: objectKeys}
	assignments, err := custody.NewAssignments(c.DB, objectStore, artifactKeys, c.ArtifactPolicy)
	if err != nil {
		return nil, workerapi.ErrUnavailable
	}
	engine := &workerengine.Store{
		DB: c.DB, Cipher: cipher, Assignments: assignments,
		Qualifications: c.Qualifications, Successes: c.Successes, Teardown: c.Teardown,
		Metering: c.Metering, LogFinalization: c.LogFinalization,
		BrokerCapabilities: c.BrokerCapabilities, BuildPolicyKeys: buildKeys,
		ReadinessKeys: readinessKeys, BuildAdmissionPolicyHash: c.BuildAdmissionPolicyHash,
		ReadinessPolicyHash: c.ReadinessPolicyHash, PoolSlots: slots,
	}
	return &Control{state: &controlState{db: c.DB, authority: c.Authority, options: workerapi.Options{
		TLS: tlsConfig, Registry: workerapi.SQLRegistry{DB: c.DB}, Engine: engine,
		Limiter: workerapi.SQLRequestLimiter{DB: c.DB}, Logs: c.Logs, Objects: c.Sources,
		Secrets: c.Secrets, Artifacts: c.Artifacts, Broker: c.Broker,
	}}}, nil
}

// Run owns the supplied listener on entry. A denied or canceled activation
// closes it, and success transfers it to the private transport lifecycle.
// Copies of a Control share one startup attempt. Reconfiguration is explicit.
func (c *Control) Run(ctx context.Context, listener net.Listener, drain time.Duration) error {
	if !present(listener) {
		return workerapi.ErrUnavailable
	}
	handedOff := false
	defer func() {
		if !handedOff {
			_ = listener.Close()
		}
	}()
	if c == nil || c.state == nil || ctx == nil || ctx.Err() != nil ||
		drain <= 0 || drain > 30*time.Second || !c.state.started.CompareAndSwap(false, true) {
		return workerapi.ErrUnavailable
	}
	check, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	if c.state.authority.CheckWorkerControl(check, c.state.db) != nil || check.Err() != nil {
		return workerapi.ErrUnavailable
	}
	handedOff = true
	return workerapi.RunControl(ctx, listener, c.state.options, drain)
}

var keyID = regexp.MustCompile(`^[A-Za-z0-9_-]{1,128}$`)

func controlSlots(slots map[string]int) (map[string]int, bool) {
	if len(slots) != 3 {
		return nil, false
	}
	out := make(map[string]int, 3)
	for _, pool := range []string{"build", "execution", "readiness"} {
		n, ok := slots[pool]
		if !ok || n < 0 || n > 1024 {
			return nil, false
		}
		out[pool] = n
	}
	return out, true
}
func copyKeySet(keys map[string]ed25519.PublicKey) (map[string]ed25519.PublicKey, bool) {
	if len(keys) < 1 || len(keys) > 16 {
		return nil, false
	}
	out := make(map[string]ed25519.PublicKey, len(keys))
	for id, key := range keys {
		if !keyID.MatchString(id) || len(key) != ed25519.PublicKeySize {
			return nil, false
		}
		out[id] = append(ed25519.PublicKey(nil), key...)
	}
	return out, true
}
func validReplayKeys(active string, keys map[string][]byte) bool {
	if !keyID.MatchString(active) || len(keys) < 1 || len(keys) > 8 || len(keys[active]) != 32 {
		return false
	}
	seen := map[[32]byte]bool{}
	for id, key := range keys {
		if !keyID.MatchString(id) || len(key) != 32 {
			return false
		}
		var k [32]byte
		copy(k[:], key)
		if k == ([32]byte{}) || seen[k] {
			return false
		}
		seen[k] = true
	}
	return true
}
func digest(s string) bool {
	if len(s) != 64 {
		return false
	}
	b, err := hex.DecodeString(s)
	return err == nil && hex.EncodeToString(b) == s
}
func present(v any) bool {
	if v == nil {
		return false
	}
	x := reflect.ValueOf(v)
	switch x.Kind() {
	case reflect.Chan, reflect.Func, reflect.Interface, reflect.Map, reflect.Pointer, reflect.Slice:
		return !x.IsNil()
	default:
		return true
	}
}
