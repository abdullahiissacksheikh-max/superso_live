package testutil

// AUTHORED NOT RUN: pure injected proc observations and synthetic owned files.
// No /proc, ps, libproc, Go child, PostgreSQL or provider is invoked.
import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func syntheticProcStat(pid int, birth string) []byte {
	fields := []string{"S"}
	for len(fields) < 19 {
		fields = append(fields, "0")
	}
	fields = append(fields, birth)
	return []byte(fmt.Sprintf("%d (synthetic ) proc) %s\n", pid, strings.Join(fields, " ")))
}
func TestFixtureProcessPG02LinuxParsers(t *testing.T) {
	status := []byte("Name:\tfixture\nPid:\t4242\nUid:\t501\t501\t501\t501\n")
	if uid, e := parseProcUID(status, 4242); e != nil || uid != 501 {
		t.Fatal(uid, e)
	}
	if birth, e := parseProcBirth(syntheticProcStat(4242, "123456"), 4242); e != nil || birth != "linux-startticks:123456" {
		t.Fatal(birth, e)
	}
	for _, raw := range [][]byte{nil, []byte("Pid: 4242\nUid: 501 502 501 501\n"), append(append([]byte{}, status...), []byte("Uid: 501 501 501 501\n")...), []byte("Pid: 4343\nUid: 501 501 501 501\n")} {
		if _, e := parseProcUID(raw, 4242); e == nil {
			t.Fatal("malformed identity accepted")
		}
	}
	for _, raw := range [][]byte{nil, syntheticProcStat(4343, "123"), syntheticProcStat(4242, "0"), syntheticProcStat(4242, "18446744073709551616"), []byte("4242 (short) S 0\n")} {
		if _, e := parseProcBirth(raw, 4242); e == nil {
			t.Fatal("malformed birth accepted")
		}
	}
}
func TestFixtureProcessPG02LinuxPrivacyOrderAndStableBirth(t *testing.T) {
	for _, kind := range []string{"valid", "foreign-owner", "foreign-exe", "changed-birth", "changed-owner", "deleted-exe", "read-error"} {
		t.Run(kind, func(t *testing.T) {
			calls := []string{}
			statuses, stats := 0, 0
			exe := "/synthetic/postgres"
			status := []byte("Pid: 4242\nUid: 501 501 501 501\n")
			read := func(path string, limit int) ([]byte, error) {
				if !strings.HasPrefix(path, "/proc/4242/") {
					t.Fatal("not exact PID", path)
				}
				name := filepath.Base(path)
				calls = append(calls, name)
				switch name {
				case "status":
					statuses++
					if kind == "read-error" {
						return nil, errors.New("synthetic private error")
					}
					if kind == "foreign-owner" || kind == "changed-owner" && statuses == 2 {
						return []byte("Pid: 4242\nUid: 502 502 502 502\n"), nil
					}
					return status, nil
				case "stat":
					stats++
					if kind == "changed-birth" && stats == 2 {
						return syntheticProcStat(4242, "456"), nil
					}
					return syntheticProcStat(4242, "123"), nil
				case "cmdline":
					if kind == "foreign-owner" || kind == "foreign-exe" || kind == "deleted-exe" {
						t.Fatal("foreign arguments read")
					}
					return []byte(exe + "\x00-D\x00/synthetic/data\x00"), nil
				}
				t.Fatal("unexpected proc file", path, limit)
				return nil, nil
			}
			link := func(path string) (string, error) {
				calls = append(calls, "exe")
				if path != "/proc/4242/exe" {
					t.Fatal(path)
				}
				if kind == "foreign-owner" {
					t.Fatal("foreign owner executable read")
				}
				if kind == "foreign-exe" {
					return "/synthetic/other", nil
				}
				if kind == "deleted-exe" {
					return exe + " (deleted)", nil
				}
				return exe, nil
			}
			result, e := observeProcPostmaster(4242, exe, 501, read, link)
			if kind == "valid" {
				if e != nil || result.BirthIdentity != "linux-startticks:123" || result.StartUnix != 0 {
					t.Fatal(result, e)
				}
				if !reflect.DeepEqual(calls, []string{"status", "exe", "stat", "cmdline", "status", "exe", "stat"}) {
					t.Fatal(calls)
				}
			} else if e == nil {
				t.Fatal("uncertain observation accepted", kind)
			}
		})
	}
}
func TestFixtureProcessPG03DistinctOSBirthAndPGInitialization(t *testing.T) {
	f, _ := syntheticOwnedCluster(t, true)
	syntheticStartedPostmaster(t, f)
	original := f.inspect
	f.inspect = func(pid int, exe string) (processObservation, error) {
		v, e := original(pid, exe)
		v.StartUnix = 1699999990
		v.BirthIdentity = "darwin-bsd:1699999990:987654"
		return v, e
	}
	receipt, e := f.confirmPostmaster()
	if e != nil || receipt.StartUnix != 1700000000 || receipt.ProcessStartUnix != 1699999990 || receipt.ProcessBirthIdentity != "darwin-bsd:1699999990:987654" {
		t.Fatal(receipt, e)
	}
	f.started = receipt
	if _, e = f.confirmPostmaster(); e != nil {
		t.Fatal("stable independent identities rejected", e)
	}
	f.inspect = func(pid int, exe string) (processObservation, error) {
		v, e := original(pid, exe)
		v.StartUnix = 1699999990
		v.BirthIdentity = "darwin-bsd:1699999990:987655"
		return v, e
	}
	stopCalls := 0
	if e = f.cleanup(true, func() error { stopCalls++; return nil }); e == nil || stopCalls != 0 {
		t.Fatal("changed OS birth signaled", e, stopCalls)
	}
}
func TestFixtureProcessPG03FirstReceiptNeedsStableObservations(t *testing.T) {
	f, _ := syntheticOwnedCluster(t, true)
	syntheticStartedPostmaster(t, f)
	original := f.inspect
	calls := 0
	f.inspect = func(pid int, exe string) (processObservation, error) {
		v, e := original(pid, exe)
		calls++
		v.BirthIdentity = fmt.Sprintf("linux-startticks:%d", calls)
		return v, e
	}
	stops := 0
	if e := f.cleanup(true, func() error { stops++; return nil }); e == nil || stops != 0 || calls != 2 {
		t.Fatal("unstable first receipt signaled", e, stops, calls)
	}
}
func TestFixtureProcessPG03PGEpochPinnedIndependently(t *testing.T) {
	f, _ := syntheticOwnedCluster(t, true)
	syntheticStartedPostmaster(t, f)
	receipt, e := f.confirmPostmaster()
	if e != nil {
		t.Fatal(e)
	}
	f.started = receipt
	path := filepath.Join(f.record.Data.Path, "postmaster.pid")
	raw := bytes.Replace(syntheticPIDBytes(f), []byte("1700000000\n"), []byte("1700000001\n"), 1)
	if e = os.WriteFile(path, raw, 0600); e != nil {
		t.Fatal(e)
	}
	f.inspect = func(int, string) (processObservation, error) {
		t.Fatal("changed PG epoch should reject before observation")
		return processObservation{}, nil
	}
	stops := 0
	if e = f.cleanup(true, func() error { stops++; return nil }); e == nil || stops != 0 {
		t.Fatal("changed PG epoch signaled", e, stops)
	}
}
