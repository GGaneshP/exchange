# Database foundation

Primary cloud target: Supabase PostgreSQL, development project named
`QbitExchange`. The existing project was inspected through Supabase MCP before applying both
migrations. Its public schema and migration history were empty. The foundation
filename now matches the version assigned by Supabase. For an existing local
installation of the old 20261226000100 schema, skip the identical foundation
SQL. Use a separate clean Compose project for a fresh verification.

## Versioned schema

`supabase/migrations/20261226065529_phase01_foundation.sql` creates these 16
tables: users, user_profiles, user_sessions, email_verification_tokens,
password_reset_tokens, roles, permissions, role_permissions, user_roles,
admin_users, system_settings, audit_logs, market_segments, instruments,
api_providers, feature_flags. The extra role_permissions join table supports
normalized future RBAC. No wallet or trading tables are introduced yet.

- `public.users.id` references `auth.users.id`. Supabase Auth owns passwords
  and link issuance in Phase 2; no duplicate password/tokens are stored.
- Reserved token tables contain unique exactly-32-byte digests and expiry/use
  metadata. The foundation does not issue or consume tokens.
- Every table enables RLS and explicitly revokes client writes. Authenticated
  users can select only their own identity/profile using `auth.uid()`.
  Anonymous/authenticated clients can read the synthetic catalog only.
  Admin, authorization, token, audit and configuration tables have no client grants.
- Audit update/delete rejected by a trigger; later services need restricted
  append-only roles. A DB owner can still administer the database, so this
  is not a tamper-proof external audit system.
- Administrative enablement, provider activation, live flags and synthetic-only
  instrument constraints fail closed at the DB layer. No payment information.
- Nine catalog instruments: BTC, ETH, SOL, XRP, BNB (Binance); GOLD, SILVER,
  CRUDEOIL, NATURALGAS (Upstox). Catalog definitions only, no contract or quote feed.
- Current balance is only a configured illustrative INR 100,000; there are no
  authoritative financial balances. Later financial tables use fixed-point
  precision, indexes, atomic posting and restricted service roles.

## Local fallback and test

A clean isolated native PostgreSQL 16.2 instance was used. Only locally,
`infrastructure/docker/local-auth-bootstrap.sql` provides the minimum
`auth.users`, `auth.uid()` and roles shape for migration tests. It is not
authentication and must never be applied to Supabase. Test:

```sh
psql -v ON_ERROR_STOP=1 -f infrastructure/docker/local-auth-bootstrap.sql
psql -v ON_ERROR_STOP=1 -f supabase/migrations/20261226065529_phase01_foundation.sql
psql -v ON_ERROR_STOP=1 -f supabase/migrations/20261226065754_phase01_health_role.sql
psql -v ON_ERROR_STOP=1 -f tests/foundation_db.sql
```

Set connection details securely via your shell or a local credential store.
Run on a clean disposable database, not an existing project. The test data
is rolled back. The health service role only needs a connection and no table
mutations. Compose uses a separate health password.

## Codex Cloud connection

Both migrations are recorded in QbitExchange. The health role migration grants
CONNECT, limits sessions to five and defaults transactions to read only. It
sets no password. MCP verified no table access or RLS bypass for this role.
MCP runs as a management connection and cannot stand in for the Go pool.

1. Set a unique password for qbit_health through a secure database administration
   channel. Store the resulting session pooler URI as a backend-only DATABASE_URL
   secret in Codex Cloud. Never use a project owner password or service key.
2. Set SUPABASE_PROJECT_REF to the exact development project reference. Use
   the dashboard's session pooler host, port 5432, database postgres, username
   qbit_health.<project-ref>, URL-encoded password and sslmode=verify-full.
   Point sslrootcert at a trusted CA file if required. No additional URL options
   are accepted. Keep REDIS_URL local or use rediss for remote Redis.
3. Run the gateway directly with these bindings and check GET /ready for both
   dependencies. Compose deliberately uses its isolated local database. Never
   send the local auth bootstrap or SQL test fixtures to a hosted project.
