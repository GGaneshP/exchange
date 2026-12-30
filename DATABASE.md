# Phase 2 database changes

Migration 20261226122012_phase02_accounts.sql ran once via Supabase MCP after clean local testing. There were no existing Auth users at migration time. Do not assume backfill for another installation. The hosted public schema has 21 RLS tables. Read the foundation section below as historical.

Auth insert and verification synchronize the UUID, profile and settings. A unique wallet_provisioning row enables a fixed INR 100,000 demo display without a ledger or money movements. user_devices, security_events, kyc_sandbox and user_settings complete the five new tables. Security events and audit rows capture status and review history. Timestamps use timestamptz.

Direct authenticated identity and profile reads have been revoked. qbit_account uses an empty search path, a caller-derived actor and row locking. Only authenticated clients can invoke it. Auth tables remain provider-owned. Catalog access is unchanged. The prior password and verification token tables stay unused. Never insert test users directly on the hosted project.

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
psql -v ON_ERROR_STOP=1 -f supabase/migrations/20261226122012_phase02_accounts.sql
psql -v ON_ERROR_STOP=1 -f tests/foundation_db.sql
psql -v ON_ERROR_STOP=1 -f tests/accounts.sql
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

### Shared Session Pooler verification

1. In the running Codex Cloud environment, bind a vault secret to the direct
   runtime variable `DB_PASSWORD` for the backend. Use the rotated database
   password of the project postgres role. Enter the raw value only in secure
   settings. Do not encode it, use a frontend variable or put it in a setup script.
2. Set `SUPABASE_PROJECT_REF` to the development project's reference and leave
   `DATABASE_URL` empty. The gateway constructs the shared pooler username
   from the postgres role and project reference. It uses the eu-central-1
   session host configured in Go, port 5432 and database postgres. The password
   is assigned directly to pgx after parsing. Certificate and hostname
   verification are required. No plaintext fallback is allowed.
3. Ensure the runtime supports outbound PostgreSQL TCP on port 5432 to the
   configured host. Check project network restrictions and approved egress
   addresses if refused. HTTP access to MCP alone cannot validate this route.
4. From services/api-gateway run
   `QBIT_VERIFY_POOL=1 go test -count=1 ./internal/config -run '^TestDatabasePoolReuse$'`.
   This checks a read-only session, verified TLS in password mode and two
   acquisitions using one physical connection. With local Redis available,
   run `HTTP_ADDR=127.0.0.1:8081 go run ./cmd/server` and check
   `curl -fsS http://127.0.0.1:8081/ready` from another terminal.
   Compose intentionally remains isolated from hosted credentials.

The postgres role is privileged. Read-only session defaults are reversible.
Limit this credential to development verification and remove its binding after
testing. For ongoing health checks use the restricted qbit_health role through
the existing DATABASE_URL mode with sslmode=verify-full, the same project
reference and DB_PASSWORD unset. Never apply the local auth stub to Supabase.

### Diagnosing a refused connection

At implementation commit `60d2fd6`, both runtime variables were present.
The configured host resolved but refused TCP 5432 inside and outside the
command sandbox. This happens before the TLS handshake and password exchange.
Check the Cloud network's outbound PostgreSQL policy and the project's
approved source addresses. Retest from an authorized route with verify-full.
Require the reuse test to pass and /ready to return HTTP 200 with both
dependencies healthy. Migration history is current. No SQL replay is needed.

### GitHub Actions verification

The dedicated **Phase 1 Supabase verification** workflow runs on changes to
its own file on the trusted codex/phase1-verification branch. It has no PR
trigger. It checks PostgreSQL TLS before authentication and reports missing
secrets by name. Codex Personal vault entries do not populate GitHub Actions.

For a reviewed revision only, use GitHub Settings → Secrets and variables →
Actions → Repository secrets. Set DB_PASSWORD and SUPABASE_PROJECT_REF for
the authorized development project only. Use temporary credentials, review
other workflows with repository secret access and remove the bindings after
verification. The password mode uses a privileged database account with
reversible read-only defaults. Never add production credentials.

After saving both secrets, re-run the failed job on the reviewed commit.
GitHub may require a new push to load newly created repository secrets.
Manual dispatch requires the workflow to exist on the default branch.
The Go test verifies two acquisitions of one TLS session. The gateway must
also return healthy and ready with Redis. No migrations, fixtures or financial
writes are run. Runner success does not change Codex Cloud TCP policy.

The shared pooler uses the [Supabase public root CA](https://supabase-downloads.s3-ap-southeast-1.amazonaws.com/prod/ssl/prod-ca-2021.crt).
The verification workflow checks the published file against a pinned SHA-256
digest and supplies PGSSLROOTCERT to pgx and the TLS probe. For local password
mode point PGSSLROOTCERT at the same verified file. Keep verify-full enabled.
Review any CA rotation against official Supabase documentation before changing
the pin.
