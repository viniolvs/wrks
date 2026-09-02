// Package report coordinates report-oriented application use cases.
package report

import (
	"context"
	"fmt"
	"time"

	"github.com/viniolvs/wrks/internal/domain"
	"github.com/viniolvs/wrks/internal/metrics"
	"github.com/viniolvs/wrks/internal/provider"
)

// Clock supplies the current time where a report needs a default period end.
type Clock interface {
	Now() time.Time
}

// SystemClock reads the current system time.
type SystemClock struct{}

// Now returns the current system time.
func (SystemClock) Now() time.Time { return time.Now() }

// PullRequestReportQuery describes one report request. From and any explicit
// To are already interpreted as instants by the caller.
type PullRequestReportQuery struct {
	ProviderID string
	User       string
	Repository string
	From       time.Time
	To         *time.Time
	Location   *time.Location
}

// ReportPeriod identifies the period and timezone used to build a report.
type ReportPeriod struct {
	From     time.Time
	To       time.Time
	Timezone string
}

// ReportWarning reserves a structured channel for partial capabilities.
type ReportWarning struct {
	Capability string
	Message    string
}

// PullRequestReport is independent of command, terminal, JSON, and provider
// transport representations.
type PullRequestReport struct {
	ProviderID string
	Subject    domain.Identity
	Period     ReportPeriod
	Summary    metrics.PullRequestSummary
	CycleTime  *metrics.DurationStats
	Weekly     []metrics.WeeklyPullRequestActivity
	Warnings   []ReportWarning
}

// PullRequestReportService builds normalized pull request activity reports.
type PullRequestReportService struct {
	providers provider.Registry
	clock     Clock
}

// NewPullRequestReportService creates a report service with explicit
// dependencies. A nil clock uses the system clock.
func NewPullRequestReportService(providers provider.Registry, clock Clock) *PullRequestReportService {
	if clock == nil {
		clock = SystemClock{}
	}
	return &PullRequestReportService{providers: providers, clock: clock}
}

// Build resolves the provider and builds one report without formatting output.
func (s *PullRequestReportService) Build(ctx context.Context, query PullRequestReportQuery) (PullRequestReport, error) {
	if query.ProviderID == "" {
		return PullRequestReport{}, fmt.Errorf("report provider is required")
	}
	if query.From.IsZero() {
		return PullRequestReport{}, fmt.Errorf("report start is required")
	}
	location := query.Location
	if location == nil {
		location = time.Local
	}
	to := endOfDay(s.clock.Now(), location)
	if query.To != nil {
		to = *query.To
	}
	if query.From.After(to) {
		return PullRequestReport{}, fmt.Errorf("report start is after end")
	}

	configuredProvider, err := s.providers.Get(query.ProviderID)
	if err != nil {
		return PullRequestReport{}, fmt.Errorf("resolve report provider %q: %w", query.ProviderID, err)
	}
	reader, ok := configuredProvider.(provider.PullRequestReader)
	if !ok {
		return PullRequestReport{}, fmt.Errorf("provider %q does not support pull request reports", query.ProviderID)
	}
	identityResolver, ok := configuredProvider.(provider.IdentityResolver)
	if !ok {
		return PullRequestReport{}, fmt.Errorf("provider %q does not support identity resolution", query.ProviderID)
	}
	repositoryResolver, ok := configuredProvider.(provider.RepositoryResolver)
	if !ok {
		return PullRequestReport{}, fmt.Errorf("provider %q does not support repository resolution", query.ProviderID)
	}

	identityQuery := query.User
	if identityQuery == "" {
		defaultIdentity, ok := configuredProvider.(provider.DefaultIdentityQuery)
		if !ok {
			return PullRequestReport{}, fmt.Errorf("provider %q has no configured default user", query.ProviderID)
		}
		identityQuery = defaultIdentity.DefaultIdentityQuery()
	}
	subject, err := identityResolver.ResolveIdentity(ctx, identityQuery)
	if err != nil {
		return PullRequestReport{}, fmt.Errorf("resolve report user: %w", err)
	}
	repository, err := repositoryResolver.ResolveRepository(ctx, query.Repository)
	if err != nil {
		return PullRequestReport{}, fmt.Errorf("resolve report repository: %w", err)
	}

	filter := provider.PullRequestFilter{AuthorID: subject.ID}
	if repository != nil {
		filter.Repository = repository.ID
	}
	pullRequests, err := collectReportPullRequests(ctx, reader, filter, query.From, to)
	if err != nil {
		return PullRequestReport{}, err
	}
	calculated, err := metrics.BuildPullRequestMetrics(pullRequests, query.From, to, location)
	if err != nil {
		return PullRequestReport{}, fmt.Errorf("calculate report metrics: %w", err)
	}

	return PullRequestReport{
		ProviderID: query.ProviderID,
		Subject:    subject,
		Period: ReportPeriod{
			From:     query.From,
			To:       to,
			Timezone: location.String(),
		},
		Summary:   calculated.Summary,
		CycleTime: calculated.CycleTime,
		Weekly:    calculated.Weekly,
	}, nil
}

func collectReportPullRequests(ctx context.Context, reader provider.PullRequestReader, filter provider.PullRequestFilter, from, to time.Time) ([]domain.PullRequest, error) {
	createdFilter := filter
	createdFilter.From = &from
	createdFilter.To = &to
	createdFilter.TimeField = provider.PullRequestTimeCreated

	closedFilter := filter
	closedFilter.From = &from
	closedFilter.To = &to
	closedFilter.TimeField = provider.PullRequestTimeClosed

	historyFilter := filter
	historyFilter.To = &to
	historyFilter.TimeField = provider.PullRequestTimeCreated

	filters := []provider.PullRequestFilter{createdFilter, closedFilter, historyFilter}
	unique := make(map[domain.PullRequestRef]domain.PullRequest)
	for _, currentFilter := range filters {
		pullRequests, err := reader.ListPullRequests(ctx, currentFilter)
		if err != nil {
			return nil, fmt.Errorf("list report pull requests: %w", err)
		}
		for _, pullRequest := range pullRequests {
			unique[pullRequest.Ref] = pullRequest
		}
	}

	pullRequests := make([]domain.PullRequest, 0, len(unique))
	for _, pullRequest := range unique {
		pullRequests = append(pullRequests, pullRequest)
	}
	return pullRequests, nil
}

func endOfDay(value time.Time, location *time.Location) time.Time {
	local := value.In(location)
	nextDay := time.Date(local.Year(), local.Month(), local.Day()+1, 0, 0, 0, 0, location)
	return nextDay.Add(-time.Nanosecond)
}
