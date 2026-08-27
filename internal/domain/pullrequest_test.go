package domain

import (
	"testing"
	"time"
)

func TestPullRequestStatusValues(t *testing.T) {
	tests := map[string]struct {
		status PullRequestStatus
		want   string
	}{
		"active":    {status: PullRequestActive, want: "active"},
		"completed": {status: PullRequestCompleted, want: "completed"},
		"abandoned": {status: PullRequestAbandoned, want: "abandoned"},
	}

	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			if string(tt.status) != tt.want {
				t.Fatalf("status = %q, want %q", tt.status, tt.want)
			}
		})
	}
}

func TestPullRequestPreservesClosedAtWhenPresent(t *testing.T) {
	createdAt := time.Date(2026, time.June, 22, 10, 0, 0, 0, time.UTC)
	closedAt := createdAt.Add(24 * time.Hour)
	pr := PullRequest{
		Ref:        PullRequestRef{Provider: "azure-work", Repository: "backend", ID: "1842"},
		Title:      "Improve authentication",
		Repository: RepositoryRef{Provider: "azure-work", ID: "repo-1", Name: "backend"},
		Author:     Identity{ID: "user-1", DisplayName: "User", UniqueName: "user@example.com"},
		Status:     PullRequestCompleted,
		URL:        "https://example.test/pr/1842",
		CreatedAt:  createdAt,
		ClosedAt:   &closedAt,
	}

	if pr.Ref.Repository != "backend" || pr.Repository.ID != "repo-1" || pr.Author.ID != "user-1" {
		t.Fatalf("pull request did not preserve references: %#v", pr)
	}
	if !pr.CreatedAt.Equal(createdAt) || pr.ClosedAt == nil || !pr.ClosedAt.Equal(closedAt) {
		t.Fatalf("pull request did not preserve timestamps: %#v", pr)
	}
}

func TestPullRequestAllowsAbsentClosedAt(t *testing.T) {
	pr := PullRequest{Status: PullRequestActive}

	if pr.ClosedAt != nil {
		t.Fatalf("ClosedAt = %v, want nil", pr.ClosedAt)
	}
}
