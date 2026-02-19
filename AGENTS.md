# Agent Guidelines for gh-dash

This document provides essential information for AI coding agents working on the gh-dash codebase.

## Project Overview

gh-dash is a terminal UI application written in Go that displays GitHub pull requests awaiting review. It uses the Bubble Tea framework for TUI, GitHub GraphQL API for data fetching, and go-git for repository detection.

## Build & Run Commands

### Building
```bash
# Build the application
just build

# Or use Go directly
go build -o gh-dash ./cmd/gh-dash

# Install to GOPATH/bin
just install
# Or: go install ./cmd/gh-dash
```

### Running
```bash
# Run with build
just run

# Run directly (after building)
./gh-dash

# Run with Go (no build artifact)
go run ./cmd/gh-dash

# Run with json output. Great for fast iteration by agents.
go run ./cmd/gh-dash --json
```

### Code Quality
```bash
# Format code (REQUIRED before committing)
just fmt
# Or: go fmt ./...

# Run vet (static analysis)
just vet
# Or: go vet ./...

# Run all checks (format + vet + build)
just check

# Clean build artifacts
just clean
```

### Testing
```bash
# Run all tests
go test ./...

# Run tests for a single package
go test ./internal/github
go test ./internal/ui
go test ./internal/models
go test ./internal/git

# Run tests with verbose output
go test -v ./...

# Run a specific test function
go test -v ./internal/github -run TestFunctionName

# Run tests with coverage
go test -cover ./...
go test -coverprofile=coverage.out ./...
go tool cover -html=coverage.out
```

Note: Currently no test files exist in the codebase. When adding tests, create `*_test.go` files following Go conventions.

## Project Structure

```
gh-dash/
├── cmd/gh-dash/          # Main application entry point
│   └── main.go          # Application initialization and orchestration
├── internal/            # Private application code
│   ├── github/          # GitHub API client and GraphQL queries
│   │   ├── client.go    # GitHub client initialization
│   │   ├── prs.go       # PR processing and filtering logic
│   │   └── types.go     # GraphQL query types and errors
│   ├── git/             # Git repository detection
│   │   └── repo.go      # Parse GitHub repo from git remote
│   ├── models/          # Core data models
│   │   └── pr.go        # PR struct and utility functions
│   └── ui/              # Terminal UI (Bubble Tea)
│       ├── model.go     # TUI state management
│       ├── update.go    # Event handling and commands
│       ├── view.go      # View rendering functions
│       └── styles.go    # Lipgloss style definitions
├── go.mod               # Go module definition
├── Justfile             # Just command runner recipes
└── README.md
```

## Code Style Guidelines

### Import Organization
Organize imports in three groups (with blank lines between):
1. Standard library packages
2. External dependencies
3. Internal packages

Example:
```go
import (
    "context"
    "fmt"
    "os"

    tea "github.com/charmbracelet/bubbletea"
    "github.com/shurcooL/githubv4"

    "github.com/riley/gh-dash/internal/github"
    "github.com/riley/gh-dash/internal/ui"
)
```

### Naming Conventions
- **Packages**: Short, lowercase, single-word names (e.g., `github`, `models`, `ui`)
- **Files**: Lowercase with underscores for multi-word (e.g., `repo.go`, `prs.go`)
- **Types**: PascalCase (e.g., `Client`, `QueryResult`, `PR`)
- **Functions/Methods**: PascalCase for exported, camelCase for unexported
- **Variables**: camelCase (e.g., `username`, `requestedAt`)
- **Constants**: PascalCase for exported, camelCase for unexported

### Type Definitions
- Use explicit type definitions for clarity
- Add comments for all exported types
- Keep struct fields organized logically

Example:
```go
// PR represents a pull request
type PR struct {
    Number      int
    Title       string
    URL         string
    Repository  string // "owner/repo"
    RequestedAt time.Time
    Author      string
}
```

### Error Handling
- Always check and handle errors explicitly
- Use predefined error variables for common errors (e.g., `ErrMissingToken`)
- Provide context in error messages
- Use `fmt.Fprintf(os.Stderr, ...)` for error output in main package

Example:
```go
var (
    ErrMissingToken = errors.New("GITHUB_TOKEN environment variable not set")
)

client, err := github.NewClient()
if err != nil {
    fmt.Fprintf(os.Stderr, "Error: %s\n", err)
    os.Exit(1)
}
```

### Comments
- Add doc comments for all exported functions, types, and methods
- Use complete sentences starting with the name being documented
- Keep comments concise and meaningful

Example:
```go
// NewClient creates a new GitHub client using the GITHUB_TOKEN environment variable
func NewClient() (*Client, error) {
    // ...
}
```

### Formatting
- Use `gofmt` (automatically via `just fmt` or `go fmt ./...`)
- Use tabs for indentation (enforced by gofmt)
- Keep line length reasonable (aim for 80-120 characters)
- Add blank lines between logical sections

### Best Practices
- Prefer composition over inheritance
- Keep functions small and focused
- Use early returns to reduce nesting
- Initialize structs with field names for clarity
- Use zero values effectively
- Avoid naked returns except in very short functions

## Key Dependencies

- **Bubble Tea**: TUI framework - use Model-Update-View pattern
- **Lipgloss**: Styling - use predefined styles from `ui/styles.go`
- **githubv4**: GraphQL client - queries defined in `github/types.go`
- **go-git**: Git operations - used for repository detection only

## Environment Variables

- `GITHUB_TOKEN`: Required. GitHub Personal Access Token with `repo` scope

## Additional Notes

- The application is context-aware: filters PRs to current repo when run in a git directory
- GraphQL query uses `review-requested:@me` to find PRs requesting user's review
- PRs are sorted by review request date, newest first
- UI uses neutral colors (no bright/bold styling by design)
- Browser opening is cross-platform (Linux: xdg-open, macOS: open, Windows: rundll32)

## Before Committing

Always run:
```bash
just check
```

This ensures code is formatted, passes vet checks, and builds successfully.
