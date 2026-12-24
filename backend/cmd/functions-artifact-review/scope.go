package main

import (
	"bytes"
	"crypto/ed25519"
	"os"

	"superso.io/core/internal/modules/functions/credfile"
	sp "superso.io/core/internal/modules/functions/supervisorproof"
)

// Fixed roles. A role is selected only by the systemd unit name that
// systemd exposes as CREDENTIALS_DIRECTORY:
// /run/credentials/superso-artifact-<role>.service (staging default) or the
// stage-scoped /run/credentials/superso-artifact-<role>-<stage>.service.
const (
	roleVerify   = "verify"
	roleManifest = "manifest"
	roleWorkload = "workload"
	roleIntake   = "intake"
	roleObserve  = "observe"
)

// selectRole returns the role and unit stage suffix ("" for the unscoped
// staging-default unit name) for a credentials directory.
func selectRole(dir string) (role, unitStage string, ok bool) {
	role, unitStage, ok = credfile.Unit(dir)
	if !ok {
		return "", "", false
	}
	switch role {
	case roleVerify, roleManifest, roleWorkload, roleIntake, roleObserve:
		return role, unitStage, true
	}
	return "", "", false
}

// unitScope binds a stage-scoped unit name to the signed configuration stage.
// The unscoped unit name keeps the previous behaviour (any valid stage).
func unitScope(unitStage, stage string) bool { return unitStage == "" || unitStage == stage }

type intakeConfig struct {
	Public   config
	CoreUID  uint32
	Observer ed25519.PublicKey
	// RuntimeRoot is the private tmpfs RuntimeDirectory holding the request
	// socket, spool and receipts. Absent = sp.ReviewRuntimeRoot (staging
	// default, unchanged). Otherwise it must be the fixed root or its
	// stage-scoped sibling for Public.Stage.
	RuntimeRoot string `json:",omitempty"`
}

// root returns the validated runtime root.
func (p intakeConfig) root() (string, bool) {
	if p.RuntimeRoot == "" {
		return sp.ReviewRuntimeRoot, true
	}
	if !sp.ValidReviewRoot(p.RuntimeRoot) {
		return "", false
	}
	if s := sp.ReviewRootStage(p.RuntimeRoot); s != "" && s != p.Public.Stage {
		return "", false
	}
	return p.RuntimeRoot, true
}

func (p intakeConfig) valid() bool {
	c := p.Public
	if !c.separate() || p.CoreUID == 0 || int(p.CoreUID) == os.Geteuid() || !validKey(p.Observer) || (c.Stage != "staging" && c.Stage != "development" && c.Stage != "production") {
		return false
	}
	if _, ok := p.root(); !ok {
		return false
	}
	for _, k := range []ed25519.PublicKey{c.Scanner, c.Reviewer, c.Manifest, c.Gateway, c.Verifier} {
		if bytes.Equal(k, p.Observer) {
			return false
		}
	}
	return true
}
