# ARCH-12: Pre-existing data race in email login device recording
Hierarchy: Product → Platform → ARCH-01 → ARCH-12
- Status: passed (fixed with ARCH-07: strings detached in email_service.go; -race clean ×3; deploys with ARCH-07)
- Found by: independent reviewer V (AI) during ARCH-03 review, 2026-12-08 (1 of 4 -race runs)
- Location: backend/internal/modules/extauth/service/email_service.go:385 — RecordDevice goroutine reads request strings owned by fasthttp after the handler returns
- Fix: copy the strings before starting the goroutine; add a -race regression test
- Not part of the A0/A0b release (pre-existing, unrelated to the diff)
