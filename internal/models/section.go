package models

// PRSection groups pull requests under a named section.
type PRSection struct {
	Name string
	PRs  []PR
}
