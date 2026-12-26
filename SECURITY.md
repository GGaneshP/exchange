# Security controls and unresolved prerequisites

Phase 1 is a local sandbox, not an authorized exchange.

- Server startup rejects live trading, real deposit/withdrawal, external
  routing, provider activation, options, OTP and AI flags. No write routes
  or execution/financial modules exist. Changing flags alone cannot activate them.
- Administrative proxy and protected server layout deny all admin routes.
  No administrator credentials are seeded. Login/registration forms are
  disabled and do not collect or transmit sensitive data.
- RLS and explicit revocation protect public foundation tables; catalog only
  and own-profile reads are allowed. No plaintext passwords/token storage.
- PostgreSQL max pool size five; Redis bounded pool. Remote database requires
  `sslmode=verify-full` and remote Redis requires TLS. Local Compose uses an
  isolated development DB/cache and health-only role, bound to loopback.
- CORS allowlist, request IDs, request timeouts, rate limiting and graceful
  shutdown are baseline controls, not a production security certification.
- `.gitignore`, `.dockerignore` and tracked-file secret preflight help
  prevent leaks. Actual credentials stay out of Git and frontend code.
  Local CI scanner is heuristic, not a complete security audit.
- Repository is **public**. Private visibility recommended; changing
  visibility needs explicit approval. No private credentials or customer data
  should appear in this repository.
- Binance/Upstox may only be used for read-only market data. No live adapter
  is active. Verify licensing and redistribution before any public deployment.
- No actual payment services, regulatory authorization, KYC collection,
  account funding, or live financial functionality.

Before any future live capability: obtain required regulatory/payment approvals
and independent financial/security review, validate licensing, document
maker-checker authorization, strong administrator MFA, service isolation,
immutable double-entry/atomic postings, deterministic risk and audit controls.
There is no authorization to implement these live capabilities now.
