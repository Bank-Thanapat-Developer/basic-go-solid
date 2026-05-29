.PHONY: help db-up db-down db-logs run build test test-cov tidy

help:
	@echo "Targets:"
	@echo "  db-up     - start PostgreSQL via docker compose"
	@echo "  db-down   - stop PostgreSQL"
	@echo "  db-logs   - tail postgres logs"
	@echo "  run       - run API server"
	@echo "  build     - compile binary to bin/api"
	@echo "  test      - run unit tests"
	@echo "  test-cov  - run tests with coverage report"
	@echo "  tidy      - go mod tidy"

db-up:
	docker compose up -d
	@echo "Postgres is starting..."

db-down:
	docker compose down

db-logs:
	docker compose logs -f postgres

run:
	go run ./cmd/api

build:
	mkdir -p bin
	go build -o bin/api ./cmd/api

test:
	go test ./... -v

test-cov:
	go test ./... -cover -coverprofile=coverage.out
	go tool cover -func=coverage.out

tidy:
	go mod tidy
