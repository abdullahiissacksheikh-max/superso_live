// functions-observer signs independent decision records for one
// functions-authority role. Usage: functions-observer check|run CONFIG SHA256
// It holds only the observer seed, reads facts through a dedicated read-only
// database role, and fails closed: any doubt leaves the authority denying.
package main

import (
	"bytes"
	"context"
	"crypto/ed25519"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"
	"time"

	"github.com/google/uuid"
	_ "github.com/jackc/pgx/v5/stdlib"
	"superso.io/core/internal/modules/functions/observer"
)

type config struct {
	Stage, Role                        string
	Deployment                         uuid.UUID
	SeedFile, Spool, Records, Manifest string
	ManifestSHA256, DatabaseURLFile    string
	LifetimeSeconds, PollMilliseconds  int
}

func private(path string, max int64) ([]byte, error) {
	st, e := os.Lstat(path)
	if e != nil || !filepath.IsAbs(path) || !st.Mode().IsRegular() || st.Mode().Perm()&0o077 != 0 || st.Size() > max {
		return nil, fmt.Errorf("private file %s", path)
	}
	return os.ReadFile(path)
}

func exact(raw []byte, v any) bool {
	d := json.NewDecoder(bytes.NewReader(raw))
	d.DisallowUnknownFields()
	if d.Decode(v) != nil || d.More() {
		return false
	}
	c, e := json.Marshal(v)
	return e == nil && bytes.Equal(c, raw)
}

func digest(b []byte) string { h := sha256.Sum256(b); return hex.EncodeToString(h[:]) }

type facts struct{ db *sql.DB }

func (f facts) WorkerActive(ctx context.Context, id uuid.UUID, pool, fp string) (bool, error) {
	var ok bool
	e := f.db.QueryRowContext(ctx, `SELECT state='active' AND revoked_at IS NULL FROM functions_workers WHERE id=$1 AND pool=$2 AND certificate_fingerprint=$3`, id, pool, fp).Scan(&ok)
	return ok, e
}
func (f facts) RuntimeQualified(ctx context.Context, key string) (bool, error) {
	var ok bool
	e := f.db.QueryRowContext(ctx, `SELECT status='qualified' FROM functions_runtimes WHERE runtime_key=$1`, key).Scan(&ok)
	return ok, e
}
func (f facts) ProjectOwner(ctx context.Context, id uuid.UUID) (uuid.UUID, error) {
	var owner uuid.UUID
	e := f.db.QueryRowContext(ctx, `SELECT developer_id FROM projects WHERE id=$1 AND status='active' AND NOT is_archived`, id).Scan(&owner)
	return owner, e
}

// manifest is re-read and re-hashed on every pass (G-a): removing or changing
// the owner manifest withdraws all signing at the next pass.
func manifest(c config) (observer.Manifest, error) {
	var m observer.Manifest
	mraw, e := os.ReadFile(c.Manifest) // public, owner-pinned by hash
	if e != nil || digest(mraw) != c.ManifestSHA256 || !exact(mraw, &m) || m.Stage != c.Stage || m.Role != c.Role || m.Deployment != c.Deployment {
		return m, fmt.Errorf("manifest")
	}
	return m, nil
}

