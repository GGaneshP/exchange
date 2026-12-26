# Supabase migrations

Keep reviewed forward SQL migrations in this directory, using filenames such as
`YYYYMMDDHHMMSS_description.sql`.

Before applying any migration, connect the Supabase MCP integration, identify
the authorized development project, inspect existing tables and migration
history, and establish the approved schema from the Master Prompt.

Test migrations and access policies against a disposable development database
before applying them to shared environments. Do not apply destructive changes
or production migrations without explicit authorization. Never store secrets or
customer data in migrations.

No schema migrations have been authored or applied yet; both the approved schema
and the development Supabase connection are pending.
