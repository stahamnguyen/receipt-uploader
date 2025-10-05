.PHONY: build run test clean dev lint

# Build the application
build:
	go build -o bin/server cmd/server/main.go

# Run the application
run:
	go run cmd/server/main.go

# Run tests
test:
	go test -v -race -coverprofile=coverage.out ./...

# Run tests with coverage report
coverage: test
	go tool cover -html=coverage.out

# Clean build artifacts
clean:
	rm -rf bin/
	rm -f coverage.out

# Run in development mode with auto-reload (requires air)
dev:
	air

# Lint the code
lint:
	golangci-lint run

# Run benchmarks
bench:
	go test -bench=. -benchmem ./...

# Initialize test data
init-testdata:
	mkdir -p data/receipts data/users logs

# Docker build
docker-build:
	docker build -t receipt-uploader:latest .

# Docker run
docker-run:
	docker-compose up
