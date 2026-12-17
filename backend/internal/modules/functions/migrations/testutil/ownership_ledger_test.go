package testutil

// AUTHORED ONLY. These cases use synthetic filesystem data and memory stop
// callbacks. They never call New/NewWithLedger, Command.Run, PG, SQL or providers.
import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"syscall"
	"testing"
	"time"
)

func syntheticOwnedCluster(t *testing.T, ledger bool) (*ownedCluster, string) {
	t.Helper()
	root, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	dir := filepath.Join(root, "cluster")
	if err = os.Mkdir(dir, 0700); err != nil {
		t.Fatal(err)
	}
	ledgerDirectory := ""
	if ledger {
		ledgerDirectory = filepath.Join(root, "ledger")
		if err = os.Mkdir(ledgerDirectory, 0700); err != nil {
			t.Fatal(err)
		}
	}
	f, err := prepareOwnedCluster(dir, ledgerDirectory, ledger)
	if err != nil {
		t.Fatal(err)
	}
	if f.ledger != nil {
		t.Cleanup(func() { _ = f.ledger.Close() })
	}
	return f, root
}

func TestFixtureOwnershipLedgerDurableIdentityAndStartAttempt(t *testing.T) {
	f, _ := syntheticOwnedCluster(t, true)
	if err := f.append("start_attempt"); err != nil {
		t.Fatal(err)
	}
	raw, err := os.ReadFile(f.record.LedgerPath)
	if err != nil {
		t.Fatal(err)
	}
	lines := bytes.Split(bytes.TrimSuffix(raw, []byte("\n")), []byte("\n"))
	if len(lines) != 2 {
		t.Fatalf("events %d", len(lines))
	}
	var first, second clusterEvent
	if json.Unmarshal(lines[0], &first) != nil || json.Unmarshal(lines[1], &second) != nil {
		t.Fatal("event shape")
	}
	sum := sha256.Sum256(append(append([]byte{}, lines[0]...), '\n'))
	if first.Sequence != 0 || first.State != "created" || first.PreviousSHA256 != "" || second.Sequence != 1 || second.State != "start_attempt" || second.PreviousSHA256 != hex.EncodeToString(sum[:]) {
		t.Fatal("durable event order/binding")
	}
	if first.Cluster.Nonce == "" || !reflect.DeepEqual(first.Cluster, second.Cluster) || first.Cluster.PostgresBin != controlledPostgresBin() {
		t.Fatal("identity changed")
	}
	if err = f.verify(); err != nil {
		t.Fatal(err)
	}
	for _, forbidden := range []string{"password", "postgresql://", "dsn", "pgpassword"} {
		if strings.Contains(strings.ToLower(string(raw)), forbidden) {
			t.Fatal("credential/DSN in ledger")
		}
	}
	for _, p := range []string{f.record.LedgerPath, filepath.Join(f.record.Parent.Path, fixtureMarker)} {
		info, e := os.Stat(p)
		if e != nil || info.Mode().Perm() != 0600 {
			t.Fatal("private record mode", e)
		}
	}
}

func TestFixtureOwnershipLedgerRejectsUnsafeLedgerDirectory(t *testing.T) {
	root, e := filepath.EvalSymlinks(t.TempDir())
	if e != nil {
		t.Fatal(e)
	}
	for _, kind := range []string{"relative", "public", "alias", "nested"} {
		t.Run(kind, func(t *testing.T) {
			dir := filepath.Join(root, kind)
			if e = os.Mkdir(dir, 0700); e != nil {
				t.Fatal(e)
			}
			ledger := filepath.Join(root, kind+"-ledger")
			if e = os.Mkdir(ledger, 0700); e != nil {
				t.Fatal(e)
			}
			switch kind {
			case "relative":
				ledger = "relative-path"
			case "public":
				if e = os.Chmod(ledger, 0755); e != nil {
					t.Fatal(e)
				}
			case "alias":
				alias := ledger + "-alias"
				if e = os.Symlink(ledger, alias); e != nil {
					t.Fatal(e)
				}
				ledger = alias
			case "nested":
				ledger = filepath.Join(dir, "inside")
				if e = os.Mkdir(ledger, 0700); e != nil {
					t.Fatal(e)
				}
			}
			if _, e = prepareOwnedCluster(dir, ledger, true); e == nil {
				t.Fatal("unsafe ledger accepted")
			}
		})
	}
}

