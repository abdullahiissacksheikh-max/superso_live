package execution

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"io"
	"reflect"
	"sort"
	"time"

	"github.com/google/uuid"
	"superso.io/core/internal/modules/functions/accounting"
	"superso.io/core/internal/modules/functions/management"
	fnruntime "superso.io/core/internal/modules/functions/runtime"
)

// scheduleEvent mirrors the existing private triggers.Event encoding. It is not
// a newly exposed guest input schema. Event payload mapping remains unavailable.
type scheduleEvent struct {
	EventID                                        uuid.UUID
	Type                                           string
	ResourceID, PayloadObjectID, OriginExecutionID *uuid.UUID
	SchemaVersion, Depth                           int
	OccurredAt                                     time.Time
}

func currentTriggerRequest(ctx context.Context, tx *sql.Tx, r TriggerRequest) (string, error) {
	if tx == nil || r.ProjectID == uuid.Nil || r.FunctionID == uuid.Nil || r.TriggerID == uuid.Nil || r.DeliveryID == uuid.Nil || r.EventID == uuid.Nil || r.Revision < 1 || r.Environment != "development" && r.Environment != "production" || r.ScheduledAt.IsZero() || r.ScheduledAt.Year() < 1970 || r.ScheduledAt.Year() > 9999 || !r.ScheduledAt.Equal(r.ScheduledAt.UTC().Truncate(time.Minute)) || !validTriggerSnapshot(r.Snapshot) || fnruntime.ValidateJSON([]byte(r.Event), 16<<10) != nil {
		return "", ErrInvalid
	}
	var event scheduleEvent
	d := json.NewDecoder(bytes.NewReader([]byte(r.Event)))
	d.DisallowUnknownFields()
	if d.Decode(&event) != nil {
		return "", ErrInvalid
	}
	exact, _ := json.Marshal(event)
	if !bytes.Equal(exact, []byte(r.Event)) || event.EventID != r.EventID || event.Type != "schedule.tick" || event.SchemaVersion != 1 || event.Depth != 0 || event.ResourceID != nil || event.PayloadObjectID != nil || event.OriginExecutionID != nil || !event.OccurredAt.Equal(r.ScheduledAt) || uuid.NewSHA1(uuid.NameSpaceOID, []byte("superso.functions.schedule/1:"+r.TriggerID.String()+":"+r.ScheduledAt.UTC().Format(time.RFC3339Nano))) != r.EventID {
		return "", ErrInvalid
	}
	payload, _ := json.Marshal(struct {
		Event scheduleEvent
		Due   *time.Time
	}{event, &r.ScheduledAt})
	want := digest(payload)
	var allowed bool
	var hash string
	err := tx.QueryRowContext(ctx, `SELECT coalesce(p.status='active' AND NOT p.is_archived AND p.environment::text=t.environment AND NOT EXISTS(SELECT 1 FROM functions_operations WHERE project_id=p.id AND kind='internal_project_delete') AND f.enabled AND f.state='enabled' AND t.enabled AND isfinite(t.created_at) AND t.created_at<=clock_timestamp() AND t.deleted_at IS NULL AND t.type='schedule' AND t.event_type IS NULL AND coalesce(t.resource_filter,'')='' AND t.http_secret_version_id IS NULL AND t.revision=$6 AND d.trigger_revision=t.revision AND d.state='pending' AND d.execution_id IS NULL AND d.attempts>=0 AND d.attempts<5 AND isfinite(d.created_at) AND d.created_at<=clock_timestamp() AND d.created_at>clock_timestamp()-interval '24 hours' AND (d.next_attempt_at IS NULL OR d.next_attempt_at<=clock_timestamp()) AND d.event_id=$7 AND d.scheduled_at=$8 AND $8::timestamptz<=clock_timestamp() AND $8::timestamptz>=clock_timestamp()-interval '5 minutes' AND d.trigger_snapshot=$9::jsonb AND d.trigger_snapshot->>'id'=t.id::text AND d.trigger_snapshot->>'project_id'=t.project_id::text AND d.trigger_snapshot->>'environment'=t.environment AND d.trigger_snapshot->>'function_id'=t.function_id::text AND (d.trigger_snapshot->>'revision')::bigint=t.revision AND d.trigger_snapshot->>'type'=t.type AND (d.trigger_snapshot->>'enabled')::boolean=t.enabled AND d.trigger_snapshot->>'name'=t.name AND (d.trigger_snapshot->>'created_at')::timestamptz=t.created_at AND d.trigger_snapshot->>'event_type' IS NOT DISTINCT FROM t.event_type AND d.trigger_snapshot->>'resource_filter' IS NOT DISTINCT FROM t.resource_filter AND d.trigger_snapshot->>'http_secret_version_id' IS NOT DISTINCT FROM t.http_secret_version_id::text AND coalesce(d.trigger_snapshot->'input_template','null'::jsonb)=coalesce(t.input_template,'null'::jsonb) AND s.next_due_at<=$8 AND (s.last_due_at IS NULL OR s.last_due_at<$8) AND isfinite(s.created_at) AND s.created_at<=clock_timestamp() AND s.revision>=1 AND s.overlap IN ('skip','queue') AND s.misfire='coalesce_latest',false),d.payload_hash
 FROM projects p JOIN functions_functions f ON f.project_id=p.id AND f.environment=p.environment::text JOIN functions_triggers t ON t.function_id=f.id AND t.project_id=f.project_id AND t.environment=f.environment JOIN functions_deliveries d ON d.trigger_id=t.id AND d.project_id=t.project_id AND d.environment=t.environment JOIN functions_schedules s ON s.trigger_id=t.id AND s.project_id=t.project_id AND s.environment=t.environment
 WHERE p.id=$1 AND f.id=$2 AND t.id=$3 AND d.id=$4 AND t.environment=$5 FOR UPDATE OF p,f,t,d,s`, r.ProjectID, r.FunctionID, r.TriggerID, r.DeliveryID, r.Environment, r.Revision, r.EventID, r.ScheduledAt, r.Snapshot).Scan(&allowed, &hash)
	if errors.Is(err, sql.ErrNoRows) || err == nil && (!allowed || hash != want) {
		return "", ErrDenied
	}
	if err != nil {
		return "", ErrUnavailable
	}
	return hash, nil
}

