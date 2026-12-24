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
	"sort"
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

func main() {
	if len(os.Args) != 3 {
		os.Exit(64)
	}
	raw, e := os.ReadFile(os.Args[1])
	var c config
	if e != nil || sum(raw) != os.Args[2] || !exact(raw, &c) || c.ChainBudgetSeconds < 1 || c.ChainBudgetSeconds > 30 || c.MaxEntries < 1 {
		fmt.Fprintln(os.Stderr, "supervisor refused: config")
		os.Exit(78)
	}
	for _, p := range []string{c.Spool, c.Work, c.Records, c.Proofs, c.ClamdConf, c.ClamdDir, c.ReviewBin, c.ScanBin} {
		if !filepath.IsAbs(p) || filepath.Clean(p) != p {
			os.Exit(78)
		}
	}
	roots := map[string]*os.Root{}
	for k, p := range map[string]string{"spool": c.Spool, "work": c.Work, "records": c.Records, "proofs": c.Proofs} {
		r, e := os.OpenRoot(p)
		if e != nil {
			os.Exit(78)
		}
		defer r.Close()
		roots[k] = r
	}
	cfg := ac.Config{Deployment: c.Deployment, StaticFiles: c.StaticFiles, Observer: c.Observer, MaxEntries: c.MaxEntries, ChainBudget: time.Duration(c.ChainBudgetSeconds) * time.Second}
	runner := ac.SystemdRunner{Users: c.Users, ReviewBin: c.ReviewBin, ScanBin: c.ScanBin, ClamdDir: c.ClamdDir}
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGTERM, os.Interrupt)
	defer stop()
	for ctx.Err() == nil {
		once(ctx, c, cfg, runner, roots)
		select {
		case <-ctx.Done():
		case <-time.After(100 * time.Millisecond): // intake waits ≤38 s; poll fast
		}
	}
}

// once handles every pending directory present now, strictly one at a time.
func once(ctx context.Context, c config, cfg ac.Config, runner ac.Runner, roots map[string]*os.Root) {
	// P2: the whole clamd.conf is pinned by hash; any drift stops all chains.
	if b, e := os.ReadFile(c.ClamdConf); e != nil || sum(b) != c.ClamdConfSHA256 {
		fmt.Fprintln(os.Stderr, "supervisor: clamd.conf does not match its pin; no chain runs")
		return
	}
	d, e := roots["spool"].Open(".")
	if e != nil {
		return
	}
	names, _ := d.ReadDir(256)
	d.Close()
	sort.Slice(names, func(i, j int) bool { return names[i].Name() < names[j].Name() })
	for _, n := range names {
		if ctx.Err() != nil {
			return
		}
		handle(ctx, c, cfg, runner, roots, n.Name())
	}
}

func handle(ctx context.Context, c config, cfg ac.Config, runner ac.Runner, roots map[string]*os.Root, name string) {
	defer roots["spool"].RemoveAll(name) // everything removed afterwards, success or not
	p, e := ac.Inspect(roots["spool"], name, cfg, time.Now())
	if e != nil {
		fmt.Fprintln(os.Stderr, "supervisor: refused", e) // never content, only the reason
		return
	}
	work := p.ID
	if roots["work"].Mkdir(work, 0o700) != nil {
		return
	}
	defer roots["work"].RemoveAll(work)
	wr, e := roots["work"].OpenRoot(work)
	if e != nil {
		return
	}
	defer wr.Close()
	envelope, e := ac.Run(ctx, runner, cfg, roots["spool"], p, wr, filepath.Join(c.Work, work), c.Spool)
	if e != nil {
		fmt.Fprintln(os.Stderr, "supervisor: chain refused")
		return
	}
	fname, e := ac.Verify(cfg, p, envelope, time.Now())
	if e != nil || ac.Publish(roots["records"], roots["proofs"], fname, envelope) != nil {
		fmt.Fprintln(os.Stderr, "supervisor: publication refused")
	}
}
