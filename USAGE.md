# gh-dash Usage Guide

## Quick Start

1. **Set up your GitHub token:**
   ```bash
   export GITHUB_TOKEN=ghp_your_token_here
   ```

2. **Run the application:**
   ```bash
   ./gh-dash
   ```

## Usage Scenarios

### View All PRs Requesting Your Review
Run `gh-dash` from any directory:
```bash
cd ~
./path/to/gh-dash
```

This will show open PRs across all repositories, organized into dashboard sections based on:
- PRs requesting your review
- PRs authored by users you watch directly
- PRs authored by members of teams you watch

### View PRs for a Specific Repository
Run `gh-dash` from within a git repository:
```bash
cd ~/projects/my-repo
./gh-dash
```

This automatically filters the PR list to show only PRs from the current repository.

## Navigation

| Key | Action |
|-----|--------|
| `↑` / `k` | Move up in the list |
| `↓` / `j` | Move down in the list |
| `Enter` | Open selected PR in your default browser |
| `r` | Refresh pull requests |
| `q` | Quit the application |
| `Ctrl+C` | Quit the application |

## What You'll See

### Header
Shows:
- Application name (`gh-dash`)
- Your GitHub username
- Current repository context (if running in a git directory)

### PR List
Each PR shows:
- Repository name (e.g., `owner/repo#123`)
- PR title
- When the review was requested (relative time)
- PR author

Example:
```
owner/repo#123 - Fix critical bug
Requested: 2 days ago | Author: @username
```

### Footer
Quick reference for keyboard shortcuts

## Expected Behavior

### When No PRs Are Found
If you have no PRs requesting your review, you'll see:
```
No pull requests awaiting your review

Press q to quit
```

### When Filtered to a Repository with No PRs
If the current repository has no PRs requesting your review:
```
No pull requests awaiting your review in owner/repo

Press q to quit
```

### When GitHub API Fails
If there's an error communicating with GitHub:
```
Error: [error message]

Press q to quit
```

## Troubleshooting

### "GITHUB_TOKEN environment variable not set"
- Make sure you've exported the `GITHUB_TOKEN` environment variable
- Verify the token is valid and has the `repo` scope
- Check that you're running the command in the same shell where you set the variable

### "Error: ..." when running
- Verify your token has the correct permissions (`repo` scope)
- Check your internet connection
- Ensure you have access to the GitHub API (not blocked by firewall/proxy)

### No PRs showing but you expect to see some
- Verify you actually have pending review requests on GitHub
- Check if you're in a git repository that might be filtering results
- Run from a non-git directory to see all PRs

### Git repository not detected
- Make sure you're in a directory that is a git repository
- Verify the repository has an "origin" remote configured
- Check that the remote URL is a GitHub URL

## Creating a GitHub Token

1. Go to GitHub: Settings → Developer settings → Personal access tokens → Tokens (classic)
2. Click "Generate new token (classic)"
3. Give it a descriptive name (e.g., "gh-dash")
4. Select scopes:
   - `repo` (Full control of private repositories)
5. Click "Generate token"
6. Copy the token immediately (you won't be able to see it again)
7. Add to your shell profile (`~/.bashrc`, `~/.zshrc`, etc.):
   ```bash
   export GITHUB_TOKEN=ghp_your_token_here
   ```

## Tips

- Add `gh-dash` to your `$PATH` to run it from anywhere
- Create a shell alias: `alias prs='gh-dash'`
- Run it from different repositories to quickly check repo-specific PRs
- Use it as part of your daily workflow to stay on top of review requests
