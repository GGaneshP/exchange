# Development workflow

Read the [Master Prompt](MASTER_PROMPT.md), [Phase 1 brief](PHASE_01.md),
[agent instructions](../AGENTS.md) and [project checkpoint](../PROJECT_STATUS.md)
before making changes. Run relevant tests, secret preflight, migration/RLS
checks, and builds. Document unavailable tests honestly. Commit verified
changes to the existing repository without force-pushing, creating new
repositories or changing visibility.

Real-money functionality, external trade routing and public deployment are
not authorized. Current synthetic preview and placeholders remain clearly
identified. Stop at the Phase 1 checkpoint; do not start Phase 2 automatically.
