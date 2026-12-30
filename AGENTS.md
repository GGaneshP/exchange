# Qbit Exchange — repository instructions
Continue development exclusively in Codex Cloud.


Read `docs/MASTER_PROMPT.md`, `docs/PHASE_01.md`, `PROJECT_STATUS.md` and
`TASKS.md` before changing anything. The Master Prompt is authoritative.

- Work in the existing GGaneshP/exchange repository; preserve history/settings.
  No additional repository, force push, branch deletion or visibility change.
- Phase 2 is authorized by docs/PHASE_02.md. Read docs/AUTHENTICATION.md.
  Stop before Phase 3 and wait for explicit approval.
- No live trading, external order routing, real deposits/payouts, options or customer OTP.
  No real credentials, customer data, production services, or public deployment.
- Binance and Upstox only; read-only market data. Real provider feeds are Phase 3.
  Clearly label synthetic market fixtures.
- Financial calculations in later phases must be fixed-point, deterministic,
  and backed by atomic immutable ledger entries. Never allow admin price or
  balance manipulation.
- Supabase migrations are versioned. Inspect the authorized QbitExchange
  development project and migrations via MCP before applying anything.
  Never create a cloud project, paid resource or destructive operation without
  separate approval; never apply the local auth stub to Supabase.
- Admin access remains deny-by-default until valid strong-MFA authentication and
  server-side permissions exist. Never seed a default administrator.
- Use original interface design. Layouts and reserved boundaries are not
  completed features. Record actual PASS/FAIL/BLOCKED test outcomes.
- Run the relevant unit tests, builds, database access tests and secret preflight;
  commit verified changes, update docs and publish only to authorized branches.

The repository is currently public. Do not put keys, tokens or sensitive
configuration in any tracked file. Actual local environment variables belong
in ignored `.env` files; never print them in logs.
