package azuredevops

import (
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/viniolvs/wrks/internal/domain"
	workprovider "github.com/viniolvs/wrks/internal/provider"
)

func TestListPullRequestsUsesProjectEndpointFiltersAndPagination(t *testing.T) {
	pageOne := readFixture(t, "pull_requests_page_1.json")
	pageTwo := readFixture(t, "pull_requests_page_2.json")
	server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		if request.URL.Path != "/company/backend/_apis/git/pullrequests" {
			t.Fatalf("path = %q", request.URL.Path)
		}
		query := request.URL.Query()
		if query.Get("searchCriteria.creatorId") != "user-1" || query.Get("searchCriteria.reviewerId") != "reviewer-1" {
			t.Fatalf("identity filters = %q", request.URL.RawQuery)
		}
		if query.Get("searchCriteria.status") != "completed" || query.Get("searchCriteria.queryTimeRangeType") != "closed" {
			t.Fatalf("status/time filters = %q", request.URL.RawQuery)
		}
		if query.Get("searchCriteria.minTime") != "2026-06-22T03:00:00Z" || query.Get("searchCriteria.maxTime") != "2026-06-23T03:00:00Z" {
			t.Fatalf("time bounds = %q", request.URL.RawQuery)
		}
		if query.Get("$top") != "100" {
			t.Fatalf("top = %q", query.Get("$top"))
		}

		switch query.Get("$skip") {
		case "0":
			_, _ = writer.Write(pageOne)
		case "2":
			_, _ = writer.Write(pageTwo)
		case "3":
			_, _ = writer.Write([]byte(`{"value": []}`))
		default:
			t.Fatalf("skip = %q", query.Get("$skip"))
		}
	}))
	defer server.Close()

	provider := newPullRequestProvider(t, server)
	status := domain.PullRequestCompleted
	from := time.Date(2026, time.June, 22, 0, 0, 0, 0, time.FixedZone("BRT", -3*60*60))
	to := time.Date(2026, time.June, 23, 0, 0, 0, 0, time.FixedZone("BRT", -3*60*60))
	pullRequests, err := provider.ListPullRequests(context.Background(), workprovider.PullRequestFilter{
		AuthorID:   "user-1",
		ReviewerID: "reviewer-1",
		Status:     &status,
		From:       &from,
		To:         &to,
		TimeField:  workprovider.PullRequestTimeClosed,
	})
	if err != nil {
		t.Fatalf("ListPullRequests() error = %v", err)
	}
	if len(pullRequests) != 3 || pullRequests[0].Status != domain.PullRequestActive || pullRequests[1].ClosedAt == nil || pullRequests[2].Status != domain.PullRequestAbandoned {
		t.Fatalf("ListPullRequests() = %#v", pullRequests)
	}
	if pullRequests[1].Ref.ID != "102" || pullRequests[1].Ref.Repository != "repo-1" || pullRequests[1].Repository.Name != "backend" {
		t.Fatalf("pull request mapping = %#v", pullRequests[1])
	}
}

func TestListPullRequestsUsesRepositoryEndpointAndAllStatus(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		if request.URL.Path != "/company/backend/_apis/git/repositories/repo-1/pullrequests" {
			t.Fatalf("path = %q", request.URL.Path)
		}
		if request.URL.Query().Get("searchCriteria.status") != "all" {
			t.Fatalf("status = %q", request.URL.Query().Get("searchCriteria.status"))
		}
		_, _ = writer.Write([]byte(`{"value": []}`))
	}))
	defer server.Close()

	provider := newPullRequestProvider(t, server)
	pullRequests, err := provider.ListPullRequests(context.Background(), workprovider.PullRequestFilter{Repository: "repo-1"})
	if err != nil || len(pullRequests) != 0 {
		t.Fatalf("ListPullRequests() pulls=%#v error=%v", pullRequests, err)
	}
}

func TestListPullRequestsReturnsNoPartialResultOnPageError(t *testing.T) {
	pageOne := readFixture(t, "pull_requests_page_1.json")
	server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		if request.URL.Query().Get("$skip") == "0" {
			_, _ = writer.Write(pageOne)
			return
		}
		writer.WriteHeader(http.StatusInternalServerError)
	}))
	defer server.Close()

	provider := newPullRequestProvider(t, server)
	pullRequests, err := provider.ListPullRequests(context.Background(), workprovider.PullRequestFilter{})
	if err == nil || pullRequests != nil {
		t.Fatalf("ListPullRequests() pulls=%#v error=%v", pullRequests, err)
	}
}

func TestMapPullRequestRejectsUnknownStatusAndInvalidTimestamp(t *testing.T) {
	_, err := mapPullRequest("azure-work", pullRequestDTO{ID: 1, CreationDate: "2026-06-22T10:00:00Z", Status: "notSet"})
	if err == nil {
		t.Fatal("mapPullRequest() error = nil for status")
	}

	_, err = mapPullRequest("azure-work", pullRequestDTO{ID: 1, CreationDate: "invalid", Status: "active"})
	if err == nil {
		t.Fatal("mapPullRequest() error = nil for timestamp")
	}
}

func TestPullRequestQueryRejectsUnknownTimeField(t *testing.T) {
	from := time.Now()
	_, err := pullRequestQuery(workprovider.PullRequestFilter{From: &from, TimeField: "updated"}, 0)
	if err == nil {
		t.Fatal("pullRequestQuery() error = nil")
	}
}

func newPullRequestProvider(t *testing.T, server *httptest.Server) *Provider {
	t.Helper()
	client, err := NewClient(ClientConfig{ProviderID: "azure-work", BaseURL: server.URL, Token: "secret-token", HTTPClient: server.Client()})
	if err != nil {
		t.Fatalf("NewClient() error = %v", err)
	}
	return &Provider{id: "azure-work", organization: "company", project: "backend", client: client}
}

func readFixture(t *testing.T, name string) []byte {
	t.Helper()
	contents, err := os.ReadFile(filepath.Join("testdata", name))
	if err != nil {
		t.Fatalf("ReadFile(%q) error = %v", name, err)
	}
	return contents
}