// ActiveExecution reads, lock-free and read-only, the enabled function's
// ACTIVE deployment and its version/build/artifact/runtime chain.
func (f facts) ActiveExecution(ctx context.Context, project uuid.UUID, environment string, function, deployment uuid.UUID) (observer.ExecutionTruth, error) {
	var t observer.ExecutionTruth
	var caps []byte
	e := f.db.QueryRowContext(ctx, `SELECT f.policy_epoch,v.id,v.build_id,b.source_id,v.object_id,d.configuration_id,v.runtime_id,
 r.runtime_key,r.language,r.toolchain_version,r.image_digest,r.adapter_digest,r.os,r.arch,r.protocol,r.status,r.capabilities,r.family
 FROM functions_functions f
 JOIN functions_deployments d ON d.id=f.active_deployment_id AND d.function_id=f.id AND d.project_id=f.project_id AND d.environment=f.environment
 JOIN functions_versions v ON v.id=d.version_id AND v.function_id=f.id AND v.project_id=f.project_id AND v.environment=f.environment
 JOIN functions_builds b ON b.id=v.build_id
 JOIN functions_objects o ON o.id=v.object_id
 JOIN functions_runtimes r ON r.id=v.runtime_id
 WHERE f.id=$2 AND f.project_id=$1 AND f.environment=$3 AND f.active_deployment_id=$4 AND f.enabled AND f.state='enabled'
 AND d.state='active' AND d.cancel_requested_at IS NULL AND o.state='verified' AND r.status='qualified'`,
		project, function, environment, deployment).Scan(&t.PolicyEpoch, &t.VersionID, &t.BuildID, &t.SourceID, &t.ArtifactID, &t.ConfigurationID, &t.RuntimeID,
		&t.Runtime.ID, &t.Runtime.Language, &t.Runtime.ToolchainVersion, &t.Runtime.ImageDigest, &t.Runtime.AdapterDigest, &t.Runtime.OS, &t.Runtime.Arch, &t.Runtime.Protocol, &t.Runtime.Status, &caps, &t.Runtime.Family)
	t.Runtime.Capabilities = caps
	return t, e
}
func (f facts) WorkerCapabilities(ctx context.Context, worker uuid.UUID) (json.RawMessage, error) {
	var caps []byte
	e := f.db.QueryRowContext(ctx, `SELECT capabilities FROM functions_workers WHERE id=$1 AND state='active' AND revoked_at IS NULL`, worker).Scan(&caps)
	return caps, e
}
func (f facts) ApplicationKeyActive(ctx context.Context, project, key uuid.UUID) (bool, error) {
	var ok bool
	e := f.db.QueryRowContext(ctx, `SELECT is_active AND (expires_at IS NULL OR expires_at>clock_timestamp()) FROM api_keys WHERE id=$2 AND project_id=$1`, project, key).Scan(&ok)
	return ok, e
}

// Version reads one version of a live function with its build, verified
// artifact and qualified runtime (lock-free, read-only).
func (f facts) Version(ctx context.Context, project uuid.UUID, environment string, function, version uuid.UUID) (observer.VersionTruth, error) {
	var t observer.VersionTruth
	var caps []byte
	e := f.db.QueryRowContext(ctx, `SELECT f.policy_epoch,f.generation,v.build_id,b.source_id,v.object_id,v.runtime_id,
 r.runtime_key,r.language,r.toolchain_version,r.image_digest,r.adapter_digest,r.os,r.arch,r.protocol,r.status,r.capabilities,r.family
 FROM functions_functions f
 JOIN functions_versions v ON v.function_id=f.id AND v.project_id=f.project_id AND v.environment=f.environment
 JOIN functions_builds b ON b.id=v.build_id
 JOIN functions_objects o ON o.id=v.object_id AND o.kind='artifact'
 JOIN functions_runtimes r ON r.id=v.runtime_id
 WHERE f.id=$2 AND f.project_id=$1 AND f.environment=$3 AND v.id=$4 AND f.state NOT IN ('deleting','deleted')
 AND b.state='succeeded' AND o.state='verified' AND r.status='qualified'`, project, function, environment, version).Scan(
		&t.PolicyEpoch, &t.Generation, &t.BuildID, &t.SourceID, &t.ArtifactID, &t.RuntimeID,
		&t.Runtime.ID, &t.Runtime.Language, &t.Runtime.ToolchainVersion, &t.Runtime.ImageDigest, &t.Runtime.AdapterDigest, &t.Runtime.OS, &t.Runtime.Arch, &t.Runtime.Protocol, &t.Runtime.Status, &caps, &t.Runtime.Family)
	t.Runtime.Capabilities = caps
	return t, e
}

// PreparingProfiles returns recorded (signed) readiness profiles of preparing,
// uncancelled deployments with exactly this version and configuration.
func (f facts) PreparingProfiles(ctx context.Context, project uuid.UUID, environment string, function, version, configuration uuid.UUID) ([]observer.StoredProfile, error) {
	rows, e := f.db.QueryContext(ctx, `SELECT readiness_profile,readiness_profile_digest FROM functions_deployments
 WHERE project_id=$1 AND environment=$2 AND function_id=$3 AND version_id=$4 AND configuration_id=$5
 AND state='preparing' AND cancel_requested_at IS NULL AND readiness_profile IS NOT NULL LIMIT 16`, project, environment, function, version, configuration)
	if e != nil {
		return nil, e
	}
	defer rows.Close()
	var out []observer.StoredProfile
	for rows.Next() {
		var p observer.StoredProfile
		if e := rows.Scan(&p.Raw, &p.Digest); e != nil {
			return nil, e
		}
		out = append(out, p)
	}
	if e := rows.Err(); e != nil {
		return nil, e
	}
	if len(out) == 0 {
		return nil, sql.ErrNoRows
	}
	return out, nil
}

