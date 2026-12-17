package deletion

// Static SQL only. Canonical ancestor predicates remain in every statement;
// callers hold the owning project/function locks. Function tombstone, operations,
// 24h replay, audit and daily usage aggregates remain for their retention policy.
var eraseQueries = []string{
	`DELETE FROM functions_dead_letters WHERE project_id=$2 AND environment=$3 AND (execution_id IN(SELECT id FROM functions_executions WHERE function_id=$1) OR delivery_id IN(SELECT d.id FROM functions_deliveries d JOIN functions_triggers t ON t.id=d.trigger_id WHERE t.function_id=$1))`,
	`DELETE FROM functions_service_operations WHERE project_id=$2 AND environment=$3 AND execution_id IN(SELECT id FROM functions_executions WHERE function_id=$1)`,
	`DELETE FROM functions_usage_records WHERE project_id=$2 AND environment=$3 AND (build_id IN(SELECT id FROM functions_builds WHERE function_id=$1) OR attempt_id IN(SELECT a.id FROM functions_attempts a JOIN functions_executions e ON e.id=a.execution_id WHERE e.function_id=$1) OR lease_id IN(SELECT l.id FROM functions_job_leases l JOIN functions_jobs j ON j.id=l.job_id WHERE j.function_id=$1))`,
	`DELETE FROM functions_log_chunks WHERE project_id=$2 AND environment=$3 AND (build_id IN(SELECT id FROM functions_builds WHERE function_id=$1) OR deployment_id IN(SELECT id FROM functions_deployments WHERE function_id=$1) OR attempt_id IN(SELECT a.id FROM functions_attempts a JOIN functions_executions e ON e.id=a.execution_id WHERE e.function_id=$1) OR lease_id IN(SELECT l.id FROM functions_job_leases l JOIN functions_jobs j ON j.id=l.job_id WHERE j.function_id=$1))`,
	`DELETE FROM functions_deliveries WHERE project_id=$2 AND environment=$3 AND trigger_id IN(SELECT id FROM functions_triggers WHERE function_id=$1)`,
	`DELETE FROM functions_reservations WHERE project_id=$2 AND environment=$3 AND (build_id IN(SELECT id FROM functions_builds WHERE function_id=$1) OR execution_id IN(SELECT id FROM functions_executions WHERE function_id=$1))`,
	`UPDATE functions_jobs SET lease_id=NULL WHERE project_id=$2 AND environment=$3 AND function_id=$1`,
	`DELETE FROM functions_job_leases WHERE project_id=$2 AND environment=$3 AND job_id IN(SELECT id FROM functions_jobs WHERE function_id=$1)`,
	`DELETE FROM functions_jobs WHERE project_id=$2 AND environment=$3 AND function_id=$1`,
	`DELETE FROM functions_attempts WHERE project_id=$2 AND environment=$3 AND execution_id IN(SELECT id FROM functions_executions WHERE function_id=$1)`,
	`DELETE FROM functions_executions WHERE project_id=$2 AND environment=$3 AND function_id=$1`,
	`DELETE FROM functions_deployments WHERE project_id=$2 AND environment=$3 AND function_id=$1`,
	`DELETE FROM functions_grants WHERE project_id=$2 AND environment=$3 AND configuration_id IN(SELECT id FROM functions_configurations WHERE function_id=$1)`,
	`DELETE FROM functions_secret_refs WHERE project_id=$2 AND environment=$3 AND configuration_id IN(SELECT id FROM functions_configurations WHERE function_id=$1)`,
	`DELETE FROM functions_configurations WHERE project_id=$2 AND environment=$3 AND function_id=$1`,
	`DELETE FROM functions_versions WHERE project_id=$2 AND environment=$3 AND function_id=$1`,
	`DELETE FROM functions_builds WHERE project_id=$2 AND environment=$3 AND function_id=$1`,
	`DELETE FROM functions_sources WHERE project_id=$2 AND environment=$3 AND function_id=$1`,
	`DELETE FROM functions_triggers WHERE project_id=$2 AND environment=$3 AND function_id=$1`,
}
