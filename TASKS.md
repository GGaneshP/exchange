# Phase 2 tasks

- [x] Inspect Phase 1, preserve its branch and open a stacked draft.
- [x] Apply and inspect the tested accounts migration in the authorized project.
- [x] Add gateway sessions, website, staff routes, mobile integration, synthetic KYC and demo wallet state.
- [x] Exercise local Supabase Auth and isolated mail, database controls and security regressions.
- [x] Confirm hosted Google login, verified profile, session and wallet. Test expiry, refresh and device revocation on isolated Auth.
- [x] Move the privileged account routine outside the public API and verify hosted privileges and Security Advisor.
- [ ] Enable leaked password protection when supported by the project plan and verify the advisor again.
- [x] Verify hosted refresh rotation and targeted session revocation with two browser sessions on the same Google account.
- [ ] Verify hosted email change with a dedicated test identity when mail testing resumes.
- [x] Exercise all eight branded mail templates and replay the isolated notification batch without duplicate messages.
- [x] Test the mobile SDK with simulated registration, password recovery, login, PKCE exchange, restricted RPC and access denial.
- [ ] Approve external delivery and a durable notification worker. Verify hosted Google linking and delivery.
- [ ] Install and test app associations with approved signing identities and verify Google return on a physical phone.
- [x] Verify hosted staff MFA, admin audit entry and customer list. Exercise all seven roles on isolated PostgreSQL.
- [x] Run the Phase 2 engineering review, native registration checks and mocked SDK recovery tests.
- [ ] Complete security and legal review before general customer onboarding.
- [ ] Confirm removal of temporary verification secrets.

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

Historical checkpoint. Direct TCP from Codex Cloud remains
restricted. Use the approved GitHub runner for hosted checks. Remove temporary
verification secrets when no longer needed. No live provider or money operations.

## Phase 3 · authorized
- [x] Decode and validate fixture Binance trades and single-contract Upstox full quotes.
- [x] Select nearest unexpired MCX futures from the provider master and test rollover logic.
- [x] Add Binance streaming, intraday chart, depth, cache, freshness and internal WebSocket distribution.
- [x] Implement Upstox V3 full feed decoding, subscription and segment status handling.
- [ ] Verify authenticated Upstox data and live expiry transitions. Validate redistribution rights before any public rollout.
- [x] Gate private subscriptions with the public market timings calendar and reject mini contracts through exact underlying-symbol selection.
