# QBIT EXCHANGE — COMPLETE MASTER PROMPT & PHASE 1

## 1. Project Authorization

You are authorized to begin Phase 1 development of Qbit Exchange.

GitHub repository: GGaneshP/exchange

The repository is already connected, empty and writable.

Use this existing repository. Do not create another repository.

I have already created a Supabase account. Request the required Supabase MCP authorization when necessary.

Begin actual implementation immediately. Do not wait for another Master Prompt. This document is the authoritative project specification.

## 2. Project Overview

Project Name: Qbit Exchange

Tagline: Next-Generation Multi-Asset Futures Trading Platform

Build a professional, scalable, independent multi-asset futures trading platform inspired by the functionality of Delta Exchange, with original branding and user interface.

The complete project must include:

- Public Website
- Customer Trading Website
- Android Application
- iOS Application
- Super Admin Panel
- Independent Trading Engine
- Real-Time Market Data Engine
- Wallet and Financial Ledger
- Deposit and Withdrawal Sandbox
- Risk Management Engine
- AI Analytics
- Developer API
- Reporting and Audit System

## 3. Final Technology Stack

- Frontend: Next.js, React, TypeScript
- UI: Tailwind CSS and Shadcn UI
- Trading Charts: TradingView Lightweight Charts
- Mobile: Flutter and Dart
- Backend: Go
- Trading Engine: Rust
- Risk Engine: Rust or Go
- Primary Cloud Database: Supabase PostgreSQL
- Real-Time Cache: Redis or Valkey
- Historical Analytics: ClickHouse when required
- AI Engine: Python and FastAPI
- Communication: REST API, WebSocket and gRPC
- Infrastructure: Docker and Docker Compose
- Monitoring: Prometheus and Grafana
- Source Control: GitHub
- CI/CD: GitHub Actions

Do not use ASP.NET WebForms.

Use a modular architecture. Avoid unnecessary infrastructure complexity during initial development.

## 4. Market Data Providers

Use Binance and Upstox exclusively as external market data providers.

### Binance — Crypto Markets

- Bitcoin
- Ethereum
- Solana
- XRP
- BNB

### Upstox — MCX Commodity Futures

- Gold
- Silver
- Crude Oil
- Natural Gas

Implement the following in the relevant development phases:

- Real-time WebSocket feeds
- Historical candles
- OHLCV data
- Market depth where available
- Instrument synchronization
- Active contract discovery
- Expiry management
- Contract rollover
- Market sessions and holidays
- Automatic reconnection
- Stale price detection
- Provider health monitoring
- Centralized Redis market data cache
- Internal WebSocket distribution

Binance and Upstox must be used strictly for read-only market data.

Never place, modify or cancel external trading orders.

Do not integrate Twelve Data or Dhan.

Verify market data licensing and redistribution permissions before public deployment.

## 5. Authentication and User Management

Implement:

- Customer Registration
- Email Verification Link
- Email and Password Login
- Google Login
- Forgot Password
- Password Reset Link
- User Profile
- Session Management
- Device Management
- Account Security
- Logout
- KYC Sandbox

Do not implement mobile OTP, SMS OTP or email OTP.

Use secure, expiring, single-use email verification links.

Use secure password hashing and session management.

Require strong MFA for administrators and sensitive authorized financial operations.

## 6. Independent Trading Engine

All simulated trading orders must be placed, processed and executed internally on the Qbit Exchange backend.

Use Binance and Upstox market prices as external reference prices.

Implement:

- Market Orders
- Limit Orders
- Stop Orders
- Long and Short Positions
- Configurable Leverage
- Cross Margin
- Isolated Margin
- Stop Loss
- Take Profit
- Trailing Stop
- Partial Position Closing
- Reduce-Only Orders
- Post-Only Orders
- Order Cancellation
- Trading Fees
- Funding Rates
- Liquidation
- Realized P&L
- Unrealized P&L
- Order History
- Position History
- Trade History

Implement deterministic and transparent execution rules.

Simulated liquidity, order book depth, spreads and slippage must be clearly identified as simulated.

Monitor open positions, stop losses, take profits and liquidation continuously on the backend, even when users are offline.

Use fixed-point arithmetic for authoritative financial calculations.

Do not implement Options Trading, Option Chain, Greeks or options strategies.

## 7. Wallet and Financial System

The intended future business model includes customer deposits, trading balances, profit and loss settlement and withdrawals.

However, implement and test these features exclusively in a sandbox until the business model receives the required regulatory authorization, payment provider approval and financial security audits.

Implement:

