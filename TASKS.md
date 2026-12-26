# Phase 1 tasks

## Completed

- [x] Review main, all three original commits, repository layout and Phase 1 brief.
- [x] Preserve all existing applications and the Go read-only gateway.
- [x] Verify clean PostgreSQL migrations, client privileges, role limits, RLS and denied writes.
- [x] Inspect QbitExchange via Supabase MCP, apply both migrations and confirm cloud catalog and privileges.
- [x] Validate project-scoped session pooler settings and reject unsafe overrides.
- [x] Verify PostgreSQL and Redis readiness, API tests and financial operation locks.
- [x] Build and typecheck all three Next applications and verify browser interactions and admin redirects.
- [x] Generate Flutter Android and iOS runners and dependency lockfile.
- [x] Run sandbox, tracked-secret and workflow validation.
- [x] Recommend private visibility. No repository settings changed.

- [x] Verify full Compose health, SQL and web and backend CI jobs.
- [x] Verify Android debug APK on GitHub Actions at dd03c55.
- [x] Build unsigned iOS debug application on GitHub macOS runner at 232ae87.

- [x] Confirm both runtime bindings and verify migration history without changes.

- [x] Verify the hosted Supabase session pooler from GitHub Actions with
  certificate and hostname verification, authentication, read-only session
  reuse and gateway readiness with Redis (777d937).

## Phase 1 checkpoint

Stop here until explicitly authorized. Direct TCP from Codex Cloud remains
restricted. Use the approved GitHub runner for hosted checks. Remove temporary
verification secrets when no longer needed. No live provider or money operations.
