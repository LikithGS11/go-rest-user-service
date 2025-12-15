# Makefile

.PHONY: help build run test docker-up docker-down clean

help:
	@echo "Available targets:"
	@echo "  build       - Build the application"
	@echo "  run         - Run the application"
	@echo "  test        - Run tests"
	@echo "  docker-up   - Start PostgreSQL with Docker Compose"
	@echo "  docker-down - Stop PostgreSQL"
	@echo "  deps        - Download dependencies"
	@echo "  clean       - Clean build artifacts"

deps:
	go mod download
	go mod tidy

build: deps
	go build -o server cmd/server/main.go

run: build
	./server

test:
	go test ./... -v

docker-up:
	docker-compose up -d

docker-down:
	docker-compose down

clean:
	rm -f server
