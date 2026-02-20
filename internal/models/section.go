package models

// PRSection groups pull requests under a named section.
type PRSection struct {
	Name string
	PRs  []PR
}

// CountPRs returns the total number of pull requests across all sections.
func CountPRs(sections []PRSection) int {
	total := 0
	for _, section := range sections {
		total += len(section.PRs)
	}
	return total
}
