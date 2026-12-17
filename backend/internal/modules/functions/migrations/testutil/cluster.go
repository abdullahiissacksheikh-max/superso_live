// Package testutil provides self-owned disposable PostgreSQL fixtures.
package testutil

import (
	"bytes"
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"net/url"
	"os"
	"os/exec"
	"os/user"
	"path/filepath"
	"strconv"
	"strings"
	"superso.io/core/internal/database"
	"syscall"
	"testing"
	"time"
)

const fixturePostgresBin = "/opt/homebrew/Cellar/postgresql@16/16.13/bin"
const fixtureMarker = ".functions-fixture-owner.json"

// New never reads environment database URLs or binds a TCP socket.
// Its historical signature remains unchanged. It has no implicit ledger/env option.
func New(t *testing.T) (*database.DB, string) { t.Helper(); return newCluster(t, "", false) }

// NewWithLedger is an explicit controlled-fixture option. The caller supplies a
// canonical, private, owned0700 directory, preferably unique to this one fixture.
// Empty string explicitly disables the ledger, equivalent to New(t).
// It records no DSN/password and never discovers clusters through /tmp inventory.
// The second return is still the private socket directory, not a cleanup handle.
func NewWithLedger(t *testing.T, ledgerDirectory string) (*database.DB, string) {
	t.Helper()
	return newCluster(t, ledgerDirectory, ledgerDirectory != "")
}

func newCluster(t *testing.T, ledgerDirectory string, strict bool) (*database.DB, string) {
	t.Helper()
	if !processInspectionSupported() {
		if strict {
			t.Fatal("owned PostgreSQL process inspection unsupported")
		}
		t.Skip("owned PostgreSQL process inspection unsupported; no cluster started")
	}
	for _, entry := range os.Environ() {
		name, _, _ := strings.Cut(entry, "=")
		if strings.HasPrefix(strings.ToUpper(name), "PG") {
			t.Setenv(name, "")
		}
	}
	tools := map[string]string{}
	selectedTools := []string{"initdb", "pg_ctl", "pg_dump", "psql", "createdb"}
	if strict {
		selectedTools = append(selectedTools, "postgres")
	}
	for _, tool := range selectedTools {
		selected := tool
		if strict {
			selected = filepath.Join(controlledPostgresBin(), tool)
		}
		if _, err := exec.LookPath(selected); err != nil {
			if strict {
				t.Fatalf("pinned disposable PostgreSQL prerequisite missing: %s", tool)
			}
			t.Skipf("disposable PostgreSQL prerequisite missing: %s", tool)
		}
		tools[tool] = selected
	}
	if strict {
		if _, err := ownedDirectory(ledgerDirectory, true); err != nil {
			t.Fatalf("private fixture ledger: %v", err)
		}
		// No cluster directory or daemon exists until every selected tool has
		// identified itself as the exact accepted PostgreSQL patch release.
		if err := verifyFixtureToolVersions(tools, func(path string) ([]byte, error) {
			return boundedFixtureCommand(2*time.Second, path, "--version")
		}); err != nil {
			t.Fatal("pinned PostgreSQL version preflight denied")
		}
	}
	dir, err := os.MkdirTemp("/tmp", "sfn-pg-")
	if err != nil {
		t.Fatal(err)
	}
	// Canonicalize only the just-created owned path (/tmp can be a system alias).
	dir, err = filepath.EvalSymlinks(dir)
	if err != nil {
		t.Fatal(err)
	}
	parent, err := ownedDirectory(dir, true)
	if err != nil {
		t.Fatal(err)
	}
	var fixture *ownedCluster
	attempted := false
	// Registered before initdb/start. Uncertain stop never authorizes removal.
	t.Cleanup(func() {
		if fixture == nil {
			if current, e := ownedDirectory(dir, true); e == nil && current == parent {
				if e = os.RemoveAll(dir); e != nil {
					t.Errorf("private fixture allocation cleanup: %v", e)
				}
			} else {
				t.Errorf("private fixture allocation ownership changed; preserved")
			}
			return
		}
		err := fixture.cleanup(attempted, func() error {
			// pg_ctl timeout does not prove the daemon stopped. Any error preserves it.
			_, e := boundedFixtureCommand(12*time.Second, tools["pg_ctl"], "-D", fixture.record.Data.Path, "-m", "fast", "-w", "-t", "10", "stop")
			return e
		})
		if err != nil {
			t.Errorf("private PostgreSQL preserved for owned recovery: %v", err)
		}
	})
	fixture, err = prepareOwnedCluster(dir, ledgerDirectory, strict)
	if err != nil {
		t.Fatal(err)
	}
	selected, err := exec.LookPath(tools["pg_ctl"])
	if err != nil {
		t.Fatal(err)
	}
	selected, err = filepath.EvalSymlinks(selected)
	if err != nil {
		t.Fatal(err)
	}
	fixture.expectedExecutable = filepath.Join(filepath.Dir(selected), "postgres")
	run := func(tool string, args ...string) {
		t.Helper()
		if out, e := Command(tools[tool], args...).CombinedOutput(); e != nil {
			t.Fatalf("%s: %v: %s", tool, e, out)
		}
	}
	run("initdb", "-D", fixture.record.Data.Path, "--auth=trust", "--no-locale", "--encoding=UTF8")
	if err = fixture.append("start_attempt"); err != nil {
		t.Fatal(err)
	}
	attempted = true
	run("pg_ctl", "-D", fixture.record.Data.Path, "-l", filepath.Join(dir, "postgres.log"), "-o", "-F -c listen_addresses='' -k "+fixture.record.Socket.Path, "-w", "start")
	if fixture.started, err = fixture.confirmPostmaster(); err != nil {
		t.Fatal("owned postmaster identity unavailable; preserved")
	}
	if err = fixture.append("started"); err != nil {
		t.Fatal(err)
	}
	account, err := user.Current()
	if err != nil {
		t.Fatal(err)
	}
	dsn := "postgresql:///postgres?" + url.Values{"host": {fixture.record.Socket.Path}, "port": {"5432"}, "sslmode": {"disable"}, "user": {account.Username}, "password": {"functions-disposable-trust-fixture"}}.Encode()
	db, err := database.Connect(dsn)
	if err != nil {
		t.Fatal(err)
	}
	// Runs first, before the previously registered stop/removal cleanup.
	t.Cleanup(func() { db.Close() })
	return db, fixture.record.Socket.Path
}

