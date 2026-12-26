# QBIT EXCHANGE — PHASE 2
## Complete Authentication, User Management and Account Security

You are authorized to begin Phase 2 development of Qbit Exchange.

Repository: GGaneshP/exchange

Phase 1 reported verified commit: 2364dcb

Existing Pull Request: #1

## 1. Verify Previous Development

Before starting implementation:

- Inspect the latest repository branches and commits.
- Verify Phase 1 completion reports and CI results.
- Check whether Pull Request #1 has been merged.
- If not merged, request approval or use the verified Phase 1 branch as the development base.
- Read docs/MASTER_PROMPT.md, AGENTS.md, PROJECT_STATUS.md, TASKS.md, DATABASE.md and SECURITY.md.
- Preserve all existing working functionality.
- Create a dedicated Phase 2 development branch.
- Do not rebuild completed Phase 1 modules.

## 2. Authentication Architecture

Use Supabase Auth integrated securely with the existing Go backend, Next.js web applications and Flutter mobile application.

Supabase Auth must manage user identity and authentication.

Use the existing PostgreSQL database for application-specific customer profiles, permissions, audit logs and account settings.

Inspect the existing identity schema and implement a compatible migration without creating duplicate authentication systems.

Never store duplicate plaintext passwords or unnecessary password hashes in application tables.

Implement server-side JWT signature, issuer, audience and expiration validation.

Do not trust user-controlled metadata for administrative permissions.

## 3. Customer Registration

Create a premium registration page with:

- Full Name
- Email Address
- Password
- Confirm Password
- Country
- Referral Code (Optional)
- Terms and Conditions Acceptance
- Privacy Policy Acceptance
- Create Account Button
- Continue with Google
- Existing Account Login Link

Implement:

- Email normalization
- Duplicate account protection
- Password strength validation
- Password visibility toggle
- Bot and abuse protection
- Registration rate limiting
- Secure server-side validation
- Responsive error messages
- Loading animations
- Registration success confirmation

Do not require a mobile number for registration.

## 4. Email Verification

Implement secure email verification using Supabase Auth confirmation links.

Required flow:

1. User submits registration.
2. Verification email is sent.
3. User clicks the verification link.
4. Supabase verifies the account.
5. Qbit Exchange securely updates the customer profile.
6. User is redirected to the appropriate authenticated screen.

Implement:

- Verification link expiration
- Single-use verification behavior
- Resend verification email
- Resend cooldown
- Invalid link handling
- Expired link handling
- Already verified account handling
- Secure redirect allowlists
- Mobile deep-link support

Do not implement SMS OTP, mobile OTP or email OTP.

Unverified users must not access protected trading functionality.

## 5. Professional Email Templates

Create original Qbit Exchange branded email templates for:

- Welcome Email
- Email Verification
- Password Reset
- Password Changed
- New Device Login
- Account Security Alert
- Account Suspension Notification

Use responsive HTML email designs.

Include Qbit Exchange branding, clear action buttons and security information.

Use mock email delivery during automated tests.

Configure production SMTP only after credentials and provider approval are available.

Never commit SMTP credentials.

## 6. Login System

Implement:

- Email and Password Login
- Google OAuth Login
- Remember Me
- Password Visibility Toggle
- Forgot Password
- Secure Session Creation
- Session Refresh
- Account Status Validation
- Email Verification Validation
- Login Rate Limiting
- Suspicious Login Detection
- Secure Logout

Use generic authentication errors to prevent account enumeration.

Implement secure browser session handling using appropriate HttpOnly, Secure and SameSite cookie settings.

Protect cookie-authenticated state-changing requests against CSRF.

For mobile, store authentication tokens using platform secure storage.

Never store sensitive authentication tokens in insecure browser or mobile storage.

## 7. Google Login

Integrate Google OAuth through Supabase Auth.

Implement:

- Secure OAuth callback
- PKCE where supported
- OAuth state validation
- Account linking
- Duplicate account prevention
- Verified identity handling
- Web redirect configuration
- Android deep links
- iOS universal links or secure application callbacks

If Google OAuth credentials are unavailable, prepare the integration and provide exact configuration instructions.

Do not invent credentials or claim successful Google authentication without testing.

## 8. Forgot Password and Reset Password

Implement:

- Forgot Password Page
- Password Reset Email Link
- Secure Reset Password Page
- Confirm New Password
- Password Strength Validation
- Expired Link Handling
- Single-Use Reset Behavior
- Password Changed Notification
- Session Revocation after Password Reset

Do not implement OTP-based password recovery.

Do not disclose whether an email address is registered.

## 9. User Profile Management

