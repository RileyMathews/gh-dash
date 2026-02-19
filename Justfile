# Build the application
build:
    go build -o gh-dash ./cmd/gh-dash

# Run the application
run: build
    ./gh-dash --config ./config.dev.toml

# Clean build artifacts
clean:
    rm -f gh-dash

# Install to GOPATH/bin
install:
    go install ./cmd/gh-dash

# Format code
fmt:
    go fmt ./...

# Vet code
vet:
    go vet ./...

# Run tests
test:
    go test ./... -v

# Run tests with coverage
test-coverage:
    go test ./... -cover

# Run all checks (format, vet, test, build)
check: fmt vet test build

dev: build
    ./gh-dash --config ./config.dev.toml

dev-agent: build
    ./gh-dash --config ./config.dev.toml --json
