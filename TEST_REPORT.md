# Phase 1 verification report

**Date:** 2026-12-26. **Environment:** Linux x86-64, isolated development workspace.
No production deployment, customer account, live provider or financial operation.

## Toolchain inventory (actual observed versions)

| Tool | Version / status |
|---|---|
| Git | 2.56.1 |
| GitHub | PASS: account GGaneshP, repo exchange, push/pull access, public, main |
| Node.js | 24.24.0 |
| pnpm | 11.25.0 |
| Next.js / React / TypeScript | 16.5.3 / 19.3.1 / 6.0.3 (lockfile) |
| Go | 1.26.12 — verified official download SHA-256; temporary workspace toolchain |
| Rust / Cargo | 1.101.0 / 1.101.0 — temporary rustup installation; no Phase 5 engine |
| Python | 3.12.16 |
| Dart | 3.14.5 — standalone SDK; official archive checksum endpoint unavailable |
| Flutter | BLOCKED — official release metadata/archive returned HTTP 404 |
| Docker CLI / Compose | 28.5.2 / v2.39.4 — CLI installed temporarily; daemon socket denied |
| PostgreSQL / client | 16.2 — local test binaries from pgserver 0.1.4 |
| Redis | 8.2.3 — local compiled test server |
| Supabase CLI | 3.8.0 (npm exec version) |
| Supabase MCP | BLOCKED — account connection/authorization required |
| Browser | Chromium 158 headless + Playwright 1.62.1 |

The toolchains are local/temporary, not committed. Do not confuse installed
clients with cloud connectivity. No paid services purchased.

## Verification results

| Check | Result | Evidence |
|---|---|---|
| Go build, go test, go vet | PASS | Compiled API; configuration and HTTP tests passed |
| Python baseline tests | PASS | 4/4 tests, preflight rejects enabled real-money flag |
| PostgreSQL clean migration | PASS | Fresh native PostgreSQL 16.2; 16 tables, 9 catalog rows, disabled flags |
| SQL access-control regression | PASS | Own-profile isolation, anon catalog, denied identity/admin writes/reads, audit update and live flag rejection |
| Actual PostgreSQL/Redis readiness | PASS | Local restricted health role, Redis PING, GET /ready returned 200 with both ok |
| API endpoints | PASS | /health, /ready, /api/v1/status, /api/v1/config/public, /api/v1/instruments |
| API fail closed | PASS | POST deposit rejected 405; untrusted CORS 403; rate limit, remote TLS validation, disabled live flags tested |
| Website build | PASS | Next production build and TypeScript, eight page URLs returned 200 |
| Trading website build | PASS | Next production build and TypeScript, dashboard/markets/wallet/profile HTTP checks |
| Admin build/access | PASS | Next production build and TypeScript; all eight protected paths redirected 307 to locked login |
| Browser interaction | PASS | Responsive landing at desktop/mobile, market filter, theme toggle, rendered candlestick canvas, market selection, disabled order/auth buttons, admin redirects, no JS errors |
| Docker Compose config | PASS | v2.39.4 `docker-compose config --quiet` using temporary dummy values |
| Docker runtime | BLOCKED | Docker daemon socket operation not permitted, so image build and container health not verified |
| GitHub Actions workflow syntax | PASS | actionlint 1.7.7; CI defined, remote run not yet verified at commit |
| Dart syntax/format | PASS | dart format parsed Dart app, client and widget test; missing Flutter lint package expected |
| Flutter analyze/widget tests/APK | BLOCKED | Flutter official SDK metadata/archive unavailable; platform runners not generated |
| iOS build | BLOCKED | No macOS/Xcode in execution environment |
| Live Supabase cloud integration | BLOCKED | MCP unconnected; project lookup, remote pool/TLS/roles, migration application pending |
| Secret preflight | PASS | Tracked file heuristic check; no production secrets supplied; not a complete security audit |

Reproduce web checks after starting the three built apps:
`pnpm exec playwright install chromium`, then `pnpm test:web`.
If using an approved local Chromium binary, set QBIT_CHROMIUM_PATH.
For DB tests, follow DATABASE.md with a disposable clean DB.
Remote CI, actual Supabase and Docker image runtime checks must not be
claimed PASS until observed. Phase 1 is a **partial checkpoint**, not complete.
