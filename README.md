# gh-dash

A terminal UI for viewing GitHub pull requests that need your review.

## Features

- 🎯 Shows PRs where review was requested from you or your teams
- 📍 Context-aware: automatically filters to current repository when run inside a git directory
- ⌨️ Simple keyboard navigation
- 🌐 Opens PRs directly in your browser
- ⏱️ Displays relative timestamps for review requests

## Prerequisites

- Go 1.21 or higher
- [just](https://github.com/casey/just) command runner
- GitHub Personal Access Token with `repo` scope

## Installation

```bash
# Build from source
just build

# Or install to GOPATH/bin
just install
```

## Setup

Create a GitHub Personal Access Token:

1. Go to GitHub Settings → Developer settings → Personal access tokens → Tokens (classic)
2. Generate a new token with `repo` scope
3. Export the token as an environment variable:

```bash
export GITHUB_TOKEN=ghp_your_token_here
```

For permanent setup, add this to your `~/.bashrc`, `~/.zshrc`, or equivalent.

## Usage

```bash
# Run from anywhere to see all PRs requesting your review
gh-dash

# Run from inside a git repository to see only PRs for that repo
cd /path/to/your/repo
gh-dash

# Print PRs in plain text instead of opening the TUI
gh-dash --text

# Combine demo data with plain-text output
gh-dash --demo --text

# Print PRs as JSON for scripting/automation
gh-dash --json

# Combine demo data with JSON output
gh-dash --demo --json
```

### Keyboard Shortcuts

- `↑/↓` or `j/k` - Navigate through PR list
- `Enter` - Open selected PR in browser
- `q` or `Ctrl+C` - Quit

## How It Works

1. Reads your GitHub token from the `GITHUB_TOKEN` environment variable
2. Queries GitHub GraphQL API to find:
   - Your GitHub teams
   - Open PRs where review was requested from you or your teams
3. Optionally filters PRs to the current repository (if running inside a git directory)
4. Displays PRs sorted by review request date (newest first)
5. Allows you to open PRs in your browser with a single keypress

## Development

```bash
# Build the project
just build

# Run directly
just run

# Clean build artifacts
just clean

# Run all checks (format, vet, build)
just check
```

## Project Structure

```
gh-dash/
├── cmd/gh-dash/          # Main application entry point
├── internal/
│   ├── github/          # GitHub API client and GraphQL queries
│   ├── git/             # Git repository detection
│   ├── models/          # Data models
│   └── ui/              # Terminal UI (Bubble Tea)
├── go.mod
├── Justfile
└── README.md
```

## Built With

- [Bubble Tea](https://github.com/charmbracelet/bubbletea) - Terminal UI framework
- [Lipgloss](https://github.com/charmbracelet/lipgloss) - Style definitions
- [Bubbles](https://github.com/charmbracelet/bubbles) - TUI components
- [githubv4](https://github.com/shurcooL/githubv4) - GitHub GraphQL API client
- [go-git](https://github.com/go-git/go-git) - Git repository detection

## License

MIT
