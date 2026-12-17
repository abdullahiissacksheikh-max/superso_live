-- Additive implementation constraints; canonical research C001-C290 unchanged.
-- Worker identity owns accounting, so certificate rotation cannot reset budget.
ALTER TABLE functions_workers
 ADD COLUMN request_rate_timestamps timestamptz[] NOT NULL DEFAULT '{}',
 ADD COLUMN last_claim_admitted_at timestamptz;
ALTER TABLE functions_workers ADD CONSTRAINT functions_wr001 CHECK (
 cardinality(request_rate_timestamps)<=600 AND
 (cardinality(request_rate_timestamps)=0 OR
 (array_ndims(request_rate_timestamps)=1 AND array_lower(request_rate_timestamps,1)=1))
);
ALTER TABLE functions_workers ADD CONSTRAINT functions_wr002 CHECK (
 CASE WHEN cardinality(request_rate_timestamps)=0 THEN true
 WHEN array_ndims(request_rate_timestamps)=1 THEN
 array_position(request_rate_timestamps,NULL) IS NULL AND
 array_position(request_rate_timestamps,'infinity'::timestamptz) IS NULL AND
 array_position(request_rate_timestamps,'-infinity'::timestamptz) IS NULL
 ELSE false END
);
ALTER TABLE functions_workers ADD CONSTRAINT functions_wr003 CHECK (
 last_claim_admitted_at IS NULL OR isfinite(last_claim_admitted_at)
);
