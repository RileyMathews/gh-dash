package dashboard

import (
	"sort"
	"strings"
	"time"

	"github.com/riley/gh-dash/internal/models"
)

type reviewState string

const (
	reviewStateNone             reviewState = "NONE"
	reviewStateApproved         reviewState = "APPROVED"
	reviewStateChangesRequested reviewState = "CHANGES_REQUESTED"
)

// RawPR is the input model for dashboard enrichment.
type RawPR struct {
	PR                 models.PR
	ReviewRequestUsers []string
	ReviewRequestTeams []string
	Reviews            []Review
}

// Review is a normalized review event used for derived dashboard fields.
type Review struct {
	Author    string
	State     string
	Submitted time.Time
}

// Config contains contextual values used to compute derived fields.
type Config struct {
	Username       string
	WatchedAuthors []string
}

// EnrichedPR contains derived fields used by section assignment.
type EnrichedPR struct {
	PR                        models.PR
	IsAuthoredByMe            bool
	HasOpenReviewRequestForMe bool
	HasReviewedByMe           bool
	IsAuthoredByWatched       bool
	HasUnaddressedChanges     bool
	IsApproved                bool
	NeedsReview               bool
	MyLatestReviewState       reviewState
}

// BuildSections computes and assigns PRs into opinionated dashboard sections.
func BuildSections(raw []RawPR, cfg Config) []models.PRSection {
	enriched := enrich(raw, cfg)
	sections := newSections()

	for _, pr := range enriched {
		for i := range sections {
			if sections[i].match(pr) {
				sections[i].prs = append(sections[i].prs, pr.PR)
				break
			}
		}
	}

	output := make([]models.PRSection, len(sections))
	for i, section := range sections {
		sortPRsByRequestedAt(section.prs)
		output[i] = models.PRSection{
			Name: section.name,
			PRs:  section.prs,
		}
	}

	return output
}

type sectionDef struct {
	name  string
	match func(pr EnrichedPR) bool
	prs   []models.PR
}

func newSections() []sectionDef {
	return []sectionDef{
		{
			name: "Needs my review",
			match: func(pr EnrichedPR) bool {
				return !pr.IsAuthoredByMe && !pr.PR.IsDraft && pr.HasOpenReviewRequestForMe && !pr.HasUnaddressedChanges
			},
		},
		{
			name: "Returned to me",
			match: func(pr EnrichedPR) bool {
				return pr.IsAuthoredByMe && !pr.PR.IsDraft && pr.HasUnaddressedChanges
			},
		},
		{
			name: "Approved",
			match: func(pr EnrichedPR) bool {
				return pr.IsAuthoredByMe && !pr.PR.IsDraft && pr.IsApproved
			},
		},
		{
			name: "Team review requests (ready)",
			match: func(pr EnrichedPR) bool {
				return !pr.IsAuthoredByMe && !pr.PR.IsDraft && pr.IsAuthoredByWatched &&
					pr.PR.CIStatus != models.CIStatusFailing && pr.NeedsReview && !pr.HasReviewedByMe
			},
		},
		{
			name: "Waiting for reviews",
			match: func(pr EnrichedPR) bool {
				return pr.IsAuthoredByMe && !pr.PR.IsDraft && pr.NeedsReview
			},
		},
		{
			name: "Drafts",
			match: func(pr EnrichedPR) bool {
				return pr.IsAuthoredByMe && pr.PR.IsDraft
			},
		},
		{
			name: "Waiting for author",
			match: func(pr EnrichedPR) bool {
				return !pr.IsAuthoredByMe && !pr.PR.IsDraft &&
					(pr.HasOpenReviewRequestForMe ||
						(pr.HasReviewedByMe && !pr.HasOpenReviewRequestForMe))
			},
		},
		{
			name: "Team review requests (not ready)",
			match: func(pr EnrichedPR) bool {
				return !pr.IsAuthoredByMe && !pr.PR.IsDraft && pr.IsAuthoredByWatched &&
					pr.PR.CIStatus == models.CIStatusFailing && pr.NeedsReview && !pr.HasReviewedByMe
			},
		},
	}
}

func enrich(raw []RawPR, cfg Config) []EnrichedPR {
	username := strings.ToLower(strings.TrimSpace(cfg.Username))
	watchAuthors := normalizeSet(cfg.WatchedAuthors)

	enriched := make([]EnrichedPR, len(raw))
	for i, r := range raw {
		author := strings.ToLower(strings.TrimSpace(r.PR.Author))
		hasRequestForMe := containsValue(r.ReviewRequestUsers, username)
		hasReviewedByMe := hasReviewByUser(r.Reviews, username)
		latestMyReview := latestReviewStateByUser(r.Reviews, username)

		enriched[i] = EnrichedPR{
			PR:                        r.PR,
			IsAuthoredByMe:            author == username,
			HasOpenReviewRequestForMe: hasRequestForMe,
			HasReviewedByMe:           hasReviewedByMe,
			IsAuthoredByWatched:       containsInSet(author, watchAuthors),
			HasUnaddressedChanges:     r.PR.ReviewStatus == models.ReviewStatusChangesRequested,
			IsApproved:                r.PR.ReviewStatus == models.ReviewStatusApproved,
			NeedsReview: r.PR.ReviewStatus == models.ReviewStatusReviewRequired ||
				r.PR.ReviewStatus == models.ReviewStatusNone,
			MyLatestReviewState: latestMyReview,
		}
	}

	return enriched
}

func latestReviewStateByUser(reviews []Review, username string) reviewState {
	if username == "" {
		return reviewStateNone
	}

	latest := reviewStateNone
	var latestAt time.Time
	for _, review := range reviews {
		if strings.ToLower(review.Author) != username {
			continue
		}

		if !review.Submitted.After(latestAt) {
			continue
		}

		latestAt = review.Submitted
		switch strings.ToUpper(review.State) {
		case "APPROVED":
			latest = reviewStateApproved
		case "CHANGES_REQUESTED":
			latest = reviewStateChangesRequested
		default:
			latest = reviewStateNone
		}
	}

	return latest
}

func hasReviewByUser(reviews []Review, username string) bool {
	if username == "" {
		return false
	}

	for _, review := range reviews {
		if strings.ToLower(review.Author) == username {
			return true
		}
	}

	return false
}

func normalizeSet(values []string) map[string]struct{} {
	set := make(map[string]struct{}, len(values))
	for _, value := range values {
		normalized := strings.ToLower(strings.TrimSpace(value))
		if normalized == "" {
			continue
		}
		set[normalized] = struct{}{}
	}

	return set
}

func containsValue(values []string, needle string) bool {
	if needle == "" {
		return false
	}

	for _, value := range values {
		if strings.ToLower(value) == needle {
			return true
		}
	}

	return false
}

func containsInSet(value string, candidates map[string]struct{}) bool {
	if value == "" || len(candidates) == 0 {
		return false
	}
	_, ok := candidates[value]
	return ok
}

func sortPRsByRequestedAt(prs []models.PR) {
	sort.Slice(prs, func(i, j int) bool {
		return prs[i].RequestedAt.After(prs[j].RequestedAt)
	})
}