type fixturePath struct {
	Path   string `json:"path"`
	UID    uint32 `json:"uid"`
	Device uint64 `json:"device"`
	Inode  uint64 `json:"inode"`
	Mode   uint32 `json:"mode"`
}
type clusterIdentity struct {
	Schema          string       `json:"schema"`
	Nonce           string       `json:"nonce"`
	Parent          fixturePath  `json:"parent"`
	Data            fixturePath  `json:"data"`
	Socket          fixturePath  `json:"socket"`
	LedgerDirectory *fixturePath `json:"ledger_directory,omitempty"`
	LedgerPath      string       `json:"ledger_path,omitempty"`
	PostgresBin     string       `json:"postgres_bin,omitempty"`
}
type clusterEvent struct {
	Sequence       int                `json:"sequence"`
	State          string             `json:"state"`
	PreviousSHA256 string             `json:"previous_sha256"`
	Cluster        clusterIdentity    `json:"cluster"`
	Postmaster     *postmasterReceipt `json:"postmaster,omitempty"`
}
type ownedCluster struct {
	record             clusterIdentity
	marker             []byte
	ledger             *os.File
	ledgerInfo         os.FileInfo
	sequence           int
	previous           string
	ledgerContent      []byte
	expectedExecutable string
	inspect            func(int, string) (processObservation, error)
	started            *postmasterReceipt
}

func ownedDirectory(path string, canonical bool) (fixturePath, error) {
	var value fixturePath
	if !filepath.IsAbs(path) || filepath.Clean(path) != path || path == string(filepath.Separator) {
		return value, errors.New("noncanonical fixture directory")
	}
	if canonical {
		// Reject aliases outer-to-inner before traversing a caller-supplied parent.
		var chain []string
		for part := path; ; part = filepath.Dir(part) {
			chain = append(chain, part)
			if part == string(filepath.Separator) {
				break
			}
		}
		for i := len(chain) - 1; i >= 0; i-- {
			entry, err := os.Lstat(chain[i])
			if err != nil || !entry.IsDir() || entry.Mode()&os.ModeSymlink != 0 {
				return value, errors.New("fixture directory alias")
			}
		}
	}
	info, err := os.Lstat(path)
	if err != nil {
		return value, err
	}
	st, ok := info.Sys().(*syscall.Stat_t)
	if !ok || !info.IsDir() || info.Mode().Perm() != 0700 || info.Mode()&(os.ModeSymlink|os.ModeSetuid|os.ModeSetgid|os.ModeSticky) != 0 || int(st.Uid) != os.Geteuid() {
		return value, errors.New("fixture directory not private owned0700")
	}
	// #nosec G115 -- device identity bits, or OS pid and fixed buffer length in a test helper
	return fixturePath{path, st.Uid, uint64(st.Dev), uint64(st.Ino), uint32(info.Mode().Perm())}, nil
}

