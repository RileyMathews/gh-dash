# gh-dash

A terminal UI for viewing GitHub pull requests that need your review.

## Features

- 🎯 Opinionated dashboard sections for common review workflows
- 👥 Optional watch lists for teams and team members
- 🧠 Rich in-memory classification after GitHub fetches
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

# Run from any directory
gh-dash

# Print PRs in plain text instead of opening the TUI
gh-dash --text

# Combine demo data with plain-text output
gh-dash --demo --text

# Print PRs as JSON for scripting/automation
gh-dash --json

# Combine demo data with JSON output
gh-dash --demo --json

# Use a specific config file
gh-dash --config /path/to/config.toml
```

## Configuration

gh-dash supports optional watch-list configuration via a TOML config file.

- Default config path: `~/.config/gh-dash/config.toml` (XDG via `os.UserConfigDir`)
- Override path for local development:
  - `--config /path/to/config.toml`
  - `GH_DASH_CONFIG=/path/to/config.toml`
  - Precedence: `--config` > `GH_DASH_CONFIG` > default XDG path

If no config file is present at the default path, gh-dash runs with empty watch lists.

### Config Format

```toml
version = 1

[watch]
teams = ["acme/platform", "acme/backend"]
team_members = ["alice", "bob"]
```

Configured values are used for team-watch sections by showing PRs authored by:
- users in `watch.team_members`
- members of teams in `watch.teams`

The watched-author sections are split into:
- `Team review requests (ready)`: watched-author PRs that are review-needed and have passing checks
- `Team review requests (not ready)`: remaining watched-author PRs not covered above

The dashboard currently uses these built-in sections:

- Needs my review
- Returned to me
- Approved
- Team review requests (ready)
- Waiting for reviews
- Drafts
- Waiting for author
- Team review requests (not ready)

### Keyboard Shortcuts

- `↑/↓` or `j/k` - Navigate through PR list
- `Space` - Toggle selected section expanded/collapsed
- `Enter` - Open selected PR in browser
- `r` - Refresh pull requests
- `q` or `Ctrl+C` - Quit

## How It Works

1. Reads your GitHub token from the `GITHUB_TOKEN` environment variable
2. Loads watch configuration from config if present
3. Fetches candidate PRs from GitHub using coarse queries
4. Computes derived review fields in memory
5. Assigns PRs into opinionated sections in priority order
6. Displays sectioned PR lists sorted by review request date (newest first)
7. Allows you to open PRs in your browser with a single keypress

## Development

```bash
# Build the project
just build

# Run directly
just run

# Run demo mode with a local config file
just dev-config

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
