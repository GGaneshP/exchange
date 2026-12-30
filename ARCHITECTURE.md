# Architecture — Phase 2

[Authentication](docs/AUTHENTICATION.md) connects browser cookies and mobile bearer requests to Go, Supabase Auth and a session-gated PostgREST RPC over HTTPS. No database owner key is required. The independent health pool still uses PostgreSQL TCP.

## Implemented development foundation

- **apps/website:** Next.js, React, TypeScript, Tailwind, original shared UI
  primitives (Shadcn-style Slot + utility class composition). Marketing and
  markets pages; account flows and draft legal layouts.
- **apps/trading-web:** responsive synthetic catalog, Lightweight Charts
  visual-only candles, locked order ticket and wallet/profile layouts.
- **apps/admin:** independent Next.js app. A server proxy and protected route
  layout gate staff pages. The database checks live MFA and permissions on each request.
- **apps/mobile:** Flutter/Dart source, navigation, themes, sandbox layouts and
  read-only health client. Native runners included. See TEST_REPORT.md for build status.
- **services/api-gateway:** Go HTTP API, request IDs, JSON logging, bounded
  per-address rate limit, explicit CORS, config guard, pgx pool and Redis client.
  Read-only mock provider interface. Liveness is independent of dependencies;
  readiness is fail-closed when either PostgreSQL or Redis cannot be reached.
- **packages/**: shared instrument/types, sandbox configuration, read-only API
  client, UI/style primitives.
- **supabase/**: authoritative migration with auth identity foreign key,
  admin metadata, catalog, audit log and disabled feature flags; tested on
  a disposable PostgreSQL database with a local-only Auth shim.
- **infrastructure/**: Docker Compose for local-only app/API/database/cache,
  reserved monitoring and proxy boundaries. No public deployment.

```text
Website ─────────┐
Trading website ─┼─ shared synthetic catalog / read-only API client
Mobile (sandbox) ┘             │
                          Go API :8080
                       /                \
                pgx pool                 Redis
               PostgreSQL              readiness
Admin app ── server deny-by-default with AAL2 and live grants
```

The frontend currently uses bundled synthetic fixtures; the shared API client
provides a GET-only integration seam. No market price is a live quote and
order execution is disabled.

## Planned boundaries (not working features yet)

Live read-only provider adapters (Phase 3); wallet/ledger/
payment sandbox (Phase 4); Rust execution (Phase 5); risk and backend
monitoring (Phase 6); customer/admin/mobile expansions (Phases 7–9);
FastAPI/analytics/developer API (Phase 10); security/performance/approval
and deployment (Phases 11–12). REST first; WebSocket, gRPC, ClickHouse,
Prometheus/Grafana when warranted by the roadmap.

Do not introduce microservices, live trades or unnecessary infrastructure
before their authorized phases.
