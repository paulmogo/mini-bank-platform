# Database Migrations

This directory contains database migrations using [golang-migrate](https://github.com/golang-migrate/migrate).

## Migration Files

Migrations are versioned files with `.up.sql` and `.down.sql` extensions:
- `*.up.sql` - Applied when running migrations forward
- `*.down.sql` - Applied when rolling back migrations

## Running Migrations

### Using Make (Recommended)

```bash
# Apply all pending migrations
make migrate-up

# Rollback all migrations
make migrate-down

# Check current migration version
make migrate-version

# Create a new migration
make migrate-create NAME=add_user_roles

# Force migration to specific version (use with caution)
make migrate-force VERSION=3
```

### Using Go directly

```bash
# Apply migrations
go run cmd/migrate/main.go up

# Rollback migrations
go run cmd/migrate/main.go down

# Check version
go run cmd/migrate/main.go version

# Force version
go run cmd/migrate/main.go force 3
```

## Creating New Migrations

To create a new migration:

```bash
make migrate-create NAME=your_migration_name
```

This creates two files:
- `migrations/NNNNNN_your_migration_name.up.sql`
- `migrations/NNNNNN_your_migration_name.down.sql`

Edit these files to add your SQL statements.

## Migration Best Practices

1. **Always create both up and down migrations** - This allows you to rollback changes if needed
2. **Test migrations locally first** - Run `migrate-up` and `migrate-down` to ensure both directions work
3. **Keep migrations small and focused** - One logical change per migration
4. **Never modify existing migrations** - Once a migration is committed and run, create a new migration for changes
5. **Use transactions when possible** - Most DDL statements in PostgreSQL are transactional

## Existing Migrations

1. `000001_create_users_table` - Creates the users table
2. `000002_create_accounts_table` - Creates the accounts table and indexes
3. `000003_create_transactions_table` - Creates the transactions table and indexes
4. `000004_create_ledger_table` - Creates the ledger table and indexes
5. `000005_create_audit_logs_table` - Creates the audit_logs table and indexes
6. `000006_seed_test_users` - Seeds test users (handled by Go code in `internal/database/seed.go`)

## Data Seeding

Test user seeding is automatically run after schema migrations. The seed logic is in `internal/database/seed.go` and:
- Generates bcrypt password hashes dynamically (not hardcoded)
- Only seeds if the users table is empty (idempotent)
- Creates 4 test users: alice, bob, charlie, and admin
- Each user gets USD ($1000) and EUR (€500) accounts
- Default password is `password123` (can be customized with `SEED_PASSWORD` env var)

**Customizing seed password:**
```bash
SEED_PASSWORD=mypassword make migrate-up
# or
SEED_PASSWORD=mypassword docker compose up
```

## Troubleshooting

### Dirty database state

If a migration fails partway through, the database may be in a "dirty" state:

```bash
# Check current version and dirty status
make migrate-version

# Force to a specific version if needed
make migrate-force VERSION=<last_known_good_version>

# Then fix the issue and run migrations again
make migrate-up
```

### Database connection issues

Ensure your `.env` file or environment variables are properly configured:
- `DB_HOST`
- `DB_PORT`
- `DB_USER`
- `DB_PASSWORD`
- `DB_NAME`
- `DB_SSLMODE`

Or set a complete `DATABASE_URL`:
```
DATABASE_URL=postgres://user:password@localhost:5432/dbname?sslmode=disable
```