func TestFixtureOwnershipLedgerNoStartCleanupRemovesOnlyOwnedCluster(t *testing.T) {
	f, root := syntheticOwnedCluster(t, true)
	unrelated := filepath.Join(root, "unrelated")
	if e := os.WriteFile(unrelated, []byte("keep"), 0600); e != nil {
		t.Fatal(e)
	}
	if e := f.cleanup(false, func() error { t.Fatal("stop called without start attempt"); return nil }); e != nil {
		t.Fatal(e)
	}
	if _, e := os.Stat(f.record.Parent.Path); !os.IsNotExist(e) {
		t.Fatal("owned parent not removed", e)
	}
	if raw, e := os.ReadFile(unrelated); e != nil || string(raw) != "keep" {
		t.Fatal("unrelated changed", e)
	}
	if raw, e := os.ReadFile(f.record.LedgerPath); e != nil || !bytes.Contains(raw, []byte(`"state":"removed"`)) {
		t.Fatal("external recovery ledger removed", e)
	}
}

func TestFixtureOwnershipLedgerUncertainStopPreservesEverything(t *testing.T) {
	f, _ := syntheticOwnedCluster(t, true)
	syntheticStartedPostmaster(t, f)
	if e := f.append("start_attempt"); e != nil {
		t.Fatal(e)
	}
	calls := 0
	if e := f.cleanup(true, func() error { calls++; return errors.New("synthetic uncertain stop") }); e == nil || calls != 1 {
		t.Fatal("uncertain stop accepted", e, calls)
	}
	if e := f.verify(); e != nil {
		t.Fatal("uncertain cluster removed", e)
	}
	raw, e := os.ReadFile(f.record.LedgerPath)
	if e != nil || !bytes.Contains(raw, []byte(`"state":"stop_uncertain"`)) {
		t.Fatal("failure not preserved", e)
	}
}

func TestFixtureOwnershipLedgerConfirmedStopAllowsOwnedRemoval(t *testing.T) {
	f, _ := syntheticOwnedCluster(t, true)
	syntheticStartedPostmaster(t, f)
	calls := 0
	if e := f.append("start_attempt"); e != nil {
		t.Fatal(e)
	}
	if e := f.cleanup(true, func() error { calls++; return os.Remove(filepath.Join(f.record.Data.Path, "postmaster.pid")) }); e != nil || calls != 1 {
		t.Fatal(e, calls)
	}
	if _, e := os.Stat(f.record.Parent.Path); !os.IsNotExist(e) {
		t.Fatal("owned parent remains", e)
	}
}

func TestFixtureOwnershipLedgerRemainingPIDFilePreventsRemoval(t *testing.T) {
	f, _ := syntheticOwnedCluster(t, true)
	// Valid synthetic receipt; stop intentionally leaves the synthetic PIDfile.
	syntheticStartedPostmaster(t, f)
	pid := filepath.Join(f.record.Data.Path, "postmaster.pid")
	calls := 0
	if e := f.cleanup(true, func() error { calls++; return nil }); e == nil {
		t.Fatal("uncertain PID state removed")
	}
	if _, e := os.Stat(pid); e != nil {
		t.Fatal("PID-state fixture removed", e)
	}
	if calls != 1 {
		t.Fatal("post-stop PID guard was not exercised", calls)
	}
}

func TestFixtureOwnershipLedgerChangedNoncePreventsStopAndRemoval(t *testing.T) {
	f, _ := syntheticOwnedCluster(t, true)
	if e := os.WriteFile(filepath.Join(f.record.Parent.Path, fixtureMarker), []byte("changed nonce"), 0600); e != nil {
		t.Fatal(e)
	}
	calls := 0
	if e := f.cleanup(true, func() error { calls++; return nil }); e == nil || calls != 0 {
		t.Fatal("wrong ownership acted upon", e, calls)
	}
	if _, e := os.Stat(f.record.Parent.Path); e != nil {
		t.Fatal("unverified parent removed", e)
	}
}

func TestFixtureOwnershipLedgerChangedDirectoryPreventsStop(t *testing.T) {
	f, _ := syntheticOwnedCluster(t, true)
	if e := os.Rename(f.record.Data.Path, f.record.Data.Path+"-original"); e != nil {
		t.Fatal(e)
	}
	if e := os.Mkdir(f.record.Data.Path, 0700); e != nil {
		t.Fatal(e)
	}
	calls := 0
	if e := f.cleanup(true, func() error { calls++; return nil }); e == nil || calls != 0 {
		t.Fatal("changed data directory accepted", e, calls)
	}
}

