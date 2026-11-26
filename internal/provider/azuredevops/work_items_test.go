package azuredevops

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/viniolvs/wrks/internal/provider"
)

func TestListWorkItemsQueriesConfiguredIdentityAndMapsAssignedItems(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		switch request.URL.Path {
		case "/company/backend/_apis/wit/wiql":
			if request.Method != http.MethodPost || request.Header.Get("Content-Type") != "application/json" {
				t.Fatalf("WIQL request method/header = %s/%q", request.Method, request.Header.Get("Content-Type"))
			}
			var body wiqlRequest
			if err := json.NewDecoder(request.Body).Decode(&body); err != nil {
				t.Fatalf("decode WIQL request: %v", err)
			}
			if !strings.Contains(body.Query, "[System.AssignedTo] = @Me") || !strings.Contains(body.Query, "[System.AssignedTo] = 'identity-1'") || !strings.Contains(body.Query, "@project") {
				t.Fatalf("WIQL query = %q", body.Query)
			}
			_, _ = writer.Write([]byte(`{"workItems":[{"id":11},{"id":12},{"id":13},{"id":14}]}`))
		case "/company/backend/_apis/wit/workitemsbatch":
			var body workItemsBatchRequest
			if err := json.NewDecoder(request.Body).Decode(&body); err != nil {
				t.Fatalf("decode batch request: %v", err)
			}
			if len(body.IDs) != 4 || len(body.Fields) == 0 || request.URL.Query().Get("$expand") != "fields" {
				t.Fatalf("batch request=%#v query=%q", body, request.URL.RawQuery)
			}
			_, _ = writer.Write([]byte(`{"value":[
{"id":11,"fields":{"System.Title":"Build feature","System.WorkItemType":"Task","System.State":"Active","System.AssignedTo":{"id":"identity-1","displayName":"A User","uniqueName":"a@example.com"},"System.Tags":"one; two","Microsoft.VSTS.Common.Priority":2,"System.ChangedDate":"2026-11-02T10:00:00Z"},"_links":{"html":{"href":"https://dev.azure.com/company/backend/_workitems/edit/11"}}},
{"id":12,"fields":{"System.Title":"Closed bug","System.WorkItemType":"Bug","System.State":"Closed"}},
{"id":13,"fields":{"System.Title":"Completed story","System.WorkItemType":"User Story","System.State":"Completed"}},
{"id":14,"fields":{"System.Title":"Open item","System.WorkItemType":"Feature","System.State":"Proposed","System.AssignedTo":"A User"}}
]}`))
		default:
			t.Fatalf("unexpected path %q", request.URL.Path)
		}
	}))
	defer server.Close()

	configured := newWorkItemProvider(t, server)
	items, err := configured.ListWorkItems(context.Background(), provider.WorkItemFilter{AssignedTo: "identity-1"})
	if err != nil {
		t.Fatalf("ListWorkItems() error = %v", err)
	}
	if len(items) != 2 || items[0].Ref.ID != "11" || items[1].Ref.ID != "14" {
		t.Fatalf("items = %#v", items)
	}
	if items[0].Assignee.DisplayName != "A User" || len(items[0].Tags) != 2 || items[0].Priority == nil || *items[0].Priority != 2 {
		t.Fatalf("mapped fields = %#v", items[0])
	}
	if items[0].URL != "https://dev.azure.com/company/backend/_workitems/edit/11" || items[1].URL == "" {
		t.Fatalf("work item URLs = %q, %q", items[0].URL, items[1].URL)
	}
}

func TestListWorkItemsIncludesCompletedWhenRequestedAndBatchesAt200(t *testing.T) {
	var batchSizes []int
	server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		if strings.HasSuffix(request.URL.Path, "/wiql") {
			ids := make([]string, 201)
			for i := range ids {
				ids[i] = fmt.Sprintf(`{"id":%d}`, i+1)
			}
			_, _ = fmt.Fprintf(writer, `{"workItems":[%s]}`, strings.Join(ids, ","))
			return
		}
		var body workItemsBatchRequest
		if err := json.NewDecoder(request.Body).Decode(&body); err != nil {
			t.Fatalf("decode batch request: %v", err)
		}
		batchSizes = append(batchSizes, len(body.IDs))
		values := make([]string, 0, len(body.IDs))
		for _, id := range body.IDs {
			values = append(values, fmt.Sprintf(`{"id":%d,"fields":{"System.Title":"item","System.State":"Closed"}}`, id))
		}
		_, _ = fmt.Fprintf(writer, `{"value":[%s]}`, strings.Join(values, ","))
	}))
	defer server.Close()

	items, err := newWorkItemProvider(t, server).ListWorkItems(context.Background(), provider.WorkItemFilter{AssignedTo: "identity-1", IncludeComplete: true})
	if err != nil {
		t.Fatalf("ListWorkItems() error = %v", err)
	}
	if len(items) != 201 || len(batchSizes) != 2 || batchSizes[0] != 200 || batchSizes[1] != 1 {
		t.Fatalf("items=%d batch sizes=%v", len(items), batchSizes)
	}
}

