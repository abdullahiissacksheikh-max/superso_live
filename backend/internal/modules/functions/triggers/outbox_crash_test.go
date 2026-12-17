//go:build darwin || linux

package triggers

import (
	"context"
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
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/stdlib"
	"superso.io/core/internal/modules/functions/orchestration"
)

type outboxStep struct {
	User                 string
	Delivery, Deployment uuid.UUID
	Replay               bool
}

// A fresh worker inherits only one connected disposable PostgreSQL socket.
// No DSN, signing keys, network endpoints or provider configuration.
func outboxChild(t *testing.T) {
	input := json.NewDecoder(os.Stdin)
	var step outboxStep
	if input.Decode(&step) != nil || step.User == "" {
		t.Fatal("missing fixture")
	}
	fd := os.NewFile(3, "pg")
	conn, e := net.FileConn(fd)
	fd.Close()
	if e != nil {
		t.Fatal("private connection")
	}
	defer conn.Close()
	cfg, e := pgx.ParseConfig("postgres:///postgres?sslmode=disable&passfile=/dev/null")
	if e != nil {
		t.Fatal("fixture config")
	}
	cfg.User = step.User
	cfg.DialFunc = func(context.Context, string, string) (net.Conn, error) { return conn, nil }
	db := stdlib.OpenDB(*cfg, stdlib.OptionAfterConnect(func(_ context.Context, c *pgx.Conn) error {
		// Document fanout hashes UTC. Match native event normalization in
		// the pre-011 simulated admission fixture without changing process TZ.
		c.TypeMap().RegisterType(&pgtype.Type{Name: "timestamptz", OID: pgtype.TimestamptzOID, Codec: &pgtype.TimestamptzCodec{ScanLocation: time.UTC}})
		return nil
	}))
	db.SetMaxOpenConns(1)
	defer db.Close()
	ctx := context.Background()
	if step.Delivery == uuid.Nil {
		out, e := (&orchestration.Scheduler{DB: db}).DispatchDocumentCreated(ctx, 1)
		expected := orchestration.DeliveryBatch{Events: 1, Deliveries: 2}
		if step.Replay {
			expected = orchestration.DeliveryBatch{}
		}
		if e != nil || out != expected {
			t.Fatal("dispatch result")
		}
	} else {
		f := fixture{s: &Store{DB: db}, deployment: step.Deployment}
		f.simulate()
		ok, e := f.s.ConsumeDelivery(ctx, step.Delivery)
		if e != nil || ok == step.Replay {
			t.Fatal("consumption result")
		}
	}
	if step.Replay {
		return
	}
	// Block before acknowledging work. Parent waits for independently
	// visible committed rows, then SIGKILLs without releasing the barrier.
	var release bool
	if input.Decode(&release) != nil || !release {
		t.Fatal("unexpected release")
	}
}

