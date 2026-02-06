# Build the application
build:
    go build -o gh-dash ./cmd/gh-dash

# Run the application
run: build
    ./gh-dash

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

# Run all checks
check: fmt vet build
