-- Existing projects retain their shared OTP policy until the owner explicitly
-- saves an email override. Newly created policy rows receive independent email
-- defaults from the repository. A null value is intentional compatibility.
ALTER TABLE auth_otp_policy ADD COLUMN IF NOT EXISTS email_policy JSONB;
