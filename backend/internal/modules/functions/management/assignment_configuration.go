package management

import (
	"context"
	"database/sql"
	"encoding/json"
	"github.com/google/uuid"
)

// ReadAssignmentConfiguration is a neutral metadata reader, not authorization.
// The caller must hold current original worker/job/tenant authority and use its
// same transaction. No owner Principal/session or nested GetConfiguration exists.
// It returns reference IDs only and never unwraps secret values.
func ReadAssignmentConfiguration(ctx context.Context, tx *sql.Tx, project uuid.UUID, environment string, function, id uuid.UUID) (Configuration, error) {
	var out Configuration
	if tx == nil || project == uuid.Nil || function == uuid.Nil || id == uuid.Nil || environment != "development" && environment != "production" {
		return out, ErrUnavailable
	}
	var storedHash string
	var valid bool
	err := tx.QueryRowContext(ctx, `SELECT content_hash,revision>=1 AND isfinite(created_at) AND created_at<=clock_timestamp()
 AND octet_length(environment_variables::text)<=65536 AND octet_length(limits::text)+octet_length(invocation_policy::text)+octet_length(retry_policy::text)<=327680
 AND (SELECT count(*) FROM functions_grants g WHERE g.configuration_id=c.id)<=20
 AND (SELECT count(*) FROM functions_secret_refs r WHERE r.configuration_id=c.id)<=20
 AND coalesce((SELECT sum(octet_length(g.actions::text)+octet_length(g.resources::text)+octet_length(g.limits::text)) FROM functions_grants g WHERE g.configuration_id=c.id),0)<=327680
 AND NOT EXISTS(SELECT 1 FROM functions_grants g WHERE g.configuration_id=c.id AND (g.project_id!=c.project_id OR g.environment!=c.environment))
 AND NOT EXISTS(SELECT 1 FROM functions_secret_refs r LEFT JOIN functions_secrets s ON s.id=r.secret_id LEFT JOIN functions_secret_versions v ON v.id=r.version_id WHERE r.configuration_id=c.id AND (r.project_id!=c.project_id OR r.environment!=c.environment OR s.id IS NULL OR v.id IS NULL OR s.project_id!=c.project_id OR s.environment!=c.environment OR v.project_id!=c.project_id OR v.environment!=c.environment OR v.secret_id!=s.id OR s.revoked OR s.deleted_at IS NOT NULL OR v.revoked OR v.purged_at IS NOT NULL OR v.number<1 OR octet_length(v.ciphertext) NOT BETWEEN 17 AND 16400 OR octet_length(v.nonce)!=12 OR octet_length(v.wrapped_key)<29 OR v.key_id=''))
 FROM functions_configurations c WHERE c.id=$1 AND c.project_id=$2 AND c.environment=$3 AND c.function_id=$4 FOR SHARE OF c`, id, project, environment, function).Scan(&storedHash, &valid)
	if err != nil || !valid {
		return out, ErrUnavailable
	}
	out, err = readConfigurationFor(ctx, tx, project, environment, function, id)
	if err != nil {
		return Configuration{}, ErrUnavailable
	}
	normalize(&out.ConfigurationCreate)
	body, err := json.Marshal(out.ConfigurationCreate)
	if err != nil || hash(body) != storedHash {
		return Configuration{}, ErrUnavailable
	}
	if _, err = DecodeConfiguration(body); err != nil {
		return Configuration{}, ErrUnavailable
	}
	return out, nil
}
