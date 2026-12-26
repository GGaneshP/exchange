# Qbit Exchange

**Next-Generation Multi-Asset Futures Trading Platform**

Phase 1 development foundation — original web applications, a read-only Go API,
local PostgreSQL/Redis integration, versioned Supabase schema and mobile source.
**Not a deployed exchange or financial service.** Authentication, trading
execution, wallets and monetary operations are disabled; all prices are synthetic.

## Quick start

Requirements: Node 24, pnpm, Go 1.26, Docker with Compose (for local database/cache)
and, for mobile, Flutter with the relevant platform SDK. See [deployment setup](DEPLOYMENT.md)
for Linux and Windows and [test results](TEST_REPORT.md) for constraints.

```sh
cp .env.example .env
# Set two unique, URL-safe local-only passwords in your ignored .env:
# POSTGRES_PASSWORD and QBIT_DB_HEALTH_PASSWORD
docker compose config --quiet
docker compose up --build
```

Local applications (when started):

| Application | URL |
|---|---|
| Public website | http://localhost:3000 |
| Customer trading workspace | http://localhost:3001 |
| Admin (access locked) | http://localhost:3002 |
| Go API health | http://localhost:8080/health |
| Go API readiness | http://localhost:8080/ready |

No public deployment is authorized. Docker ports bind to loopback.

## Development without Docker

```sh
pnpm install --frozen-lockfile
pnpm build
pnpm typecheck
pnpm --filter @qbit/website dev
# other terminals:
pnpm --filter @qbit/trading-web dev
pnpm --filter @qbit/admin dev
```

Run the backend from `services/api-gateway` with `go run ./cmd/server`.
Set `DATABASE_URL` and `REDIS_URL` locally for readiness; never commit them.
Run `go test ./...` and `go vet ./...` from the same directory.
The web applications contain a synthetic preview fallback and do not require
working customer authentication or cloud resources.

## Persistent checkpoint

- [Master Prompt (full specification)](docs/MASTER_PROMPT.md)
- [Phase 1 instructions](docs/PHASE_01.md)
- [Project status](PROJECT_STATUS.md) and [tasks](TASKS.md)
- [Architecture](ARCHITECTURE.md), [database](DATABASE.md), [API](API_DOCUMENTATION.md)
- [Security](SECURITY.md), [test report](TEST_REPORT.md), [changelog](CHANGELOG.md)
- [Agent instructions](AGENTS.md)

The existing repository is `GGaneshP/exchange`. Phase 2 must not start
automatically. Cloud Supabase access and unverified environment checks remain
explicit checkpoint blockers.