// CheckTriggerIdentity revalidates the native pending delivery and pinned active
// deployment in THIS transaction. It is not an authority/producer substitute.
func CheckTriggerIdentity(ctx context.Context, tx *sql.Tx, i TriggerIdentity) error {
	hash, err := currentTriggerRequest(ctx, tx, i.Request)
	if err != nil {
		return err
	}
	if hash != i.PayloadSHA256 || digest([]byte(i.Request.Snapshot)) != i.SnapshotSHA256 || i.DeploymentID == uuid.Nil || i.ConfigurationID == uuid.Nil || i.PolicyEpoch < 0 || i.DeadlineAt.IsZero() {
		return ErrUnavailable
	}
	var valid bool
	err = tx.QueryRowContext(ctx, `SELECT f.policy_epoch=$4 AND f.active_deployment_id=d.id AND d.state='active' AND d.cancel_requested_at IS NULL AND d.configuration_id=$6 AND $7::timestamptz>clock_timestamp() FROM functions_functions f JOIN functions_deployments d ON d.id=$5 AND d.project_id=f.project_id AND d.environment=f.environment AND d.function_id=f.id WHERE f.id=$1 AND f.project_id=$2 AND f.environment=$3 FOR SHARE OF f,d`, i.Request.FunctionID, i.Request.ProjectID, i.Request.Environment, i.PolicyEpoch, i.DeploymentID, i.ConfigurationID, i.DeadlineAt).Scan(&valid)
	if err != nil || !valid {
		return ErrUnavailable
	}
	return nil
}

// TriggerNativeSnapshot fences the complete current delivery/configuration,
// quota and actual input charge across policy/crypto callbacks. It returns a
// digest only; it grants no authority and exposes no secret envelopes.
func TriggerNativeSnapshot(ctx context.Context, tx *sql.Tx, i TriggerIdentity, input uuid.UUID) (string, error) {
	return triggerNativeSnapshot(ctx, tx, i, input, false)
}

func triggerNativeSnapshot(ctx context.Context, tx *sql.Tx, i TriggerIdentity, input uuid.UUID, publication bool) (string, error) {
	if err := CheckTriggerIdentity(ctx, tx, i); err != nil {
		return "", err
	}
	return producerSnapshot(ctx, tx, i, input, publication)
}

