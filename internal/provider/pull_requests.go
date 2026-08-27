package provider

import (
	"context"
	"time"

	"github.com/viniolvs/wrks/internal/domain"
)

// PullRequestTimeField identifies which pull request timestamp limits a query.
type PullRequestTimeField string

const (
	PullRequestTimeCreated PullRequestTimeField = "created"
	PullRequestTimeClosed  PullRequestTimeField = "closed"
)

// PullRequestFilter constrains a normalized pull request query.
type PullRequestFilter struct {
	Repository string
	AuthorID   string
	ReviewerID string
	Status     *domain.PullRequestStatus

	From      *time.Time
	To        *time.Time
	TimeField PullRequestTimeField
}

// PullRequestReader is implemented by providers that can list pull requests.
type PullRequestReader interface {
	ListPullRequests(ctx context.Context, filter PullRequestFilter) ([]domain.PullRequest, error)
}