func exclusiveFixtureFile(path string, raw []byte) error {
	fd, err := syscall.Open(path, syscall.O_WRONLY|syscall.O_CREAT|syscall.O_EXCL|syscall.O_NOFOLLOW|syscall.O_CLOEXEC, 0600)
	if err != nil {
		return err
	}
	f := os.NewFile(uintptr(fd), path)
	defer f.Close()
	if n, e := f.Write(raw); e != nil {
		return e
	} else if n != len(raw) {
		return io.ErrShortWrite
	}
	return f.Sync()
}
func syncFixtureDirectory(path string) error {
	// #nosec G304 -- test-fixture path created by the helper itself
	f, err := os.Open(path)
	if err != nil {
		return err
	}
	defer f.Close()
	return f.Sync()
}

// prepareOwnedCluster performs filesystem-only setup. It never starts a child.
func prepareOwnedCluster(dir, ledgerDirectory string, strict bool) (*ownedCluster, error) {
	f := &ownedCluster{expectedExecutable: filepath.Join(fixturePostgresBin, "postgres"), inspect: inspectExactPostmasterProcess}
	parent, err := ownedDirectory(dir, true)
	if err != nil {
		return nil, err
	}
	f.record = clusterIdentity{Schema: "functions-private-pg-fixture/1", Parent: parent}
	random := make([]byte, 16)
	if _, err = rand.Read(random); err != nil {
		return nil, err
	}
	f.record.Nonce = hex.EncodeToString(random)
	for _, path := range []string{filepath.Join(dir, "data"), filepath.Join(dir, "socket")} {
		if err = os.Mkdir(path, 0700); err != nil {
			return nil, err
		}
	}
	if f.record.Data, err = ownedDirectory(filepath.Join(dir, "data"), true); err != nil {
		return nil, err
	}
	if f.record.Socket, err = ownedDirectory(filepath.Join(dir, "socket"), true); err != nil {
		return nil, err
	}
	if strict {
		if ledgerDirectory == dir || strings.HasPrefix(ledgerDirectory, dir+string(filepath.Separator)) {
			return nil, errors.New("ledger must survive outside cluster parent")
		}
		ledger, e := ownedDirectory(ledgerDirectory, true)
		if e != nil {
			return nil, e
		}
		f.record.LedgerDirectory = &ledger
		f.record.LedgerPath = filepath.Join(ledgerDirectory, "cluster-"+f.record.Nonce+".jsonl")
		f.record.PostgresBin = controlledPostgresBin()
	}
	f.marker, err = json.Marshal(f.record)
	if err != nil {
		return nil, err
	}
	if len(f.marker) > 4096 {
		return nil, errors.New("fixture marker byte limit")
	}
	if err = exclusiveFixtureFile(filepath.Join(dir, fixtureMarker), f.marker); err != nil {
		return nil, err
	}
	if err = syncFixtureDirectory(dir); err != nil {
		return nil, err
	}
	if strict {
		fd, e := syscall.Open(f.record.LedgerPath, syscall.O_WRONLY|syscall.O_APPEND|syscall.O_CREAT|syscall.O_EXCL|syscall.O_NOFOLLOW|syscall.O_CLOEXEC, 0600)
		if e != nil {
			return nil, e
		}
		f.ledger = os.NewFile(uintptr(fd), f.record.LedgerPath)
		f.ledgerInfo, err = f.ledger.Stat()
		if err == nil {
			err = f.append("created")
		}
		if err == nil {
			err = syncFixtureDirectory(ledgerDirectory)
		}
		if err != nil {
			f.ledger.Close()
			return nil, err
		}
	}
	return f, nil
}

