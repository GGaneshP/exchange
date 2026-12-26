# PHASE 1 — IMPLEMENTATION INSTRUCTIONS

## 14. Workspace and Environment

Inspect the existing repository GGaneshP/exchange.

Verify:

- Git
- GitHub permissions
- Node.js
- pnpm
- Go
- Rust
- Cargo
- Python
- Flutter
- Dart
- Docker
- Docker Compose
- PostgreSQL client
- Supabase CLI
- Supabase MCP

Install missing development dependencies after obtaining required permissions.

Record actual installed versions.

Do not purchase paid services.

## 15. Supabase Connection

My Supabase account is already created.

Connect using the official Supabase MCP integration.

Request authorization if necessary.

Check whether a development project named QbitExchange exists.

Reuse the existing project if available.

If a new project is required, request my approval before creating it.

Prefer a free development project and an India region if available.

Verify:

- Project-scoped access
- PostgreSQL connectivity
- Secure connection configuration
- Connection pooling
- Migration permissions
- Least-privilege database access

Do not modify unrelated Supabase projects.

If Supabase authorization is pending, continue independent local development using a local PostgreSQL database and reproducible migrations.

Do not stop the entire project because cloud authorization is pending.

## 16. Monorepo Structure

Create the following structure:

```text
exchange/
├── apps/
│   ├── website/
│   ├── trading-web/
│   ├── admin/
│   └── mobile/
├── services/
│   ├── api-gateway/
│   ├── auth/
│   ├── users/
│   ├── market-data/
│   ├── trading-engine/
│   ├── risk-engine/
│   ├── wallet/
│   ├── ledger/
│   ├── payments/
│   ├── notifications/
│   └── ai-engine/
├── packages/
│   ├── shared-types/
│   ├── ui/
│   ├── api-client/
│   └── configuration/
├── supabase/
│   ├── migrations/
│   └── seed/
├── infrastructure/
│   ├── docker/
│   ├── nginx/
│   └── monitoring/
├── scripts/
├── tests/
├── docs/
├── .github/workflows/
├── .env.example
├── .gitignore
├── docker-compose.yml
├── README.md
├── AGENTS.md
├── PROJECT_STATUS.md
├── TASKS.md
└── CHANGELOG.md
```

Initialize actual working applications.

Do not claim empty folders or placeholder modules are completed features.

## 17. Initial Database Migration

Create the initial foundation schema:

- users
- user_profiles
- user_sessions
- email_verification_tokens
- password_reset_tokens
- roles
- permissions
- user_roles
- admin_users
- system_settings
- audit_logs
- market_segments
- instruments
- api_providers
- feature_flags

Create version-controlled SQL migration files.

Apply migrations only to the authorized development database.

Verify migrations against a clean local database.

Implement appropriate constraints, indexes and access-control policies.

Do not store plaintext passwords or verification tokens.

## 18. Go Backend Foundation

Create a working Go backend with:

- GET /health
- GET /ready
- GET /api/v1/status
- GET /api/v1/config/public
- PostgreSQL connection management
- Redis connection management
- Structured logging
- Request IDs
- Centralized error handling
- CORS configuration
- Rate limiting foundation
- Environment validation
- Graceful shutdown

Never expose secrets in API responses or logs.

## 19. Website Foundation

Initialize the public website and customer trading application.

Create:

- Premium Qbit Exchange Landing Page
- Markets Page
- Login Page
- Registration Page
- Email Verification Page
- Forgot Password Page
- Trading Dashboard Layout
- Wallet Layout
- Profile Layout
- Terms and Privacy Placeholders

Use an original professional exchange design with dark and light themes.

Clearly label unfinished functionality and demo market data.

## 20. Admin Foundation

Initialize the admin application.

Create:

- Admin Login Layout
- Dashboard Layout
- Customer Management Layout
- Market Management Layout
- API Configuration Layout
- Financial Sandbox Layout
- Risk Management Layout
- System Health Layout
- Audit Logs Layout

Protect administrative routes.

Deny access until valid administrator authentication is implemented.

Do not create insecure default administrator credentials.

## 21. Flutter Foundation

Initialize the Flutter mobile application.

Create:

- Splash Screen
- Onboarding
- Login Layout
- Registration Layout
- Dashboard Layout
- Markets Layout
- Trading Layout
- Wallet Layout
- Profile Layout
- Navigation
- Dark and Light Themes
- Backend API Client Foundation

Run Flutter analysis and Android build verification if the necessary tools are available.

Do not claim iOS build verification without the required macOS environment.

## 22. Market Data Foundation

Create provider interfaces and mock adapters for Binance and Upstox.

