.PHONY: help build run test clean docker-build docker-run migrate seed
help: 
	@echo "Evently Backend - Available commands:"
	@echo ""
	@grep -E '^[a-zA-Z_-]+:.*?
build: 
	@echo "Building Evently backend..."
	go build -o bin/server cmd/server/main.go
	go build -o bin/worker cmd/worker/main.go
	@echo "Build complete!"
build-linux: 
	@echo "Building for Linux..."
	GOOS=linux GOARCH=amd64 go build -o bin/server-linux cmd/server/main.go
	GOOS=linux GOARCH=amd64 go build -o bin/worker-linux cmd/worker/main.go
	@echo "Linux build complete!"
run: 
	@echo "Starting Evently server..."
	go run cmd/server/main.go
run-worker: 
	@echo "Starting background worker..."
	go run cmd/worker/main.go
dev: 
	@echo "Starting development environment..."
	@echo "Starting server on port 8080..."
	go run cmd/server/main.go &
	@echo "Starting worker..."
	go run cmd/worker/main.go
test: 
	@echo "Running tests..."
	go test -v ./...
test-unit: 
	@echo "Running unit tests..."
	go test -v ./tests/unit/...
test-integration: 
	@echo "Running integration tests..."
	go test -v -tags=integration ./tests/integration/...
test-coverage: 
	@echo "Running tests with coverage..."
	go test -v -coverprofile=coverage.out ./...
	go tool cover -html=coverage.out -o coverage.html
	@echo "Coverage report generated: coverage.html"
benchmark: 
	@echo "Running benchmarks..."
	go test -bench=. ./...
migrate: 
	@echo "Running database migrations..."
	./scripts/migrate.sh
seed: 
	@echo "Seeding database..."
	./scripts/seed.sh
reset-db: 
	@echo "Resetting database..."
	$(MAKE) migrate
	$(MAKE) seed
docker-build: 
	@echo "Building Docker images..."
	docker build -t evently-api .
	docker build -t evently-worker -f Dockerfile.worker .
docker-run: 
	@echo "Starting services with Docker Compose..."
	docker-compose up -d
docker-stop: 
	@echo "Stopping Docker Compose services..."
	docker-compose down
docker-logs: 
	@echo "Viewing Docker Compose logs..."
	docker-compose logs -f
docker-clean: 
	@echo "Cleaning up Docker resources..."
	docker-compose down -v
	docker system prune -f
load-test: 
	@echo "Running load tests..."
	k6 run tests/load/booking-load-test.js
load-test-custom: 
	@echo "Running custom load tests..."
	@read -p "Enter base URL (default: http://localhost:8080): " url; \
	k6 run tests/load/booking-load-test.js --env BASE_URL=$${url:-http://localhost:8080}
lint: 
	@echo "Running linter..."
	golangci-lint run
fmt: 
	@echo "Formatting code..."
	go fmt ./...
vet: 
	@echo "Running go vet..."
	go vet ./...
deps: 
	@echo "Downloading dependencies..."
	go mod download
	go mod tidy
deps-update: 
	@echo "Updating dependencies..."
	go get -u ./...
	go mod tidy
clean: 
	@echo "Cleaning build artifacts..."
	rm -rf bin/
	rm -f coverage.out coverage.html
clean-all: clean 
	@echo "Cleaning everything..."
	$(MAKE) docker-clean
setup: 
	@echo "Setting up development environment..."
	cp env.example .env
	@echo "Please edit .env file with your configuration"
	@echo "Starting database and Redis with Docker..."
	docker-compose up -d postgres redis
	@echo "Waiting for services to be ready..."
	sleep 10
	$(MAKE) migrate
	$(MAKE) seed
	@echo "Setup complete! Run 'make dev' to start the application."
deploy-prep: build-linux 
	@echo "Preparing for production deployment..."
	@echo "Build artifacts ready in bin/"
health: 
	@echo "Checking application health..."
	curl -f http://localhost:8080/health || echo "Server not responding"
ready: 
	@echo "Checking if application is ready..."
	curl -f http://localhost:8080/ready || echo "Server not ready"
metrics: 
	@echo "Viewing Prometheus metrics..."
	curl http://localhost:8080/metrics
docs: 
	@echo "Generating API documentation..."
	swag init -g cmd/server/main.go -o docs/
version: 
	@echo "Evently Backend"
	@echo "Go version: $(shell go version)"
	@echo "Git commit: $(shell git rev-parse --short HEAD 2>/dev/null || echo 'unknown')"
	@echo "Build date: $(shell date -u '+%Y-%m-%d %H:%M:%S UTC')"
