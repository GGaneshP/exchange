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

## Verification still open

- [ ] Restore TCP access to the session pooler on 5432 and check the gateway
  against the hosted development database over verified TLS. See DATABASE.md.

Phase 2 requires verified Phase 1 and explicit authorization. Keep Binance and
Upstox synthetic. No provider credentials or payment services are required.
