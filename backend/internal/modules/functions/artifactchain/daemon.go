package artifactchain

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"time"
)

// Paths are fixed absolute directories. Spool and Proofs live inside the
// intake's RuntimeDirectory, which is recreated on every intake start, so
// they are reopened on EVERY pass and never held across passes (S4). The
// supervisor unit is also BindsTo= the intake, so an intake restart restarts
// the supervisor with fresh bind mounts.
type Paths struct {
	Spool, Proofs, Work, Records string
	ClamdConf, ClamdConfSHA256   string
}

type Daemon struct {
	Paths  Paths
	Config Config
	Runner Runner
	Log    io.Writer // reasons only, never content
}

func (d Daemon) logf(format string, a ...any) {
	if d.Log != nil {
		fmt.Fprintf(d.Log, format+"\n", a...)
	}
}

// Startup recovers from a crash: every role unit is stopped and waited for,
// and leftover work directories are removed (S3).
// Only this supervisor's own stage units are touched, never another
// instance's on the same host.
func (d Daemon) Startup(ctx context.Context) error {
	roles, e := StageRoles(d.Config.Stage)
	if e != nil {
		return e
	}
	for _, r := range roles {
		if e := d.Runner.Reset(ctx, r.Unit); e != nil {
			return e
		}
	}
	entries, e := os.ReadDir(d.Paths.Work)
	if e != nil {
		return e
	}
	for _, ent := range entries {
		if e := os.RemoveAll(filepath.Join(d.Paths.Work, ent.Name())); e != nil {
			return e
		}
	}
	return nil
}

func fileSum(path string) string {
	b, e := os.ReadFile(path)
	if e != nil {
		return ""
	}
	h := sha256.Sum256(b)
	return hex.EncodeToString(h[:])
}

// Pass handles every pending directory present now, strictly one at a time.
func (d Daemon) Pass(ctx context.Context) {
	if fileSum(d.Paths.ClamdConf) != d.Paths.ClamdConfSHA256 || d.Paths.ClamdConfSHA256 == "" {
		d.logf("supervisor: clamd.conf does not match its pin; no chain runs")
		return
	}
	spool, e := os.OpenRoot(d.Paths.Spool) // fresh every pass (S4)
	if e != nil {
		return // intake not running: nothing to do
	}
	defer spool.Close()
	dir, e := spool.Open(".")
	if e != nil {
		return
	}
	names, _ := dir.ReadDir(256)
	dir.Close()
	sort.Slice(names, func(i, j int) bool { return names[i].Name() < names[j].Name() })
	for _, n := range names {
		if ctx.Err() != nil {
			return
		}
		if !IsPending(n.Name()) {
			continue // S1: .incoming-* and anything else is not ours; never touched
		}
		d.handle(ctx, spool, n.Name())
	}
}

func (d Daemon) handle(ctx context.Context, spool *os.Root, name string) {
	defer spool.RemoveAll(name) // shared with the intake; a vanished dir is fine (S2)
	p, e := Inspect(spool, name, d.Config, time.Now())
	if e != nil {
		d.logf("supervisor: refused %v", e)
		return
	}
	workPath := filepath.Join(d.Paths.Work, p.ID)
	if e := os.Mkdir(workPath, 0o700); e != nil {
		return
	}
	defer os.RemoveAll(workPath)
	work, e := os.OpenRoot(workPath)
	if e != nil {
		return
	}
	defer work.Close()
	envelope, e := Run(ctx, d.Runner, d.Config, spool, p, work, workPath, d.Paths.Spool)
	if e != nil {
		d.logf("supervisor: chain refused")
		// S3: no stale unit of THIS stage may survive into the next chain.
		// Run already refused an invalid stage; another instance's units are
		// never touched.
		roles, _ := StageRoles(d.Config.Stage)
		for _, r := range roles {
			if re := d.Runner.Reset(context.Background(), r.Unit); re != nil {
				d.logf("supervisor: unit %s could not be stopped", r.Unit)
			}
		}
		return
	}
	fname, e := Verify(d.Config, p, envelope, time.Now())
	if e != nil {
		d.logf("supervisor: envelope refused")
		return
	}
	records, e := os.OpenRoot(d.Paths.Records)
	if e != nil {
		return
	}
	defer records.Close()
	proofs, e := os.OpenRoot(d.Paths.Proofs) // fresh every chain (S4)
	if e != nil {
		d.logf("supervisor: proofs view unavailable")
		return
	}
	defer proofs.Close()
	if Publish(records, proofs, fname, envelope, d.Config.RecordsGID) != nil {
		d.logf("supervisor: publication refused")
	}
}