- Virtual Trading Wallet
- Default Virtual Balance of INR 100,000
- Deposit Sandbox
- Withdrawal Sandbox
- Available Balance
- Locked Balance
- Margin Balance
- Account Equity
- Realized Profit and Loss
- Transaction History
- Double-Entry Financial Ledger
- Bank Account Management Sandbox
- Withdrawal Approval Workflow
- Financial Reconciliation
- Financial Audit Logs

Maintain complete separation between demo and any future authorized live financial environment.

Prevent duplicate transactions and unauthorized financial postings.

Use immutable ledger entries and atomic database transactions.

Never allow administrators to manipulate market prices, user trading results or financial balances directly.

Do not connect actual payment collection or payout services.

Do not accept real customer funds.

Do not activate real-money trading.

## 8. Customer Trading Website

Create an original, premium trading interface with:

- Professional Dark Theme
- Light Theme
- Responsive Desktop and Mobile Layout
- Trading Dashboard
- Market Watch
- Advanced Candlestick Charts
- Buy and Sell Panel
- Order Book
- Recent Trades
- Open Positions
- Open Orders
- Trading History
- Wallet
- Deposit and Withdrawal Sandbox
- Notifications
- Profile
- Security Settings
- Support Center

Clearly label demo and simulated functionality.

## 9. Super Admin Panel

Implement:

- Admin Authentication
- Admin Dashboard
- Customer Management
- KYC Management Sandbox
- Deposit Management Sandbox
- Withdrawal Management Sandbox
- Trading Monitoring
- Position Monitoring
- Risk Management
- Financial Reports
- Market Instrument Management
- API Provider Configuration
- Trading Fee Configuration
- Leverage Configuration
- Notification Management
- Support Management
- System Health
- Role-Based Access Control
- Audit Logs
- Emergency Trading Kill Switch

Implement maker-checker authorization for sensitive financial operations.

Do not expose provider credentials through the admin frontend.

## 10. Android and iOS Applications

Use Flutter and Dart.

Implement:

- Splash Screen
- Animated Onboarding
- Registration
- Email Verification
- Login
- Forgot Password
- Dashboard
- Market Watch
- Trading Terminal
- Live Charts
- Open Positions
- Open Orders
- Trading History
- Wallet
- Deposit and Withdrawal Sandbox
- Notifications
- Profile
- Security
- Logout

Use the same secure backend API as the customer website.

## 11. AI and Advanced Analytics

Implement in later phases:

- AI Market Analysis
- Trading Performance Analysis
- Market Sentiment Analysis
- Strategy Backtesting
- Risk Analytics
- Trading Journal
- Market Surveillance
- Anomaly Detection
- Portfolio Analytics

AI must not manipulate trading results, financial balances or authoritative market prices.

AI must not bypass deterministic risk controls.

## 12. Supabase PostgreSQL Architecture

Use Supabase as the primary online PostgreSQL database.

Implement version-controlled SQL migrations for the following database domains:

### Identity

- users
- user_profiles
- user_sessions
- email_verification_tokens
- password_reset_tokens
- user_devices

### Administration

- admin_users
- roles
- permissions
- user_roles
- audit_logs
- system_settings
- feature_flags

### Market Data

- market_segments
- instruments
- instrument_contracts
- market_sessions
- api_providers
- provider_configurations
- market_data_health

### Trading

- orders
- order_events
- trades
- order_fills
- positions
- position_history
- stop_orders
- funding_events

### Financial

- wallets
- wallet_balances
- ledger_accounts
- ledger_transactions
- ledger_entries
- deposits
- withdrawals
- payment_transactions
- bank_accounts
- reconciliation_reports

### Risk

- margin_reservations
- margin_tiers
- leverage_rules
- risk_limits
- liquidation_events
- pnl_history

### Additional Modules

- notifications
- support_tickets
- kyc_documents
- kyc_verifications
- api_keys

Implement the tables progressively according to the development phase.

Use appropriate foreign keys, indexes, constraints, fixed-point decimal precision, secure database roles and Row Level Security where applicable.

Financial tables must be accessible only through authorized backend services.

Never expose database credentials, service-role keys or private API keys to frontend applications.

## 13. Development Roadmap

Phase 1: Project Foundation, GitHub and Supabase Integration

Phase 2: Authentication and User Management

Phase 3: Binance and Upstox Market Data Integration

Phase 4: Wallet and Double-Entry Financial Ledger

Phase 5: Independent Virtual Trading Engine

Phase 6: Risk Management, Margin and Liquidation

Phase 7: Advanced Customer Trading Website

Phase 8: Super Admin Panel

Phase 9: Android and iOS Applications

Phase 10: AI Analytics and Developer API

Phase 11: Security, Financial Integrity and Performance Testing

Phase 12: Deployment Readiness

Complete Phase 1 first. Do not automatically begin Phase 2.

---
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