Implement:

- Unique Customer ID
- Full Name
- Email Address
- Profile Picture
- Country
- Timezone
- Preferred Currency
- Account Creation Date
- Email Verification Status
- Account Status
- KYC Status
- Notification Preferences
- Theme Preferences
- Security Settings

Use INR as the default display currency and Asia/Kolkata as the default timezone.

Implement secure profile updates and validated image uploads.

Email changes must require appropriate reauthentication and verification.

## 10. Session and Device Management

Implement:

- Active Sessions
- Device Identification
- Login History
- Last Login Time
- Session Expiration
- Refresh Token Handling
- Logout Current Device
- Logout All Devices
- Session Revocation
- New Device Notifications

Implement reliable session invalidation for suspended accounts and revoked sessions.

Avoid storing unnecessary device fingerprinting information.

## 11. Account Status Management

Support:

- Pending Verification
- Active
- Suspended
- Restricted
- Closed

Enforce account status checks in the Go backend.

Suspended and restricted accounts must not bypass access controls through direct API calls.

Record all administrative status changes in immutable audit records.

## 12. KYC Sandbox

Create a clearly labelled KYC development sandbox.

Implement:

- KYC Profile
- Identity Verification Status
- Address Verification Status
- Document Submission Interface
- Review Workflow
- Approval and Rejection Workflow
- Rejection Reasons
- Audit History

Use synthetic test documents only.

Do not collect actual Aadhaar, PAN or sensitive customer identity documents during development.

Do not integrate a paid KYC provider without approval.

## 13. Virtual Wallet Initialization

After successful registration and email verification, initialize the customer's demo wallet through an idempotent backend operation.

Default virtual balance: INR 100,000.

If the full double-entry ledger is not yet available, create only the wallet provisioning state and a clearly labelled demo balance representation.

Do not create a competing financial accounting system.

Authoritative wallet accounting and ledger posting will be implemented in Phase 4.

Prevent duplicate wallet provisioning.

Never allow demo balances to be withdrawn as real money.

## 14. Super Admin Authentication

Implement a secure administrator authentication system.

Required roles:

- Super Admin
- User Manager
- Compliance Officer
- Risk Manager
- Finance Manager
- Support Executive
- Read-Only Auditor

Implement:

- Administrator Login
- Mandatory Strong MFA
- Role-Based Access Control
- Permission-Based Authorization
- Administrator Session Management
- Admin Login History
- Administrative Audit Logs
- User Suspension and Reactivation
- Session Revocation

The customer no-OTP requirement must not weaken mandatory administrator MFA.

Do not allow public administrator registration.

Do not create default administrator passwords.

Provide a secure administrator provisioning procedure.

## 15. Database Migrations

Inspect and extend the existing Phase 1 schema.

Implement the required database domains:

- User Profiles
- User Settings
- User Roles
- Roles
- Permissions
- Role Permissions
- Account Status History
- User Devices
- Login Events
- Security Events
- KYC Sandbox Profiles
- KYC Review History
- Wallet Provisioning State
- Notification Preferences
- Audit Logs

Use Supabase Auth user identifiers consistently.

Avoid duplicating Supabase-managed authentication tokens and credentials.

Implement:

- Foreign Keys
- Unique Constraints
- Appropriate Indexes
- Row Level Security
- Least-Privilege Access
- UTC Timestamps
- Idempotent Profile Provisioning
- Transactional Operations
- Version-Controlled Migrations

Test cross-user data isolation and administrative authorization.

## 16. Go Backend API

Implement secure APIs for:

- GET /api/v1/auth/me
- POST /api/v1/auth/logout
- POST /api/v1/auth/logout-all
- GET /api/v1/profile
- PATCH /api/v1/profile
- GET /api/v1/profile/settings
- PATCH /api/v1/profile/settings
- GET /api/v1/security/sessions
- DELETE /api/v1/security/sessions/{id}
- GET /api/v1/security/login-history
- GET /api/v1/kyc/status
- POST /api/v1/kyc/sandbox
- GET /api/v1/wallet/provisioning-status
- GET /api/v1/admin/users
- GET /api/v1/admin/users/{id}
- PATCH /api/v1/admin/users/{id}/status
- GET /api/v1/admin/audit-logs

Use Supabase Auth supported interfaces for registration, login, verification and password recovery rather than duplicating its authentication implementation.

Generate OpenAPI documentation.

Implement request validation, authorization middleware, rate limiting and consistent error responses.

## 17. Website UI

Build production-quality authentication screens with original Qbit Exchange branding.

Include:

