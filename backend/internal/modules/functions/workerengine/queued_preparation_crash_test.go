//go:build darwin || linux

package workerengine_test

import (
	"context"
	"crypto/ed25519"
	"database/sql"
	"encoding/json"
	"errors"
	"flag"
	"net"
	"os"
	"os/exec"
	"syscall"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/stdlib"
	"superso.io/core/internal/modules/functions/migrations/testutil"
	w "superso.io/core/internal/modules/functions/workerengine"
)

// Child receives one connected disposable socket, never a DSN or a path to
// discover another cluster. The parent's queueExpiry authority checks the
// exact serialized job against a signed receipt before returning approval.
type expiryPipe struct {
	in  *json.Decoder
	out *json.Encoder
}

func (p expiryPipe) AuthorizePreparation(_ context.Context, v w.PreparationExpiry) error {
	if e := p.out.Encode(v); e != nil {
		return e
	}
	var ok bool
	if p.in.Decode(&ok) != nil || !ok {
		return w.ErrUnavailable
	}
	return nil
}

type expiryChildInput struct {
	User          string
	ReadinessKeys map[string]ed25519.PublicKey
	Replay        bool
	ReplayKey     []byte // random disposable test key sent through the private pipe only
}

func expiryChild(t *testing.T) {
	p := expiryPipe{json.NewDecoder(os.Stdin), json.NewEncoder(os.NewFile(4, "report"))}
	var input expiryChildInput
	if p.in.Decode(&input) != nil || input.User == "" {
		t.Fatal("child configuration")
	}
	fd := os.NewFile(3, "fixture")
	conn, e := net.FileConn(fd)
	fd.Close()
	if e != nil {
		t.Fatal("fixture connection")
	}
	defer conn.Close()
	cfg, e := pgx.ParseConfig("postgres:///postgres?sslmode=disable&passfile=/dev/null")
	if e != nil {
		t.Fatal("fixture config")
	}
	cfg.User = input.User
	cfg.DialFunc = func(context.Context, string, string) (net.Conn, error) { return conn, nil }
	db := stdlib.OpenDB(*cfg)
	db.SetMaxOpenConns(1)
	defer db.Close()
	store := w.Store{DB: db, BuildPolicyKeys: testutil.TestOfflineBuildKeys(), ReadinessKeys: input.ReadinessKeys}
	var result w.RecoveryResult
	if len(input.ReplayKey) > 0 {
		store.Cipher = recoveryCipher(t, input.ReplayKey)
		clear(input.ReplayKey)
		store.Metering = fixtureMetering{}
		store.Teardown = fixtureTeardown{}
		result, e = store.RecoverExpired(context.Background(), recoveryPipe{p}, 1)
	} else {
		result, e = store.TimeoutPreparations(context.Background(), p, 1)
	}
	if e != nil || result.Blocked != 0 {
		t.Fatal("child sweep failed")
	}
	if input.Replay {
		if result.Settled != 0 || p.out.Encode(true) != nil {
			t.Fatal("terminal replay changed state")
		}
		return
	}
	if result.Settled != 1 {
		t.Fatal("expected one settlement")
	}
	// No acknowledgement may leave the worker until the parent opens the
	// barrier. The parent independently observes the committed rows and kills us.
	var release bool
	if p.in.Decode(&release) != nil || !release {
		t.Fatal("unexpected barrier release")
	}
}