// ArtifactSigningKey is the key ID recorded on a verified artifact object.
func (f facts) ArtifactSigningKey(ctx context.Context, artifact uuid.UUID) (string, error) {
	var key sql.NullString
	e := f.db.QueryRowContext(ctx, `SELECT signing_key_id FROM functions_objects WHERE id=$1 AND kind='artifact' AND state='verified'`, artifact).Scan(&key)
	if e == nil && !key.Valid {
		return "", sql.ErrNoRows
	}
	return key.String, e
}

func load(path, pin string) (config, observer.Manifest, ed25519.PrivateKey, string, error) {
	var c config
	var m observer.Manifest
	raw, e := private(path, 16<<10)
	if e != nil || digest(raw) != pin || !exact(raw, &c) || c.Deployment == uuid.Nil || c.Role != "physical" && c.Role != "policy" ||
		c.LifetimeSeconds < 1 || c.LifetimeSeconds > 300 || c.PollMilliseconds < 100 || c.PollMilliseconds > 10000 {
		return c, m, nil, "", fmt.Errorf("config")
	}
	if m, e = manifest(c); e != nil {
		return c, m, nil, "", e
	}
	seed, e := private(c.SeedFile, 32)
	if e != nil || len(seed) != 32 {
		return c, m, nil, "", fmt.Errorf("seed")
	}
	dsn, e := private(c.DatabaseURLFile, 4096)
	if e != nil {
		return c, m, nil, "", fmt.Errorf("database credential")
	}
	return c, m, ed25519.NewKeyFromSeed(seed), string(bytes.TrimSpace(dsn)), nil
}

func main() {
	if len(os.Args) == 4 && (os.Args[1] == "role-sql" || os.Args[1] == "rollback-sql") {
		// Prints the generated psql script; run it as postgres via local peer:
		//   sudo -u postgres psql -d DATABASE -v observer_password="$(cat FILE)" -f SCRIPT
		setup, rollback, e := observer.RoleScript(os.Args[2], os.Args[3])
		if e != nil {
			os.Exit(64)
		}
		if os.Args[1] == "role-sql" {
			fmt.Print(observer.PSQLScript(setup, os.Args[2], true))
		} else {
			fmt.Print(observer.PSQLScript(rollback, os.Args[2], false))
		}
		return
	}
	if len(os.Args) != 4 || os.Args[1] != "check" && os.Args[1] != "run" {
		os.Exit(64)
	}
	c, m, key, dsn, e := load(os.Args[2], os.Args[3])
	if e != nil {
		fmt.Fprintln(os.Stderr, "observer refused:", e)
		os.Exit(78)
	}
	defer clear(key)
	db, e := sql.Open("pgx", dsn)
	if e != nil {
		os.Exit(78)
	}
	defer db.Close()
	db.SetMaxOpenConns(2)
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGTERM, os.Interrupt)
	defer stop()
	// M3: refuse unless the role is provably unable to change any state.
	if observer.CheckReadOnlyRole(ctx, db) != nil {
		fmt.Fprintln(os.Stderr, "observer refused: database role is not read-only")
		os.Exit(78)
	}
	spool, e := os.OpenRoot(c.Spool)
	if e != nil {
		os.Exit(78)
	}
	defer spool.Close()
	records, e := os.OpenRoot(c.Records)
	if e != nil {
		os.Exit(78)
	}
	defer records.Close()
	o := &observer.Observer{Seed: key, Manifest: m, Facts: facts{db}, Out: observer.Dir{Spool: spool, Records: records},
		Lifetime: time.Duration(c.LifetimeSeconds) * time.Second, Now: time.Now, Decision: 5 * time.Second,
		Load: func() (observer.Manifest, error) { return manifest(c) },
		Audit: func(d string, f observer.Offer, r string) {
			b, _ := json.Marshal(map[string]any{"decision": d, "purpose": f.Purpose, "binding": f.Binding, "reason": r, "at": time.Now().Unix()})
			fmt.Println(string(b))
		}}
	if os.Args[1] == "check" {
		return
	}
	t := time.NewTicker(time.Duration(c.PollMilliseconds) * time.Millisecond)
	defer t.Stop()
	for {
		if _, _, e := o.Once(ctx); e != nil {
			fmt.Fprintln(os.Stderr, "observer spool unavailable")
		}
		select {
		case <-ctx.Done():
			return
		case <-t.C:
		}
	}
}
