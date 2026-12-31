# Phase 2 verification

The Phase 1 results below are historical. [Draft PR #2](https://github.com/GGaneshP/exchange/pull/2) targets the verified Phase 1 branch. [CI for d31860e](https://github.com/GGaneshP/exchange/actions/runs/51947483204) built the Android debug app and passed web, backend and Compose. Check the PR's latest Actions results for the current commit and unsigned iOS build.

| Scope | Evidence | Result |
|---|---|---|
| Hosted account RPC boundary | Migration 20261227062542 applied. Invoker entry point, anonymous execution denied, authenticated private schema usage denied. Security Advisor cleared the executable definer warning. | PASS |
| Leaked password protection | Security Advisor still reports this warning. [Supabase requires Pro or higher](https://supabase.com/docs/guides/auth/password-security). Project remains on Free. | BLOCKED |
| Hosted refresh rotation | Normal Chrome retained the same application session after POST /api/v1/auth/refresh. Supabase recorded a refresh, one retired token and one current token. Only counts were inspected. | PASS |
| Hosted targeted revocation | The operator revoked the Incognito session from normal Chrome. Incognito returned to login on reload. Normal Chrome retained device access. The database confirmed only the targeted session of the tested pair was marked revoked. | PASS |
| Development Supabase | Migration 20261226122012 listed, trigger enabled, 21 RLS tables, anonymous execute denied, zero seeded admins | PASS |
| Hosted Auth discovery | Settings and ES256 JWKS 200, email confirmation required, anonymous RPC 401 | PASS |
| Local Auth server with Mailpit | Synthetic registration, duplicate identity count, unverified denial, single-use confirmation, password login, wrong password, reset, global logout, replay denial and verified TOTP session | PASS |
| Go gateway with mocked Auth | Race tests, vet, build, issuer, audience, signature, expiry, password validation, generic mail responses, forged state rejection, CSRF header, cookie flags, limiter, mocked expired links | PASS |
| PostgreSQL with local Auth fixtures | Session expiry and revocation, restriction checks for suspended accounts, cross-user isolation, metadata escalation denial, MFA gate, KYC review, profile and settings, wallet uniqueness and audit | PASS |
| Next.js and Chromium | Three builds and typechecks, browser smoke including simulated login and inert markup, locked orders and unauthorized staff redirects | PASS |
| Flutter local | Analyzer and widget regression test for sandbox navigation and disabled operations | PASS |
| Hosted Google login | Verified Google identity and matching live Auth and application sessions, profile and demo wallet | PASS |
| Hosted staff | Verified live AAL2 session, verified TOTP factor, application admin session and matching admin.login audit record | PASS |
| Shared preview | Browser test with synthetic responses loaded customer and audit rows with the staff asset prefix. The operator confirmed the live customer list after refresh | PASS |
| Isolated Auth and PostgREST | Dual-inbox email change, expiry and replay, refresh rotation, second-device revocation after refresh, auditor before and after MFA, one wallet per verified account | PASS |
| Private gateway | Auth configuration detected, anonymous admin API returned 401, temporary enrollment returned 410 and all six financial and options switches were off | PASS |
| Local role checks | tests/account_roles.sql runs 42 authorization cases on a disposable database | PASS |
| Android account sandbox | Login, registration, recovery navigation and form validation passed in Flutter. Synthetic mobile callback accepted and duplicate parameters rejected. Hosted email delivery and on-phone Google sign-in are unverified. | PARTIAL |
| Android API 35 emulator | [Run 52697343426](https://github.com/GGaneshP/exchange/actions/runs/52697343426) restored a synthetic SDK session after force-stop, cleared secure storage and handled package-targeted cold and warm links. | PASS |
| Native registration | Android HTTPS filter, backup flag, three paths, iOS entitlement and both Flutter routing flags match the sandbox configuration. This is a static check. | PASS |
| SDK recovery | Fresh Supabase Auth client recovered a valid session, refreshed an expired fixture and rejected a revoked fixture. HTTP and secure storage were mocked. | PASS |
| Flutter callback validation and session storage | Approved and malformed URL fixtures, session restoration and PKCE key removal using mock storage | PASS |
| Android and iOS device tests | Approved HTTPS association host, signing identities and mobile test devices pending | BLOCKED |
| Branded email | Isolated Auth used Qbit confirmation, recovery and dual address-change links. The test consumer rendered five notifications and suppressed duplicate event IDs during replay. | PASS |
| External delivery | Durable consumer, SMTP approval and hosted delivery pending | DEFERRED |
| Mobile SDK | Mock HTTP tested signup, unconfirmed access denial, recovery, password login, PKCE exchange, scoped profile, settings and KYC operations, logout request and denied RPC. | PASS |

### Phase 2 engineering review

Go race tests and vet, six Python checks, Flutter analysis and nine Flutter tests passed. The isolated provider suite passed 65 checks. Sandbox and tracked-file secret checks passed. The review covered session cookies, JWT validation, origin checks, authorization, MFA and mobile callback validation. Extra callback credentials and blank token hashes are now rejected. An older initial link cannot supersede a link already handled from the stream.

The hosted security advisor still reports leaked password protection. Neither temporary pooler variable was present in the verification process. This does not verify removal from GitHub or the Codex Personal vault. The Phase 1 verification workflow requires fresh credentials if intentionally rerun. Signed devices, domain ownership, secret removal and independent release review remain open.

Reproduce local provider tests with bash scripts/test_auth_local.sh. The gateway tests use a mock HTTP provider separately from the local Auth container. The browser smoke test mocks account responses. These do not establish complete end-to-end hosted user authentication. Temporary repository Actions secret management returned HTTP 403. Follow docs/SUPABASE_AUTH_SETUP.md for cleanup. Phase 3 remains blocked.

# Phase 1 verification in Codex Cloud

## Hosted verification at 777d937 — PASS

[GitHub Actions job 160601407084](https://github.com/GGaneshP/exchange/actions/runs/51941815028/job/160601407084)
passed after both repository secrets were configured. The runner verified
the pinned Supabase CA, PostgreSQL on TCP 5432, certificate chain and hostname.
The compiled gateway test authenticated using pgx and verified a read-only
default and two acquisitions using one physical connection. The actual gateway
returned healthy and ready with both hosted PostgreSQL and local Redis OK.

The supplied account is privileged. A read-only default does not restrict
its grants. Use the scoped health role for routine access. The hosted check
ran no migrations or financial writes. A separate MCP read confirmed both
migration versions, 16 RLS tables, zero client-writable tables, nine synthetic
instruments and zero enabled flags. Direct TCP from Codex Cloud remains blocked.

[Full CI on 935fd68](https://github.com/GGaneshP/exchange/actions/runs/51920780578)
passed all five jobs. The changes since then add the dedicated verification
workflow and documentation. No application code changed.

## Historical Codex Cloud connection attempt at 60d2fd6 — BLOCKED

[CI run 51917663274](https://github.com/GGaneshP/exchange/actions/runs/51917663274)
passed backend-db, web, Compose, Android and iOS. CI uses isolated dependencies.
The hosted check remains separate.

- **PASS** Supabase MCP returned migration versions 20261226065529 and
  20261226065754. Read-only queries confirmed RLS on 16 of 16 public tables,
  zero tables writable by client roles, nine synthetic instruments, 12 disabled
  flags, zero enabled flags and zero admins. The health role has CONNECT,
  a five-session limit, a read-only default, no RLS bypass and no public table
  SELECT or DML privileges. No migration was applied.
- **PASS** Sandbox and tracked-file preflights and four Python tests.
- **PASS** Go 1.26.12 gateway build and Redis 8.0.2 PONG. The gateway returned
  HTTP 200 for /health, status, public config and instruments. Status reported
  synthetic sandbox mode and trading execution disabled. POST requests to
  orders, deposits and withdrawals each returned 405.
- **FAIL** Hosted /ready returned HTTP 503 with Redis ok and database unavailable.
  TestDatabasePoolReuse failed at the first acquisition.
- **BLOCKED** Both bindings are present. TCP 5432 returned ECONNREFUSED (111)
  in both sandboxed and unrestricted probes. Certificate verification,
  authentication, read-only session state and connection reuse remain untested
  on the hosted path. See DATABASE.md for the retry procedure.

## Foundation checks and earlier evidence

Continuation from 7c2f75a on 2026-12-26. See [PR 1](https://github.com/GGaneshP/exchange/pull/1/checks)
for the latest commit checks. Results below supersede the original report.

| Check | Outcome | Evidence |
|---|---|---|
| Go 1.26.12 | PASS | Race tests, vet, build, readiness with local restricted PostgreSQL role and Redis. POST orders, deposits and withdrawals returned 405. |
| Supabase MCP | PASS | Inspected empty development schema and history. Applied 20261226065529 and 20261226065754. Verified 16 RLS tables, no client writes, 9 synthetic instruments, 12 disabled flags, zero administrators and restricted health role. A read-only transaction as anon confirmed nine synthetic rows, no user reads and no catalog updates. |
| Session pool configuration | PASS locally | Raw password handling, certificate and hostname verification settings, five-connection cap and conflicting settings tested. Two local acquisitions reused one read-only connection. |
| Hosted gateway connection | BLOCKED | Both runtime variables present at 60d2fd6. DNS resolved, but TCP port 5432 returned ECONNREFUSED (111) both inside and outside the command sandbox. TLS, authentication and hosted pool reuse remain unverified. Both migrations confirmed through MCP without reapplication. |
| PostgreSQL 16.16 and Redis 8.2.13 | PASS | Fresh Docker initialization, rolled-back SQL tests and gateway readiness. |
| Node 24.22.3 and pnpm 11.25.0 | PASS | Frozen install, all Next production builds, typechecks and browser suite on native and containerized apps. |
| Docker 29.9.2 and Compose 2.40.3 | PASS | All six services passed together in CI. Rootless Cloud required temporary build proxy and CA settings. Local HTTP probes now bypass the proxy for loopback only. Disk limits required sequential web container recreation. |
| Flutter 3.50.4 and Dart 3.14.4 | PASS | SDK checksum verified, native runners and lockfile generated. Analyzer clean and widget test verified inactive trading and money movement controls. |
| Android debug APK | PASS | GitHub Actions mobile job passed twice, including dd03c55. Local Android SDK unavailable. |
| iOS unsigned build | PASS | [macOS job](https://github.com/GGaneshP/exchange/actions/runs/51913900599/job/160505238190) built the debug app without signing. No device or distribution test. |
| Python 3.12.14 and workflow | PASS | Four unit tests, sandbox preflight, tracked secret scan and actionlint 1.7.7. |
| GitHub Actions | PASS | [Run 51913241858](https://github.com/GGaneshP/exchange/actions/runs/51913241858) passed backend-db, web, compose and mobile at dd03c55. [Run 51913900599](https://github.com/GGaneshP/exchange/actions/runs/51913900599) verified iOS, web, Compose and backend on 232ae87. The initial Android attempt encountered HTTP 429 from Maven Central. The Android retry passed, completing all five checks. |

No public deployment or Phase 2 work. Git 2.56.1. Rust is reserved for Phase 5.
The Supabase integration used MCP. No standalone CLI is required for these checks.

## Historical report from the initial foundation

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

## Phase 2 follow-up and Phase 3 start

Flutter test suite passed (9 tests). Local sandbox and tracked secret checks passed. See PROJECT_STATUS.md for outstanding hosted access and physical device limitations. Phase 3 unit fixtures exercise decimal preservation, wrong contracts, unsupported assets, invalid prices, stale and future trades. No live feed or trading tests.
Go gateway race tests, vet and build passed with Go 1.26.12.

## Phase 3 market stream

- PASS — Go race suite, vet and build, including Redis 7.2.7 DB 14 expiry and warm restoration, WebSocket origin denial and snapshot delivery, stale-state transition, MCX rollover selection and a synthetic V3 protobuf frame.
- PASS — TypeScript, six Python tests, tracked secret and sandbox checks.
- PASS — Binance combined stream and history. Redis showed live frames for BTC, ETH, SOL, XRP and BNB against USDT. Chromium showed live one-minute candles, volume and depth on BTC and after switching to ETH.
- BLOCKED — Upstox live verification needs an authorized access token. Public MCX master download succeeded. No external trading operations or customer data involved.
- PASS — Chromium hid the quote on service stop, recovered live data on restart with Cloud networking inherited, and showed OFFLINE for the unconfigured commodity feed.
- PASS — Next.js optimized Trading Web build with the local market socket enabled.

## Phase 3 MCX calendar and contract checks

- PASS — Upstox public timings, including 2026-12-25 closure, 2026-12-27 Sunday, 2026-03-03 morning closure and evening session, and 2026-12-31 regular opening.
- PASS — Replayed the expiry timestamp of each standard GOLD, SILVER, CRUDEOIL and NATURALGAS future against the downloaded MCX catalog. Using underlying_symbol fixed the missing crude oil match and excluded smaller contract variants.
- PASS — Go race tests with disposable Redis, vet, build and secret scan.
- BLOCKED — UPSTOX_ACCESS_TOKEN absent. Authenticated V3 candle receipt and rollover on a running live feed are unverified. The explicit private smoke check is documented in services/market-data/README.md.