// Launch the actual timeout engine in a fresh process for every attempt.
// PostgreSQL is owned by setup(t), so the database survives abrupt worker loss.
func runCrashChild(t *testing.T, f fixture, id uuid.UUID, a w.PreparationAuthority, replayKey []byte, phase string) {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 12*time.Second)
	defer cancel()
	var path string
	var input expiryChildInput
	input.ReadinessKeys = f.store.ReadinessKeys
	input.ReplayKey = replayKey
	input.Replay = phase == "replay"
	if e := f.db.QueryRowContext(ctx, `SELECT current_setting('unix_socket_directories'),current_user WHERE current_setting('listen_addresses')=''`).Scan(&path, &input.User); e != nil {
		t.Fatal("private fixture required")
	}
	socket, e := net.DialUnix("unix", nil, &net.UnixAddr{Name: path + "/.s.PGSQL.5432", Net: "unix"})
	if e != nil {
		t.Fatal("open disposable socket")
	}
	fd, e := socket.File()
	socket.Close()
	if e != nil {
		t.Fatal(e)
	}
	defer fd.Close()
	reports, output, e := os.Pipe()
	if e != nil {
		t.Fatal(e)
	}
	defer reports.Close()
	defer output.Close()
	until, _ := ctx.Deadline()
	if e = reports.SetReadDeadline(until); e != nil {
		t.Fatal(e)
	}
	child := exec.CommandContext(ctx, os.Args[0], "-test.run=^TestPreparationProcessCrash$", "--", "expiry-child")
	child.Env = []string{"HOME=" + os.Getenv("HOME"), "PATH=" + os.Getenv("PATH"), "TMPDIR=/tmp", "GOPROXY=off"}
	child.ExtraFiles = []*os.File{fd, output}
	inputPipe, e := child.StdinPipe()
	if e != nil {
		t.Fatal(e)
	}
	defer inputPipe.Close()
	if e = child.Start(); e != nil {
		t.Fatal(e)
	}
	defer func() {
		if child.ProcessState == nil {
			_ = child.Process.Kill()
			_ = child.Wait()
		}
	}()
	fd.Close()
	output.Close()
	send := json.NewEncoder(inputPipe)
	receive := json.NewDecoder(reports)
	if send.Encode(input) != nil {
		t.Fatal("send fixture metadata")
	}
	if input.Replay {
		var ok bool
		if receive.Decode(&ok) != nil || !ok || child.Wait() != nil {
			t.Fatal("fresh worker did not observe terminal state")
		}
		return
	}
	var request w.PreparationExpiry
	var leaseID uuid.UUID
	recovery := len(replayKey) > 0
	if recovery {
		if receive.Decode(&leaseID) != nil || leaseID != id {
			t.Fatal("wrong recovery lease")
		}
	} else if receive.Decode(&request) != nil || request.ResourceID != id || a.AuthorizePreparation(ctx, request) != nil {
		t.Fatal("missing or invalid authority request")
	}
	var fence *sql.Tx
	table := "functions_audit"
	if recovery {
		table = "functions_idempotency"
	}
	if phase == "precommit" {
		fence, e = f.db.BeginTx(ctx, nil)
		if e != nil {
			t.Fatal(e)
		}
		defer fence.Rollback()
		lock := "LOCK TABLE functions_audit IN SHARE MODE"
		if recovery {
			lock = "LOCK TABLE functions_idempotency IN SHARE MODE"
		}
		if _, e = fence.ExecContext(ctx, lock); e != nil {
			t.Fatal(e)
		}
	}
	if send.Encode(true) != nil {
		t.Fatal("send approval")
	}
	// The final audit or idempotency INSERT follows job/resource updates and reservation
	// settlement. Witness its exact relation lock wait, never a guessed sleep.
	for {
		var ready bool
		if fence != nil {
			e = fence.QueryRowContext(ctx, `SELECT EXISTS(SELECT FROM pg_locks WHERE NOT granted
 AND relation=$1::regclass AND mode='RowExclusiveLock'
 AND pg_backend_pid()=ANY(pg_blocking_pids(pid)))`, table).Scan(&ready)
		} else if recovery {
			e = f.db.QueryRowContext(ctx, `SELECT EXISTS(SELECT FROM functions_idempotency WHERE key=$1 AND response_status=200)`, id).Scan(&ready)
		} else {
			e = f.db.QueryRowContext(ctx, `SELECT EXISTS(SELECT FROM functions_audit WHERE resource_id=$1 AND action=$2)`, id, request.Kind+".queue_timeout").Scan(&ready)
		}
		if e != nil {
			t.Fatal("timeout transition was not observed", phase)
		}
		if ready {
			break
		}
		time.Sleep(5 * time.Millisecond)
	}
	if child.Process.Kill() != nil {
		t.Fatal("worker exited before crash")
	}
	var exited *exec.ExitError
	if !errors.As(child.Wait(), &exited) || exited.Sys().(syscall.WaitStatus).Signal() != syscall.SIGKILL {
		t.Fatal("missing SIGKILL witness")
	}
	if fence != nil && fence.Rollback() != nil {
		t.Fatal("unlock audit")
	}
	t.Log("SIGKILL witnessed", phase)
}

