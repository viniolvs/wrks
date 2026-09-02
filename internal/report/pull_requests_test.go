package report

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/viniolvs/wrks/internal/domain"
	"github.com/viniolvs/wrks/internal/provider"
)

type fixedClock struct{ now time.Time }

func (c fixedClock) Now() time.Time { return c.now }

type fakeRegistry struct {
	provider provider.Provider
	err      error
}

func (r fakeRegistry) Get(string) (provider.Provider, error) { return r.provider, r.err }

type reportProvider struct {
	identity        domain.Identity
	repository      *domain.RepositoryRef
	defaultUser     string
	responses       [][]domain.PullRequest
	filters         []provider.PullRequestFilter
	identityQuery   string
	repositoryQuery string
}

func (p *reportProvider) ID() string                   { return "azure-work" }
func (p *reportProvider) Type() string                 { return "azure-devops" }
func (p *reportProvider) DefaultIdentityQuery() string { return p.defaultUser }
func (p *reportProvider) ResolveIdentity(_ context.Context, query string) (domain.Identity, error) {
	p.identityQuery = query
	return p.identity, nil
}
func (p *reportProvider) ResolveRepository(_ context.Context, query string) (*domain.RepositoryRef, error) {
	p.repositoryQuery = query
	return p.repository, nil
}
func (p *reportProvider) ListPullRequests(_ context.Context, filter provider.PullRequestFilter) ([]domain.PullRequest, error) {
	p.filters = append(p.filters, filter)
	index := len(p.filters) - 1
	return p.responses[index], nil
}

func TestBuildRunsHistoricalQueriesAndDeduplicates(t *testing.T) {
	location := time.UTC
	from := testTime(2026, time.June, 22, 0, location)
	to := testTime(2026, time.June, 28, 23, location)
	completedClosedAt := testTime(2026, time.June, 23, 10, location)
	activeClosedAt := testTime(2026, time.June, 29, 10, location)
	completed := domain.PullRequest{Ref: domain.PullRequestRef{Provider: "azure-work", ID: "1"}, Status: domain.PullRequestCompleted, CreatedAt: testTime(2026, time.June, 20, 10, location), ClosedAt: &completedClosedAt}
	activeAtEnd := domain.PullRequest{Ref: domain.PullRequestRef{Provider: "azure-work", ID: "2"}, Status: domain.PullRequestCompleted, CreatedAt: testTime(2026, time.June, 24, 10, location), ClosedAt: &activeClosedAt}
	configured := &reportProvider{
		identity:    domain.Identity{ID: "user-1", UniqueName: "user@example.com"},
		repository:  &domain.RepositoryRef{ID: "repo-1"},
		defaultUser: "user@example.com",
		responses:   [][]domain.PullRequest{{activeAtEnd}, {completed}, {completed, activeAtEnd}},
	}
	service := NewPullRequestReportService(fakeRegistry{provider: configured}, fixedClock{})

	report, err := service.Build(context.Background(), PullRequestReportQuery{ProviderID: "azure-work", Repository: "backend", From: from, To: &to, Location: location})
	if err != nil {
		t.Fatalf("Build() error = %v", err)
	}
	if report.Subject.ID != "user-1" || report.Summary.CreatedInPeriod != 1 || report.Summary.CompletedInPeriod != 1 || report.Summary.ActiveAtPeriodEnd != 1 {
		t.Fatalf("report = %#v", report)
	}
	if report.CycleTime == nil || report.CycleTime.Count != 1 || len(report.Weekly) != 1 {
		t.Fatalf("report metrics = %#v", report)
	}
	if configured.identityQuery != "user@example.com" || len(configured.filters) != 3 {
		t.Fatalf("identity=%q filters=%#v", configured.identityQuery, configured.filters)
	}
	for _, filter := range configured.filters {
		if filter.AuthorID != "user-1" || filter.Repository != "repo-1" {
			t.Fatalf("filter = %#v", filter)
		}
	}
	if configured.filters[0].TimeField != provider.PullRequestTimeCreated || configured.filters[1].TimeField != provider.PullRequestTimeClosed || configured.filters[2].From != nil {
		t.Fatalf("historical filters = %#v", configured.filters)
	}
}

func TestBuildUsesClockForMissingEndDate(t *testing.T) {
	location := time.UTC
	now := testTime(2026, time.June, 22, 13, location)
	configured := &reportProvider{identity: domain.Identity{ID: "user-1"}, defaultUser: "user", responses: [][]domain.PullRequest{nil, nil, nil}}
	service := NewPullRequestReportService(fakeRegistry{provider: configured}, fixedClock{now: now})

	report, err := service.Build(context.Background(), PullRequestReportQuery{ProviderID: "azure-work", From: now, Location: location})
	if err != nil {
		t.Fatalf("Build() error = %v", err)
	}
	want := testTime(2026, time.June, 22, 23, location).Add(time.Hour - time.Nanosecond)
	if !report.Period.To.Equal(want) || configured.filters[0].To == nil || !configured.filters[0].To.Equal(want) {
		t.Fatalf("report end=%s filters=%#v, want %s", report.Period.To, configured.filters, want)
	}
}

func TestBuildUsesUserOverrideAndAllowsNoRepository(t *testing.T) {
	location := time.UTC
	from := testTime(2026, time.June, 22, 0, location)
	to := testTime(2026, time.June, 22, 23, location)
	configured := &reportProvider{
		identity:    domain.Identity{ID: "override-user"},
		defaultUser: "configured-user",
		responses:   [][]domain.PullRequest{nil, nil, nil},
	}
	service := NewPullRequestReportService(fakeRegistry{provider: configured}, fixedClock{})

	_, err := service.Build(context.Background(), PullRequestReportQuery{ProviderID: "azure-work", User: "override-user", From: from, To: &to, Location: location})
	if err != nil {
		t.Fatalf("Build() error = %v", err)
	}
	if configured.identityQuery != "override-user" || configured.repositoryQuery != "" {
		t.Fatalf("identity=%q repository=%q", configured.identityQuery, configured.repositoryQuery)
	}
	for _, filter := range configured.filters {
		if filter.Repository != "" {
			t.Fatalf("filter repository = %q, want empty", filter.Repository)
		}
	}
}

func TestBuildReturnsProviderAndCapabilityErrors(t *testing.T) {
	service := NewPullRequestReportService(fakeRegistry{err: errors.New("missing")}, fixedClock{})
	_, err := service.Build(context.Background(), PullRequestReportQuery{ProviderID: "missing", From: time.Now(), To: timePtr(time.Now())})
	if err == nil {
		t.Fatal("Build() error = nil")
	}

	service = NewPullRequestReportService(fakeRegistry{provider: bareProvider{}}, fixedClock{})
	_, err = service.Build(context.Background(), PullRequestReportQuery{ProviderID: "bare", From: time.Now(), To: timePtr(time.Now())})
	if err == nil {
		t.Fatal("Build() error = nil for capability")
	}
}

type bareProvider struct{}

func (bareProvider) ID() string   { return "bare" }
func (bareProvider) Type() string { return "bare" }

func testTime(year int, month time.Month, day, hour int, location *time.Location) time.Time {
	return time.Date(year, month, day, hour, 0, 0, 0, location)
}

func timePtr(value time.Time) *time.Time { return &value }
