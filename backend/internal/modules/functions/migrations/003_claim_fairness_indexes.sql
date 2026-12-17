-- Implementation indexes beyond the canonical research constraint inventory.
-- Dedicated bounded latest-turn lookups; no synthetic physical lease is created.
CREATE INDEX functions_impl003_claim_deferral_turn
ON functions_audit (project_id, (metadata->>'pool'), created_at DESC)
WHERE action='job.claim_deferred' AND actor_type='system';

CREATE INDEX functions_impl003_claim_physical_turn
ON functions_job_leases (project_id, kind, leased_at DESC);
