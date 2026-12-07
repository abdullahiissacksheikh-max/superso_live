-- Durable OTP rows are also the send-accounting source. These indexes support
-- the transactional admission checks across application instances. No existing
-- challenge or policy is modified.
CREATE INDEX IF NOT EXISTS idx_auth_otps_project_target_channel_created
    ON auth_otps(project_id, target, channel, created_at DESC);
CREATE INDEX IF NOT EXISTS idx_auth_otps_project_ip_created
    ON auth_otps(project_id, ip, created_at DESC) WHERE ip IS NOT NULL;
CREATE INDEX IF NOT EXISTS idx_auth_otps_project_device_created
    ON auth_otps(project_id, fingerprint, created_at DESC) WHERE fingerprint IS NOT NULL;