func (f *ownedCluster) append(state string) error {
	if f.ledger == nil {
		return nil
	}
	directory, err := ownedDirectory(f.record.LedgerDirectory.Path, true)
	if err != nil || directory != *f.record.LedgerDirectory {
		return errors.New("ledger directory ownership changed")
	}
	current, err := os.Lstat(f.record.LedgerPath)
	if err != nil || !os.SameFile(current, f.ledgerInfo) || !current.Mode().IsRegular() || current.Mode().Perm() != 0600 || current.Size() != int64(len(f.ledgerContent)) || current.Size() > 16384 || f.sequence >= 8 {
		return errors.New("ledger identity/bound changed")
	}
	st, ok := current.Sys().(*syscall.Stat_t)
	if !ok || int(st.Uid) != os.Geteuid() || st.Nlink != 1 {
		return errors.New("ledger ownership changed")
	}
	switch state {
	case "created", "start_attempt", "started", "ownership_uncertain", "process_uncertain", "stop_validated", "stop_uncertain", "pid_state_uncertain", "cleanup_confirmed", "remove_uncertain", "removed":
	default:
		return errors.New("unknown fixture ledger state")
	}
	// The record is append-only; reject replacement/truncation/content changes.
	prior, e := readFixtureRegular(f.record.LedgerPath, 16384)
	if e != nil || !bytes.Equal(prior, f.ledgerContent) {
		return errors.New("fixture ledger content changed")
	}
	raw, err := json.Marshal(clusterEvent{Sequence: f.sequence, State: state, PreviousSHA256: f.previous, Cluster: f.record, Postmaster: f.started})
	if err != nil {
		return err
	}
	raw = append(raw, '\n')
	if len(f.ledgerContent)+len(raw) > 16384 {
		return errors.New("fixture ledger byte limit")
	}
	if n, e := f.ledger.Write(raw); e != nil {
		return e
	} else if n != len(raw) {
		return io.ErrShortWrite
	}
	if err = f.ledger.Sync(); err != nil {
		return err
	}
	sum := sha256.Sum256(raw)
	f.previous = hex.EncodeToString(sum[:])
	f.sequence++
	f.ledgerContent = append(f.ledgerContent, raw...)
	return nil
}

func (f *ownedCluster) verify() error {
	for _, expected := range []fixturePath{f.record.Parent, f.record.Data, f.record.Socket} {
		current, err := ownedDirectory(expected.Path, true)
		if err != nil || current != expected {
			return errors.New("fixture directory identity changed")
		}
	}
	raw, err := readFixtureRegular(filepath.Join(f.record.Parent.Path, fixtureMarker), 4096)
	if err != nil || !bytes.Equal(raw, f.marker) {
		return errors.New("fixture nonce marker changed")
	}
	return nil
}

func readFixtureRegular(path string, limit int64) ([]byte, error) {
	fd, err := syscall.Open(path, syscall.O_RDONLY|syscall.O_NOFOLLOW|syscall.O_NONBLOCK|syscall.O_CLOEXEC, 0)
	if err != nil {
		return nil, err
	}
	file := os.NewFile(uintptr(fd), path)
	defer file.Close()
	info, err := file.Stat()
	if err != nil {
		return nil, err
	}
	st, ok := info.Sys().(*syscall.Stat_t)
	if !ok || !info.Mode().IsRegular() || info.Mode().Perm() != 0600 || int(st.Uid) != os.Geteuid() || st.Nlink != 1 || info.Size() > limit {
		return nil, errors.New("fixture file ownership/bound changed")
	}
	raw, err := io.ReadAll(io.LimitReader(file, limit+1))
	if err != nil || int64(len(raw)) != info.Size() {
		return nil, errors.New("fixture file changed during read")
	}
	after, err := file.Stat()
	current, pathErr := os.Lstat(path)
	if err != nil || pathErr != nil || !os.SameFile(info, after) || !os.SameFile(info, current) || after.Size() != info.Size() || !after.ModTime().Equal(info.ModTime()) {
		return nil, errors.New("fixture file changed during read")
	}
	return raw, nil
}

// PG16.13 source contract: src/include/utils/pidfile.h. Partial startup,
// malformed/foreign bindings, or unknown process inspection always preserve.
type postmasterReceipt struct {
	PID                  int         `json:"pid"`
	StartUnix            int64       `json:"start_unix"`
	ProcessStartUnix     int64       `json:"process_start_unix,omitempty"`
	ProcessBirthIdentity string      `json:"process_birth_identity"`
	PIDFile              fixturePath `json:"pid_file"`
}
type processObservation struct {
	PID           int
	UID           uint32
	Executable    string
	StartUnix     int64
	BirthIdentity string
	Arguments     []string
}

