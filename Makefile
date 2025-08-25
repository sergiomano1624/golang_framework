# Hybrid Go Framework Makefile
# =================================
# Enhanced version with framework-specific features

# Variables
APP_NAME := hybrid-go-framework
VERSION := $(shell git describe --tags --always --dirty 2>/dev/null || echo "dev")
BUILD_TIME := $(shell date -u '+%Y-%m-%d_%H:%M:%S')
GIT_COMMIT := $(shell git rev-parse --short HEAD 2>/dev/null || echo "unknown")
GO_VERSION := $(shell go version | cut -d ' ' -f 3)
GOLANG_CI_VERSION := v1.55.2
TEST_TIMEOUT := 30s
TEST_PARALLELISM := 4

# Build flags
LDFLAGS := -ldflags "-X main.version=$(VERSION) -X main.buildTime=$(BUILD_TIME) -X main.gitCommit=$(GIT_COMMIT) -s -w"

# Directories
BIN_DIR := bin
DIST_DIR := dist
DOCS_DIR := docs
SCRIPTS_DIR := scripts
TEST_DIR := test
COVERAGE_DIR := $(TEST_DIR)/coverage
MIGRATIONS_DIR := internal/database/migrations
CONFIG_DIR := configs
DEPLOY_DIR := deployments

# Go commands
GOCMD := go
GOBUILD := $(GOCMD) build
GOCLEAN := $(GOCMD) clean
GOTEST := $(GOCMD) test
GOGET := $(GOCMD) get
GOMOD := $(GOCMD) mod
GOFMT := $(GOCMD) fmt
GOVET := $(GOCMD) vet

# Docker
DOCKER_REGISTRY ?= your-registry.com
DOCKER_IMAGE := $(DOCKER_REGISTRY)/$(APP_NAME)
DOCKER_TAG ?= $(VERSION)
DOCKER_BUILDX_PLATFORMS := linux/amd64,linux/arm64

# Kubernetes
K8S_NAMESPACE ?= default
HELM_CHART_NAME := $(APP_NAME)

# Database
DB_HOST ?= localhost
DB_PORT ?= 5432
DB_NAME ?= $(APP_NAME)_dev
DB_USER ?= postgres
DB_PASSWORD ?= password
DB_URL := postgres://$(DB_USER):$(DB_PASSWORD)@$(DB_HOST):$(DB_PORT)/$(DB_NAME)?sslmode=disable

# Load environment variables from .env if it exists
ifneq (,$(wildcard ./.env))
    include .env
    export
endif

