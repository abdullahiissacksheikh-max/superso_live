//go:build (!darwin && !linux) || (darwin && !cgo)

package testutil

import "errors"

// No fallback to ps argv0 or broad process inventory. Refuse startup before any
// PostgreSQL subprocess on unsupported/CGo-disabled platforms.
func processInspectionSupported() bool { return false }
func kernelExecutablePath(_ int) (string, error) {
	return "", errors.New("kernel executable inspection unsupported")
}

func inspectPlatformPostmaster(_ int, _ string) (processObservation, error) {
	return processObservation{}, errors.New("process inspection unsupported")
}

func controlledPostgresBin() string { return fixturePostgresBin }