func TestFixtureOwnershipLedgerRejectsChangedLedgerBytes(t *testing.T) {
	f, _ := syntheticOwnedCluster(t, true)
	raw, e := os.ReadFile(f.record.LedgerPath)
	if e != nil {
		t.Fatal(e)
	}
	raw[0] = '['
	if e = os.WriteFile(f.record.LedgerPath, raw, 0600); e != nil {
		t.Fatal(e)
	}
	if e = f.append("start_attempt"); e == nil {
		t.Fatal("tampered ledger accepted")
	}
}

func TestFixtureOwnershipLedgerRejectsMarkerFIFOWithoutBlocking(t *testing.T) {
	f, _ := syntheticOwnedCluster(t, true)
	path := filepath.Join(f.record.Parent.Path, fixtureMarker)
	if e := os.Remove(path); e != nil {
		t.Fatal(e)
	}
	if e := syscall.Mkfifo(path, 0600); e != nil {
		t.Fatal(e)
	}
	if e := f.verify(); e == nil {
		t.Fatal("FIFO marker accepted")
	}
}

func TestFixtureOwnershipLedgerStateAndSizeBounds(t *testing.T) {
	f, _ := syntheticOwnedCluster(t, true)
	before, e := os.ReadFile(f.record.LedgerPath)
	if e != nil {
		t.Fatal(e)
	}
	if e = f.append(strings.Repeat("x", 20000)); e == nil {
		t.Fatal("unknown payload state accepted")
	}
	after, e := os.ReadFile(f.record.LedgerPath)
	if e != nil || !bytes.Equal(before, after) {
		t.Fatal("invalid state appended", e)
	}
	f.sequence = 8
	if e = f.append("start_attempt"); e == nil {
		t.Fatal("event count exceeded")
	}
}

func TestFixtureOwnershipLedgerDefaultWithoutLedgerStillCleans(t *testing.T) {
	f, _ := syntheticOwnedCluster(t, false)
	if f.ledger != nil || f.record.LedgerPath != "" || f.record.LedgerDirectory != nil {
		t.Fatal("default implicitly opts in")
	}
	if e := f.cleanup(false, func() error { t.Fatal("default starts no child in pure fixture"); return nil }); e != nil {
		t.Fatal(e)
	}
	if _, e := os.Stat(f.record.Parent.Path); !os.IsNotExist(e) {
		t.Fatal("default owned fixture remains", e)
	}
}

