.PHONY: migrate-up migrate-down migrate-create migrate-version migrate-force swagger help run dev test build clean

help:
	@echo "Available commands:"
	@echo ""
	@echo "Development:"
	@echo "  make run               - Run the application"
	@echo "  make dev               - Run in development mode with hot reload"
	@echo "  make build             - Build the application"
	@echo "  make test              - Run tests"
	@echo "  make clean             - Clean build artifacts"
	@echo ""
	@echo "Documentation:"
	@echo "  make swagger           - Generate Swagger documentation"
	@echo ""
	@echo "Database Migrations:"
	@echo "  make migrate-up        - Apply all pending migrations"
	@echo "  make migrate-down      - Rollback all migrations"
	@echo "  make migrate-version   - Show current migration version"
	@echo "  make migrate-create NAME=<name> - Create a new migration file"
	@echo "  make migrate-force VERSION=<n>  - Force migration to specific version"

# Application commands
run:
	@echo "Running application..."
	@go run cmd/api/main.go

dev:
	@echo "Running in development mode..."
	@APP_ENV=development go run cmd/api/main.go

build:
	@echo "Building application..."
	@go build -o bin/api cmd/api/main.go
	@echo "Built: bin/api"

test:
	@echo "Running tests..."
	@go test -v ./...

clean:
	@echo "Cleaning build artifacts..."
	@rm -rf bin/
	@rm -rf docs/
	@echo "Cleaned"

# Swagger documentation
swagger:
	@echo "Installing swag if not present..."
	@which swag > /dev/null || go install github.com/swaggo/swag/cmd/swag@latest
	@echo "Generating Swagger documentation..."
	@swag init -g cmd/api/main.go -o docs
	@echo "Swagger docs generated in docs/"
	@echo "View at: http://localhost:8080/swagger/index.html (after starting server)"

migrate-up:
	@echo "Running migrations..."
	@go run cmd/migrate/main.go up

migrate-down:
	@echo "Rolling back migrations..."
	@go run cmd/migrate/main.go down

migrate-version:
	@go run cmd/migrate/main.go version

migrate-force:
	@if [ -z "$(VERSION)" ]; then echo "Usage: make migrate-force VERSION=<version>"; exit 1; fi
	@go run cmd/migrate/main.go force $(VERSION)

migrate-create:
	@if [ -z "$(NAME)" ]; then echo "Usage: make migrate-create NAME=<migration_name>"; exit 1; fi
	@timestamp=$$(date +%s); \
	filename="migrations/$$(printf '%06d' $$((timestamp % 1000000)))_$(NAME)"; \
	touch "$${filename}.up.sql" "$${filename}.down.sql"; \
	echo "Created migration files:"; \
	echo "  $${filename}.up.sql"; \
	echo "  $${filename}.down.sql"
