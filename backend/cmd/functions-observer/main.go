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
	"io"
	"os"
	"os/signal"
	"path/filepath"
	"strings"
	"syscall"
	"time"

	"github.com/google/uuid"
	_ "github.com/jackc/pgx/v5/stdlib"
	"superso.io/core/internal/modules/functions/buildplane"
	"superso.io/core/internal/modules/functions/deployments"
	obs "superso.io/core/internal/modules/functions/hostobservation"
	"superso.io/core/internal/modules/functions/observer"
)

type config struct {
	Stage, Role                        string
	Deployment                         uuid.UUID
	SeedFile, Spool, Records, Manifest string
	ManifestSHA256, DatabaseURLFile    string
	LifetimeSeconds, PollMilliseconds  int
	// TicketsDirectory (policy role, custody-*): observer-private 0700 directory.
	TicketsDirectory string `json:",omitempty"`
	// ObservationReaderGID (physical role, purpose "recover"): the launcher
	// observations group; the observer process must be a member. Zero leaves
	// build/readiness recovery refused.
	ObservationReaderGID uint32 `json:",omitempty"`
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
	e := f.db.QueryRowContext(ctx, `SELECT f.policy_epoch,f.generation,v.build_id,b.source_id,v.object_id,v.runtime_id,o.sha256,o.storage_charge_state='charged',
 r.runtime_key,r.language,r.toolchain_version,r.image_digest,r.adapter_digest,r.os,r.arch,r.protocol,r.status,r.capabilities,r.family
 FROM functions_functions f
 JOIN functions_versions v ON v.function_id=f.id AND v.project_id=f.project_id AND v.environment=f.environment
 JOIN functions_builds b ON b.id=v.build_id
 JOIN functions_objects o ON o.id=v.object_id AND o.kind='artifact'
 JOIN functions_runtimes r ON r.id=v.runtime_id
 WHERE f.id=$2 AND f.project_id=$1 AND f.environment=$3 AND v.id=$4 AND f.state NOT IN ('deleting','deleted')
 AND b.state='succeeded' AND o.state='verified' AND r.status='qualified'`, project, function, environment, version).Scan(
		&t.PolicyEpoch, &t.Generation, &t.BuildID, &t.SourceID, &t.ArtifactID, &t.RuntimeID, &t.ArtifactSHA256, &t.ArtifactCharged,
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

// Build reads one live build job, its build/source/runtime and the offline
// receipt recorded on its reservation (lock-free, read-only).
func (f facts) Build(ctx context.Context, project uuid.UUID, environment string, function, build, job uuid.UUID) (observer.BuildTruth, error) {
	var t observer.BuildTruth
	var caps, budget []byte
	e := f.db.QueryRowContext(ctx, `SELECT f.policy_epoch,j.deadline_at,b.source_id,s.object_id,b.runtime_id,
 r.runtime_key,r.language,r.toolchain_version,r.image_digest,r.adapter_digest,r.os,r.arch,r.protocol,r.status,r.capabilities,r.family,rs.budget
 FROM functions_jobs j
 JOIN functions_builds b ON b.id=j.build_id AND b.project_id=j.project_id AND b.environment=j.environment AND b.function_id=j.function_id
 JOIN functions_functions f ON f.id=j.function_id AND f.project_id=j.project_id AND f.environment=j.environment
 JOIN functions_sources s ON s.id=b.source_id AND s.project_id=b.project_id AND s.environment=b.environment AND s.function_id=b.function_id
 JOIN functions_objects so ON so.id=s.object_id AND so.project_id=b.project_id AND so.environment=b.environment
 JOIN functions_runtimes r ON r.id=b.runtime_id
 JOIN functions_reservations rs ON rs.build_id=b.id AND rs.kind='build' AND rs.project_id=b.project_id AND rs.environment=b.environment
 WHERE j.id=$5 AND j.kind='build' AND j.build_id=$4 AND j.project_id=$1 AND j.environment=$2 AND j.function_id=$3
 AND j.state IN ('queued','retry_wait','leased','running') AND b.state IN ('queued','retry_wait','leased','running')
 AND b.cancel_requested_at IS NULL AND f.state NOT IN ('deleting','deleted') AND r.status='qualified'
 AND s.state='validated' AND so.kind='source' AND so.state='verified'
 AND b.deadline_at=j.deadline_at AND rs.settled_at IS NULL AND rs.expires_at=b.deadline_at`,
		project, environment, function, build, job).Scan(&t.PolicyEpoch, &t.JobDeadline, &t.SourceID, &t.SourceObjectID, &t.RuntimeID,
		&t.Runtime.ID, &t.Runtime.Language, &t.Runtime.ToolchainVersion, &t.Runtime.ImageDigest, &t.Runtime.AdapterDigest, &t.Runtime.OS, &t.Runtime.Arch, &t.Runtime.Protocol, &t.Runtime.Status, &caps, &t.Runtime.Family, &budget)
	if e != nil {
		return t, e
	}
	t.Runtime.Capabilities = caps
	var b struct {
		Offline *buildplane.StoredPolicy `json:"offline_profile"`
	}
	if json.Unmarshal(budget, &b) != nil || b.Offline == nil {
		return t, observer.ErrRefused
	}
	t.Offline, e = json.Marshal(*b.Offline)
	return t, e
}

// ManifestIdentity reuses deployments' own validation, lock-free.
func (f facts) ManifestIdentity(ctx context.Context, project uuid.UUID, environment string, function, version uuid.UUID) (string, error) {
	return deployments.ObservedManifestIdentity(ctx, f.db, project, environment, function, version)
}

// Configuration reuses prepare's own snapshot code (canonicalJSON + digest),
// lock-free; only digests and resources come back. Errors are opaque.
func (f facts) Configuration(ctx context.Context, project uuid.UUID, environment string, function, configuration uuid.UUID) (string, deployments.Resources, string, error) {
	h, r, snap, e := deployments.ObservedConfiguration(ctx, f.db, project, environment, function, configuration)
	if e != nil {
		return "", deployments.Resources{}, "", observer.ErrRefused
	}
	return h, r, snap, nil
}

// FunctionLive: the function exists in this project/environment and is enabled.
func (f facts) FunctionLive(ctx context.Context, project uuid.UUID, environment string, function uuid.UUID) (bool, error) {
	var ok bool
	e := f.db.QueryRowContext(ctx, `SELECT enabled AND state='enabled' FROM functions_functions WHERE id=$3 AND project_id=$1 AND environment=$2`, project, environment, function).Scan(&ok)
	return ok, e
}

// OpenLease reads one lease and its job row (purpose "recover"). Currency and
// expiry are decided by the database clock with the engine's 5 s grace.
func (f facts) OpenLease(ctx context.Context, lease uuid.UUID) (observer.RecoveryLease, error) {
	var t observer.RecoveryLease
	e := f.db.QueryRowContext(ctx, `SELECT l.job_id,l.worker_id,l.project_id,j.function_id,l.environment,l.kind,l.state,j.state,l.generation,
 coalesce(j.lease_id=l.id AND j.worker_id=l.worker_id AND j.generation=l.generation AND j.kind=l.kind AND j.project_id=l.project_id AND j.environment=l.environment,false),
 coalesce(l.lease_expires_at+interval '5 seconds'<=clock_timestamp(),false),
 coalesce(j.deadline_at+$2::int*interval '1 second'<=clock_timestamp(),false)
 FROM functions_job_leases l JOIN functions_jobs j ON j.id=l.job_id WHERE l.id=$1`, lease, int(observer.UnmeteredGrace/time.Second)).Scan(
		&t.JobID, &t.WorkerID, &t.ProjectID, &t.FunctionID, &t.Environment, &t.Kind, &t.LeaseState, &t.JobState, &t.Generation, &t.Current, &t.Expired, &t.PastDeadline)
	return t, e
}

// ObjectRecorded: a live object row with exactly this identity exists.
func (f facts) ObjectRecorded(ctx context.Context, project uuid.UUID, environment, kind, sha string, size int64) (bool, error) {
	var ok bool
	e := f.db.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM functions_objects WHERE project_id=$1 AND environment=$2 AND kind=$3 AND sha256=$4 AND size_bytes=$5 AND state IN ('quarantined','verified'))`,
		project, environment, kind, sha, size).Scan(&ok)
	return ok, e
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
	if len(os.Args) == 6 && (os.Args[1] == "role-sql" || os.Args[1] == "rollback-sql") {
		// role-sql reads the observer's PLAINTEXT password on STDIN (from its
		// root-only credential file), derives a SCRAM-SHA-256 verifier here and
		// prints a script that contains ONLY the verifier:
		//   functions-observer role-sql ROLE DB STAGE physical|policy < password-file > script   (umask 077)
		//   sudo -u postgres psql -d DB -f - < script
		// The plaintext is never on a command line, in SQL, or in the server log.
		setup, rollback, e := observer.RoleScript(os.Args[2], os.Args[3], os.Args[4], os.Args[5])
		if e != nil {
			os.Exit(64)
		}
		stmts, verifier := rollback, ""
		if os.Args[1] == "role-sql" {
			raw, e := io.ReadAll(io.LimitReader(os.Stdin, 1025))
			if e != nil {
				os.Exit(66)
			}
			pw := strings.TrimRight(string(raw), "\n")
			clear(raw)
			if verifier, e = observer.NewSCRAMVerifier(pw); e != nil {
				os.Exit(65)
			}
			stmts = setup
		}
		script, e := observer.PSQLScript(stmts, os.Args[2], verifier)
		if e != nil {
			os.Exit(65)
		}
		fmt.Print(script)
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
	if observer.CheckReadOnlyRole(ctx, db, c.Stage, c.Role) != nil {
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
	var tickets observer.Tickets
	if c.TicketsDirectory != "" {
		st, e := os.Lstat(c.TicketsDirectory)
		if e != nil || !st.IsDir() || st.Mode().Perm() != 0o700 {
			os.Exit(78)
		}
		root, e := os.OpenRoot(c.TicketsDirectory)
		if e != nil {
			os.Exit(78)
		}
		defer root.Close()
		dt := observer.DirTickets{Root: root}
		if dt.Clean() != nil {
			os.Exit(78)
		}
		tickets = dt
	}
	var stops observer.StopReader
	if c.ObservationReaderGID != 0 {
		if c.Role != "physical" {
			os.Exit(78)
		}
		root, e := obs.OpenDirectory(c.Deployment, c.ObservationReaderGID)
		if e != nil {
			os.Exit(78)
		}
		defer root.Close()
		stops = observer.DirStops{Root: root}
	}
	o := &observer.Observer{Seed: key, Manifest: m, Facts: facts{db}, Out: observer.Dir{Spool: spool, Records: records},
		Lifetime: time.Duration(c.LifetimeSeconds) * time.Second, Now: time.Now, Decision: 5 * time.Second, Tickets: tickets, Hidden: facts{db}, Stops: stops,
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
