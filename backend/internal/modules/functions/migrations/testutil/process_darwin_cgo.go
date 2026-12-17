//go:build darwin && cgo

package testutil

/*
#cgo LDFLAGS: -lproc
#include <libproc.h>
*/
import "C"

import (
	"bytes"
	"errors"
	"os"
	"strconv"
	"unsafe"
)

func processInspectionSupported() bool { return true }

// Kernel-reported path is distinct from ps argv[0]. Exact PID only; no list API.
// System API availability/enforcement still requires separate host qualification.
func kernelExecutablePath(pid int) (string, error) {
	if pid <= 1 {
		return "", errors.New("invalid kernel PID observation")
	}
	buffer := make([]byte, int(C.PROC_PIDPATHINFO_MAXSIZE))
	n := int(C.proc_pidpath(C.int(pid), unsafe.Pointer(&buffer[0]), C.uint32_t(len(buffer))))
	end := bytes.IndexByte(buffer, 0)
	if n <= 0 || n >= len(buffer) || end <= 0 || end > n {
		return "", errors.New("kernel executable observation unavailable")
	}
	return string(buffer[:end]), nil
}

// proc_bsdinfo birth identity preserves microseconds independently of PG epoch.
func darwinBirthIdentity(pid int) (string, error) {
	var value C.struct_proc_bsdinfo
	n := C.proc_pidinfo(C.int(pid), C.PROC_PIDTBSDINFO, 0, unsafe.Pointer(&value), C.int(C.sizeof_struct_proc_bsdinfo))
	if n != C.int(C.sizeof_struct_proc_bsdinfo) || int(value.pbi_pid) != pid || int(value.pbi_uid) != os.Geteuid() || value.pbi_start_tvsec == 0 || value.pbi_start_tvusec >= 1000000 {
		return "", errors.New("kernel process birth unavailable")
	}
	return "darwin-bsd:" + strconv.FormatUint(uint64(value.pbi_start_tvsec), 10) + ":" + strconv.FormatUint(uint64(value.pbi_start_tvusec), 10), nil
}
func inspectPlatformPostmaster(pid int, expected string) (processObservation, error) {
	observed, err := observeExactPostmasterProcess(pid, expected, boundedPS, kernelExecutablePath)
	if err != nil {
		return processObservation{}, err
	}
	birth, err := darwinBirthIdentity(pid)
	if err != nil {
		return processObservation{}, err
	}
	// Recheck owner/exe/args around the birth query; no arbitrary args persisted.
	again, err := observeExactPostmasterProcess(pid, expected, boundedPS, kernelExecutablePath)
	birthAgain, birthErr := darwinBirthIdentity(pid)
	if err != nil || birthErr != nil || birth != birthAgain || !sameProcessObservation(observed, again) {
		return processObservation{}, errors.New("kernel process birth unstable")
	}
	observed.BirthIdentity = birth
	return observed, nil
}

func controlledPostgresBin() string { return fixturePostgresBin }