func outboxAttempt(t *testing.T, f *fixture, event, delivery uuid.UUID, phase string) {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 12*time.Second)
	defer cancel()
	db := f.s.DB
	step := outboxStep{Delivery: delivery, Deployment: f.deployment, Replay: phase == "replay"}
	var path string
	if db.QueryRowContext(ctx, `SELECT current_setting('unix_socket_directories'),current_user WHERE current_setting('listen_addresses')=''`).Scan(&path, &step.User) != nil {
		t.Fatal("nonprivate fixture")
	}
	sock, e := net.DialUnix("unix", nil, &net.UnixAddr{Name: path + "/.s.PGSQL.5432", Net: "unix"})
	if e != nil {
		t.Fatal("open disposable socket")
	}
	fd, e := sock.File()
	sock.Close()
	if e != nil {
		t.Fatal(e)
	}
	defer fd.Close()
	var gate *sql.Tx
	if phase == "precommit" {
		gate, e = db.BeginTx(ctx, nil)
		if e != nil {
			t.Fatal(e)
		}
		defer gate.Rollback()
		if _, e = gate.ExecContext(ctx, "SELECT pg_advisory_xact_lock(68137,1)"); e != nil {
			t.Fatal(e)
		}
	}
	cmd := exec.CommandContext(ctx, os.Args[0], "-test.run=^TestDocumentOutboxProcessReplay$", "--", "outbox-child")
	cmd.ExtraFiles = []*os.File{fd}
	cmd.Env = []string{"HOME=" + os.Getenv("HOME"), "PATH=" + os.Getenv("PATH"), "TMPDIR=/tmp", "GOPROXY=off"}
	in, e := cmd.StdinPipe()
	if e != nil {
		t.Fatal(e)
	}
	defer in.Close()
	if e = cmd.Start(); e != nil {
		t.Fatal(e)
	}
	defer func() {
		if cmd.ProcessState == nil {
			_ = cmd.Process.Kill()
			_ = cmd.Wait()
		}
	}()
	fd.Close()
	if e = json.NewEncoder(in).Encode(step); e != nil {
		t.Fatal(e)
	}
	if step.Replay {
		if cmd.Wait() != nil {
			t.Fatal("replay not inert")
		}
		return
	}
	for {
		var ready bool
		switch {
		case gate != nil:
			e = gate.QueryRowContext(ctx, `SELECT EXISTS (SELECT FROM pg_locks WHERE locktype='advisory'
 AND classid=68137 AND objid=1 AND NOT granted AND pg_backend_pid()=ANY(pg_blocking_pids(pid)))`).Scan(&ready)
		case delivery == uuid.Nil:
			e = db.QueryRowContext(ctx, "SELECT published_at IS NOT NULL FROM functions_outbox WHERE event_id=$1", event).Scan(&ready)
		default:
			e = db.QueryRowContext(ctx, "SELECT state='admitted' FROM functions_deliveries WHERE id=$1", delivery).Scan(&ready)
		}
		if e != nil {
			t.Fatal("unobserved transition", phase)
		}
		if ready {
			break
		}
		time.Sleep(5 * time.Millisecond)
	}
	if cmd.Process.Kill() != nil {
		t.Fatal("child exited early")
	}
	var exited *exec.ExitError
	if !errors.As(cmd.Wait(), &exited) || exited.Sys().(syscall.WaitStatus).Signal() != syscall.SIGKILL {
		t.Fatal("missing process-loss witness")
	}
	if gate != nil && gate.Rollback() != nil {
		t.Fatal("release fixture gate")
	}
	t.Log("SIGKILL witnessed", phase)
}

