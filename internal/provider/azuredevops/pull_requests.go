package azuredevops

import (
	"context"
	"fmt"
	"net/url"
	"strconv"
	"time"

	"github.com/viniolvs/wrks/internal/domain"
	workprovider "github.com/viniolvs/wrks/internal/provider"
)

const pullRequestPageSize = 100

var _ workprovider.PullRequestReader = (*Provider)(nil)

// ListPullRequests lists normalized Azure DevOps pull requests matching filter.
func (p *Provider) ListPullRequests(ctx context.Context, filter workprovider.PullRequestFilter) ([]domain.PullRequest, error) {
	endpoint := fmt.Sprintf("/%s/%s/_apis/git/pullrequests", p.organization, p.project)
	if filter.Repository != "" {
		endpoint = fmt.Sprintf("/%s/%s/_apis/git/repositories/%s/pullrequests", p.organization, p.project, filter.Repository)
	}

	return CollectOffsetPages(ctx, func(ctx context.Context, skip int) ([]domain.PullRequest, error) {
		query, err := pullRequestQuery(filter, skip)
		if err != nil {
			return nil, err
		}

		var response listResponse[pullRequestDTO]
		_, err = p.client.GetJSON(ctx, "list pull requests", endpoint, query, &response)
		if err != nil {
			return nil, err
		}

		pullRequests := make([]domain.PullRequest, 0, len(response.Value))
		for _, item := range response.Value {
			pullRequest, err := mapPullRequest(p.id, item)
			if err != nil {
				return nil, err
			}
			pullRequests = append(pullRequests, pullRequest)
		}
		return pullRequests, nil
	})
}

func pullRequestQuery(filter workprovider.PullRequestFilter, skip int) (url.Values, error) {
	query := url.Values{
		"$skip": {strconv.Itoa(skip)},
		"$top":  {strconv.Itoa(pullRequestPageSize)},
	}
	if filter.AuthorID != "" {
		query.Set("searchCriteria.creatorId", filter.AuthorID)
	}
	if filter.ReviewerID != "" {
		query.Set("searchCriteria.reviewerId", filter.ReviewerID)
	}
	if filter.Status == nil {
		query.Set("searchCriteria.status", "all")
	} else {
		query.Set("searchCriteria.status", string(*filter.Status))
	}
	if filter.From != nil {
		query.Set("searchCriteria.minTime", filter.From.UTC().Format(time.RFC3339Nano))
	}
	if filter.To != nil {
		query.Set("searchCriteria.maxTime", filter.To.UTC().Format(time.RFC3339Nano))
	}
	if filter.From != nil || filter.To != nil {
		switch filter.TimeField {
		case "", workprovider.PullRequestTimeCreated:
			query.Set("searchCriteria.queryTimeRangeType", "created")
		case workprovider.PullRequestTimeClosed:
			query.Set("searchCriteria.queryTimeRangeType", "closed")
		default:
			return nil, fmt.Errorf("unsupported pull request time field %q", filter.TimeField)
		}
	}
	return query, nil
}

func mapPullRequest(providerID string, item pullRequestDTO) (domain.PullRequest, error) {
	createdAt, err := time.Parse(time.RFC3339, item.CreationDate)
	if err != nil {
		return domain.PullRequest{}, fmt.Errorf("map pull request %d creationDate: %w", item.ID, err)
	}

	status, err := mapPullRequestStatus(item.Status)
	if err != nil {
		return domain.PullRequest{}, fmt.Errorf("map pull request %d: %w", item.ID, err)
	}

	var closedAt *time.Time
	if item.ClosedDate != nil {
		parsedClosedAt, err := time.Parse(time.RFC3339, *item.ClosedDate)
		if err != nil {
			return domain.PullRequest{}, fmt.Errorf("map pull request %d closedDate: %w", item.ID, err)
		}
		closedAt = &parsedClosedAt
	}

	return domain.PullRequest{
		Ref: domain.PullRequestRef{
			Provider:   providerID,
			Repository: item.Repository.ID,
			ID:         strconv.FormatInt(item.ID, 10),
		},
		Title: item.Title,
		Repository: domain.RepositoryRef{
			Provider: providerID,
			ID:       item.Repository.ID,
			Name:     item.Repository.Name,
		},
		Author: domain.Identity{
			ID:          item.CreatedBy.ID,
			DisplayName: item.CreatedBy.DisplayName,
			UniqueName:  item.CreatedBy.UniqueName,
		},
		Status:    status,
		URL:       item.URL,
		CreatedAt: createdAt,
		ClosedAt:  closedAt,
	}, nil
}

func mapPullRequestStatus(status string) (domain.PullRequestStatus, error) {
	switch status {
	case string(domain.PullRequestActive):
		return domain.PullRequestActive, nil
	case string(domain.PullRequestCompleted):
		return domain.PullRequestCompleted, nil
	case string(domain.PullRequestAbandoned):
		return domain.PullRequestAbandoned, nil
	default:
		return "", fmt.Errorf("unsupported pull request status %q", status)
	}
}
