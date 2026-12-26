# Database foundation

Primary cloud target: Supabase PostgreSQL, development project named
`QbitExchange`. **Cloud authorization, project discovery, pooling and migration
application remain blocked:** no Supabase MCP connection is currently active.
Never create a project or apply to another project without approval.

## Versioned schema

`supabase/migrations/20261226000100_phase01_foundation.sql` creates these 16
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
psql -v ON_ERROR_STOP=1 -f supabase/migrations/20261226000100_phase01_foundation.sql
psql -v ON_ERROR_STOP=1 -f tests/foundation_db.sql
```

Set connection details securely via your shell or a local credential store.
Run on a clean disposable database, not an existing project. The test data
is rolled back. The health service role only needs a connection and no table
mutations. Compose uses a separate health password.

## Cloud connection checkpoint

1. Connect Supabase MCP through account authorization; do not paste tokens.
2. Discover existing development projects and reuse QbitExchange if present.
3. If absent, stop for approval before creating a free development project;
   prefer an India region if available.
4. Verify the exact project scope, PostgreSQL connectivity, migration history,
   least-privilege roles and secure pooler settings.
5. Apply reviewed migration only to that authorized development project and
   verify RLS, table catalog and flags. Keep all database URLs/passwords private.
6. Use TLS hostname validation for remote PostgreSQL (sslmode=verify-full with
   trusted CA), TLS Redis where remote, and max five API pool connections at
   this stage. Never substitute a service-role key in a browser.
