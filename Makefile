# URL Shortener Service Makefile

.PHONY: help build run test clean docker docker-up docker-down tidy fmt vet

# Default target
help: ## Show this help message
	@echo "URL Shortener Service - Available commands:"
	@echo ""
	@grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | sort | awk 'BEGIN {FS = ":.*?## "}; {printf "  \033[36m%-15s\033[0m %s\n", $$1, $$2}'

build: ## Build the application
	@echo "🔨 Building application..."
	@mkdir -p build
	@go build -o build/url-shortener main.go
	@echo "✅ Build completed: build/url-shortener"

build-all: ## Build for multiple platforms
	@echo "🔨 Building for multiple platforms..."
	@mkdir -p build
	@echo "Building for Linux (amd64)..."
	@GOOS=linux GOARCH=amd64 go build -o build/url-shortener-linux-amd64 main.go
	@echo "Building for Linux (arm64)..."
	@GOOS=linux GOARCH=arm64 go build -o build/url-shortener-linux-arm64 main.go
	@echo "Building for macOS (amd64)..."
	@GOOS=darwin GOARCH=amd64 go build -o build/url-shortener-darwin-amd64 main.go
	@echo "Building for macOS (arm64)..."
	@GOOS=darwin GOARCH=arm64 go build -o build/url-shortener-darwin-arm64 main.go
	@echo "Building for Windows (amd64)..."
	@GOOS=windows GOARCH=amd64 go build -o build/url-shortener-windows-amd64.exe main.go
	@echo "✅ All builds completed in build/ directory"

build-release: ## Build optimized release version
	@echo "🔨 Building optimized release version..."
	@mkdir -p build
	@go build -ldflags="-s -w" -o build/url-shortener main.go
	@echo "✅ Release build completed: build/url-shortener"

run: build ## Build and run the application
	@echo "🚀 Starting URL Shortener Service..."
	@./build/url-shortener

dev: tidy ## Run in development mode with auto-reload (requires air)
	@if command -v air > /dev/null; then \
		air; \
	else \
		echo "❌ Air not installed. Install with: go install github.com/cosmtrek/air@latest"; \
		echo "   Or run: make run"; \
	fi

test: ## Run tests
	@echo "🧪 Running tests..."
	@go test -v ./...

test-coverage: ## Run tests with coverage
	@echo "🧪 Running tests with coverage..."
	@go test -v -coverprofile=coverage.out ./...
	@go tool cover -html=coverage.out -o coverage.html
	@echo "✅ Coverage report generated: coverage.html"

tidy: ## Download and tidy dependencies
	@echo "📦 Tidying dependencies..."
	@go mod tidy
	@echo "✅ Dependencies updated"

fmt: ## Format code
	@echo "🎨 Formatting code..."
	@go fmt ./...
	@echo "✅ Code formatted"

vet: ## Run go vet
	@echo "🔍 Running go vet..."
	@go vet ./...
	@echo "✅ Vet completed"

lint: ## Run golangci-lint (requires golangci-lint)
	@if command -v golangci-lint > /dev/null; then \
		echo "🔍 Running golangci-lint..."; \
		golangci-lint run; \
		echo "✅ Lint completed"; \
	else \
		echo "❌ golangci-lint not installed. Install with:"; \
		echo "   curl -sSfL https://raw.githubusercontent.com/golangci/golangci-lint/master/install.sh | sh -s -- -b \$$(go env GOPATH)/bin v1.54.2"; \
	fi

clean: ## Clean build artifacts
	@echo "🧹 Cleaning build artifacts..."
	@rm -rf build/
	@rm -f url-shortener golang-link-shorten
	@rm -f coverage.out coverage.html
	@rm -rf logs/
	@echo "✅ Clean completed"

# Docker commands
docker-build: ## Build Docker image
	@echo "🐳 Building Docker image..."
	@docker build -t url-shortener .
	@echo "✅ Docker image built"

docker-run: docker-build ## Build and run with Docker
	@echo "🐳 Running with Docker..."
	@docker run -p 8888:8888 -p 3000:3000 --rm url-shortener

docker-up: ## Start services with docker-compose
	@echo "🐳 Starting services with docker-compose..."
	@docker-compose up -d
	@echo "✅ Services started"
	@echo "   API Server: http://localhost:8888"
	@echo "   Web Interface: http://localhost:3000"
	@echo "   MongoDB: localhost:27017"

docker-down: ## Stop services with docker-compose
	@echo "🐳 Stopping services with docker-compose..."
	@docker-compose down
	@echo "✅ Services stopped"

docker-logs: ## Show docker-compose logs
	@docker-compose logs -f

mongo-start: ## Start MongoDB with Docker
	@echo "🐳 Starting MongoDB with Docker..."
	@docker run -d --name url-shortener-mongo -p 27017:27017 mongo:7.0
	@echo "✅ MongoDB started on port 27017"

mongo-stop: ## Stop MongoDB container
	@echo "🐳 Stopping MongoDB..."
	@docker stop url-shortener-mongo || true
	@docker rm url-shortener-mongo || true
	@echo "✅ MongoDB stopped"

# Development setup
setup: ## Setup development environment
	@echo "🔧 Setting up development environment..."
	@go mod tidy
	@mkdir -p logs
	@if [ ! -f .env ]; then \
		cp .env.example .env; \
		echo "✅ Created .env file from .env.example"; \
		echo "📝 Please review and update .env file with your configuration"; \
	else \
		echo "✅ .env file already exists"; \
	fi
	@echo "✅ Development environment setup completed"
	@echo ""
	@echo "Next steps:"
	@echo "1. Review and update .env file with your configuration"
	@echo "2. Start MongoDB: make mongo-start"
	@echo "3. Run the application: make run"

env-check: ## Check environment configuration
	@echo "🔍 Checking environment configuration..."
	@go run -ldflags="-X main.printEnv=true" . --env-check || echo "Run 'make setup' first"

env-example: ## Create .env file from example
	@cp .env.example .env
	@echo "✅ Created .env file from .env.example"
	@echo "📝 Please review and update .env file with your configuration"

install-tools: ## Install development tools
	@echo "🔧 Installing development tools..."
	@go install github.com/cosmtrek/air@latest
	@curl -sSfL https://raw.githubusercontent.com/golangci/golangci-lint/master/install.sh | sh -s -- -b $$(go env GOPATH)/bin v1.54.2
	@echo "✅ Development tools installed"

# Quick commands
start: docker-up ## Quick start with docker-compose
stop: docker-down ## Quick stop with docker-compose
restart: docker-down docker-up ## Restart services

# Show service status
status: ## Show service status
	@echo "📊 Service Status:"
	@echo ""
	@if curl -s http://localhost:8888/health > /dev/null 2>&1; then \
		echo "✅ API Server: Running (http://localhost:8888)"; \
	else \
		echo "❌ API Server: Not running"; \
	fi
	@if curl -s http://localhost:3000 > /dev/null 2>&1; then \
		echo "✅ Web Server: Running (http://localhost:3000)"; \
	else \
		echo "❌ Web Server: Not running"; \
	fi
	@if docker ps | grep url-shortener-mongo > /dev/null 2>&1; then \
		echo "✅ MongoDB: Running (Docker)"; \
	elif nc -z localhost 27017 2>/dev/null; then \
		echo "✅ MongoDB: Running (Local)"; \
	else \
		echo "❌ MongoDB: Not running"; \
	fi
