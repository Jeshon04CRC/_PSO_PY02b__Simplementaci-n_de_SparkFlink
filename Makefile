.PHONY: build test run-local run-docker demo clean benchmark install-deps

# Build all binaries
build:
	@echo "Building binaries..."
	go build -o bin/master.exe ./cmd/master
	go build -o bin/worker.exe ./cmd/worker
	go build -o bin/client.exe ./cmd/client
	@echo "Build complete!"

# Install dependencies
install-deps:
	go mod download
	go mod tidy

# Run tests
test:
	go test -v ./...

test-integration:
	go test -v ./tests/integration/...

test-e2e:
	powershell -File ./scripts/run-e2e-tests.ps1

# Run local cluster (PowerShell)
run-local:
	powershell -File ./scripts/start-local-cluster.ps1

# Run with Docker
run-docker:
	docker-compose up --build

run-docker-bg:
	docker-compose up -d --build

stop-docker:
	docker-compose down

# Demo
demo:
	powershell -File ./scripts/demo.ps1

# Benchmark
benchmark:
	powershell -File ./scripts/benchmark.ps1

# Generate test data
generate-data:
	go run ./scripts/generate-data/main.go

# Clean
clean:
	Remove-Item -Recurse -Force bin -ErrorAction SilentlyContinue
	Remove-Item -Recurse -Force tmp -ErrorAction SilentlyContinue
	Remove-Item -Recurse -Force results -ErrorAction SilentlyContinue
	docker-compose down -v

# Help
help:
	@echo "Available targets:"
	@echo "  build          - Build all binaries"
	@echo "  install-deps   - Install Go dependencies"
	@echo "  test           - Run unit tests"
	@echo "  test-e2e       - Run end-to-end tests"
	@echo "  run-local      - Start local cluster"
	@echo "  run-docker     - Start Docker cluster"
	@echo "  demo           - Run demo scenarios"
	@echo "  benchmark      - Run benchmarks"
	@echo "  generate-data  - Generate test data"
	@echo "  clean          - Clean build artifacts"
