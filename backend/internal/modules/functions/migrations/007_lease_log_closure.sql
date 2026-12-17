-- Unknown historical closure is intentional: do not infer delivery completeness
-- from a terminal sandbox or backfill old leases as successfully flushed.
ALTER TABLE functions_job_leases ADD COLUMN logs_closed_at timestamptz;
ALTER TABLE functions_job_leases ADD COLUMN logs_incomplete boolean;
ALTER TABLE functions_job_leases ADD CONSTRAINT functions_007_log_closure_pair
  CHECK ((logs_closed_at IS NULL) = (logs_incomplete IS NULL));
ALTER TABLE functions_job_leases ADD CONSTRAINT functions_007_log_closure_finite
  CHECK (logs_closed_at IS NULL OR isfinite(logs_closed_at));