func parsePostmasterPID(raw []byte, record clusterIdentity) (int, int64, error) {
	if len(raw) == 0 || len(raw) > 4096 || !bytes.HasSuffix(raw, []byte("\n")) || bytes.ContainsAny(raw, "\x00\r") {
		return 0, 0, errors.New("postmaster PID shape")
	}
	lines := strings.Split(strings.TrimSuffix(string(raw), "\n"), "\n")
	if len(lines) != 8 {
		return 0, 0, errors.New("incomplete postmaster PID")
	}
	pid, e := strconv.Atoi(lines[0])
	start, se := strconv.ParseInt(lines[2], 10, 64)
	if e != nil || se != nil || pid <= 1 || int64(pid) > 2147483647 || start <= 0 || strconv.Itoa(pid) != lines[0] || strconv.FormatInt(start, 10) != lines[2] {
		return 0, 0, errors.New("postmaster PID numeric fields")
	}
	if lines[1] != record.Data.Path || lines[3] != "5432" || lines[4] != record.Socket.Path || lines[5] != "" || strings.TrimSpace(lines[7]) != "ready" {
		return 0, 0, errors.New("postmaster PID scope")
	}
	return pid, start, nil
}

func pidFileIdentity(path string) (fixturePath, error) {
	var result fixturePath
	info, err := os.Lstat(path)
	if err != nil {
		return result, err
	}
	st, ok := info.Sys().(*syscall.Stat_t)
	if !ok || !info.Mode().IsRegular() || info.Mode().Perm() != 0600 || int(st.Uid) != os.Geteuid() || st.Nlink != 1 || info.Size() > 4096 {
		return result, errors.New("postmaster PID file ownership")
	}
	// #nosec G115 -- device identity bits, or OS pid and fixed buffer length in a test helper
	return fixturePath{path, st.Uid, uint64(st.Dev), uint64(st.Ino), uint32(info.Mode().Perm())}, nil
}

func (f *ownedCluster) confirmPostmaster() (*postmasterReceipt, error) {
	if err := f.verify(); err != nil {
		return nil, err
	}
	path := filepath.Join(f.record.Data.Path, "postmaster.pid")
	identity, err := pidFileIdentity(path)
	if err != nil {
		return nil, errors.New("postmaster PID unavailable")
	}
	raw, err := readFixtureRegular(path, 4096)
	if err != nil {
		return nil, errors.New("postmaster PID unreadable")
	}
	pid, start, err := parsePostmasterPID(raw, f.record)
	if err != nil {
		return nil, err
	}
	if f.started != nil && (f.started.PID != pid || f.started.StartUnix != start || f.started.PIDFile != identity) {
		return nil, errors.New("postmaster start receipt changed")
	}
	if f.inspect == nil {
		return nil, errors.New("postmaster inspector missing")
	}
	observed, err := f.inspect(pid, f.expectedExecutable)
	if err != nil || observed.PID != pid || observed.UID != f.record.Parent.UID || observed.Executable != f.expectedExecutable || observed.BirthIdentity == "" {
		return nil, errors.New("postmaster process identity mismatch")
	}
	expected := []string{f.expectedExecutable, "-D", f.record.Data.Path, "-F", "-c", "listen_addresses=", "-k", f.record.Socket.Path}
	if len(observed.Arguments) != len(expected) {
		return nil, errors.New("postmaster arguments mismatch")
	}
	for i := range expected {
		if observed.Arguments[i] != expected[i] {
			return nil, errors.New("postmaster arguments mismatch")
		}
	}
	after, err := readFixtureRegular(path, 4096)
	afterIdentity, identityErr := pidFileIdentity(path)
	if err != nil || identityErr != nil || identity != afterIdentity || !bytes.Equal(raw, after) {
		return nil, errors.New("postmaster PID substituted during inspection")
	}
	// OS birth and PG initialization epoch are different clocks/instants.
	// Pin each independently; no equality or skew window is inferred.
	second, secondErr := f.inspect(pid, f.expectedExecutable)
	if secondErr != nil || !sameProcessObservation(observed, second) {
		return nil, errors.New("postmaster observations unstable")
	}
	if f.started != nil && (observed.StartUnix != f.started.ProcessStartUnix || observed.BirthIdentity != f.started.ProcessBirthIdentity) {
		return nil, errors.New("postmaster process start changed")
	}
	finalRaw, finalErr := readFixtureRegular(path, 4096)
	finalIdentity, finalIdentityErr := pidFileIdentity(path)
	if finalErr != nil || finalIdentityErr != nil || finalIdentity != identity || !bytes.Equal(finalRaw, raw) {
		return nil, errors.New("postmaster PID changed after stable observations")
	}
	return &postmasterReceipt{PID: pid, StartUnix: start, ProcessStartUnix: observed.StartUnix, ProcessBirthIdentity: observed.BirthIdentity, PIDFile: identity}, nil
}

