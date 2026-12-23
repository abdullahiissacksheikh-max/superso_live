package workerconfig

import (
	"bytes"
	"crypto/ed25519"
	"crypto/tls"
	"crypto/x509"
	"encoding/json"
	guuid "github.com/google/uuid"
	"net/netip"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"superso.io/core/internal/modules/functions/artifact"
	"superso.io/core/internal/modules/functions/supervisor"
	"time"
)

// PoolApproval is an operator-signed, expiring activation, independent from
// the host receipt. All credentials live outside this signed public document.
type PoolApproval struct {
	Observation                                               *ObservationPin `json:",omitempty"`
	Stage, Pool, Runtime, Control, AssetRoot, WorkRoot        string
	WorkerUID, UID, GID                                       uint32
	IssuedAt, ExpiresAt                                       time.Time
	LauncherSHA256, WorkerSHA256, CertificateSHA256, CASHA256 string
	QualificationKey                                          ed25519.PublicKey
	AssignmentKeys, ArtifactKeys                              map[string]ed25519.PublicKey
	Receipt                                                   supervisor.SignedQualification
}
type ObservationPin struct {
	ReaderGID  uint32
	Deployment guuid.UUID
	Key        ed25519.PublicKey
}
type ApprovalEnvelope struct{ Payload, Signature []byte }

var poolRuntime = regexp.MustCompile(`^[a-z][a-z0-9.-]{2,79}$`)

func DecodeApproval(raw []byte, root ed25519.PublicKey, now time.Time) (PoolApproval, error) {
	var env ApprovalEnvelope
	var a PoolApproval
	if len(root) != 32 || len(raw) > 65536 || json.Unmarshal(raw, &env) != nil || !ed25519.Verify(root, append([]byte("superso.functions.pool-activation/1\x00"), env.Payload...), env.Signature) || json.Unmarshal(env.Payload, &a) != nil {
		return PoolApproval{}, errRoleCredential
	}
	canonical, _ := json.Marshal(a)
	addr, err := netip.ParseAddrPort(a.Control)
	if !bytes.Equal(canonical, env.Payload) || err != nil || addr.Port() == 0 || addr.Addr().Zone() != "" || !(addr.Addr().IsPrivate() || addr.Addr().IsLoopback()) || a.Stage != "development" && a.Stage != "staging" && a.Stage != "production" || a.Pool != "execution" && a.Pool != "readiness" && a.Pool != "build" || a.Runtime == "" || a.IssuedAt.After(now) || !a.ExpiresAt.After(now) || a.ExpiresAt.Sub(a.IssuedAt) > 24*time.Hour || len(a.QualificationKey) != 32 || a.UID == 0 || a.GID == 0 || a.AssetRoot == a.WorkRoot {
		return PoolApproval{}, errRoleCredential
	}
	if a.UID == ^uint32(0) || a.GID == ^uint32(0) || a.WorkerUID == ^uint32(0) || a.WorkerUID == 0 || a.WorkerUID == a.UID || !isHex(a.LauncherSHA256, 64) || !isHex(a.WorkerSHA256, 64) || !isHex(a.CASHA256, 64) || !isHex(a.CertificateSHA256, 64) || !poolRuntime.MatchString(a.Runtime) || strings.HasPrefix(a.AssetRoot, a.WorkRoot+"/") || strings.HasPrefix(a.WorkRoot, a.AssetRoot+"/") {
		return PoolApproval{}, errRoleCredential
	}
	seen := map[string]bool{string(make([]byte, 32)): true}
	unique := func(k []byte) bool {
		if len(k) != 32 || seen[string(k)] {
			return false
		}
		seen[string(k)] = true
		return true
	}
	if !unique(root) || !unique(a.QualificationKey) || a.Observation != nil && (a.Observation.ReaderGID == 0 || a.Observation.ReaderGID == a.GID || a.Observation.ReaderGID == ^uint32(0) || a.Observation.Deployment == guuid.Nil || !unique(a.Observation.Key)) {
		return PoolApproval{}, errRoleCredential
	}
	for _, p := range []string{a.AssetRoot, a.WorkRoot} {
		if !path(p) || !filepath.IsAbs(p) || p == "/" || filepath.Clean(p) != p {
			return PoolApproval{}, errRoleCredential
		}
	}
	for _, ring := range []map[string]ed25519.PublicKey{a.AssignmentKeys, a.ArtifactKeys} {
		if len(ring) < 1 || len(ring) > 4 {
			return PoolApproval{}, errRoleCredential
		}
		for name, key := range ring {
			if len(name) > 80 || !runtimeKey(name) || !unique(key) {
				return PoolApproval{}, errRoleCredential
			}
		}
	}
	return a, nil
}

