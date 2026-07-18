.PHONY: dev test docker-up docker-down deps run clean

# Run local development server
dev: docker-up
	@echo "Starting development server..."
	go run cmd/server/main.go

# Run tests
test:
	@echo "Running tests..."
	go test -v ./...

# Start docker services
docker-up:
	@echo "Starting Postgres and Redis..."
	docker compose up -d

# Stop docker services
docker-down:
	@echo "Stopping Postgres and Redis..."
	docker compose down

# Install dependencies
deps:
	@echo "Downloading dependencies..."
	go mod download
	go mod tidy

# Clean build files
clean:
	@echo "Cleaning up..."
	go clean
