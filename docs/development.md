# Development workflow

## Guardrails

- Continue in the existing `GGaneshP/exchange` repository. Preserve existing
  files and history; never force-push over other work.
- Treat the repository as public. Never commit keys, passwords, access tokens,
  connection strings containing credentials, or production/customer data.
- Keep real-money deposits, withdrawals, payments, settlement, funding and
  order execution disabled. The preflight rejects a non-sandbox configuration;
  it does not yet protect an application that has not been built.
- Enable no real-money functionality until required approvals have been
  documented and implementation is separately authorized, security reviewed,
  and tested.

## Phase 1 preflight

- Establish a repository baseline and ignore local secrets.
- Validate the sandbox-only configuration with local tests.
- Maintain versioned migration files under `supabase/migrations/`.
- Obtain the Master Prompt, confirm its Phase 1 scope and architecture, and
  implement the specified requirements with tests.
- Connect the authorized development Supabase project through MCP; inspect its
  schema and migration history before applying changes. No database credentials
  should be committed.

## Each phase

1. Read the current spec, repository status and migration history.
2. Implement the phase with focused tests and update documentation.
3. Review changes for secrets, safety and compatibility.
4. Run the required checks; record any tests that cannot run.
5. Commit and push verified changes without overwriting others' work.

The current preflight is not a completed application or a compliance approval.
