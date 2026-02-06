package git

import (
	"regexp"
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
func parseGitHubRepo(url string) string {
	// SSH format: git@github.com:owner/repo.git
	sshRegex := regexp.MustCompile(`git@github\.com:([^/]+)/(.+?)(?:\.git)?$`)
	if matches := sshRegex.FindStringSubmatch(url); len(matches) == 3 {
		return matches[1] + "/" + matches[2]
	}

	// HTTPS format: https://github.com/owner/repo.git
	httpsRegex := regexp.MustCompile(`https://github\.com/([^/]+)/(.+?)(?:\.git)?$`)
	if matches := httpsRegex.FindStringSubmatch(url); len(matches) == 3 {
		return matches[1] + "/" + matches[2]
	}

	// HTTP format (less common): http://github.com/owner/repo.git
	httpRegex := regexp.MustCompile(`http://github\.com/([^/]+)/(.+?)(?:\.git)?$`)
	if matches := httpRegex.FindStringSubmatch(url); len(matches) == 3 {
		return matches[1] + "/" + matches[2]
	}

	// If we can't parse it, try a simple approach
	// Look for github.com and extract the next two path components
	if strings.Contains(url, "github.com") {
		parts := strings.Split(url, "/")
		for i, part := range parts {
			if part == "github.com" && i+2 < len(parts) {
				owner := parts[i+1]
				repo := strings.TrimSuffix(parts[i+2], ".git")
				return owner + "/" + repo
			}
		}
	}

	return ""
}
