package testutil

// Pure Linux proc parsers/ordered observation seam. No process enumeration,
// environment retrieval, clock conversion, or host access occurs in this file.
import (
	"bytes"
	"errors"
	"strconv"
	"strings"
)

func parseProcUID(raw []byte, pid int) (uint32, error) {
	if len(raw) == 0 || len(raw) > 16384 || bytes.ContainsAny(raw, "\x00\r") {
		return 0, errors.New("proc status bound")
	}
	var uid uint32
	seenUID, seenPID := false, false
	for _, line := range strings.Split(string(raw), "\n") {
		if strings.HasPrefix(line, "Pid:") {
			if seenPID {
				return 0, errors.New("duplicate proc PID")
			}
			seenPID = true
			fields := strings.Fields(line)
			if len(fields) != 2 || fields[1] != strconv.Itoa(pid) {
				return 0, errors.New("proc PID mismatch")
			}
		}
		if strings.HasPrefix(line, "Uid:") {
			if seenUID {
				return 0, errors.New("duplicate proc UID")
			}
			seenUID = true
			fields := strings.Fields(line)
			if len(fields) != 5 {
				return 0, errors.New("proc UID shape")
			}
			for i := 1; i < 5; i++ {
				v, e := strconv.ParseUint(fields[i], 10, 32)
				if e != nil {
					return 0, errors.New("proc UID malformed")
				}
				if i == 1 {
					uid = uint32(v)
				} else if uint32(v) != uid {
					return 0, errors.New("proc mixed credentials")
				}
			}
		}
	}
	if !seenUID || !seenPID {
		return 0, errors.New("proc identity missing")
	}
	return uid, nil
}

func parseProcBirth(raw []byte, pid int) (string, error) {
	if len(raw) == 0 || len(raw) > 4096 || !bytes.HasSuffix(raw, []byte("\n")) || bytes.Count(raw, []byte("\n")) != 1 || bytes.ContainsAny(raw, "\x00\r") {
		return "", errors.New("proc stat shape")
	}
	text := strings.TrimSuffix(string(raw), "\n")
	open := strings.IndexByte(text, '(')
	close := strings.LastIndexByte(text, ')')
	if open < 1 || close <= open || strings.TrimSpace(text[:open]) != strconv.Itoa(pid) {
		return "", errors.New("proc stat PID")
	}
	// Remaining first field is kernel field3; starttime is field22, offset19.
	fields := strings.Fields(text[close+1:])
	if len(fields) < 20 || len(fields[0]) != 1 || !strings.Contains("RSDTtKWPI", fields[0]) {
		return "", errors.New("proc stat state/fields")
	}
	ticks, e := strconv.ParseUint(fields[19], 10, 64)
	if e != nil || ticks == 0 || strconv.FormatUint(ticks, 10) != fields[19] {
		return "", errors.New("proc birth unavailable")
	}
	return "linux-startticks:" + fields[19], nil
}

func observeProcPostmaster(pid int, expected string, owner uint32, read func(string, int) ([]byte, error), link func(string) (string, error)) (processObservation, error) {
	var empty processObservation
	if pid <= 1 || expected == "" {
		return empty, errors.New("proc inspection target")
	}
	base := "/proc/" + strconv.Itoa(pid) + "/"
	status, e := read(base+"status", 16384)
	if e != nil {
		return empty, errors.New("proc status unavailable")
	}
	uid, e := parseProcUID(status, pid)
	if e != nil || uid != owner {
		return empty, errors.New("proc owner mismatch")
	}
	executable, e := link(base + "exe")
	if e != nil || executable != expected {
		return empty, errors.New("proc kernel executable mismatch")
	}
	stat, e := read(base+"stat", 4096)
	if e != nil {
		return empty, errors.New("proc birth unavailable")
	}
	birth, e := parseProcBirth(stat, pid)
	if e != nil {
		return empty, e
	}
	// Sensitive arguments requested only after owner and kernel executable match.
	cmd, e := read(base+"cmdline", 4096)
	if e != nil || len(cmd) == 0 || len(cmd) > 4096 || !bytes.HasSuffix(cmd, []byte{0}) {
		return empty, errors.New("proc arguments unavailable")
	}
	fields := strings.Split(string(cmd[:len(cmd)-1]), "\x00")
	for _, v := range fields {
		if v == "" || strings.ContainsAny(v, "\r\n") {
			return empty, errors.New("proc arguments malformed")
		}
	}
	statusAfter, e := read(base+"status", 16384)
	if e != nil {
		return empty, errors.New("proc owner recheck")
	}
	uidAfter, e := parseProcUID(statusAfter, pid)
	if e != nil || uidAfter != uid {
		return empty, errors.New("proc owner changed")
	}
	exeAfter, e := link(base + "exe")
	if e != nil || exeAfter != executable {
		return empty, errors.New("proc executable changed")
	}
	statAfter, e := read(base+"stat", 4096)
	if e != nil {
		return empty, errors.New("proc birth recheck")
	}
	birthAfter, e := parseProcBirth(statAfter, pid)
	if e != nil || birthAfter != birth {
		return empty, errors.New("proc birth changed")
	}
	return processObservation{PID: pid, UID: uid, Executable: executable, BirthIdentity: birth, Arguments: fields}, nil
}
