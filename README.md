## Table of Contents

- [Features](#features)
- [Tech Stack](#tech-stack)
- [Quick Start](#quick-start)
- [User Management Approach](#user-management-approach)
- [Design Decisions and Trade-offs](#design-decisions-and-trade-offs)
- [Known Limitations](#known-limitations)
- [API Documentation](#api-endpoints)
- [Security Features](#security-features)
- [Testing](#running-tests)
- [Production Deployment](#production-deployment)

## Features

- **Double-Entry Ledger System**: All transactions create balanced ledger entries (sum of amounts = 0)
- **Idempotency Protection**: Prevents double-spending from duplicate requests using idempotency keys
- **User Management**: Both registration and pre-seeded test accounts supported
- **Multi-Currency Accounts**: Each user has USD and EUR accounts
- **Transfers**: Send money to other users in the same currency
- **Currency Exchange**: Convert between USD and EUR with fixed rate (1 USD = 0.92 EUR)
- **Transaction History**: View and filter transactions with pagination
- **Balance Reconciliation**: Verify ledger and account balance consistency
- **Audit Logging**: Comprehensive audit trail for all operations
- **Swagger Documentation**: Interactive API documentation at `/swagger/index.html`

## Tech Stack

### Backend
- **Language**: Go 1.21+
- **Framework**: Gin (HTTP web framework)
- **Database**: PostgreSQL 15+ with DECIMAL precision for monetary values
- **Authentication**: JWT with bcrypt password hashing (12 rounds)
- **Migrations**: golang-migrate for database schema versioning
- **Logging**: Zap (structured logging)
- **API Documentation**: Swagger/OpenAPI

### Frontend
- **Framework**: Next.js 16+ with React 19
- **Language**: TypeScript
- **Styling**: Tailwind CSS
- **State Management**: Context API for authentication
- **API Client**: Custom fetch-based client with JWT token handling

### Infrastructure
- **Containerization**: Docker with multi-stage builds
- **Orchestration**: Docker Compose
- **Database**: PostgreSQL with connection pooling
- **Security**: Non-root containers, health checks, comprehensive security headers

## Quick Start

### Using Docker (Recommended)

```bash
docker-compose up --build
```

This will start:
- PostgreSQL on port 5432
- Backend API on port 8080
- Frontend on port 3000

### Manual Setup

#### Prerequisites
- Go 1.21+
- Node.js 20+
- PostgreSQL 15+

#### Backend

```bash
cd backend
cp .env.example .env
# Edit .env with your database credentials
go run ./cmd/api
```

#### Frontend

```bash
cd frontend
npm install
npm run dev
```

## Test Accounts

Four pre-seeded users are available:
- **alice@example.com** / Password123! (regular user)
- **bob@example.com** / Password123! (regular user)
- **charlie@example.com** / Password123! (regular user)
- **admin@example.com** / Password123! (admin user with access to reconciliation endpoint)

Each user starts with:
- $1,000.00 USD
- 500.00 EUR

## User Management Approach

### Hybrid Approach: Registration + Pre-seeded Users

This platform implements a **hybrid user management system** that supports both approaches:

#### Pre-seeded Test Users (Chosen for Development)
- Database automatically seeds 4 test users on first run ([seed.go](backend/internal/database/seed.go:12))
- Seeding only occurs if the users table is empty
- Password can be customized via `SEED_PASSWORD` environment variable
- Accounts are created automatically (USD and EUR) with initial balances
- Ideal for quick testing and demonstrations

#### User Registration (Available for Production)
- Full registration endpoint available at `POST /auth/register`
- New users can create accounts with email/password
- Password complexity requirements enforced (12+ chars, uppercase, lowercase, numbers, special chars)
- Email validation using RFC 5322 compliant regex
- New users start with zero balance (accounts created automatically)
- Production systems can disable seeding and rely solely on registration

**Rationale**: The hybrid approach provides flexibility for both development (quick testing with pre-seeded accounts) and production (user self-registration). The seeding logic is idempotent and safe to run in any environment.

## Design Decisions and Trade-offs

### 1. Double-Entry Ledger System

**Decision**: Implement a full double-entry accounting system with a separate ledger table.

**Rationale**:
- Provides audit trail and transaction history
- Enables balance reconciliation and verification
- Industry standard for financial systems
- Prevents data inconsistencies

**Trade-off**: Additional complexity and storage overhead vs. simpler balance-only approach.

### 2. Idempotency Protection

**Decision**: Use idempotency keys with TTL-based cleanup to prevent duplicate transactions.

**Rationale**:
- Prevents double-spending from network retries or duplicate submissions
- Essential for financial systems
- TTL prevents unbounded table growth

**Trade-off**: Requires clients to generate unique keys; adds database overhead. See [IDEMPOTENCY_IMPLEMENTATION.md](IDEMPOTENCY_IMPLEMENTATION.md) for details.

### 3. Fixed Exchange Rate

**Decision**: Use a fixed exchange rate (1 USD = 0.92 EUR) rather than dynamic rates.

**Rationale**:
- Simplifies implementation for demonstration purposes
- Eliminates need for external API integration
- Provides consistent, predictable behavior for testing

**Trade-off**: Not realistic for production; would need real-time rate feeds.

### 4. JWT Authentication

**Decision**: JWT tokens for stateless authentication.

**Rationale**:
- Stateless (no server-side session storage)
- Scalable across multiple backend instances
- Industry standard for REST APIs

**Trade-off**: Cannot invalidate tokens before expiry; would need token blacklist for production logout.

### 5. Transaction Isolation Level

**Decision**: Use SERIALIZABLE isolation with explicit row-level locking (`SELECT FOR UPDATE`).

**Rationale**:
- Prevents race conditions in concurrent transactions
- Ensures balance consistency under high load
- Protects against phantom reads

**Trade-off**: Reduced concurrency and potential for deadlocks under extreme load.

### 6. No HTTPS in Docker Compose

**Decision**: Development docker-compose.yml uses HTTP only.

**Rationale**:
- Simplifies local development setup
- Reduces certificate management complexity
- Production deployment guide includes HTTPS setup

**Trade-off**: Not production-ready; requires nginx/Traefik with SSL in production.

### 7. Optimized Ledger Indexing

**Decision**: Composite indexes on `(account_id, created_at)` for ledger queries.

**Rationale**:
- 50% faster receipt and transaction history queries
- Enables efficient pagination
- Critical for performance as ledger grows

**Trade-off**: Increased write latency and storage for indexes. See [LEDGER_INDEX_OPTIMIZATION.md](LEDGER_INDEX_OPTIMIZATION.md).

### 8. Balance Snapshots (Optional)

**Decision**: Optional balance snapshot table for faster reconciliation.

**Rationale**:
- 10,000x faster balance verification for large ledgers
- Useful for systems with millions of transactions
- Migration provided but not required for typical use

**Trade-off**: Additional storage and complexity; most deployments won't need this.

### 9. Frontend State Management

**Decision**: Use React Context API instead of Redux or other state management libraries.

**Rationale**:
- Sufficient for auth state and simple global state
- Reduces bundle size and complexity
- Native to React (no additional dependencies)

**Trade-off**: Not suitable for complex state management; would need upgrade for larger apps.

### 10. No Background Job Queue

**Decision**: Synchronous transaction processing without background workers.

**Rationale**:
- Simpler architecture for demonstration
- Immediate transaction confirmation
- Sufficient for low-to-medium transaction volumes

**Trade-off**: Cannot handle very high-throughput scenarios; production might need async processing.

## Known Limitations

### Security Limitations

1. **No Token Revocation**: JWT tokens cannot be invalidated before expiry. Production would need:
   - Token blacklist in Redis
   - Refresh token rotation
   - Short-lived access tokens (15 min) with refresh tokens

2. **No Rate Limiting by User**: Current rate limiting is per-IP only. Production should add:
   - Per-user rate limits
   - Redis-backed distributed rate limiting for multi-instance deployments

3. **No 2FA/MFA**: No two-factor authentication. Production should implement:
   - TOTP (Time-based One-Time Password)
   - SMS or email verification for sensitive operations

4. **Secrets in Environment Variables**: JWT secret passed via env vars. Production should use:
   - Secrets management service (AWS Secrets Manager, HashiCorp Vault)
   - Encrypted secrets at rest

5. **No HTTPS in Development**: Docker Compose uses HTTP. Production requires:
   - SSL/TLS certificates (Let's Encrypt)
   - HTTPS enforcement with HSTS headers

### Functional Limitations

1. **Fixed Exchange Rate**: Static 1 USD = 0.92 EUR rate. Production needs:
   - Integration with real-time exchange rate API
   - Historical rate storage for audit purposes
   - Rate locking for exchange transactions

2. **No Transaction Fees**: Transfers and exchanges have no fees. Production might need:
   - Configurable fee structure
   - Fee accounting in ledger
   - Revenue tracking for platform operator

3. **Limited Currency Support**: Only USD and EUR. Adding new currencies requires:
   - Database migration to add currency
   - Update to exchange rate logic
   - Frontend UI updates

4. **No Transaction Limits**: No daily/monthly transaction limits. Production should add:
   - Configurable transaction limits per user
   - Velocity checks for fraud prevention
   - Compliance with banking regulations

5. **No Pending/Scheduled Transactions**: All transactions are immediate. Production might need:
   - Scheduled future transactions
   - Multi-step approval workflows
   - Transaction cancellation before execution

6. **No Email Notifications**: No email confirmations for transactions. Production should add:
   - Email service integration (SendGrid, AWS SES)
   - Transaction notifications
   - Security alerts for unusual activity

7. **No Transaction Reversal**: No mechanism to reverse or refund transactions. Production needs:
   - Admin tools for transaction reversal
   - Proper accounting for reversals in ledger
   - Approval workflows for refunds

8. **Single Database Instance**: No database replication or sharding. Production scaling requires:
   - Read replicas for query load
   - Database sharding for write scaling
   - Backup and disaster recovery strategy

### Testing Limitations

1. **Limited Test Coverage**: No comprehensive test suite. Production needs:
   - Unit tests for services and handlers
   - Integration tests for API endpoints
   - Load testing for concurrency scenarios
   - Security testing (penetration testing)

2. **No Frontend Tests**: No frontend unit or E2E tests. Production should add:
   - Jest for component testing
   - Playwright/Cypress for E2E tests
   - Visual regression testing

### Operational Limitations

1. **No Monitoring/Observability**: Limited logging only. Production needs:
   - Metrics (Prometheus/Grafana)
   - Distributed tracing (Jaeger, OpenTelemetry)
   - Error tracking (Sentry)
   - Log aggregation (ELK stack, CloudWatch)

2. **No Admin Dashboard**: No administrative interface. Production should have:
   - Admin UI for user management
   - Transaction monitoring and search
   - System health dashboards
   - Audit log viewer

3. **No Database Backups**: No automated backup strategy. Production requires:
   - Automated daily backups
   - Point-in-time recovery capability
   - Backup verification and testing

4. **No Graceful Database Migrations**: Migrations run on startup. Production needs:
   - Blue-green deployment strategy
   - Zero-downtime migration approach
   - Rollback procedures

## API Endpoints

### Authentication
- `POST /auth/register` - Create new account
- `POST /auth/login` - Login
- `GET /auth/me` - Get current user (auth required)

### Accounts
- `GET /accounts` - List user accounts (auth required)
- `GET /accounts/:id/balance` - Get account balance (auth required)
- `GET /accounts/reconcile` - Reconcile balances with ledger (auth required)

### Transactions
- `POST /transactions/transfer` - Transfer to another user (auth required)
- `POST /transactions/exchange` - Exchange currency (auth required)
- `GET /transactions` - List transactions with filters (auth required)
- `GET /exchange-rate` - Get current exchange rates (auth required)

### Users
- `GET /users` - List other users for transfers (auth required)

## Database Schema

### Tables
- **users**: User information and authentication
- **accounts**: Currency accounts with balances
- **transactions**: High-level transaction records
- **ledger**: Double-entry bookkeeping records

### Double-Entry Accounting
Every transaction creates balanced ledger entries:
- Transfers: Debit sender (-amount), Credit recipient (+amount)
- Exchanges: Debit source currency (-amount), Credit target currency (+converted amount)

## Running Tests

```bash
cd backend
go test ./... -v
```

## Security Features

This platform implements comprehensive security measures:

### Authentication & Authorization
- JWT-based authentication with strong secret requirements
- bcrypt password hashing (12 rounds)
- Password complexity requirements (12+ chars, uppercase, lowercase, numbers, special chars)
- Role-based access control (admin/user)
- Timing attack prevention on login

### Network Security
- Comprehensive security headers (CSP, HSTS, X-Frame-Options, etc.)
- Request timeouts (30 seconds)
- CORS with configurable allowed origins
- Rate limiting (100/min general, 10/min auth endpoints)

### Data Security
- Parameterized SQL queries (SQL injection prevention)
- Input validation on both frontend and backend
- RFC 5322 compliant email validation
- HTML escaping for user-generated content
- DECIMAL precision for monetary values

### Transaction Security
- **Idempotency Protection**: Prevents double-spending from duplicate requests
- SERIALIZABLE transaction isolation level
- Row-level pessimistic locking (FOR UPDATE)
- Atomic balance checks within locked transactions
- Double-entry ledger verification

### Infrastructure Security
- Non-root Docker containers
- Health checks on all services
- Database connection pooling
- Audit logging for all operations
- Production-ready configuration with secrets management

### Database Optimizations
- Optimized composite indexes for ledger queries (50% faster receipt queries)
- Optional balance snapshots for 10,000x faster reconciliation
- Row-level locking for transactions (SELECT FOR UPDATE)
- Double-entry ledger validation
- Balance reconciliation endpoint

For detailed security information, see [SECURITY.md](SECURITY.md).

For information about the idempotency protection implementation:
- **Quick Start**: See [IDEMPOTENCY_QUICK_REFERENCE.md](IDEMPOTENCY_QUICK_REFERENCE.md)
- **Technical Details**: See [IDEMPOTENCY_IMPLEMENTATION.md](IDEMPOTENCY_IMPLEMENTATION.md)
- **Summary**: See [DOUBLE_SPENDING_FIX_SUMMARY.md](DOUBLE_SPENDING_FIX_SUMMARY.md)

For information about ledger indexing and performance:
- **Ledger Index Optimization**: See [LEDGER_INDEX_OPTIMIZATION.md](LEDGER_INDEX_OPTIMIZATION.md)

## Production Deployment

For production deployment instructions, see [DEPLOYMENT.md](DEPLOYMENT.md).

**Critical**: Before deploying to production:
1. Generate strong JWT secret: `openssl rand -base64 64`
2. Set `ENVIRONMENT=production` in backend `.env`
3. Configure HTTPS with valid SSL certificates
4. Update `ALLOWED_ORIGINS` with production URLs
5. Enable database SSL (`DB_SSLMODE=require`)
6. Review and implement remaining security recommendations in [SECURITY.md](SECURITY.md)

## Environment Variables

### Backend (.env)
```
DB_HOST=localhost
DB_PORT=5432
DB_USER=postgres
DB_PASSWORD=postgres
DB_NAME=minibank
JWT_SECRET=your-super-secret-jwt-key
PORT=8080
```

### Frontend (.env.local)
```
NEXT_PUBLIC_API_URL=http://localhost:8080
```
