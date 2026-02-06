package git

import (
	"strings"

	"github.com/go-git/go-git/v5"
)

// GetCurrentRepo detects if the current directory is a git repository
// and returns the repository in "owner/repo" format.
// Returns empty string if not in a git repository or can't determine the repo.
func GetCurrentRepo() string {
	repo, err := git.PlainOpen(".")
	if err != nil {
		return ""
	}

	// Get the origin remote
	remote, err := repo.Remote("origin")
	if err != nil {
		return ""
	}

	// Get the first URL (usually there's only one)
	if len(remote.Config().URLs) == 0 {
		return ""
	}

	url := remote.Config().URLs[0]
	return parseGitHubRepo(url)
}

// parseGitHubRepo extracts "owner/repo" from a GitHub URL
// Handles both SSH and HTTPS formats:
// - git@github.com:owner/repo.git
// - https://github.com/owner/repo.git
// - http://github.com/owner/repo.git
func parseGitHubRepo(url string) string {
	// Remove .git suffix if present
	url = strings.TrimSuffix(url, ".git")

	// SSH format: git@github.com:owner/repo
	if strings.HasPrefix(url, "git@github.com:") {
		return strings.TrimPrefix(url, "git@github.com:")
	}

	// HTTP(S) format: https://github.com/owner/repo or http://github.com/owner/repo
	if idx := strings.Index(url, "github.com/"); idx != -1 {
		return strings.TrimPrefix(url[idx:], "github.com/")
	}

	return ""
}
