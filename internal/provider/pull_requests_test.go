package provider

import (
	"context"
	"testing"
	"time"

	"github.com/viniolvs/wrks/internal/domain"
)

type fakePullRequestReader struct{}

func (fakePullRequestReader) ListPullRequests(context.Context, PullRequestFilter) ([]domain.PullRequest, error) {
	return nil, nil
}

var _ PullRequestReader = fakePullRequestReader{}

func TestPullRequestTimeFieldValues(t *testing.T) {
	if PullRequestTimeCreated != "created" {
		t.Fatalf("PullRequestTimeCreated = %q", PullRequestTimeCreated)
	}
	if PullRequestTimeClosed != "closed" {
		t.Fatalf("PullRequestTimeClosed = %q", PullRequestTimeClosed)
	}
}

func TestPullRequestFilterPreservesOptionalFields(t *testing.T) {
	from := time.Date(2026, time.June, 22, 0, 0, 0, 0, time.UTC)
	to := time.Date(2026, time.August, 27, 23, 59, 59, 0, time.UTC)
	status := domain.PullRequestCompleted
	filter := PullRequestFilter{
		Repository: "backend",
		AuthorID:   "author-1",
		ReviewerID: "reviewer-1",
		Status:     &status,
		From:       &from,
		To:         &to,
		TimeField:  PullRequestTimeClosed,
	}

	if filter.Repository != "backend" || filter.AuthorID != "author-1" || filter.ReviewerID != "reviewer-1" {
		t.Fatalf("filter did not preserve identifiers: %#v", filter)
	}
	if filter.Status == nil || *filter.Status != domain.PullRequestCompleted {
		t.Fatalf("filter status = %v, want completed", filter.Status)
	}
	if filter.From == nil || !filter.From.Equal(from) || filter.To == nil || !filter.To.Equal(to) {
		t.Fatalf("filter did not preserve time bounds: %#v", filter)
	}
	if filter.TimeField != PullRequestTimeClosed {
		t.Fatalf("filter time field = %q, want closed", filter.TimeField)
	}
}
