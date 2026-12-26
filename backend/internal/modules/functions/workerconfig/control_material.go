//go:build linux || darwin

package workerconfig

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"os"
	"strings"
)

// UseControlMaterial reads an explicitly pinned inert configuration and its
// four role files through an already trusted credential directory. The caller
// must independently authorize the pin, root and stage. This helper neither
// loads the database credential nor authorizes activation.
//
// The composer borrows the four byte slices for a single call and must not
// save, publish or log them. It may construct a TLS config and dedicated
// cipher using constructors that take owned snapshots. All borrowed slices
// are cleared on return, including on errors.
func UseControlMaterial(ctx context.Context, root *os.Root, uid uint32, configFile, expectedStage, configSHA string,
	compose func(ControlConfig, []byte, []byte, []byte, []byte) error) error {
	if ctx == nil || ctx.Err() != nil || compose == nil || (expectedStage != "development" && expectedStage != "staging" && expectedStage != "production") ||
		len(configSHA) != 64 {
		return ErrControlConfig
	}
	raw, err := readRoleCredential(root, configFile, uid, 16<<10)
	if err != nil {
		return ErrControlConfig
	}
	defer clear(raw)
	hash := sha256.Sum256(raw)
	if hex.EncodeToString(hash[:]) != configSHA {
		return ErrControlConfig
	}
	plan, err := DecodeControlConfig(raw)
	if err != nil || plan.DeploymentStage != expectedStage {
		return ErrControlConfig
	}
	type roleRead struct {
		name string
		cap  int
	}
	specs := [...]roleRead{
		{plan.TLS.ServerCertificateFile, roleCredentialMaxBytes},
		{plan.TLS.ServerPrivateKeyFile, roleCredentialMaxBytes},
		{plan.TLS.WorkerClientCAFile, roleCredentialMaxBytes},
		{plan.LeaseReplay.DedicatedKeyCredentialFile, 32},
	}
	for _, spec := range specs {
		if strings.EqualFold(configFile, spec.name) {
			return ErrControlConfig
		}
	}
	var borrowed [len(specs)][]byte
	defer func() {
		for _, data := range borrowed {
			clear(data)
		}
	}()
	for i, spec := range specs {
		if ctx.Err() != nil {
			return ErrControlConfig
		}
		data, err := readRoleCredential(root, spec.name, uid, spec.cap)
		if err != nil {
			return ErrControlConfig
		}
		borrowed[i] = data
	}
	if len(borrowed[3]) != 32 || ctx.Err() != nil {
		return ErrControlConfig
	}
	if compose(plan, borrowed[0], borrowed[1], borrowed[2], borrowed[3]) != nil || ctx.Err() != nil {
		return ErrControlConfig
	}
	return nil
}