// The real document producer and scheduler use the disposable pre-011
// schema. Only trigger qualification and execution admission are simulated.
// This does not exercise a guest or the native 011 execution authority.
func TestDocumentOutboxProcessReplay(t *testing.T) {
	if flag.NArg() == 1 && flag.Arg(0) == "outbox-child" {
		outboxChild(t)
		return
	}
	f := setup(t)
	f.simulate()
	ctx, cancel := context.WithTimeout(context.Background(), 45*time.Second)
	defer cancel()
	add := func(name string) uuid.UUID {
		tr, e := f.s.CreateTrigger(ctx, f.p, f.fid, uuid.New(), Create{Name: name, Type: "event", Enabled: true, EventType: ptr(documentCreatedType)})
		if e != nil {
			t.Fatal(e)
		}
		return tr.ID
	}
	keep, revoke := add("first"), add("second")
	tx, e := f.s.DB.BeginTx(ctx, nil)
	if e != nil {
		t.Fatal(e)
	}
	defer tx.Rollback()
	produce, e := (orchestration.DocumentCreatedProducer{MaxBacklog: 4, MaxFanout: 2}).PrepareDocumentCreated(ctx, tx, f.p.ProjectID)
	if e != nil {
		t.Fatal(e)
	}
	resource := uuid.New()
	if e = produce(resource); e != nil {
		t.Fatal(e)
	}
	if e = tx.Commit(); e != nil {
		t.Fatal(e)
	}
	event := f.id("SELECT event_id FROM functions_outbox WHERE resource_id=$1", resource)
	// These test-only AFTER triggers witness the final SQL mutation before
	// commit. They are inert unless the parent holds the advisory gate.
	f.exec(`CREATE FUNCTION wait_outbox_test() RETURNS trigger LANGUAGE plpgsql AS $$
 BEGIN PERFORM pg_advisory_xact_lock(68137,1); RETURN NEW; END $$;
 CREATE TRIGGER observe_publish AFTER UPDATE OF published_at ON functions_outbox
 FOR EACH ROW WHEN (NEW.published_at IS NOT NULL) EXECUTE FUNCTION wait_outbox_test();
 CREATE TRIGGER observe_admit AFTER UPDATE OF state ON functions_deliveries
 FOR EACH ROW WHEN (NEW.state='admitted') EXECUTE FUNCTION wait_outbox_test()`)
	check := func(t *testing.T, published, admitted bool) {
		t.Helper()
		var visible bool
		if e := f.s.DB.QueryRowContext(ctx, "SELECT published_at IS NOT NULL FROM functions_outbox WHERE event_id=$1 FOR UPDATE", event).Scan(&visible); e != nil || visible != published {
			t.Fatal("publication state", e)
		}
		expected := 0
		if published {
			expected = 2
			// Drain a killed consumer's row lock before testing rollback.
			if e := f.s.DB.QueryRowContext(ctx, "SELECT state='admitted' FROM functions_deliveries WHERE trigger_id=$1 AND event_id=$2 FOR UPDATE", keep, event).Scan(&visible); e != nil || visible != admitted {
				t.Fatal("delivery state", e)
			}
		}
		count := 0
		if admitted {
			count = 1
		}
		var ok bool
		e := f.s.DB.QueryRowContext(ctx, `SELECT (SELECT count(*) FROM functions_outbox)=1 AND
   (SELECT count(*) FROM functions_deliveries WHERE event_id=$1 AND trigger_id IN ($2,$3))=$4
   AND (SELECT count(*) FROM functions_executions)=$5 AND (SELECT count(*) FROM functions_jobs)=$5
   AND (SELECT count(*) FROM functions_reservations)=$5 AND NOT EXISTS(SELECT FROM functions_usage_records)
   AND (SELECT count(*) FROM functions_deliveries d JOIN functions_executions x ON x.id=d.execution_id
    JOIN functions_jobs j ON j.execution_id=x.id JOIN functions_reservations r ON r.execution_id=x.id
    WHERE d.event_id=$1 AND d.trigger_id=$2 AND d.attempts=1 AND x.state='queued' AND j.state='queued' AND r.settled_at IS NULL)=$5`, event, keep, revoke, expected, count).Scan(&ok)
		if e != nil || !ok {
			t.Fatal("partial or duplicate graph", e)
		}
	}
	t.Run("dispatch", func(t *testing.T) {
		outboxAttempt(t, f, event, uuid.Nil, "precommit")
		check(t, false, false)
		outboxAttempt(t, f, event, uuid.Nil, "postcommit")
		check(t, true, false)
		outboxAttempt(t, f, event, uuid.Nil, "replay")
		check(t, true, false)
	})
	if t.Failed() {
		return
	}
	if _, e = f.s.UpdateTrigger(ctx, f.p, f.fid, revoke, uuid.New(), Update{ExpectedRevision: 1, Enabled: ptr(false)}); e != nil {
		t.Fatal(e)
	}
	pending := f.id("SELECT id FROM functions_deliveries WHERE trigger_id=$1", keep)
	skipped := f.id("SELECT id FROM functions_deliveries WHERE trigger_id=$1", revoke)
	t.Run("simulated-admission", func(t *testing.T) {
		outboxAttempt(t, f, event, pending, "precommit")
		check(t, true, false)
		outboxAttempt(t, f, event, pending, "postcommit")
		check(t, true, true)
		outboxAttempt(t, f, event, pending, "replay")
		outboxAttempt(t, f, event, skipped, "replay")
		check(t, true, true)
		var ok bool
		if e := f.s.DB.QueryRowContext(ctx, "SELECT state='skipped' AND execution_id IS NULL FROM functions_deliveries WHERE id=$1", skipped).Scan(&ok); e != nil || !ok {
			t.Fatal("disabled trigger resurrected", e)
		}
	})
}