# Colors for output
RED := \033[31m
GREEN := \033[32m
YELLOW := \033[33m
BLUE := \033[34m
MAGENTA := \033[35m
CYAN := \033[36m
RESET := \033[0m

# Default target
.DEFAULT_GOAL := help

# PHONY targets
.PHONY: all build build-prod build-race build-debug test test-unit test-integration test-coverage \
        test-race test-bench test-load test-stress deps deps-dev deps-tools clean run dev debug \
        migrate migrate-down migrate-status migration-create db-setup db-reset db-seed db-backup \
        db-restore swagger lint format vet security docker-build docker-run docker-stop docker-clean \
        k8s-deploy k8s-delete generate generate-mocks generate-swagger generate-models generate-routes \
        scaffold health-check performance-test stress-test load-test api-test e2e-test smoke-test \
        setup install uninstall release pre-commit git-hooks ci-test local-env prod-env staging-env \
        cert-gen logs tail-logs backup restore monitor alerts cache-clear session-clean \
        framework-init framework-update framework-doctor help version info

##@ Framework Commands

framework-init: ## Initialize a new project with the framework
	@echo "$(GREEN)🚀 Initializing Hybrid Go Framework project...$(RESET)"
	@if [ ! -f "go.mod" ]; then \
		$(GOCMD) mod init $(APP_NAME); \
	fi
	@mkdir -p cmd/server internal/{controllers,services,repositories,models,middleware,validators,config} \
		pkg/{logger,database,cache,utils} configs test/{mocks,fixtures,integration} \
		api/{handlers,middleware} docs deployments/{docker,k8s,helm} scripts
	@echo "$(BLUE)📁 Directory structure created$(RESET)"
	@cp -n configs/app.example.yaml configs/app.yaml 2>/dev/null || echo "app.yaml already exists"
	@cp -n .env.example .env 2>/dev/null || echo ".env already exists"
	@echo "$(GREEN)✅ Framework initialized successfully!$(RESET)"

framework-update: ## Update framework dependencies
	@echo "$(BLUE)🔄 Updating framework dependencies...$(RESET)"
	$(GOGET) -u github.com/gin-gonic/gin
	$(GOGET) -u gorm.io/gorm
	$(GOGET) -u github.com/go-redis/redis/v8
	$(GOGET) -u github.com/spf13/viper
	$(GOGET) -u github.com/sirupsen/logrus
	$(GOMOD) tidy
	@echo "$(GREEN)✅ Framework dependencies updated$(RESET)"

framework-doctor: ## Run diagnostic checks on the framework setup
	@echo "$(BLUE)🏥 Running framework diagnostics...$(RESET)"
	@echo "$(CYAN)Go version:$(RESET) $$(go version)"
	@echo "$(CYAN)Project structure:$(RESET)"
	@ls -la | grep "^d" || echo "No directories found"
	@echo "$(CYAN)Configuration files:$(RESET)"
	@ls -la configs/ 2>/dev/null || echo "No config directory"
	@echo "$(CYAN)Database status:$(RESET)"
	@$(MAKE) --no-print-directory db-status 2>/dev/null || echo "Database not configured"
	@echo "$(CYAN)Dependencies:$(RESET)"
	@$(GOMOD) verify && echo "✅ Dependencies OK" || echo "❌ Dependencies have issues"

##@ Build Commands

all: deps lint test build ## Run all essential tasks (deps, lint, test, build)

build: clean ## Build the application for current platform
	@echo "$(BLUE)🔨 Building $(APP_NAME) v$(VERSION)...$(RESET)"
	@mkdir -p $(BIN_DIR)
	$(GOBUILD) $(LDFLAGS) -o $(BIN_DIR)/server ./cmd/server
	@echo "$(GREEN)✅ Build completed: $(BIN_DIR)/server$(RESET)"

build-prod: clean ## Build optimized production binary
	@echo "$(MAGENTA)🏭 Building production binary...$(RESET)"
	@mkdir -p $(BIN_DIR)
	CGO_ENABLED=0 GOOS=linux GOARCH=amd64 $(GOBUILD) $(LDFLAGS) -a -installsuffix cgo -o $(BIN_DIR)/server-linux-amd64 ./cmd/server
	@echo "$(GREEN)✅ Production build completed: $(BIN_DIR)/server-linux-amd64$(RESET)"

build-race: clean ## Build with race detection enabled
	@echo "$(YELLOW)🏃 Building with race detection...$(RESET)"
	@mkdir -p $(BIN_DIR)
	CGO_ENABLED=1 $(GOBUILD) $(LDFLAGS) -race -o $(BIN_DIR)/server-race ./cmd/server
	@echo "$(GREEN)✅ Race-enabled build completed: $(BIN_DIR)/server-race$(RESET)"

build-debug: clean ## Build with debug symbols
	@echo "$(CYAN)🐛 Building debug binary...$(RESET)"
	@mkdir -p $(BIN_DIR)
	CGO_ENABLED=1 $(GOBUILD) -gcflags="all=-N -l" -o $(BIN_DIR)/server-debug ./cmd/server
	@echo "$(GREEN)✅ Debug build completed: $(BIN_DIR)/server-debug$(RESET)"

build-all: clean ## Build for multiple platforms
	@echo "$(BLUE)🌐 Building for multiple platforms...$(RESET)"
	@mkdir -p $(DIST_DIR)
	CGO_ENABLED=0 GOOS=linux GOARCH=amd64 $(GOBUILD) $(LDFLAGS) -o $(DIST_DIR)/$(APP_NAME)-linux-amd64 ./cmd/server
	CGO_ENABLED=0 GOOS=linux GOARCH=arm64 $(GOBUILD) $(LDFLAGS) -o $(DIST_DIR)/$(APP_NAME)-linux-arm64 ./cmd/server
	CGO_ENABLED=0 GOOS=darwin GOARCH=amd64 $(GOBUILD) $(LDFLAGS) -o $(DIST_DIR)/$(APP_NAME)-darwin-amd64 ./cmd/server
	CGO_ENABLED=0 GOOS=darwin GOARCH=arm64 $(GOBUILD) $(LDFLAGS) -o $(DIST_DIR)/$(APP_NAME)-darwin-arm64 ./cmd/server
	CGO_ENABLED=0 GOOS=windows GOARCH=amd64 $(GOBUILD) $(LDFLAGS) -o $(DIST_DIR)/$(APP_NAME)-windows-amd64.exe ./cmd/server
	@echo "$(GREEN)✅ Multi-platform build completed in $(DIST_DIR)/$(RESET)"

##@ Test Commands

test: test-unit test-integration ## Run all tests

test-unit: ## Run unit tests only
	@echo "$(YELLOW)🧪 Running unit tests...$(RESET)"
	@mkdir -p $(TEST_DIR)/coverage
	DB_DRIVER=$(DB_URL) CGO_ENABLED=1 $(GOTEST) -v -short -timeout=$(TEST_TIMEOUT) -parallel=$(TEST_PARALLELISM) ./internal/... ./pkg/...

test-integration: ## Run integration tests
	@echo "🔄 Running integration tests..."
	DB_DRIVER=sqlite DB_NAME=:memory: CGO_ENABLED=1 $(GOTEST) -v -tags=integration -timeout=$(TEST_TIMEOUT) ./test/integration/...

test-repos: ## Run repository tests only
	@echo "🗃️ Running repository tests..."
	DB_DRIVER=$(DB_URL) CGO_ENABLED=1 $(GOTEST) -v -timeout=$(TEST_TIMEOUT) ./internal/repositories/...

test-services: ## Run service tests only
	@echo "⚙️ Running service tests..."
	DB_DRIVER=sqlite DB_NAME=:memory: CGO_ENABLED=1 $(GOTEST) -v -timeout=$(TEST_TIMEOUT) ./internal/services/...

test-controllers: ## Run controller tests only
	@echo "🎮 Running controller tests..."
	DB_DRIVER=sqlite DB_NAME=:memory: CGO_ENABLED=1 $(GOTEST) -v -timeout=$(TEST_TIMEOUT) ./internal/controllers/...

test-graphql: ## Run graphql tests only
	@echo "$(YELLOW)🧪 Running graphql tests...$(RESET)"
	DB_DRIVER=sqlite DB_NAME=:memory: CGO_ENABLED=1 $(GOTEST) -v -short -timeout=$(TEST_TIMEOUT) ./internal/graphql/...

test-coverage: ## Generate enhanced HTML coverage report with beautiful UI
	@echo "$(YELLOW)🧪 Running enhanced test coverage analysis...$(RESET)"
	@mkdir -p $(TEST_DIR)/coverage
	@echo "$(BLUE)🔨 Running coverage generator...$(RESET)"
	@cd . && DB_DRIVER=$(DB_URL) CGO_ENABLED=1 go run scripts/coverage-generator.go
	@echo ""
	@echo "$(GREEN)✅ Enhanced coverage report generated!$(RESET)"
	@echo "$(CYAN)📊 View the beautiful HTML report at: $(RESET)test/coverage/coverage.html"
	@echo "$(CYAN)🔗 Open in browser: $(RESET)file://$(shell pwd)/test/coverage/coverage.html"
	@if command -v open >/dev/null 2>&1; then \
		echo "$(YELLOW)🚀 Opening in browser...$(RESET)"; \
		open test/coverage/coverage.html; \
	elif command -v xdg-open >/dev/null 2>&1; then \
		echo "$(YELLOW)🚀 Opening in browser...$(RESET)"; \
		xdg-open test/coverage/coverage.html; \
	elif command -v start >/dev/null 2>&1; then \
		echo "$(YELLOW)🚀 Opening in browser...$(RESET)"; \
		start test/coverage/coverage.html; \
	fi

test-coverage-simple: ## Generate standard Go coverage report (fallback)
	@echo "$(YELLOW)🧪 Running standard coverage tests...$(RESET)"
	@mkdir -p $(TEST_DIR)/coverage
	@if [ "$(CGO_AVAILABLE)" = "1" ]; then \
		echo "$(BLUE)Running coverage tests with race detection...$(RESET)"; \
		DB_DRIVER=$(TEST_DB_DRIVER) DB_NAME=$(TEST_DB_NAME) CGO_ENABLED=1 $(GOTEST) -v -race -coverprofile=$(TEST_DIR)/coverage/coverage.out ./...; \
	else \
		echo "$(YELLOW)Running coverage tests without race detection (no C compiler)...$(RESET)"; \
		DB_DRIVER=$(TEST_DB_DRIVER) DB_NAME=$(TEST_DB_NAME) CGO_ENABLED=0 $(GOTEST) -v -coverprofile=$(TEST_DIR)/coverage/coverage.out ./...; \
	fi
	$(GOCMD) tool cover -html=$(TEST_DIR)/coverage/coverage.out -o $(TEST_DIR)/coverage/coverage-simple.html
	$(GOCMD) tool cover -func=$(TEST_DIR)/coverage/coverage.out | tail -1
	@echo "$(GREEN)Coverage report: $(TEST_DIR)/coverage/coverage-simple.html$(RESET)"

coverage-server: test-coverage ## Start a local server to view coverage report
	@echo "$(BLUE)🌐 Starting local server for coverage report...$(RESET)"
	@echo "$(CYAN)📊 Coverage report will be available at: http://localhost:8080$(RESET)"
	@echo "$(YELLOW)Press Ctrl+C to stop the server$(RESET)"
	@cd test/coverage && python3 -m http.server 8080 2>/dev/null || python -m SimpleHTTPServer 8080 2>/dev/null || echo "$(RED)❌ Python not available for server$(RESET)"

test-race: ## Run tests with race detection
	@echo "$(YELLOW)🏃 Running tests with race detection...$(RESET)"
	DB_DRIVER=sqlite DB_NAME=:memory: CGO_ENABLED=1 $(GOTEST) -v -race ./...

test-bench: ## Run benchmark tests
	@echo "$(CYAN)⚡ Running benchmarks...$(RESET)"
	CGO_ENABLED=1 $(GOTEST) -bench=. -benchmem ./...

test-load: ## Run load tests
	@echo "$(MAGENTA)🏋️ Running load tests...$(RESET)"
	@if command -v hey >/dev/null 2>&1; then \
		hey -z 30s -c 10 http://localhost:8080/health; \
	else \
		echo "$(RED)❌ 'hey' not installed. Run: go install github.com/rakyll/hey@latest$(RESET)"; \
	fi

test-stress: ## Run stress tests
	@echo "$(RED)💪 Running stress tests...$(RESET)"
	@if command -v hey >/dev/null 2>&1; then \
		hey -z 60s -c 50 http://localhost:8080/health; \
	else \
		echo "$(RED)❌ 'hey' not installed. Run: go install github.com/rakyll/hey@latest$(RESET)"; \
	fi

api-test: ## Run API tests using Newman (requires Postman collection)
	@echo "$(BLUE)🔗 Running API tests...$(RESET)"
	@if command -v newman >/dev/null 2>&1; then \
		newman run test/postman/collection.json -e test/postman/environment.json; \
	else \
		echo "$(RED)❌ Newman not installed. Run: npm install -g newman$(RESET)"; \
	fi

e2e-test: ## Run end-to-end tests
	@echo "$(MAGENTA)🎭 Running end-to-end tests...$(RESET)"
	CGO_ENABLED=1 $(GOTEST) -v -tags=e2e ./test/e2e/...

smoke-test: ## Run smoke tests against deployed service
	@echo "$(CYAN)🌪️ Running smoke tests...$(RESET)"
	@curl -f http://localhost:8080/health || (echo "$(RED)❌ Health check failed$(RESET)" && exit 1)
	@curl -f http://localhost:8080/metrics || (echo "$(RED)❌ Metrics endpoint failed$(RESET)" && exit 1)
	@echo "$(GREEN)✅ Smoke tests passed$(RESET)"

##@ Development Commands

deps: ## Install production dependencies
	@echo "$(BLUE)📦 Installing dependencies...$(RESET)"
	$(GOMOD) tidy
	$(GOMOD) download
	$(GOMOD) verify

deps-dev: deps deps-tools ## Install all dependencies including development tools

deps-tools: ## Install development tools
	@echo "$(CYAN)🛠️ Installing development tools...$(RESET)"
	$(GOGET) github.com/swaggo/swag/cmd/swag@latest
	$(GOGET) github.com/cosmtrek/air@latest
	$(GOGET) github.com/golang/mock/mockgen@latest
	$(GOGET) github.com/99designs/gqlgen@latest
	$(GOGET) github.com/golangci/golangci-lint/cmd/golangci-lint@$(GOLANG_CI_VERSION)
	$(GOGET) github.com/securego/gosec/v2/cmd/gosec@latest
	$(GOGET) -tags 'sqlite,postgres' github.com/golang-migrate/migrate/v4/cmd/migrate@latest
	$(GOGET) github.com/rakyll/hey@latest
	$(GOGET) github.com/githubnemo/CompileDaemon@latest
	$(GOGET) github.com/go-delve/delve/cmd/dlv@latest
	@echo "$(GREEN)✅ Development tools installed$(RESET)"

run: build ## Build and run the application
	@echo "$(GREEN)🚀 Running $(APP_NAME)...$(RESET)"
	./$(BIN_DIR)/server

dev: ## Run with hot reload using air
	@echo "$(YELLOW)🔥 Starting development server with hot reload...$(RESET)"
	@if command -v air >/dev/null 2>&1; then \
		air; \
	else \
		echo "$(RED)❌ Air not installed. Installing...$(RESET)"; \
		$(GOGET) github.com/cosmtrek/air@latest; \
		air; \
	fi

debug: build-debug ## Run application with debugger
	@echo "$(CYAN)🐛 Starting debug server...$(RESET)"
	dlv --listen=:2345 --headless=true --api-version=2 --accept-multiclient exec ./$(BIN_DIR)/server-debug

##@ Database Commands

db-setup: ## Setup database with initial schema
	@echo "$(BLUE)🗄️ Setting up database...$(RESET)"
	@echo "CREATE DATABASE IF NOT EXISTS $(DB_NAME);" | PGPASSWORD=$(DB_PASSWORD) psql -h $(DB_HOST) -p $(DB_PORT) -U $(DB_USER) postgres || true
	@$(MAKE) --no-print-directory migrate

db-reset: ## Reset database (drop and recreate)
	@echo "$(YELLOW)🗄️ Resetting database...$(RESET)"
	@echo "DROP DATABASE IF EXISTS $(DB_NAME); CREATE DATABASE $(DB_NAME);" | PGPASSWORD=$(DB_PASSWORD) psql -h $(DB_HOST) -p $(DB_PORT) -U $(DB_USER) postgres
	@$(MAKE) --no-print-directory migrate

db-seed: ## Seed database with sample data
	@echo "$(GREEN)🌱 Seeding database...$(RESET)"
	@if [ -f "$(SCRIPTS_DIR)/seed.sql" ]; then \
		PGPASSWORD=$(DB_PASSWORD) psql -h $(DB_HOST) -p $(DB_PORT) -U $(DB_USER) -d $(DB_NAME) -f $(SCRIPTS_DIR)/seed.sql; \
	else \
		echo "$(YELLOW)⚠️ No seed file found at $(SCRIPTS_DIR)/seed.sql$(RESET)"; \
	fi

db-backup: ## Backup database
	@echo "$(BLUE)💾 Backing up database...$(RESET)"
	@mkdir -p backups
	PGPASSWORD=$(DB_PASSWORD) pg_dump -h $(DB_HOST) -p $(DB_PORT) -U $(DB_USER) $(DB_NAME) > backups/$(DB_NAME)_$(shell date +%Y%m%d_%H%M%S).sql
	@echo "$(GREEN)✅ Database backed up$(RESET)"

db-restore: ## Restore database from backup (usage: make db-restore file=backup.sql)
	@if [ -z "$(file)" ]; then echo "$(RED)❌ Usage: make db-restore file=backup.sql$(RESET)"; exit 1; fi
	@echo "$(BLUE)📥 Restoring database from $(file)...$(RESET)"
	PGPASSWORD=$(DB_PASSWORD) psql -h $(DB_HOST) -p $(DB_PORT) -U $(DB_USER) -d $(DB_NAME) < $(file)

db-status: ## Check database connection and status
	@echo "$(CYAN)📊 Checking database status...$(RESET)"
	@PGPASSWORD=$(DB_PASSWORD) psql -h $(DB_HOST) -p $(DB_PORT) -U $(DB_USER) -d $(DB_NAME) -c "\dt" || echo "$(RED)❌ Database connection failed$(RESET)"

migrate: ## Run database migrations
	@echo "$(BLUE)📊 Running database migrations...$(RESET)"
	@if command -v migrate >/dev/null 2>&1; then \
		migrate -database "$(DB_URL)" -path $(MIGRATIONS_DIR) up; \
	else \
		echo "$(RED)❌ migrate not installed$(RESET)"; \
	fi

migrate-down: ## Rollback database migrations
	@echo "$(YELLOW)↩️ Rolling back database migrations...$(RESET)"
	migrate -database "$(DB_URL)" -path $(MIGRATIONS_DIR) down

migrate-status: ## Check migration status
	@echo "$(CYAN)📋 Checking migration status...$(RESET)"
	migrate -database "$(DB_URL)" -path $(MIGRATIONS_DIR) version

migration-create: ## Create new migration file (usage: make migration-create name=add_users_table)
	@if [ -z "$(name)" ]; then echo "$(RED)❌ Usage: make migration-create name=migration_name$(RESET)"; exit 1; fi
	@echo "$(GREEN)📝 Creating migration: $(name)$(RESET)"
	migrate create -ext sql -dir $(MIGRATIONS_DIR) -seq $(name)

##@ Code Generation Commands

generate: generate-mocks generate-swagger ## Generate all code

generate-mocks: ## Generate mocks for testing
	@echo "$(MAGENTA)🎭 Generating mocks...$(RESET)"
	@mkdir -p test/mocks
	mockgen -source=internal/services/interfaces.go -destination=test/mocks/services.go -package=mocks
	mockgen -source=internal/repositories/interfaces.go -destination=test/mocks/repositories.go -package=mocks
	@echo "$(GREEN)✅ Mocks generated in test/mocks/$(RESET)"

generate-swagger: ## Generate Swagger documentation
	@echo "$(BLUE)📚 Generating Swagger documentation...$(RESET)"
	swag init -g cmd/server/main.go -o $(DOCS_DIR) --parseInternal --parseDependency

generate-models: ## Generate models from database schema
	@echo "$(CYAN)🏗️ Generating models from database...$(RESET)"
	@echo "$(YELLOW)⚠️ This feature requires custom implementation$(RESET)"

generate-routes: ## Generate route documentation
	@echo "$(BLUE)🛣️ Generating route documentation...$(RESET)"
	@$(GOCMD) run scripts/route-gen.go > docs/routes.md || echo "$(YELLOW)⚠️ Route generator not implemented$(RESET)"

scaffold: ## Scaffold new CRUD module (usage: make scaffold name=user)
	@if [ -z "$(name)" ]; then echo "$(RED)❌ Usage: make scaffold name=module_name$(RESET)"; exit 1; fi
	@echo "$(GREEN)🏗️ Scaffolding $(name) module...$(RESET)"
	@mkdir -p internal/controllers internal/services internal/repositories internal/models
	@echo "// TODO: Implement $(name) controller" > internal/controllers/$(name)_controller.go
	@echo "// TODO: Implement $(name) service" > internal/services/$(name)_service.go
	@echo "// TODO: Implement $(name) repository" > internal/repositories/$(name)_repository.go
	@echo "// TODO: Implement $(name) model" > internal/models/$(name).go
	@echo "$(GREEN)✅ $(name) module scaffolded$(RESET)"

##@ Code Quality Commands

format: ## Format Go code
	@echo "$(BLUE)🎨 Formatting code...$(RESET)"
	$(GOFMT) ./...
	@if command -v goimports >/dev/null 2>&1; then \
		goimports -w .; \
	fi

lint: ## Run linter
	@echo "$(YELLOW)🔍 Running linter...$(RESET)"
	@if command -v golangci-lint >/dev/null 2>&1; then \
		golangci-lint run --config .golangci.yml; \
	else \
		echo "$(RED)❌ golangci-lint not installed$(RESET)"; \
		$(GOVET) ./...; \
	fi

vet: ## Run go vet
	@echo "$(CYAN)🔎 Running go vet...$(RESET)"
	$(GOVET) ./...

security: ## Run security scan
	@echo "$(RED)🔒 Running security scan...$(RESET)"
	@if command -v gosec >/dev/null 2>&1; then \
		gosec ./...; \
	else \
		echo "$(RED)❌ gosec not installed$(RESET)"; \
	fi

pre-commit: format lint vet test-unit ## Run pre-commit checks

git-hooks: ## Install git hooks
	@echo "$(BLUE)🪝 Installing git hooks...$(RESET)"
	@echo "#!/bin/sh\nmake pre-commit" > .git/hooks/pre-commit
	@chmod +x .git/hooks/pre-commit
	@echo "$(GREEN)✅ Git hooks installed$(RESET)"

##@ Docker Commands

docker-build: ## Build Docker image
	@echo "$(BLUE)🐳 Building Docker image...$(RESET)"
	docker build -t $(DOCKER_IMAGE):$(DOCKER_TAG) .
	docker tag $(DOCKER_IMAGE):$(DOCKER_TAG) $(DOCKER_IMAGE):latest

docker-build-multi: ## Build multi-platform Docker image
	@echo "$(MAGENTA)🐳 Building multi-platform Docker image...$(RESET)"
	docker buildx build --platform $(DOCKER_BUILDX_PLATFORMS) -t $(DOCKER_IMAGE):$(DOCKER_TAG) .

docker-run: ## Run application with Docker Compose
	@echo "$(GREEN)🚀 Starting services with Docker Compose...$(RESET)"
	docker-compose up -d

docker-dev: ## Run development environment with Docker Compose
	@echo "$(YELLOW)🔥 Starting development environment...$(RESET)"
	docker-compose -f docker-compose.yml -f docker-compose.dev.yml up -d

docker-logs: ## View Docker Compose logs
	@echo "$(CYAN)📜 Viewing Docker Compose logs...$(RESET)"
	docker-compose logs -f

docker-stop: ## Stop Docker Compose services
	@echo "$(YELLOW)🛑 Stopping Docker Compose services...$(RESET)"
	docker-compose down

docker-clean: ## Clean Docker images and containers
	@echo "$(RED)🧹 Cleaning Docker resources...$(RESET)"
	docker-compose down -v --remove-orphans
	docker system prune -f

##@ Monitoring & Operations

health-check: ## Check application health
	@echo "$(GREEN)🏥 Checking application health...$(RESET)"
	@curl -f http://localhost:8080/health && echo "$(GREEN)✅ Application is healthy$(RESET)" || echo "$(RED)❌ Application is unhealthy$(RESET)"

logs: ## View application logs
	@echo "$(CYAN)📜 Viewing application logs...$(RESET)"
	tail -f logs/app.log 2>/dev/null || echo "$(YELLOW)⚠️ No log file found$(RESET)"

tail-logs: logs ## Alias for logs command

monitor: ## Start monitoring dashboard
	@echo "$(BLUE)📊 Starting monitoring...$(RESET)"
	@echo "$(YELLOW)⚠️ Monitoring setup required$(RESET)"

cache-clear: ## Clear application cache
	@echo "$(YELLOW)🧹 Clearing application cache...$(RESET)"
	@if command -v redis-cli >/dev/null 2>&1; then \
		redis-cli FLUSHDB; \
	else \
		echo "$(YELLOW)⚠️ Redis not available$(RESET)"; \
	fi

##@ Environment Commands

local-env: ## Setup local environment
	@echo "$(BLUE)🏠 Setting up local environment...$(RESET)"
	@cp configs/local.example.yaml configs/local.yaml 2>/dev/null || echo "local.yaml already exists"
	@echo "APP_ENV=local" > .env.local

dev-env: ## Setup development environment
	@echo "$(YELLOW)🧪 Setting up development environment...$(RESET)"
	@cp configs/dev.example.yaml configs/dev.yaml 2>/dev/null || echo "dev.yaml already exists"
	@echo "APP_ENV=development" > .env.dev

staging-env: ## Setup staging environment
	@echo "$(MAGENTA)🎭 Setting up staging environment...$(RESET)"
	@cp configs/staging.example.yaml configs/staging.yaml 2>/dev/null || echo "staging.yaml already exists"
	@echo "APP_ENV=staging" > .env.staging

prod-env: ## Setup production environment
	@echo "$(RED)🏭 Setting up production environment...$(RESET)"
	@cp configs/prod.example.yaml configs/prod.yaml 2>/dev/null || echo "prod.yaml already exists"
	@echo "APP_ENV=production" > .env.prod

##@ Utility Commands

clean: ## Clean build artifacts and cache
	@echo "$(RED)🧹 Cleaning build artifacts...$(RESET)"
	$(GOCLEAN)
	@rm -rf $(BIN_DIR) $(DIST_DIR) $(TEST_DIR)/coverage
	$(GOCLEAN) -modcache

cert-gen: ## Generate self-signed certificates for development
	@echo "$(BLUE)🔐 Generating development certificates...$(RESET)"
	@mkdir -p certs
	openssl req -x509 -newkey rsa:4096 -keyout certs/key.pem -out certs/cert.pem -days 365 -nodes -subj "/C=US/ST=State/L=City/O=Organization/CN=localhost"

version: ## Show version information
	@echo "$(CYAN)📋 Version Information:$(RESET)"
	@echo "  App Name:    $(APP_NAME)"
	@echo "  Version:     $(VERSION)"
	@echo "  Build Time:  $(BUILD_TIME)"
	@echo "  Git Commit:  $(GIT_COMMIT)"
	@echo "  Go Version:  $(GO_VERSION)"

info: version ## Show comprehensive project information
	@echo ""
	@echo "$(CYAN)📊 Project Information:$(RESET)"
	@echo "  Database:    $(DB_NAME)"
	@echo "  Docker Image: $(DOCKER_IMAGE):$(DOCKER_TAG)"
	@echo "  Environment: $${APP_ENV:-not set}"
	@echo ""
	@echo "$(CYAN)📁 Directory Structure:$(RESET)"
	@find . -type d -name ".*" -prune -o -type d -print | head -20

check-system: ## Check system requirements and capabilities
	@echo "System Requirements Check:"
	@echo "========================="
	@echo "Go version: $(GO_VERSION)"
	@echo -n "C Compiler: "
	@if [ "$(CGO_AVAILABLE)" = "1" ]; then \
		if [ -n "$(HAS_GCC)" ]; then \
			echo "GCC available at $(HAS_GCC)"; \
		elif [ -n "$(HAS_CLANG)" ]; then \
			echo "Clang available at $(HAS_CLANG)"; \
		fi; \
		echo "CGO: Enabled"; \
		echo "Race detection: Available"; \
		echo "SQLite support: Available"; \
	else \
		echo "Not found"; \
		echo "CGO: Disabled"; \
		echo "Race detection: Not available"; \
		echo "SQLite support: Limited"; \
		echo ""; \
		echo "To enable full features, install a C compiler:"; \
		echo "  Windows: Install TDM-GCC or Visual Studio Build Tools"; \
		echo "  macOS: Run 'xcode-select --install'"; \
		echo "  Linux: Install build-essential or gcc package"; \
	fi

help: ## Show this help message
	@echo "$(CYAN)$(APP_NAME) Framework Makefile$(RESET)"
	@echo "$(CYAN)==============================$(RESET)"
	@echo ""
	@awk 'BEGIN {FS = ":.*##"; printf "\n"} /^[a-zA-Z_-]+:.*?##/ { printf "  $(CYAN)%-20s$(RESET) %s\n", $$1, $$2 } /^##@/ { printf "\n$(MAGENTA)%s$(RESET)\n", substr($$0, 5) } ' $(MAKEFILE_LIST)
	@echo ""
	@echo "$(YELLOW)💡 Examples:$(RESET)"
	@echo "  make framework-init              # Initialize new project"
	@echo "  make dev                         # Start development server"
	@echo "  make test-coverage              # Run tests with coverage"
	@echo "  make docker-run                 # Start with Docker"
	@echo "  make scaffold name=user         # Generate user module"
	@echo "  make migration-create name=users # Create migration"