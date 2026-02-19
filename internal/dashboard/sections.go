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
	WatchedTeams   []string
	WatchedMembers []string
}

// EnrichedPR contains derived fields used by section assignment.
type EnrichedPR struct {
	PR                           models.PR
	IsAuthoredByMe               bool
	HasOpenReviewRequestForMe    bool
	HasOpenReviewRequestForWatch bool
	HasUnaddressedChanges        bool
	IsApproved                   bool
	NeedsReview                  bool
	MyLatestReviewState          reviewState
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
			name: "Team review requests",
			match: func(pr EnrichedPR) bool {
				return !pr.IsAuthoredByMe && !pr.PR.IsDraft && pr.HasOpenReviewRequestForWatch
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
				return !pr.IsAuthoredByMe && !pr.PR.IsDraft && pr.HasUnaddressedChanges && pr.MyLatestReviewState == reviewStateChangesRequested
			},
		},
	}
}

func enrich(raw []RawPR, cfg Config) []EnrichedPR {
	username := strings.ToLower(strings.TrimSpace(cfg.Username))
	watchUsers := normalizeSet(cfg.WatchedMembers)
	watchTeams := normalizeSet(cfg.WatchedTeams)

	if username != "" {
		watchUsers[username] = struct{}{}
	}

	enriched := make([]EnrichedPR, len(raw))
	for i, r := range raw {
		author := strings.ToLower(r.PR.Author)
		hasRequestForMe := containsValue(r.ReviewRequestUsers, username)
		hasRequestForWatch := containsAny(r.ReviewRequestUsers, watchUsers) || containsAny(r.ReviewRequestTeams, watchTeams)
		latestMyReview := latestReviewStateByUser(r.Reviews, username)

		enriched[i] = EnrichedPR{
			PR:                           r.PR,
			IsAuthoredByMe:               author == username,
			HasOpenReviewRequestForMe:    hasRequestForMe,
			HasOpenReviewRequestForWatch: hasRequestForWatch,
			HasUnaddressedChanges:        r.PR.ReviewStatus == models.ReviewStatusChangesRequested,
			IsApproved:                   r.PR.ReviewStatus == models.ReviewStatusApproved,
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

func containsAny(values []string, candidates map[string]struct{}) bool {
	if len(candidates) == 0 {
		return false
	}

	for _, value := range values {
		if _, ok := candidates[strings.ToLower(value)]; ok {
			return true
		}
	}

	return false
}

func sortPRsByRequestedAt(prs []models.PR) {
	sort.Slice(prs, func(i, j int) bool {
		return prs[i].RequestedAt.After(prs[j].RequestedAt)
	})
}