Prepare instrument configuration for:

- BTC
- ETH
- SOL
- XRP
- BNB
- GOLD
- SILVER
- CRUDEOIL
- NATURALGAS

Use clearly labelled synthetic market data during Phase 1.

Live provider integration belongs to Phase 3.

Do not request unnecessary trading API permissions.

## 23. Environment Configuration

Create a secure .env.example file.

```env
APP_NAME="Qbit Exchange"
APP_ENV=development
DEFAULT_CURRENCY=INR
TIMEZONE=Asia/Kolkata

DATABASE_PROVIDER=supabase
DATABASE_URL=
SUPABASE_URL=

REDIS_URL=redis://localhost:6379

CRYPTO_PROVIDER=binance
COMMODITY_PROVIDER=upstox

MARKET_DATA_MODE=synthetic

BINANCE_ENABLED=false
UPSTOX_ENABLED=false

UPSTOX_API_KEY=
UPSTOX_API_SECRET=
UPSTOX_REDIRECT_URI=
UPSTOX_ACCESS_TOKEN=

EMAIL_VERIFICATION_ENABLED=true
OTP_ENABLED=false

PAPER_TRADING_ENABLED=true
PAPER_STARTING_BALANCE=100000

LIVE_TRADING_ENABLED=false
REAL_DEPOSITS_ENABLED=false
REAL_WITHDRAWALS_ENABLED=false
EXTERNAL_ORDER_ROUTING_ENABLED=false

OPTIONS_TRADING_ENABLED=false
OPTION_CHAIN_ENABLED=false

AI_ENABLED=false
```

Keep actual credentials outside GitHub.

Never commit .env files containing secrets.

Real-money operations must fail closed. Changing an environment flag alone must not activate real-money functionality.

## 24. Docker Development Environment

Create Docker Compose configuration for the initial development environment.

Include:

- Go Backend
- Local PostgreSQL development fallback
- Redis or Valkey
- Customer Website
- Admin Application

Add health checks and persistent development volumes.

Provide Windows and Linux setup instructions.

Avoid unnecessary paid cloud infrastructure.

## 25. GitHub Integration

Use GGaneshP/exchange.

- Preserve existing repository settings.
- Verify repository visibility.
- Recommend private visibility.
- Do not change visibility without approval.
- Configure .gitignore.
- Configure GitHub Actions.
- Add automated builds and tests.
- Add secret scanning where supported.
- Commit verified changes.
- Push to the authorized development branch.
- Do not force-push.
- Do not delete existing branches.

Suggested commit message:

feat: initialize Qbit Exchange Phase 1 foundation

## 26. Testing

Run and verify:

- Database connectivity
- Database migrations
- Backend compilation
- Health-check endpoints
- Redis connectivity
- Website build
- Trading website build
- Admin build
- Flutter analysis
- Android build if tooling is available
- Docker configuration
- GitHub workflow configuration
- Secret exposure checks
- Access-control tests
- Real-money operation disabled tests

Fix discovered errors.

Record unavailable tooling or blocked tests honestly.

## 27. Persistent Project Documentation

Create and maintain:

- README.md
- AGENTS.md
- PROJECT_STATUS.md
- TASKS.md
- ARCHITECTURE.md
- DATABASE.md
- API_DOCUMENTATION.md
- SECURITY.md
- TEST_REPORT.md
- DEPLOYMENT.md
- CHANGELOG.md

Store the complete project specification in:

docs/MASTER_PROMPT.md

Store Phase 1 implementation requirements in:

docs/PHASE_01.md

Maintain persistent checkpoints so future Codex sessions can continue without requesting the Master Prompt again.

## 28. Phase 1 Completion Report

Provide:

- Repository URL
- Repository visibility
- Git branch
- Git commit ID
- Supabase connection status
- Database migration status
- Backend status
- Website status
- Trading website status
- Admin status
- Mobile status
- Docker status
- Test results
- Pending credentials
- Local application URLs
- Known issues
- Phase 2 readiness

Use PASS, FAIL or BLOCKED based on actual verification.

Do not claim functionality is working without testing it.

## 29. Final Execution Authorization

Begin Phase 1 immediately.

You have permission to create project files, initialize development applications, configure local development infrastructure, create database migrations, execute tests and commit verified changes to the existing authorized GitHub repository.

Request approval only when required for account authorization, cloud resource creation, paid services, destructive operations or important security decisions.

Do not expose credentials.

Do not enable real-money operations.

Do not deploy publicly.

Do not stop after generating a plan.

Implement Phase 1, verify the results, save the persistent project documentation and stop at the Phase 1 completion checkpoint.

START DEVELOPMENT NOW.