func LoadPool(dir string) (PoolApproval, *tls.Config, error) {
	var empty PoolApproval
	resolved, err := filepath.EvalSymlinks(dir)
	if err != nil || resolved != dir || !filepath.IsAbs(dir) {
		return empty, nil, errRoleCredential
	}
	root, err := os.OpenRoot(dir)
	if err != nil {
		return empty, nil, errRoleCredential
	}
	defer root.Close()
	read := func(name string) []byte {
		raw, _ := readRoleCredential(root, name, uint32(os.Geteuid()), 65536)
		return raw
	}
	key := read("worker-key.pem")
	defer clear(key)
	cert, ca := read("worker-cert.pem"), read("control-ca.pem")
	pair, err := tls.X509KeyPair(cert, key)
	roots := x509.NewCertPool()
	if err != nil || !roots.AppendCertsFromPEM(ca) {
		return empty, nil, errRoleCredential
	}
	a, err := DecodeApproval(read("activation.json"), read("activation.pub"), time.Now())
	leaf, parseErr := x509.ParseCertificate(pair.Certificate[0])
	if err != nil || a.WorkerUID != uint32(os.Geteuid()) || parseErr != nil || time.Now().Before(leaf.NotBefore) || leaf.NotAfter.Before(a.ExpiresAt) || artifact.Digest(pair.Certificate[0]) != a.CertificateSHA256 || artifact.Digest(ca) != a.CASHA256 {
		return empty, nil, errRoleCredential
	}
	exe, err := os.ReadFile("/proc/self/exe")
	if err != nil || artifact.Digest(exe) != a.WorkerSHA256 {
		return empty, nil, errRoleCredential
	}
	return a, &tls.Config{MinVersion: tls.VersionTLS13, Certificates: []tls.Certificate{pair}, RootCAs: roots}, nil
}

// LoadLauncher accepts only an independently provisioned root-owned public
// activation. It has no access path in this interface to the worker TLS key.
func LoadLauncher(uid uint32) (PoolApproval, error) {
	var empty PoolApproval
	if os.Geteuid() != 0 || uid == 0 {
		return empty, errRoleCredential
	}
	dir := "/etc/superso-functions/launchers/" + strconv.FormatUint(uint64(uid), 10)
	resolved, e := filepath.EvalSymlinks(dir)
	if e != nil || resolved != dir {
		return empty, errRoleCredential
	}
	root, e := os.OpenRoot(dir)
	if e != nil {
		return empty, errRoleCredential
	}
	defer root.Close()
	pub, e := readRoleCredential(root, "activation.pub", 0, 32)
	if e != nil {
		return empty, errRoleCredential
	}
	raw, e := readRoleCredential(root, "activation.json", 0, 65536)
	if e != nil {
		return empty, errRoleCredential
	}
	a, e := DecodeApproval(raw, pub, time.Now())
	if e != nil || a.WorkerUID != uid {
		return empty, errRoleCredential
	}
	exe, e := os.ReadFile("/proc/self/exe")
	if e != nil || artifact.Digest(exe) != a.LauncherSHA256 {
		return empty, errRoleCredential
	}
	return a, nil
}

// LauncherObservationKey is never loaded by the worker. This distinct pin
// authorizes only post-teardown measurement, never a launch or guest result.
func LauncherObservationKey(a PoolApproval) (ed25519.PrivateKey, error) {
	if os.Geteuid() != 0 || a.Observation == nil || a.WorkerUID == 0 {
		return nil, errRoleCredential
	}
	dir := "/etc/superso-functions/launchers/" + strconv.FormatUint(uint64(a.WorkerUID), 10)
	if real, e := filepath.EvalSymlinks(dir); e != nil || real != dir {
		return nil, errRoleCredential
	}
	root, e := os.OpenRoot(dir)
	if e != nil {
		return nil, errRoleCredential
	}
	defer root.Close()
	seed, e := readRoleCredential(root, "observation.seed", 0, 32)
	defer clear(seed)
	if e != nil || len(seed) != 32 || bytes.Equal(seed, make([]byte, 32)) {
		return nil, errRoleCredential
	}
	key := ed25519.NewKeyFromSeed(seed)
	if !bytes.Equal(key[32:], a.Observation.Key) {
		clear(key)
		return nil, errRoleCredential
	}
	return key, nil
}
