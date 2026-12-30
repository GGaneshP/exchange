# Accounts in the development sandbox

Supabase Auth owns identities, password hashing, link consumption, refresh rotation, Google identity linking and authenticator factors. The gateway uses a publishable key and the user's JWT. It has no service key or owner database connection. The separate Phase 1 health pool remains read-only.

## Request lifecycle

1. Browser mutations carry an exact allowlisted Origin and X-Qbit set to 1. The gateway accepts JSON, limits body size, applies process-local IP and per-address limits and never logs request bodies, links or tokens. It returns generic login failures and uniform mail acknowledgements. Configure provider rate limits as well, since native and direct provider clients can skip gateway controls.
2. The browser posts credentials over TLS. Only the gateway receives provider tokens. Host-only Secure, HttpOnly, SameSite=Lax cookies persist for the browser session or up to 30 days when remembered. Serve the website, admin and API on the same hostname. An expired access token triggers one refresh and retry. A hard admin page reload may require a new login.
3. Email links carry the single-use token hash in the fragment. The client clears the URL and waits for an explicit action before exchanging it. A password reset changes the Auth password, cuts off prior application sessions and requests global sign-out. Email change requires a fresh password sign-in and confirmation at both addresses.
4. Google starts at the gateway. A short-lived verifier and random state stay in an HttpOnly cookie. The callback accepts only its matching state and exchanges the authorization code using PKCE. Supabase handles automatic linking of verified matching addresses. Never merge identities by comparing user metadata.
5. Flutter uses the native Supabase client with encrypted session and verifier storage. The standard build accepts allowlisted HTTPS links. The Android account sandbox uses a separate PKCE return described below. The provider SDK calls its verification endpoint with the link hash. Customers never type a verification code. Authenticated API requests use bearer tokens. Account data is gated by the same RPC as the website.
6. The gateway checks the signature against the project JWKS, exact issuer, authenticated audience and role, expiration, subject and session ID. PostgreSQL rechecks the caller, confirmed email, account status, live Auth session and app cutoff. A revoked session cannot regain account access by refreshing its JWT. A suspended customer may still have an Auth identity. No financial or protected trading operations are available.
7. Session labels retain broad device and browser categories. New labels and more than four logins in ten minutes create security events. Multiple devices can share a label. See the sessions screen for individual revocation and recent events. The gateway re-encodes small images as PNG. Direct RPC avatar input is constrained by format and length only. Use synthetic data exclusively.

## Verification boundaries

Run scripts/test_auth_local.sh on an isolated Docker host. It creates a private network, PostgreSQL, Supabase Auth, PostgREST, Mailpit and a Python client, exercises both email-change confirmations, replay, reset, refresh, revocation and authenticator enrollment, and removes the containers. The test loads the three Qbit Auth templates and exercises five security notifications through an isolated Mailpit inbox. Go tests independently exercise gateway cookies and JWTs using a mock provider. SQL tests use a disposable local schema. Never run tests/accounts.sql or the bootstrap on a hosted database.

The public RPC is callable by authenticated clients. Business authorization must remain in PostgreSQL, including on new endpoints. Only existing privileged administrators with verified MFA can review KYC. The sandbox holds a fixture ID and one combined identity/address decision. Security events and immutable audit records retain history. No uploaded identity documents, external provider, ledger postings or payouts exist.

## Account RPC boundary

Migration 20261227062542 preserves the public invoker RPC. Its SQL body resolves the private function at creation. Authenticated callers have execution permission through the wrapper and no usage on the private schema. Keep qbit_private out of exposed schemas. The private function still checks the actor, live session, revocation and staff permissions. Test with tests/account_roles.sql on a disposable database and scripts/test_auth_local.sh before deployment.

For hosted verification use two new sessions on a dedicated non-staff identity. Verify refresh rotation, revoke only the second application session, test denial before and after another provider refresh, and confirm the first still works. Sign out both test sessions locally at the provider. Never record tokens.

## Android account sandbox

The optional Qbit Accounts build uses a separate Android package ending in .accounts. This keeps the original offline sandbox installed. The repository asset is an empty JSON object. For an owner-only account build, supply the development Supabase HTTPS URL, client publishable key and private preview HTTPS origin as url, key and origin in assets/sandbox.json before signing. Never use a server key. Keep deployment values outside version control. Standard builds still support the existing gateway configuration.

The sandbox uses Supabase Auth and the current user's JWT to invoke qbit_account for a fixed set of profile, settings, KYC and logout operations. PostgreSQL enforces live session checks and permissions. Gateway-specific throttles do not apply to this path. Browser sign-in remains separate. Do not distribute this development build to customers.

Google OAuth uses the SDK's PKCE flow. The private preview handles only /auth/callback requests with an android_ state prefix. It returns an explicit Chrome intent targeting com.qbitexchange.qbit_mobile.accounts. The app checks its stored random state and exchanges the code using its own verifier. The preview must be awake and the browser must have permission to view it. This temporary bridge does not establish domain ownership. Replace it with verified HTTPS links for release. Email confirmation and recovery depend on provider delivery and configured web templates.
