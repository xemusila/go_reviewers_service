.PHONY: run build docker-up docker-down docker-rebuild tidy test

run:
	@echo "Running API locally..."
	@DATABASE_URL="postgres://app:app@localhost:5433/pr_assign?sslmode=disable" go run .

build:
	@echo "Building binary..."
	@go build -o server .

docker-up:
	@echo "Starting Docker environment..."
	@docker compose up --build

docker-rebuild:
	@echo "Rebuilding API container..."
	@docker compose build api

docker-down:
	@echo "Stopping containers..."
	@docker compose down

tidy:
	@echo "Running go mod tidy..."
	@go mod tidy