# Phase 1 tasks

## Delivered and verified locally

- [x] Preserve and use existing GitHub repository, establish monorepo.
- [x] Versioned PostgreSQL foundation migration; nine instruments, RLS tests.
- [x] Go API, local PostgreSQL/Redis readiness, fail-closed env and access tests.
- [x] Public site and trading preview (light/dark themes, chart and disabled orders).
- [x] Locked admin login and protected module layouts.
- [x] Flutter Dart source and test scaffold (not build-verified).
- [x] Dockerfiles, Compose file, local setup, persistent volumes and health checks.
- [x] Environment example, secret preflight, CI workflow and project documentation.

## Blocked / checkpoint action

- [ ] User connects official Supabase integration. Discover QbitExchange; obtain
  approval if new free project required. No changes to unrelated projects.
- [ ] Validate authorized cloud PostgreSQL connectivity, TLS, pooling,
  least-privilege role and migration history; apply and verify migration.
- [ ] Generate platform runners and lockfile using Flutter SDK, run analyze,
  widget tests and Android build. iOS only on macOS/Xcode.
- [ ] Run Compose build/up with Docker daemon access; confirm all health checks.
- [ ] Verify GitHub Actions remote runs after commit.
- [ ] Review public repository visibility with user; never change it unilaterally.
- [ ] Obtain explicit approval to close Phase 1 and start Phase 2.

No API/provider/payment keys needed for Phase 1 synthetic development. No
credentials should be pasted into chat, committed or printed; connect accounts
through authorized integration workflows.