func sameProcessObservation(a, b processObservation) bool {
	if a.PID != b.PID || a.UID != b.UID || a.Executable != b.Executable || a.StartUnix != b.StartUnix || a.BirthIdentity != b.BirthIdentity || len(a.Arguments) != len(b.Arguments) {
		return false
	}
	for i := range a.Arguments {
		if a.Arguments[i] != b.Arguments[i] {
			return false
		}
	}
	return true
}

// boundedFixtureCommand never returns/logs arbitrary child output on error.
// Killing an owned inspection/pg_ctl subprocess is not proof of server teardown.
type fixtureOutput struct{ raw []byte }

func (w *fixtureOutput) Write(p []byte) (int, error) {
	if len(w.raw)+len(p) > 4096 {
		return 0, errors.New("fixture subprocess output limit")
	}
	w.raw = append(w.raw, p...)
	return len(p), nil
}
func boundedFixtureCommand(timeout time.Duration, name string, args ...string) ([]byte, error) {
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()
	base := Command(name, args...)
	// #nosec G204 -- test-fixture helper with fixed tool names; not linked into production
	cmd := exec.CommandContext(ctx, base.Path, base.Args[1:]...)
	cmd.Env = base.Env
	cmd.WaitDelay = time.Second
	var out, errOut fixtureOutput
	cmd.Stdout = &out
	cmd.Stderr = &errOut
	if err := cmd.Run(); err != nil || len(errOut.raw) != 0 || ctx.Err() != nil {
		return nil, errors.New("bounded fixture subprocess unavailable")
	}
	return out.raw, nil
}

func parsePSIdentity(raw []byte, pid int) (uint32, int64, error) {
	fields := strings.Fields(string(raw))
	if len(raw) > 4096 || len(fields) != 7 || !bytes.HasSuffix(raw, []byte("\n")) || bytes.Count(raw, []byte("\n")) != 1 || bytes.ContainsAny(raw, "\x00\r") {
		return 0, 0, errors.New("exact PID metadata shape")
	}
	got, e := strconv.Atoi(fields[0])
	uid, ue := strconv.ParseUint(fields[1], 10, 32)
	when, te := time.ParseInLocation(time.ANSIC, strings.Join(fields[2:], " "), time.UTC)
	if e != nil || ue != nil || te != nil || got != pid || when.Unix() <= 0 {
		return 0, 0, errors.New("exact PID metadata mismatch")
	}
	return uint32(uid), when.Unix(), nil
}

func inspectExactPostmasterProcess(pid int, expectedExecutable string) (processObservation, error) {
	return inspectPlatformPostmaster(pid, expectedExecutable)
}
func observeExactPostmasterProcess(pid int, expectedExecutable string, ps func(int, bool) ([]byte, error), executablePath func(int) (string, error)) (processObservation, error) {
	var result processObservation
	if pid <= 1 || expectedExecutable == "" {
		return result, errors.New("invalid postmaster inspection")
	}
	// UID first. Never fetch argv/environment for another owner or executable.
	metadata, err := ps(pid, false)
	if err != nil {
		return result, err
	}
	uid, start, err := parsePSIdentity(metadata, pid)
	if err != nil || int(uid) != os.Geteuid() {
		return result, errors.New("postmaster process owner mismatch")
	}
	executable, err := executablePath(pid)
	if err != nil || executable != expectedExecutable {
		return result, errors.New("postmaster kernel executable mismatch")
	}
	args, err := ps(pid, true)
	if err != nil || !bytes.HasSuffix(args, []byte("\n")) || bytes.ContainsAny(args, "\x00\r\\") || bytes.Count(args, []byte("\n")) != 1 {
		return result, errors.New("postmaster argv unavailable")
	}
	// Fixed fixture paths/options contain no whitespace. No general shell parser,
	// command execution, ps environment option, or argv persistence is used.
	argv := strings.Fields(strings.TrimSuffix(string(args), "\n"))
	metadataAfter, err := ps(pid, false)
	executableAfter, pathErr := executablePath(pid)
	if err != nil || pathErr != nil || !bytes.Equal(metadata, metadataAfter) || executableAfter != executable {
		return result, errors.New("postmaster inspection changed")
	}
	return processObservation{PID: pid, UID: uid, Executable: executable, StartUnix: start, BirthIdentity: "darwin-ps-seconds:" + strconv.FormatInt(start, 10), Arguments: argv}, nil
}

