package config

import (
	"errors"
	"os"
)

// Production must explicitly opt in after provider qualification. Development
// and staging retain their established defaults for existing installations.
func StorageEnabled(stage string) (bool, error) {
	value, set := os.LookupEnv("SUPERSO_STORAGE_ENABLED")
	if !set {
		return stage == "development" || stage == "staging" || stage == "test", nil
	}
	switch value {
	case "true":
		return true, nil
	case "false":
		return false, nil
	default:
		return false, errors.New("invalid storage gate")
	}
}
