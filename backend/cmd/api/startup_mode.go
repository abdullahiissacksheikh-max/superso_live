package main

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"os"
	"time"

	"superso.io/core/internal/config"
	"superso.io/core/internal/database"
)

// The canonical runner statically checks this marker before invoking a reused
// candidate with --preflight. Older binaries ignored flags and could migrate.
// It prevents accidental old-candidate use; SHA/provenance review is separate.
const stagePreflightCapability = "SUPERSO_STAGE_PREFLIGHT_READONLY_V1"

func startupMode(args []string) (bool, error) {
	if len(args) == 0 {
		return false, nil
	}
	if len(args) == 1 && args[0] == "--preflight" {
		return true, nil
	}
	return false, errors.New("unsupported startup arguments")
}
func writeStagePreflight(cfg *config.Config, out io.Writer) error {
	if cfg == nil || (cfg.AppEnv != "development" && cfg.AppEnv != "staging") || os.Getenv("DATABASE_EXPECTED_HOST") == "" {
		return errors.New("explicit nonproduction stage and database binding required")
	}
	db, e := database.Connect(cfg.DatabaseURL)
	if e != nil {
		return preflightStepFailure(preflightConnectionError(e).Error(), "connection", "none", e)
	}
	defer db.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	report, e := runStagePreflight(ctx, db, cfg.AppEnv, startupMigrations(functionsControlEnabled()))
	if e != nil {
		return e
	}
	return json.NewEncoder(out).Encode(struct {
		Capability string `json:"capability"`
		stagePreflightReport
	}{stagePreflightCapability, report})
}

// preflightFailureMessage exposes only a closed set of safe operator categories.
// Unknown errors, including nested database diagnostics, never reach stderr.
func preflightFailureMessage(err error) string {
	category := "unknown"
	if err != nil {
		switch err.Error() {
		case "explicit nonproduction stage and database binding required", "stage preflight requires development or staging":
			category = "stage_binding"
		case "stage preflight canonical migration catalog is invalid":
			category = "catalog"
		case "stage preflight connection unavailable", "stage preflight database unavailable":
			category = "connection"
		case "stage preflight connection authentication failed":
			category = "connection_authentication"
		case "stage preflight connection authorization failed":
			category = "connection_authorization"
		case "stage preflight connection database unavailable":
			category = "connection_database"
		case "stage preflight connection timeout":
			category = "connection_timeout"
		case "stage preflight snapshot unavailable":
			category = "snapshot"
		case "stage preflight limits unavailable":
			category = "limits"
		case "stage preflight schema inventory failed":
			category = "schema"
		case "stage preflight ledger inventory failed":
			category = "ledger"
		case "stage preflight aggregate inventory failed":
			category = "aggregate"
		case "stage preflight snapshot completion failed":
			category = "completion"
		}
	}
	message := "fatal: stage preflight unavailable (" + category + ")\n"
	var diagnostic *stagePreflightStepError
	if errors.As(err, &diagnostic) {
		encoded, _ := json.Marshal(struct {
			Diagnostic stagePreflightFailureDiagnostic `json:"preflight_diagnostic"`
		}{safePreflightDiagnostic(diagnostic.diagnostic)})
		message += string(encoded) + "\n"
	}
	return message
}

// Only selected protocol categories are exposed. A server message, database
// name, user, address or connection string is never returned to the caller.
func preflightConnectionError(err error) error {
	if errors.Is(err, context.DeadlineExceeded) {
		return errors.New("stage preflight connection timeout")
	}
	var state interface{ SQLState() string }
	if errors.As(err, &state) {
		switch state.SQLState() {
		case "28P01":
			return errors.New("stage preflight connection authentication failed")
		case "28000":
			return errors.New("stage preflight connection authorization failed")
		case "3D000":
			return errors.New("stage preflight connection database unavailable")
		}
	}
	return errors.New("stage preflight connection unavailable")
}
