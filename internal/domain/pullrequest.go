package domain

import "time"

// PullRequestStatus is the normalized lifecycle state of a pull request.
type PullRequestStatus string

const (
	PullRequestActive    PullRequestStatus = "active"
	PullRequestCompleted PullRequestStatus = "completed"
	PullRequestAbandoned PullRequestStatus = "abandoned"
)

// PullRequestRef identifies a pull request exposed by a provider.
type PullRequestRef struct {
	Provider   string
	Repository string
	ID         string
}

// PullRequest is the provider-agnostic representation used by reports and
// metrics. ClosedAt is nil while the pull request has not been closed.
type PullRequest struct {
	Ref        PullRequestRef
	Title      string
	Repository RepositoryRef
	Author     Identity
	Status     PullRequestStatus
	URL        string

	CreatedAt time.Time
	ClosedAt  *time.Time
}
