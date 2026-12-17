// Package nativeassembly composes native services. It opens no listener, applies
// no migration and supplies no host, key, scanner or readiness qualification.
package nativeassembly

import (
	"crypto/ed25519"
	"crypto/tls"
	"database/sql"
	aiservice "superso.io/core/internal/modules/ai/service"
	"superso.io/core/internal/modules/functions/artifactclosure"
	"superso.io/core/internal/modules/functions/broker"
	"superso.io/core/internal/modules/functions/brokercap"
	"superso.io/core/internal/modules/functions/buildplane"
	"superso.io/core/internal/modules/functions/custody"
	"superso.io/core/internal/modules/functions/logpolicy"
	"superso.io/core/internal/modules/functions/nativeauth"
	"superso.io/core/internal/modules/functions/workerengine"
	"superso.io/core/internal/modules/functions/workersecrets"
)

// Assignments is still an explicitly supplied qualified SQL/cipher adapter.
// Database identity is checked; no native implementation is invented here.
type Assignments interface {
	workerengine.Assignments
	Database() *sql.DB
}
type DBSuccesses interface {
	workerengine.Successes
	Database() *sql.DB
}

// Config contains only operator-owned inputs. Providers remain responsible for
// current qualification on every call. Never pass test adapters to live assembly.
type Config struct {
	documentEvents                                                      bool
	DB                                                                  *sql.DB
	TLS                                                                 *tls.Config
	TransferSlots                                                       int
	PoolSlots                                                           map[string]int
	Replay                                                              workerengine.ReplayCipher
	Qualifications                                                      workerengine.Qualifications
	Assignments                                                         Assignments
	Teardown                                                            workerengine.Teardown
	Metering                                                            workerengine.Metering
	LogFinalization                                                     workerengine.LogFinalization
	DeploymentQualifier                                                 nativeauth.Qualifier
	Gateway                                                             buildplane.Gateway
	VerifierKeys                                                        map[string]ed25519.PublicKey
	ReceiptKeys, BuildPolicyKeys, ArtifactKeys, ScanKeys, ReadinessKeys map[string]ed25519.PublicKey
	BuildAdmissionSHA256, ScanPolicySHA256, ReadinessPolicySHA256       string
	BuildPolicies                                                       buildplane.PolicyAttestor
	Scanner                                                             artifactclosure.Scanner
	Sealer                                                              artifactclosure.Sealer
	InputMAC                                                            *custody.MACKeys
	WrappingKeys                                                        logpolicy.Keys
	LogAuthority                                                        logpolicy.Authority
	SecretAuthority                                                     workersecrets.Authority
	CapabilityVerifier                                                  brokercap.Verifier
	CapabilitySigner                                                    brokercap.Signer
	BrokerPolicy                                                        broker.BrokerPolicy
	OperationFingerprints                                               broker.OperationFingerprints
	// Readiness is optional only when readiness slots are zero. No default proof
	// adapter exists. Supplying it asserts its independently qualified contract.
	Readiness DBSuccesses
	// AI is the platform AI Gateway. When set, the ai.chat broker action is
	// available to running functions via the project's configured AI provider.
	// When nil, ai.chat calls are rejected with ErrDenied.
	AI aiservice.AIService
	// Storage, Realtime and RealtimeMaxPerSecond enable the storage metadata and
	// realtime publish actions; without them those actions are unavailable.
	Storage              broker.FileMetadataService
	Realtime             broker.RealtimePublisher
	RealtimeMaxPerSecond int
}