func boundedPS(pid int, arguments bool) ([]byte, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	fields := "pid=,uid=,lstart="
	if arguments {
		fields = "command="
	}
	// #nosec G204 -- test-fixture helper with fixed tool names; not linked into production
	cmd := exec.CommandContext(ctx, "/bin/ps", "-ww", "-p", strconv.Itoa(pid), "-o", fields)
	cmd.Env = []string{"PATH=/usr/bin:/bin", "LC_ALL=C", "TZ=UTC", "HOME=" + os.Getenv("HOME")}
	cmd.WaitDelay = time.Second
	var out, errOut fixtureOutput
	cmd.Stdout = &out
	cmd.Stderr = &errOut
	if err := cmd.Run(); err != nil || len(errOut.raw) != 0 || ctx.Err() != nil {
		return nil, errors.New("exact PID observation unavailable")
	}
	return out.raw, nil
}

// cleanup never guesses a PID or scans for clusters. Any uncertainty preserves
// this exact parent for recovery, and the external ledger remains available.
func (f *ownedCluster) cleanup(attempted bool, stop func() error) (err error) {
	if f.ledger != nil {
		defer f.ledger.Close()
	}
	if err = f.verify(); err != nil {
		_ = f.append("ownership_uncertain")
		return err
	}
	if attempted {
		if receipt, e := f.confirmPostmaster(); e != nil {
			_ = f.append("process_uncertain")
			return e
		} else {
			f.started = receipt
		}
		if err = f.append("stop_validated"); err != nil {
			return err
		}
		if err = stop(); err != nil {
			_ = f.append("stop_uncertain")
			return err
		}
	}
	if _, e := os.Lstat(filepath.Join(f.record.Data.Path, "postmaster.pid")); !os.IsNotExist(e) {
		_ = f.append("pid_state_uncertain")
		return errors.New("postmaster state uncertain; preserved")
	}
	// Recheck after external stop before allowing irreversible directory removal.
	if err = f.verify(); err != nil {
		_ = f.append("ownership_uncertain")
		return err
	}
	if err = f.append("cleanup_confirmed"); err != nil {
		return err
	}
	if err = os.RemoveAll(f.record.Parent.Path); err != nil {
		_ = f.append("remove_uncertain")
		return err
	}
	return f.append("removed")
}

// Command removes inherited PostgreSQL connection configuration so a test cannot
// select a credential profile, service, host, port or startup options by accident.
// Callers must explicitly supply the private socket and database arguments.
func Command(name string, args ...string) *exec.Cmd {
	// psql startup files may contain connection or shell commands. Never load them.
	if filepath.Base(name) == "psql" {
		args = append([]string{"-X", "--no-password"}, args...)
	}
	// #nosec G204 -- test-fixture helper with fixed tool names; not linked into production
	cmd := exec.Command(name, args...)
	for _, entry := range os.Environ() {
		name, _, _ := strings.Cut(entry, "=")
		if !strings.HasPrefix(strings.ToUpper(name), "PG") && !strings.EqualFold(name, "LC_ALL") {
			cmd.Env = append(cmd.Env, entry)
		}
	}
	// Match the canonical local harness. An unset/invalid inherited locale can
	// make macOS libc initialize threads during private postmaster startup.
	// This pins only the owned child, never the user's shell configuration.
	cmd.Env = append(cmd.Env, "LC_ALL=C")
	// Disable libpq default-passfile lookup with explicit noncredential fixture text.
	cmd.Env = append(cmd.Env, "PGPASSWORD=functions-disposable-trust-fixture", "PGPASSFILE=/dev/null")
	return cmd
}