func producerSnapshot(ctx context.Context, tx *sql.Tx, i TriggerIdentity, input uuid.UUID, publication bool) (string, error) {
	var body sql.NullString
	var reservations int
	err := tx.QueryRowContext(ctx, `WITH rs AS (SELECT * FROM functions_reservations WHERE project_id=$1 AND environment=$2 AND settled_at IS NULL ORDER BY id LIMIT 1001), data AS (SELECT jsonb_build_object(
 'project',(SELECT jsonb_build_array(id,developer_id,environment,status,is_archived) FROM projects WHERE id=$1),
 'function',(SELECT to_jsonb(f) FROM functions_functions f WHERE id=$3),
 'trigger',(SELECT to_jsonb(t) FROM functions_triggers t WHERE id=$4),
 'delivery',(SELECT to_jsonb(d) FROM functions_deliveries d WHERE id=$5),
 'schedule',(SELECT to_jsonb(s) FROM functions_schedules s WHERE trigger_id=$4 AND project_id=$1 AND environment=$2),
 'deployment',(SELECT to_jsonb(d) FROM functions_deployments d WHERE id=$6),
 'configuration',(SELECT to_jsonb(c) FROM functions_configurations c WHERE id=$7),
 'version',(SELECT (to_jsonb(v)-'signed_manifest'-'manifest_signature')||jsonb_build_object('signed_manifest_length',octet_length(v.signed_manifest),'signed_manifest_sha256',encode(sha256(v.signed_manifest),'hex'),'manifest_signature_length',octet_length(v.manifest_signature),'manifest_signature_sha256',encode(sha256(v.manifest_signature),'hex')) FROM functions_versions v JOIN functions_deployments d ON d.version_id=v.id WHERE d.id=$6),
 'runtime',(SELECT to_jsonb(r) FROM functions_runtimes r JOIN functions_versions v ON v.runtime_id=r.id JOIN functions_deployments d ON d.version_id=v.id WHERE d.id=$6),
 'artifact',(SELECT to_jsonb(o) FROM functions_objects o JOIN functions_versions v ON v.object_id=o.id JOIN functions_deployments d ON d.version_id=v.id WHERE d.id=$6),
 'grants',coalesce((SELECT jsonb_agg(to_jsonb(g) ORDER BY g.id) FROM functions_grants g WHERE configuration_id=$7),'[]'::jsonb),
 'references',coalesce((SELECT jsonb_agg(jsonb_build_array(r.id,r.project_id,r.environment,r.name,r.secret_id,r.version_id,r.created_at,r.updated_at,s.project_id,s.environment,s.name,s.active_version_id,s.policy_epoch,s.revoked,s.deleted_at,s.updated_at,v.project_id,v.environment,v.secret_id,v.number,v.key_id,v.revoked,v.purged_at,v.created_at,v.updated_at,octet_length(v.ciphertext),encode(sha256(v.ciphertext),'hex'),encode(sha256(v.nonce),'hex'),encode(sha256(v.wrapped_key),'hex')) ORDER BY r.id) FROM functions_secret_refs r LEFT JOIN functions_secrets s ON s.id=r.secret_id LEFT JOIN functions_secret_versions v ON v.id=r.version_id WHERE r.configuration_id=$7),'[]'::jsonb),
 'quota',(SELECT CASE WHEN $9 THEN to_jsonb(q)-'storage_bytes'-'reserved_storage_bytes'-'updated_at' ELSE to_jsonb(q) END FROM functions_quotas q WHERE project_id=$1),
 'reservations',coalesce((SELECT jsonb_agg(to_jsonb(rs) ORDER BY rs.id) FROM rs),'[]'::jsonb),
 'input',(SELECT to_jsonb(o) FROM functions_objects o WHERE id=$8 AND project_id=$1 AND environment=$2 AND NOT $9))::text AS body)
 SELECT CASE WHEN octet_length(body)<=2097152 THEN body ELSE NULL END,(SELECT count(*) FROM rs) FROM data`, i.Request.ProjectID, i.Request.Environment, i.Request.FunctionID, i.Request.TriggerID, i.Request.DeliveryID, i.DeploymentID, i.ConfigurationID, input, publication).Scan(&body, &reservations)
	if err != nil || !body.Valid || reservations > 1000 {
		return "", ErrUnavailable
	}
	return digest([]byte(body.String)), nil
}

