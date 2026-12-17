-- No legacy charge is inferred from object kind, size or lifecycle state.
ALTER TABLE functions_objects
 ADD COLUMN storage_charge_state text NOT NULL DEFAULT 'unknown',
 ADD COLUMN storage_charged_bytes bigint,
 ADD COLUMN storage_charge_origin text,
 ADD COLUMN storage_charge_ref uuid,
 ADD COLUMN storage_charged_at timestamptz,
 ADD COLUMN storage_released_at timestamptz,
 ADD COLUMN storage_release_evidence_sha256 char(64);
ALTER TABLE functions_objects ADD CONSTRAINT functions_oa001 CHECK(storage_charge_state IN ('unknown','uncharged','charged','released'));
ALTER TABLE functions_objects ADD CONSTRAINT functions_oa002 CHECK(coalesce(
 CASE storage_charge_state
 WHEN 'unknown' THEN storage_charged_bytes IS NULL AND storage_charge_origin IS NULL AND storage_charge_ref IS NULL AND storage_charged_at IS NULL AND storage_released_at IS NULL AND storage_release_evidence_sha256 IS NULL
 WHEN 'uncharged' THEN storage_charged_bytes=0 AND ((storage_charge_origin IS NULL AND storage_charge_ref IS NULL) OR (storage_charge_origin='reconciled' AND storage_charge_ref IS NOT NULL)) AND storage_charged_at IS NULL AND storage_released_at IS NULL AND storage_release_evidence_sha256 IS NULL
 WHEN 'charged' THEN storage_charged_bytes=size_bytes AND storage_charge_origin IN ('direct','reservation','reconciled') AND storage_charge_ref IS NOT NULL AND storage_charged_at IS NOT NULL AND isfinite(storage_charged_at) AND storage_released_at IS NULL AND storage_release_evidence_sha256 IS NULL
 WHEN 'released' THEN storage_charged_bytes IS NOT NULL AND storage_charged_bytes>=0 AND storage_released_at IS NOT NULL AND isfinite(storage_released_at) AND storage_release_evidence_sha256 IS NOT NULL AND ((storage_charged_bytes=0 AND ((storage_charge_origin IS NULL AND storage_charge_ref IS NULL) OR (storage_charge_origin='reconciled' AND storage_charge_ref IS NOT NULL)) AND storage_charged_at IS NULL) OR (storage_charged_bytes=size_bytes AND storage_charge_origin IN ('direct','reservation','reconciled') AND storage_charge_ref IS NOT NULL AND storage_charged_at IS NOT NULL AND isfinite(storage_charged_at)))
 ELSE false END,false)
);
ALTER TABLE functions_objects ADD CONSTRAINT functions_oa003 CHECK(storage_release_evidence_sha256 IS NULL OR storage_release_evidence_sha256 ~ '^[0-9a-f]{64}$');
ALTER TABLE functions_reservations ADD COLUMN charged_storage_bytes bigint NOT NULL DEFAULT 0;
ALTER TABLE functions_reservations ADD CONSTRAINT functions_oa004 CHECK(charged_storage_bytes>=0 AND charged_storage_bytes<=105906176);