func TestWorkItemsWIQLCombinesExactFiltersAndEscapesValues(t *testing.T) {
	query, err := workItemsWIQL(provider.WorkItemFilter{
		AssignedTo: "A User <a@example.com>",
		Types:      []string{"Task", "User Story"},
		States:     []string{"PR Aberta", "Manager's Review"},
	})
	if err != nil {
		t.Fatalf("workItemsWIQL() error = %v", err)
	}
	for _, clause := range []string{
		"[System.WorkItemType] IN ('Task', 'User Story')",
		"[System.State] IN ('PR Aberta', 'Manager''s Review')",
		"[System.WorkItemType] IN ('Task', 'User Story') AND [System.State] IN",
		"[System.AssignedTo] = @Me OR [System.AssignedTo] = 'A User <a@example.com>'",
	} {
		if !strings.Contains(query, clause) {
			t.Fatalf("WIQL missing %q: %s", clause, query)
		}
	}
	baseQuery, err := workItemsWIQL(provider.WorkItemFilter{AssignedTo: "A User <a@example.com>"})
	if err != nil {
		t.Fatalf("workItemsWIQL() without optional filters error = %v", err)
	}
	if strings.Contains(baseQuery, "[System.WorkItemType] IN") || strings.Contains(baseQuery, "[System.State] IN") {
		t.Fatalf("unfiltered WIQL contains optional clauses: %s", baseQuery)
	}
}

func TestWorkItemsWIQLRejectsEmptyFilterValues(t *testing.T) {
	for _, filter := range []provider.WorkItemFilter{
		{AssignedTo: "user", Types: []string{"Task", " "}},
		{AssignedTo: "user", States: []string{""}},
	} {
		if _, err := workItemsWIQL(filter); err == nil {
			t.Fatalf("workItemsWIQL(%#v) error = nil", filter)
		}
	}
}

func TestExplicitCompletedStateIncludesMatchingItems(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		if strings.HasSuffix(request.URL.Path, "/wiql") {
			var body wiqlRequest
			if err := json.NewDecoder(request.Body).Decode(&body); err != nil {
				t.Fatalf("decode WIQL request: %v", err)
			}
			if !strings.Contains(body.Query, "[System.State] IN ('Closed')") {
				t.Fatalf("WIQL query = %q", body.Query)
			}
			_, _ = writer.Write([]byte(`{"workItems":[{"id":42}]}`))
			return
		}
		_, _ = writer.Write([]byte(`{"value":[{"id":42,"fields":{"System.Title":"Completed","System.State":"Closed"}}]}`))
	}))
	defer server.Close()

	items, err := newWorkItemProvider(t, server).ListWorkItems(context.Background(), provider.WorkItemFilter{AssignedTo: "user", States: []string{"Closed"}})
	if err != nil {
		t.Fatalf("ListWorkItems() error = %v", err)
	}
	if len(items) != 1 || items[0].State != "Closed" {
		t.Fatalf("items = %#v", items)
	}
}

func TestGetWorkItemMapsDetailsAndUsesWebLink(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		if request.Method != http.MethodGet || request.URL.Path != "/company/backend/_apis/wit/workitems/42" {
			t.Fatalf("request=%s %s", request.Method, request.URL.Path)
		}
		if !strings.Contains(request.URL.Query().Get("fields"), "System.Description") {
			t.Fatalf("fields = %q", request.URL.Query().Get("fields"))
		}
		_, _ = writer.Write([]byte(`{"id":42,"fields":{"System.Title":"Fix bug","System.WorkItemType":"Bug","System.State":"Active","System.Description":"<p>Details</p>","System.TeamProject":"backend"},"_links":{"html":{"href":"https://example.test/item/42"}}}`))
	}))
	defer server.Close()

	item, err := newWorkItemProvider(t, server).GetWorkItem(context.Background(), "42")
	if err != nil {
		t.Fatalf("GetWorkItem() error = %v", err)
	}
	if item.Ref.ID != "42" || item.Type != "Bug" || item.Description != "<p>Details</p>" || item.URL != "https://example.test/item/42" {
		t.Fatalf("item = %#v", item)
	}
}

func newWorkItemProvider(t *testing.T, server *httptest.Server) *Provider {
	t.Helper()
	client, err := NewClient(ClientConfig{ProviderID: "azure-work", BaseURL: server.URL, Token: "token", HTTPClient: server.Client()})
	if err != nil {
		t.Fatalf("NewClient() error = %v", err)
	}
	return &Provider{id: "azure-work", organization: "company", project: "backend", client: client}
}
