# Supabase migrations

The initial SQL migration creates the Phase 1 identity metadata, administration,
market catalog and feature controls. It uses Supabase Auth's existing
`auth.users` and `auth.uid()`; it does not implement sign-up or token issuance.

Local Postgres uses the **local-only** auth compatibility bootstrap in
`infrastructure/docker/local-auth-bootstrap.sql`. Never apply that bootstrap to
Supabase. Verify the migration against an isolated clean database and run
`tests/foundation_db.sql` there before any cloud apply.

Use chronological SQL filenames. Inspect the intended project and migration
history through MCP before applying; never use production data or credentials
in test migrations. New cloud resource creation requires approval.