func TestPreparationProcessCrash(t *testing.T) {
	if flag.NArg() == 1 && flag.Arg(0) == "expiry-child" {
		expiryChild(t)
		return
	}
	for _, kind := range []string{"build", "readiness"} {
		t.Run(kind, func(t *testing.T) {
			var f fixture
			var id uuid.UUID
			if kind == "build" {
				f = setup(t)
				id = f.build
				expireBuild(t, f)
			} else {
				f, id = readinessSetupWithDeadline(t, 1)
				var remaining float64
				if e := f.db.QueryRow("SELECT extract(epoch FROM deadline_at-clock_timestamp()) FROM functions_jobs WHERE deployment_id=$1", id).Scan(&remaining); e != nil || remaining > 2 {
					t.Fatal("deadline")
				}
				time.Sleep(time.Duration(remaining*float64(time.Second)) + 20*time.Millisecond)
			}
			a, issue := queueExpiry(t, f, id)
			issue()
			check := func(terminal bool) {
				t.Helper()
				ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
				defer cancel()
				// Wait for the killed backend to release its row locks. A snapshot
				// of uncommitted state alone cannot prove rollback.
				var state string
				if e := f.db.QueryRowContext(ctx, "SELECT state FROM functions_jobs WHERE build_id=$1 OR deployment_id=$1 FOR UPDATE", id).Scan(&state); e != nil || state != map[bool]string{true: "terminal", false: "queued"}[terminal] {
					t.Fatal("unexpected queue state", e)
				}
				var ok bool
				if e := f.db.QueryRowContext(ctx, `SELECT (SELECT count(*) FROM functions_audit WHERE action=$2 AND resource_id=$1)=$3
 AND NOT EXISTS(SELECT FROM functions_job_leases) AND NOT EXISTS(SELECT FROM functions_usage_records)`, id, kind+".queue_timeout", map[bool]int{true: 1}[terminal]).Scan(&ok); e != nil || !ok {
					t.Fatal("duplicate audit, lease or charge", e)
				}
				query := `SELECT CASE WHEN $2 THEN b.state='timed_out' AND b.error_code='TIMEOUT' AND r.settled_at IS NOT NULL AND q.reserved_storage_bytes=0
 ELSE b.state='queued' AND r.settled_at IS NULL AND q.reserved_storage_bytes=105906176 END FROM functions_builds b
 JOIN functions_reservations r ON r.build_id=b.id JOIN functions_quotas q ON q.project_id=b.project_id WHERE b.id=$1`
				if kind == "readiness" {
					query = `SELECT activation_generation IS NULL AND CASE WHEN $2 THEN state='failed' AND error_code='TIMEOUT' ELSE state='preparing' END FROM functions_deployments WHERE id=$1`
				}
				if e := f.db.QueryRowContext(ctx, query, id, terminal).Scan(&ok); e != nil || !ok {
					t.Fatal("inconsistent resource or quota", e)
				}
			}
			runCrashChild(t, f, id, a, nil, "precommit")
			check(false)
			empty, _ := queueExpiry(t, f, id)
			if out, e := f.store.TimeoutPreparations(context.Background(), empty, 1); e != nil || out.Settled != 0 || out.Blocked != 1 {
				t.Fatal("missing approval after restart")
			}
			check(false)
			issue()
			runCrashChild(t, f, id, a, nil, "postcommit")
			check(true)
			runCrashChild(t, f, id, empty, nil, "replay")
			check(true)
		})
	}
}