- Premium Login Page
- Registration Page
- Email Verification Pending Page
- Email Verification Success Page
- Forgot Password Page
- Reset Password Page
- Account Security Page
- Profile Page
- Session Management Page
- KYC Sandbox Page
- Account Restricted Page

Use professional dark and light themes, responsive layouts, accessible forms, loading states and subtle animations.

Connect all implemented screens to actual authentication services.

Do not leave working authentication buttons connected to dummy actions.

## 18. Flutter Mobile Integration

Implement the corresponding Android and iOS authentication flows.

Include:

- Splash Screen
- Authentication State Detection
- Registration
- Email Verification
- Login
- Google Login
- Forgot Password
- Password Reset
- Secure Session Storage
- Profile
- Security Settings
- KYC Sandbox
- Logout

Implement deep links and secure session restoration.

Verify Android builds and iOS builds using appropriate available environments.

## 19. Supabase Cloud Configuration

Reuse the verified QbitExchange Supabase development project.

The previous Phase 1 report identified direct TCP restrictions in Codex Cloud.

Use the previously verified GitHub Actions database verification approach when required.

If temporary database secrets are needed:

- Request secure configuration through GitHub Secrets.
- Restrict secret access to trusted workflows.
- Do not expose secrets to untrusted pull request code.
- Never print credentials.
- Remove temporary secrets after verification when no longer required.

Provide step-by-step instructions for any required Supabase Auth dashboard settings, SMTP configuration, OAuth credentials and redirect URLs.

Do not stop independent development because external credentials are pending.

Clearly distinguish local tests from actual cloud integration tests.

## 20. Security Testing

Test:

- Successful Registration
- Duplicate Registration
- Invalid Email
- Weak Password
- Email Verification
- Expired Verification Link
- Verification Link Replay
- Successful Login
- Incorrect Password
- Unverified Account Access
- Suspended Account Access
- Password Reset
- Expired Reset Link
- Session Expiration
- Session Revocation
- Logout All Devices
- Cross-User Data Access
- Unauthorized Admin Access
- Privilege Escalation
- JWT Tampering
- CSRF Protection
- Rate Limiting
- SQL Injection Protection
- XSS Protection
- Duplicate Wallet Provisioning
- Credential Exposure Prevention

Use automated unit, integration and end-to-end tests.

Fix all resolvable security issues before completion.

## 21. Mandatory Restrictions

Keep the following disabled:

LIVE_TRADING_ENABLED=false

REAL_DEPOSITS_ENABLED=false

REAL_WITHDRAWALS_ENABLED=false

EXTERNAL_ORDER_ROUTING_ENABLED=false

OPTIONS_TRADING_ENABLED=false

OPTION_CHAIN_ENABLED=false

Do not implement real-money payment collection or payouts.

Do not place external Binance or Upstox orders.

Do not deploy publicly.

Do not purchase services.

Do not modify unrelated repositories or Supabase projects.

## 22. GitHub and Documentation

Update:

- AGENTS.md
- PROJECT_STATUS.md
- TASKS.md
- DATABASE.md
- ARCHITECTURE.md
- API_DOCUMENTATION.md
- SECURITY.md
- TEST_REPORT.md
- DEPLOYMENT.md
- CHANGELOG.md

Create:

- docs/PHASE_02.md
- docs/AUTHENTICATION.md
- docs/SUPABASE_AUTH_SETUP.md
- docs/ADMIN_PROVISIONING.md

Commit verified changes and prepare a Phase 2 pull request.

Suggested commit message:

feat: implement Qbit Exchange Phase 2 authentication and user management

## 23. Phase 2 Completion Report

Report actual PASS, FAIL or BLOCKED results for:

- Supabase Auth Integration
- User Registration
- Email Verification
- Email and Password Login
- Google OAuth
- Password Recovery
- Profile Management
- Session Management
- KYC Sandbox
- Virtual Wallet Provisioning
- Administrator Authentication
- Role-Based Permissions
- Database Migrations
- Website Build
- Admin Build
- Android Build
- iOS Build
- Security Tests
- GitHub CI Tests

Include:

- Git Commit ID
- Pull Request URL
- Database Verification Results
- Test Results
- Screenshots where available
- Pending Credentials
- Known Issues
- Phase 3 Readiness

Do not mark unverified functionality as PASS.

## 24. Execution Authorization

Begin actual Phase 2 implementation immediately.

Do not respond with only a plan.

Create files, implement functionality, execute migrations where authorized, run tests and fix errors.

Ask me only when essential credentials, permissions or important business decisions are required.

Complete Phase 2 and stop at the verified checkpoint.

Do not start Phase 3 without my explicit approval.

START PHASE 2 NOW.