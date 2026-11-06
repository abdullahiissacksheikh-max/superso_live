# Production environment

**PASS** Private staging created through strict SSH. `/home/deploy/.config/superso/api.env` was created without replacing an existing file. Directory mode is 0700 and file mode is 0600. The file contains the target connection template with a password placeholder and empty signing/encryption settings. It has never been loaded by an active service.

**BLOCKED** Operator entry of the target password and existing signing/encryption keys is pending. Edit the private file from a private SSH session, URL-encoding the password as a URI component where necessary. Preserve production key material, including the API key encryption key needed to decrypt existing ciphertext. Keep the file outside release directories. Verify authenticated database and role identity without printing the URL.

The Vite production file contains the public API origin only. The release archive includes the Linux binary and built frontend, with no environment files. See [environment inventory](PRODUCTION_ENVIRONMENT_INVENTORY.md).

Redacted 2026-11-04 20:41:19 UTC recheck confirmed the target host, role and database fields and that the password is still a placeholder. Both signing and encryption variables remain empty. Existing local environment files were preserved. There is no active VPS API process or environment to switch from Neon at this time.
