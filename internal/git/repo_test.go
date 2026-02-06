package git

import "testing"

func TestParseGitHubRepo(t *testing.T) {
	tests := []struct {
		name     string
		url      string
		expected string
	}{
		// SSH format with .git
		{
			name:     "SSH format with .git",
			url:      "git@github.com:owner/repo.git",
			expected: "owner/repo",
		},
		// SSH format without .git
		{
			name:     "SSH format without .git",
			url:      "git@github.com:owner/repo",
			expected: "owner/repo",
		},
		// HTTPS format with .git
		{
			name:     "HTTPS format with .git",
			url:      "https://github.com/owner/repo.git",
			expected: "owner/repo",
		},
		// HTTPS format without .git
		{
			name:     "HTTPS format without .git",
			url:      "https://github.com/owner/repo",
			expected: "owner/repo",
		},
		// HTTP format with .git
		{
			name:     "HTTP format with .git",
			url:      "http://github.com/owner/repo.git",
			expected: "owner/repo",
		},
		// HTTP format without .git
		{
			name:     "HTTP format without .git",
			url:      "http://github.com/owner/repo",
			expected: "owner/repo",
		},
		// Real-world example: Riley's repo
		{
			name:     "Riley's gh-dash SSH",
			url:      "git@github.com:riley/gh-dash.git",
			expected: "riley/gh-dash",
		},
		// Invalid URLs
		{
			name:     "Invalid URL - no github.com",
			url:      "https://gitlab.com/owner/repo.git",
			expected: "",
		},
		{
			name:     "Invalid URL - empty string",
			url:      "",
			expected: "",
		},
		{
			name:     "Invalid URL - malformed",
			url:      "not-a-valid-url",
			expected: "",
		},
		// Edge cases
		{
			name:     "Repo name with hyphens",
			url:      "git@github.com:kubernetes/kube-scheduler.git",
			expected: "kubernetes/kube-scheduler",
		},
		{
			name:     "Repo name with dots",
			url:      "https://github.com/golang/go.git",
			expected: "golang/go",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := parseGitHubRepo(tt.url)
			if result != tt.expected {
				t.Errorf("parseGitHubRepo(%q) = %q, want %q", tt.url, result, tt.expected)
			}
		})
	}
}
