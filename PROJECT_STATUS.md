# Qbit Exchange — Phase 1 checkpoint

**Date:** 2026-12-26 (Asia/Kolkata)

**Repository:** https://github.com/GGaneshP/exchange · branch codex/phase1-verification (base main) · public
(visibility unchanged; recommend private, approval required).

The exact checked-out checkpoint ID is obtained with `git rev-parse HEAD`;
the foundation commit is published only after local verification. Do not
advance to Phase 2 automatically.

| Domain | Status | Evidence / remaining work |
|---|---|---|
| Repo and monorepo | PASS | Existing repo preserved, workspace opened, no new repository |
| Go API | PASS | Local readiness passed. Hosted /health 200 and /ready 503. Financial POSTs returned 405 |
| PostgreSQL local | PASS | Clean PostgreSQL 16.16 migrations and RLS/constraints test |
| Supabase cloud MCP | PASS | QbitExchange discovered, two migrations applied, RLS and restricted grants verified |
| Hosted Go pool | BLOCKED | Both runtime variables present. TCP 5432 refused before TLS. See DATABASE.md |
| Redis | PASS | Redis 8.0.2 PONG and gateway Redis probe ok in this run |
| Website | PASS | Production Next build, browser interaction and HTTP route checks |
| Trading website | PASS | Production Next build and HTTP route checks, synthetic layout only |
| Admin | PASS | Production Next build, protected routes redirect; no default auth |
| Mobile | PASS | Flutter analysis, widget test, Android debug APK and unsigned iOS debug build passed. No signing or device test. |
| Docker Compose syntax | PASS | Compose CLI config validation |
| Docker runtime | PASS | All services and SQL assertions passed in GitHub Actions run 51912910324 |
| CI | PASS at 60d2fd6 | Hosted backend, Compose, web and both mobile targets verified. See TEST_REPORT.md for individual runs. |
| Real-money operations | PASS (disabled) | startup flags, no writes, DB constraints, disabled UI |
| Phase 2 readiness | BLOCKED | Phase 1 must close its remaining checks; user authorization required |

The web previews use synthetic market fixtures; no provider calls, authentication,
user money, paper execution, wallets or administrative capabilities are active.
The reserved service directories identify future module boundaries, not
implemented features. See TEST_REPORT.md and TASKS.md for detailed checks.
