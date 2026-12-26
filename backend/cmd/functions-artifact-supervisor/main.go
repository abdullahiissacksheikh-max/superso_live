// functions-artifact-supervisor drives the artifact review chain on the host:
// one pending directory at a time, roles as transient units, verified
// publication to the policy authority store and the intake proofs view.
// Usage: functions-artifact-supervisor CONFIG SHA256
package main

import (
	"bytes"
	"context"
	"crypto/ed25519"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"
	"time"

	ac "superso.io/core/internal/modules/functions/artifactchain"
)

type config struct {
	Deployment                     string
	Spool, Work, Records, Proofs   string
	ClamdConf, ClamdConfSHA256     string
	ClamdDir, ReviewBin, ScanBin   string
	Users                          map[string]string
	StaticFiles                    map[string]map[string]string
	Observer                       ed25519.PublicKey
	MaxEntries, ChainBudgetSeconds int
	MaxScanBytes                   int64
	RecordsGID                     uint32 // policy authority group (S13)
	// Stage selects the role unit names. Absent = previous staging
	// supervisor (unscoped superso-artifact-<role>.service, unchanged). Set
	// (staging|development|production) = superso-artifact-<role>-<stage>.service,
	// and Spool/Proofs must lie in that stage's intake root (ac.CheckStage).
	Stage string `json:",omitempty"`
}

func sum(b []byte) string { h := sha256.Sum256(b); return hex.EncodeToString(h[:]) }

func exact(raw []byte, v any) bool {
	d := json.NewDecoder(bytes.NewReader(raw))
	d.DisallowUnknownFields()
	if d.Decode(v) != nil || d.More() {
		return false
	}
	c, e := json.Marshal(v)
	return e == nil && bytes.Equal(c, raw)
}

// scoped applies the stage rules (ac.CheckStage) to the pinned config.
func (c config) scoped() bool { return ac.CheckStage(c.Stage, c.Spool, c.Proofs, c.Users) == nil }

func main() {
	if len(os.Args) != 3 {
		os.Exit(64)
	}
	raw, e := os.ReadFile(os.Args[1])
	var c config
	if e != nil || sum(raw) != os.Args[2] || !exact(raw, &c) || c.ChainBudgetSeconds < 1 || c.ChainBudgetSeconds > 30 || c.MaxEntries < 1 || c.MaxScanBytes < 1 || c.RecordsGID == 0 {
		fmt.Fprintln(os.Stderr, "supervisor refused: config")
		os.Exit(78)
	}
	if !c.scoped() {
		fmt.Fprintln(os.Stderr, "supervisor refused: stage")
		os.Exit(78)
	}
	for _, p := range []string{c.Spool, c.Work, c.Records, c.Proofs, c.ClamdConf, c.ClamdDir, c.ReviewBin, c.ScanBin} {
		if !filepath.IsAbs(p) || filepath.Clean(p) != p {
			os.Exit(78)
		}
	}
	cfg := ac.Config{Deployment: c.Deployment, Stage: c.Stage, StaticFiles: c.StaticFiles, Observer: c.Observer, MaxEntries: c.MaxEntries, MaxScanBytes: c.MaxScanBytes, RecordsGID: c.RecordsGID, ChainBudget: time.Duration(c.ChainBudgetSeconds) * time.Second}
	d := ac.Daemon{
		Paths:  ac.Paths{Spool: c.Spool, Proofs: c.Proofs, Work: c.Work, Records: c.Records, ClamdConf: c.ClamdConf, ClamdConfSHA256: c.ClamdConfSHA256},
		Config: cfg,
		Runner: ac.SystemdRunner{Users: c.Users, ReviewBin: c.ReviewBin, ScanBin: c.ScanBin, ClamdDir: c.ClamdDir, Stage: c.Stage},
		Log:    os.Stderr,
	}
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGTERM, os.Interrupt)
	defer stop()
	if d.Startup(ctx) != nil { // S3: crash recovery before any chain
		fmt.Fprintln(os.Stderr, "supervisor refused: startup recovery failed")
		os.Exit(78)
	}
	for ctx.Err() == nil {
		d.Pass(ctx)
		select {
		case <-ctx.Done():
		case <-time.After(100 * time.Millisecond): // intake waits ≤38 s; poll fast
		}
	}
}
