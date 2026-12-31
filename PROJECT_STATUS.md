# Phase 3 · private market data preview

[Setup and limitations](services/market-data/README.md). Binance spot WebSocket candles, REST history and depth reached Redis and the private Trading Web chart. Upstox instrument discovery and offline V3 decoding are implemented. Authenticated Upstox streaming and live MCX rollover remain unverified. The Upstox timings calendar gates MCX subscriptions in Indian time, including partial holidays. Segment events can suppress updates during scheduled windows. Public redistribution remains disabled. Other screens retain synthetic prices. Phase 4 has not started.

## Phase 2 follow-up

All nine Flutter tests passed, including SDK restoration with valid, expired and revoked fixtures. The latest Phase 2 [CI run](https://github.com/GGaneshP/exchange/actions/runs/52721611271) passed all five jobs. Physical signed-device app association and Google return remain unconfirmed. SMTP and hosted mail delivery were deferred by request. Security Advisor reported one leaked-password protection warning and an informational group for 17 RLS tables without policies. Keep deny-by-default access.

The temporary local PostgreSQL test environment file was removed. Neither hosted verification variable was present in the running shell. GitHub denied listing and deleting the two temporary Actions secrets (403). Personal vault removal could not be verified. Keep hosted verification cleanup open.

# Phase 2 development checkpoint

Draft [PR #2](https://github.com/GGaneshP/exchange/pull/2) stacks on the verified Phase 1 branch at 2364dcb. PR #1 was open at branch creation. Development only. The sections below headed Phase 1 are historical.

The hosted migration and Auth discovery were verified. Local provider tests exercise branded email links, recovery and MFA. The isolated event consumer checks five notification types and duplicate suppression. External delivery is disabled. Hosted Google sign-in produced matching active Supabase and Qbit sessions, a profile and a demo wallet. Hosted Google session refresh, token rotation and targeted application revocation passed. SMTP is deferred. Hosted staff MFA and admin.login were verified. The operator confirmed Customer Management now renders the customer list. The shared preview reported Auth configured and all six financial and options switches disabled. Mobile registration and mocked SDK recovery passed. Signed-device checks and verification of temporary secret removal remain open. See [tests](TEST_REPORT.md) and [setup](docs/SUPABASE_AUTH_SETUP.md). Phase 3 subsequently authorized above. No live trading, options, external routing or payments.

# Qbit Exchange — Phase 1 checkpoint

**Date:** 2026-12-26 (Asia/Kolkata)

**Repository:** https://github.com/GGaneshP/exchange · branch codex/phase1-verification (base main) · public
(visibility unchanged; recommend private, approval required).

**Phase 1 verified for development.** The [hosted pool verification](https://github.com/GGaneshP/exchange/actions/runs/51941815028/job/160601407084)
passed on GitHub Actions at 777d937. Direct PostgreSQL TCP remains unavailable
in the Codex Cloud environment. No production deployment or Phase 2 work.

| Domain | Status | Evidence / remaining work |
|---|---|---|
| Repo and monorepo | PASS | Existing repo preserved, workspace opened, no new repository |
| Go API | PASS | Local and GitHub-hosted /health and /ready passed. Financial POSTs returned 405 |
| PostgreSQL local | PASS | Clean PostgreSQL 16.16 migrations and RLS/constraints test |
| Supabase cloud MCP | PASS | QbitExchange discovered, two migrations applied, RLS and restricted grants verified |
| Hosted Go pool | PASS | Verified TLS, authentication, read-only default, pool reuse and gateway readiness on GitHub Actions |
| Redis | PASS | Redis 8.0.2 PONG and gateway Redis probe ok in this run |
| Website | PASS | Production Next build, browser interaction and HTTP route checks |
| Trading website | PASS | Production Next build and HTTP route checks, synthetic layout only |
| Admin | PASS | Production Next build, protected routes redirect; no default auth |
| Mobile | PASS | Flutter analysis, widget test, Android debug APK and unsigned iOS debug build passed. No signing or device test. |
| Docker Compose syntax | PASS | Compose CLI config validation |
| Docker runtime | PASS | All services and SQL assertions passed in GitHub Actions run 51912910324 |
| CI | PASS at 935fd68 | Hosted backend, Compose, web and both mobile targets verified. See TEST_REPORT.md for individual runs. |
| Real-money operations | PASS (disabled) | startup flags, no writes, DB constraints, disabled UI |
| Phase 2 readiness | BLOCKED | Explicit authorization required. Work stopped at Phase 1 |

The web previews use synthetic market fixtures; no provider calls, authentication,
user money, paper execution, wallets or administrative capabilities are active.
The reserved service directories identify future module boundaries, not
implemented features. See TEST_REPORT.md and TASKS.md for detailed checks.