func (s *TriggerStore) qualify(ctx context.Context, tx *sql.Tx, i TriggerIdentity, a DeploymentAuthority, input uuid.UUID) error {
	before, err := TriggerNativeSnapshot(ctx, tx, i, input)
	if err != nil {
		return err
	}
	detached := a
	raw, _ := json.Marshal(a)
	if json.Unmarshal(raw, &detached) != nil {
		return ErrUnavailable
	}
	if s.Authority.QualifyTrigger(ctx, tx, i, detached) != nil || !reflect.DeepEqual(detached, a) {
		return ErrUnavailable
	}
	after, err := TriggerNativeSnapshot(ctx, tx, i, input)
	if err != nil || before != after {
		return ErrUnavailable
	}
	fresh, err := triggerDeployment(ctx, tx, i.Request.ProjectID, i.Request.Environment, i.Request.FunctionID)
	fresh.DeadlineAt = a.DeadlineAt
	if err != nil || !reflect.DeepEqual(fresh, a) {
		return ErrUnavailable
	}
	return nil
}

// AdmitTrigger is used only through the native scheduler bridge, which proves
// current cron/timezone occurrence semantics. Caller owns transaction+delivery CAS.
// A missing qualified actual producer/host policy always denies before cipher IO.
func (s *TriggerStore) AdmitTrigger(ctx context.Context, tx *sql.Tx, r TriggerRequest) (out Execution, retErr error) {
	defer func() {
		if retErr != nil {
			out = Execution{}
		}
	}()
	if s == nil || s.DB == nil || tx == nil || missingExecutionCapability(s.Authority) || missingExecutionCapability(s.Inputs) || s.Inputs.Database() != s.DB {
		return out, ErrUnavailable
	}
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	var fenced bool
	if tx.QueryRowContext(ctx, `SELECT pg_try_advisory_xact_lock(1398097486,1793)`).Scan(&fenced) != nil {
		return out, ErrUnavailable
	}
	if !fenced {
		return out, ErrRate
	}
	payload, err := currentTriggerRequest(ctx, tx, r)
	if err != nil {
		return out, err
	}
	a, err := triggerDeployment(ctx, tx, r.ProjectID, r.Environment, r.FunctionID)
	if err != nil {
		return out, err
	}
	budget, err := expectedReservation(a.Configuration.Limits, a.Configuration.RetryPolicy)
	if err != nil {
		return out, err
	}
	var now time.Time
	if tx.QueryRowContext(ctx, `SELECT clock_timestamp()`).Scan(&now) != nil {
		return out, ErrUnavailable
	}
	a.DeadlineAt = now.UTC().Truncate(time.Microsecond).Add(time.Duration(a.Configuration.Limits.DeadlineSeconds) * time.Second)
	i := TriggerIdentity{Request: r, DeploymentID: a.DeploymentID, ConfigurationID: a.ConfigurationID, PolicyEpoch: a.PolicyEpoch, SnapshotSHA256: digest([]byte(r.Snapshot)), PayloadSHA256: payload, DeadlineAt: a.DeadlineAt}
	if err = s.qualify(ctx, tx, i, a, uuid.Nil); err != nil {
		return out, err
	}
	if err = admissionCapacity(ctx, tx, r.ProjectID, budget, 0); err != nil {
		return out, err
	}
	if err = triggerRates(ctx, tx, r, a.Configuration.InvocationPolicy.MaxPerMinute); err != nil {
		return out, err
	}
	before, err := TriggerNativeSnapshot(ctx, tx, i, uuid.Nil)
	if err != nil {
		return out, err
	}
	plan, err := s.Inputs.PlanTrigger(ctx, tx, i)
	if err != nil {
		return out, err
	}
	after, err := TriggerNativeSnapshot(ctx, tx, i, uuid.Nil)
	if err != nil || after != before || plan.ObjectID == uuid.Nil || !validDigest(plan.SHA256) || !validDigest(plan.Fingerprint) || plan.KeyID == "" || plan.PlaintextBytes < 1 || plan.PlaintextBytes > 256<<10 || plan.NewBytes != 0 && plan.NewBytes != int64(plan.PlaintextBytes) {
		return out, ErrUnavailable
	}
	if err = admissionCapacity(ctx, tx, r.ProjectID, budget, plan.NewBytes); err != nil {
		return out, err
	}
	// Publication is a callback boundary. Only the exact new input charge may
	// change; terminal/log reservations and all other native authority stay fixed.
	publicationBefore, err := triggerNativeSnapshot(ctx, tx, i, plan.ObjectID, plan.NewBytes > 0)
	if err != nil {
		return out, err
	}
	var usedBefore, reservedBefore int64
	if tx.QueryRowContext(ctx, `SELECT storage_bytes,reserved_storage_bytes FROM functions_quotas WHERE project_id=$1`, r.ProjectID).Scan(&usedBefore, &reservedBefore) != nil {
		return out, ErrUnavailable
	}
	if plan.NewBytes > 0 {
		var exists bool
		if tx.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM functions_objects WHERE id=$1)`, plan.ObjectID).Scan(&exists) != nil || exists {
			return out, ErrUnavailable
		}
	}
	input, err := s.Inputs.PublishTrigger(ctx, tx, i, plan)
	if err != nil || input != plan.ObjectID {
		return out, ErrUnavailable
	}
	publicationAfter, err := triggerNativeSnapshot(ctx, tx, i, input, plan.NewBytes > 0)
	if err != nil || publicationBefore != publicationAfter {
		return out, ErrUnavailable
	}
	var usedAfter, reservedAfter int64
	if tx.QueryRowContext(ctx, `SELECT storage_bytes,reserved_storage_bytes FROM functions_quotas WHERE project_id=$1`, r.ProjectID).Scan(&usedAfter, &reservedAfter) != nil || usedAfter-usedBefore != plan.NewBytes || reservedAfter != reservedBefore {
		return out, ErrUnavailable
	}
	charge, err := (accounting.Ledger{}).Inspect(ctx, tx, accounting.Scope{ProjectID: r.ProjectID, Environment: r.Environment}, input)
	if err != nil || charge.State != "charged" || !charge.Bytes.Valid || charge.Bytes.Int64 != int64(plan.PlaintextBytes) || charge.Object.SizeBytes != charge.Bytes.Int64 || charge.Object.Kind != "input" || charge.Object.State != "verified" || charge.Object.SHA256 != plan.SHA256 || charge.Object.ManifestSHA256 != nil || charge.Object.SigningKeyID != nil || !charge.Reference.Valid || !charge.ChargedAt.Valid {
		return out, ErrUnavailable
	}
	if err = s.qualify(ctx, tx, i, a, input); err != nil {
		return out, err
	}
	if err = admissionCapacity(ctx, tx, r.ProjectID, budget, 0); err != nil {
		return out, err
	}
	out, err = insertTriggerProofGraph(ctx, tx, i, plan, a, budget)
	if err != nil {
		return out, err
	}
	_, err = tx.ExecContext(ctx, `INSERT INTO functions_audit(project_id,environment,actor_id,actor_type,action,resource_id,request_id,outcome,metadata,created_at,updated_at) VALUES($1,$2,$3,'trigger','trigger.admit',$4,$5,'succeeded',jsonb_build_object('trigger_id',$3::text,'delivery_id',$6::text,'event_id',$7::text,'input_sha256',$8::text),clock_timestamp(),clock_timestamp())`, r.ProjectID, r.Environment, r.TriggerID.String(), out.ID, uuid.New(), r.DeliveryID, r.EventID, plan.SHA256)
	if err != nil {
		return out, err
	}
	return out, nil
}

func triggerRates(ctx context.Context, tx *sql.Tx, r TriggerRequest, max int) error {
	if max < 1 || max > 60 {
		return ErrUnavailable
	}
	var project, trigger, function int
	err := tx.QueryRowContext(ctx, `SELECT count(*),count(*) FILTER(WHERE e.actor_type='trigger' AND EXISTS(SELECT 1 FROM functions_deliveries d WHERE d.project_id=e.project_id AND d.environment=e.environment AND d.trigger_id=$3 AND coalesce(d.execution_id::text,to_jsonb(d)->>'http_execution_id',to_jsonb(d)->>'document_execution_id')=e.id::text)),count(*) FILTER(WHERE e.function_id=$2) FROM functions_executions e WHERE e.project_id=$1 AND e.created_at>clock_timestamp()-interval '60 seconds'`, r.ProjectID, r.FunctionID, r.TriggerID).Scan(&project, &trigger, &function)
	if err != nil {
		return err
	}
	if project >= 60 || trigger >= 10 || function >= max {
		return ErrRate
	}
	var now time.Time
	if tx.QueryRowContext(ctx, `SELECT clock_timestamp()`).Scan(&now) != nil {
		return ErrUnavailable
	}
	burst := max
	if burst > 10 {
		burst = 10
	}
	for _, v := range []struct {
		id            string
		minute, burst int
		function      any
	}{{"project", 60, 10, nil}, {"trigger:" + r.TriggerID.String(), 10, 3, nil}, {"function:" + r.FunctionID.String(), max, burst, r.FunctionID}} {
		if err = consumeBucketFor(ctx, tx, r.ProjectID, r.Environment, v.id, v.minute, v.burst, v.function, now); err != nil {
			return err
		}
	}
	return nil
}

// triggerDeployment reuses native deployment resolution, then verifies the exact
// stored configuration body rather than trusting a recognizable hash column.
func triggerDeployment(ctx context.Context, tx *sql.Tx, project uuid.UUID, environment string, function uuid.UUID) (DeploymentAuthority, error) {
	a, err := deploymentFor(ctx, tx, project, environment, function)
	if err != nil {
		return a, err
	}
	sort.Slice(a.Configuration.Secrets, func(i, j int) bool { return a.Configuration.Secrets[i].Name < a.Configuration.Secrets[j].Name })
	sort.Slice(a.Configuration.Grants, func(i, j int) bool { return a.Configuration.Grants[i].Service < a.Configuration.Grants[j].Service })
	for n := range a.Configuration.Grants {
		sort.Strings(a.Configuration.Grants[n].Actions)
		sort.Strings(a.Configuration.Grants[n].Resources)
	}
	sort.Slice(a.Configuration.InvocationPolicy.AllowedKeyIDs, func(i, j int) bool {
		return a.Configuration.InvocationPolicy.AllowedKeyIDs[i].String() < a.Configuration.InvocationPolicy.AllowedKeyIDs[j].String()
	})
	body, err := json.Marshal(a.Configuration)
	if err != nil {
		return a, ErrUnavailable
	}
	if _, err = management.DecodeConfiguration(body); err != nil {
		return a, ErrUnavailable
	}
	var hash string
	var ancestry bool
	err = tx.QueryRowContext(ctx, `SELECT content_hash,NOT EXISTS(SELECT 1 FROM functions_grants g WHERE g.configuration_id=c.id AND (g.project_id!=c.project_id OR g.environment!=c.environment)) AND NOT EXISTS(SELECT 1 FROM functions_secret_refs r LEFT JOIN functions_secrets s ON s.id=r.secret_id LEFT JOIN functions_secret_versions v ON v.id=r.version_id WHERE r.configuration_id=c.id AND (r.project_id!=c.project_id OR r.environment!=c.environment OR s.id IS NULL OR v.id IS NULL OR s.project_id!=c.project_id OR s.environment!=c.environment OR v.project_id!=c.project_id OR v.environment!=c.environment OR v.secret_id!=s.id OR s.revoked OR s.deleted_at IS NOT NULL OR v.revoked OR v.purged_at IS NOT NULL)) FROM functions_configurations c WHERE id=$1 AND project_id=$2 AND environment=$3 AND function_id=$4 FOR SHARE OF c`, a.ConfigurationID, project, environment, function).Scan(&hash, &ancestry)
	if err != nil || !ancestry || hash != digest(body) {
		return a, ErrUnavailable
	}
	return a, nil
}

// The descriptor adds a wrapper around input_template. Validate each field with
// the canonical JSON validator so an allowed depth32 template does not become an
// accidentally rejected depth33 descriptor. Duplicate/unknown keys still deny.
func validTriggerSnapshot(raw string) bool {
	if len(raw) == 0 || len(raw) > 320<<10 {
		return false
	}
	allowed := map[string]bool{"id": true, "project_id": true, "environment": true, "created_at": true, "function_id": true, "revision": true, "name": true, "type": true, "enabled": true, "event_type": true, "resource_filter": true, "input_template": true, "http_secret_version_id": true}
	d := json.NewDecoder(bytes.NewReader([]byte(raw)))
	token, err := d.Token()
	if err != nil || token != json.Delim('{') {
		return false
	}
	seen := map[string]bool{}
	for d.More() {
		token, err = d.Token()
		name, ok := token.(string)
		if err != nil || !ok || !allowed[name] || seen[name] {
			return false
		}
		seen[name] = true
		var value json.RawMessage
		if d.Decode(&value) != nil || fnruntime.ValidateJSON(value, 256<<10) != nil {
			return false
		}
	}
	token, err = d.Token()
	if err != nil || token != json.Delim('}') {
		return false
	}
	_, err = d.Token()
	return err == io.EOF
}