// PG01 additional synthetic helpers/cases. No actual PID/OS inspection is used.
func syntheticPIDBytes(f *ownedCluster) []byte {
	return []byte(fmt.Sprintf("4242\n%s\n1700000000\n5432\n%s\n\n0 0\nready   \n", f.record.Data.Path, f.record.Socket.Path))
}
func syntheticStartedPostmaster(t *testing.T, f *ownedCluster) {
	t.Helper()
	if e := os.WriteFile(filepath.Join(f.record.Data.Path, "postmaster.pid"), syntheticPIDBytes(f), 0600); e != nil {
		t.Fatal(e)
	}
	f.inspect = func(pid int, exe string) (processObservation, error) {
		return processObservation{pid, f.record.Parent.UID, exe, 1700000000, "synthetic-birth:1", []string{exe, "-D", f.record.Data.Path, "-F", "-c", "listen_addresses=", "-k", f.record.Socket.Path}}, nil
	}
}
func TestFixtureOwnershipLedgerPG01AbsentPIDNeverStops(t *testing.T) {
	f, _ := syntheticOwnedCluster(t, true)
	calls := 0
	f.inspect = func(int, string) (processObservation, error) {
		t.Fatal("absent PID inspected")
		return processObservation{}, nil
	}
	if e := f.cleanup(true, func() error { calls++; return nil }); e == nil || calls != 0 {
		t.Fatal("absent PID acted upon", e, calls)
	}
	if _, e := os.Stat(f.record.Parent.Path); e != nil {
		t.Fatal("uncertain parent removed", e)
	}
}
func TestFixtureOwnershipLedgerPG01MalformedOrForeignPIDNeverStops(t *testing.T) {
	for _, name := range []string{"negative", "zero", "foreign-data", "foreign-socket", "tcp", "port", "partial", "missing-LF", "start"} {
		t.Run(name, func(t *testing.T) {
			f, _ := syntheticOwnedCluster(t, true)
			raw := string(syntheticPIDBytes(f))
			switch name {
			case "negative":
				raw = strings.Replace(raw, "4242\n", "-4242\n", 1)
			case "zero":
				raw = strings.Replace(raw, "4242\n", "0\n", 1)
			case "foreign-data":
				raw = strings.Replace(raw, f.record.Data.Path, "/synthetic/foreign-data", 1)
			case "foreign-socket":
				raw = strings.Replace(raw, f.record.Socket.Path, "/synthetic/foreign-socket", 1)
			case "tcp":
				raw = strings.Replace(raw, "\n\n0 0", "\n127.0.0.1\n0 0", 1)
			case "port":
				raw = strings.Replace(raw, "5432\n", "5433\n", 1)
			case "partial":
				raw = strings.Join(strings.Split(raw, "\n")[:5], "\n") + "\n"
			case "missing-LF":
				raw = strings.TrimSuffix(raw, "\n")
			case "start":
				raw = strings.Replace(raw, "1700000000\n", "0\n", 1)
			}
			if e := os.WriteFile(filepath.Join(f.record.Data.Path, "postmaster.pid"), []byte(raw), 0600); e != nil {
				t.Fatal(e)
			}
			f.inspect = func(int, string) (processObservation, error) {
				t.Fatal("foreign malformed PID inspected")
				return processObservation{}, nil
			}
			calls := 0
			if e := f.cleanup(true, func() error { calls++; return nil }); e == nil || calls != 0 {
				t.Fatal("foreign PID acted upon", e, calls)
			}
		})
	}
}
func TestFixtureOwnershipLedgerPG01ForeignProcessNeverStops(t *testing.T) {
	for _, name := range []string{"uid", "executable", "PID", "start", "data-arg", "socket-arg", "extra-arg"} {
		t.Run(name, func(t *testing.T) {
			f, _ := syntheticOwnedCluster(t, true)
			syntheticStartedPostmaster(t, f)
			receipt, e := f.confirmPostmaster()
			if e != nil {
				t.Fatal(e)
			}
			f.started = receipt
			original := f.inspect
			f.inspect = func(pid int, exe string) (processObservation, error) {
				value, e := original(pid, exe)
				switch name {
				case "uid":
					value.UID++
				case "executable":
					value.Executable = "/synthetic/foreign-executable"
				case "PID":
					value.PID++
				case "start":
					value.StartUnix++
				case "data-arg":
					value.Arguments[2] = "/synthetic/foreign-data"
				case "socket-arg":
					value.Arguments[7] = "/synthetic/foreign-socket"
				case "extra-arg":
					value.Arguments = append(value.Arguments, "foreign")
				}
				return value, e
			}
			calls := 0
			if e := f.cleanup(true, func() error { calls++; return nil }); e == nil || calls != 0 {
				t.Fatal("foreign process acted upon", e, calls)
			}
		})
	}
}
func TestFixtureOwnershipLedgerPG01PIDSubstitutionNeverStops(t *testing.T) {
	f, _ := syntheticOwnedCluster(t, true)
	syntheticStartedPostmaster(t, f)
	original := f.inspect
	f.inspect = func(pid int, exe string) (processObservation, error) {
		path := filepath.Join(f.record.Data.Path, "postmaster.pid")
		if e := os.Rename(path, path+"-original"); e != nil {
			t.Fatal(e)
		}
		if e := os.WriteFile(path, syntheticPIDBytes(f), 0600); e != nil {
			t.Fatal(e)
		}
		return original(pid, exe)
	}
	calls := 0
	if e := f.cleanup(true, func() error { calls++; return nil }); e == nil || calls != 0 {
		t.Fatal("substituted PID acted upon", e, calls)
	}
}
func TestFixtureOwnershipLedgerPG01StartedReceiptMismatchNeverInspectsOrStops(t *testing.T) {
	f, _ := syntheticOwnedCluster(t, true)
	syntheticStartedPostmaster(t, f)
	receipt, e := f.confirmPostmaster()
	if e != nil {
		t.Fatal(e)
	}
	f.started = receipt
	raw := bytes.Replace(syntheticPIDBytes(f), []byte("4242\n"), []byte("4343\n"), 1)
	if e = os.WriteFile(filepath.Join(f.record.Data.Path, "postmaster.pid"), raw, 0600); e != nil {
		t.Fatal(e)
	}
	f.inspect = func(int, string) (processObservation, error) {
		t.Fatal("changed cached PID inspected")
		return processObservation{}, nil
	}
	calls := 0
	if e = f.cleanup(true, func() error { calls++; return nil }); e == nil || calls != 0 {
		t.Fatal("changed start receipt acted upon", e, calls)
	}
}
func TestFixtureOwnershipLedgerPG01PIDAliasOrFIFORejected(t *testing.T) {
	for _, name := range []string{"alias", "fifo", "hardlink"} {
		t.Run(name, func(t *testing.T) {
			f, _ := syntheticOwnedCluster(t, true)
			path := filepath.Join(f.record.Data.Path, "postmaster.pid")
			target := filepath.Join(f.record.Parent.Path, "synthetic-pid")
			if e := os.WriteFile(target, syntheticPIDBytes(f), 0600); e != nil {
				t.Fatal(e)
			}
			var e error
			switch name {
			case "alias":
				e = os.Symlink(target, path)
			case "fifo":
				e = syscall.Mkfifo(path, 0600)
			case "hardlink":
				e = os.Link(target, path)
			}
			if e != nil {
				t.Fatal(e)
			}
			f.inspect = func(int, string) (processObservation, error) {
				t.Fatal("invalid PID inode inspected")
				return processObservation{}, nil
			}
			calls := 0
			if e = f.cleanup(true, func() error { calls++; return nil }); e == nil || calls != 0 {
				t.Fatal("invalid PID inode acted upon", e, calls)
			}
		})
	}
}
func TestFixtureOwnershipLedgerPG01ObservationPrivacyOrder(t *testing.T) {
	for _, name := range []string{"foreign-owner", "foreign-executable", "valid"} {
		t.Run(name, func(t *testing.T) {
			pid := 4242
			exe := filepath.Join(fixturePostgresBin, "postgres")
			calls := []string{}
			uid := os.Geteuid()
			if name == "foreign-owner" {
				uid++
			}
			metadata := []byte(fmt.Sprintf("%d %d %s\n", pid, uid, time.Unix(1700000000, 0).UTC().Format(time.ANSIC)))
			ps := func(got int, args bool) ([]byte, error) {
				if got != pid {
					t.Fatal("nonexact PID")
				}
				if args {
					calls = append(calls, "args")
					if name != "valid" {
						t.Fatal("foreign arguments fetched")
					}
					return []byte(exe + " -D /synthetic/data -F -c listen_addresses= -k /synthetic/socket\n"), nil
				}
				calls = append(calls, "metadata")
				return metadata, nil
			}
			path := func(got int) (string, error) {
				calls = append(calls, "kernel-path")
				if name == "foreign-owner" {
					t.Fatal("foreign owner kernel lookup")
				}
				if name == "foreign-executable" {
					return "/synthetic/other", nil
				}
				return exe, nil
			}
			_, e := observeExactPostmasterProcess(pid, exe, ps, path)
			if name == "valid" {
				if e != nil || !reflect.DeepEqual(calls, []string{"metadata", "kernel-path", "args", "metadata", "kernel-path"}) {
					t.Fatal("valid ordered observation", e, calls)
				}
			} else if e == nil {
				t.Fatal("foreign observation accepted")
			}
		})
	}
}
func TestFixtureOwnershipLedgerPG01OutputAndPSBounds(t *testing.T) {
	var output fixtureOutput
	if n, e := output.Write(make([]byte, 4096)); e != nil || n != 4096 {
		t.Fatal(n, e)
	}
	if _, e := output.Write([]byte("x")); e == nil || len(output.raw) != 4096 {
		t.Fatal("unbounded subprocess output")
	}
	valid := []byte(fmt.Sprintf("4242 %d %s\n", os.Geteuid(), time.Unix(1700000000, 0).UTC().Format(time.ANSIC)))
	if _, start, e := parsePSIdentity(valid, 4242); e != nil || start != 1700000000 {
		t.Fatal("valid PS metadata", start, e)
	}
	for _, raw := range [][]byte{[]byte(""), append(append([]byte{}, valid...), []byte("extra\n")...), bytes.Replace(valid, []byte("4242"), []byte("4343"), 1), bytes.Replace(valid, []byte("2023"), []byte("bad"), 1)} {
		if _, _, e := parsePSIdentity(raw, 4242); e == nil {
			t.Fatal("invalid PS metadata accepted")
		}
	}
}
