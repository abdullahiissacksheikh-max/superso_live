# Post-launch backlog

Created on 26 December 2026 at the owner's explicit request (scope freeze for the Functions production release, ENG-048). This list holds improvements that are deliberately **not** part of the current release. None of them blocks production delivery. Each entry names where it came from.

| # | Item | Source |
|---|---|---|
| 1 | Per-read audit logging for the production policy observer's database role (OD-14 configuration-column access). | Owner decision, 26 Dec (OD-14 approval) |
| 2 | Structural validation of `vault_age_recipient` in `assemble_s2.py bind` (a real age recipient parse instead of prefix + length). This would have caught the truncated recipient. | S2a re-assembly, 26 Dec |
| 3 | `Enroll.swift` / `Approval.swift`: print the underlying error domain and code (no secrets) instead of only the phase name. | Enrollment diagnosis, 26 Dec |
| 4 | `worker_certs_prd.py issue --cover`: compare the given digest with the installed cover instead of only recording it. | Infra note, step 2b |
| 5 | `predicate_host_facts_readonly.sh`: make it the predicate-shaped reader (or emit the `DERIVED:image_receipts` marker), and let docs-b accept the marker form. The measured-facts script in `s2b-tools/` is the interim path. | S2b docs-b, 26 Dec |
| 6 | hostcheck I2: exclude the bare `/etc/superso-functions/production` parent (0711, staging parity) from the staging traverse check, keeping read/write denied. Recorded as a known false positive until then. | Step-7 traverse decision (option i) |
| 7 | `generate_keys_prd.py`: create the root-owned `/etc/superso-functions/production` parent itself (step 2a failed once because it did not exist). | Step 2a, 26 Dec |
| 8 | Production tools: tolerate the watchdog's brief release-lock `flock` (bounded wait instead of an immediate `LOCK_NB` failure that also leaves an empty state dir). | Step 1, 26 Dec |
| 9 | `r2_api_deploy.sh`: add a resume entry point (promote → P5 → start) instead of a hand-written resume script, and pin checks that tolerate comment-only drop-in differences. | R2 window, 26 Dec |
| 10 | The P6 recover exercise is not covered by `prod_lifecycle.py`; add it to the production acceptance driver. | Infra note, step 9 |
