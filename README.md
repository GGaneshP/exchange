# Qbit Exchange

Development workspace for Qbit Exchange. This repository is intentionally
sandbox-only; it does not implement or permit real-money transactions.

## Status

Phase 1 has started with repository and safety preflight work. The project
Master Prompt and acceptance criteria must be supplied before choosing the
application architecture or claiming Phase 1 completion.

## Local preflight

The baseline uses Python 3.10+ standard library tooling only (not a decision
about the application stack).

```sh
python3 scripts/check_sandbox.py
python3 -m unittest discover -s tests -v
```

Do not commit credentials or copy production credentials into this workspace.
See [development workflow](docs/development.md) and
[database migration policy](supabase/migrations/README.md).
