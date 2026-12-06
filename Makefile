include .env

APP_NAME=dbo_test
BUILD_DIR=bin

# Run with hot reload (requires air: go install github.com/air-verse/air@latest)
dev:
	air -c .air.toml

# Run directly
run:
	go run ./cmd/api

# Build binary
build:
	go build -o $(BUILD_DIR)/$(APP_NAME) ./cmd/api

# Clean build artifacts
clean:
	rm -rf $(BUILD_DIR) tmp

# Database migrations (requires goose installed: brew install goose)
GOOSE_DRIVER=postgres
GOOSE_DBSTRING=host=$(DB_HOST) port=$(DB_PORT) user=$(DB_USERNAME) password=$(DB_PASSWORD) dbname=$(DB_NAME) sslmode=$(DB_SSL_MODE) TimeZone=$(DB_TIMEZONE)
GOOSE_MIGRATION_DIR=./migrations

migrate-status:
	goose -dir $(GOOSE_MIGRATION_DIR) $(GOOSE_DRIVER) "$(GOOSE_DBSTRING)" status

migrate-up:
	goose -dir $(GOOSE_MIGRATION_DIR) $(GOOSE_DRIVER) "$(GOOSE_DBSTRING)" up

migrate-up-by-one:
	goose -dir $(GOOSE_MIGRATION_DIR) $(GOOSE_DRIVER) "$(GOOSE_DBSTRING)" up-by-one

migrate-down:
	goose -dir $(GOOSE_MIGRATION_DIR) $(GOOSE_DRIVER) "$(GOOSE_DBSTRING)" down

migrate-reset-db:
	goose -dir $(GOOSE_MIGRATION_DIR) $(GOOSE_DRIVER) reset

create-migration:
	@if [ -z "$(name)" ]; then \
	        echo "Usage: make create-migration name=create_users"; \
	        exit 1; \
	fi
	goose -dir $(GOOSE_MIGRATION_DIR) create $(name) sql

# Tidy modules
tidy:
	go mod tidy
