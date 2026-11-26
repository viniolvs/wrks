package workitems

import (
	"context"
	"testing"

	"github.com/viniolvs/wrks/internal/domain"
	"github.com/viniolvs/wrks/internal/provider"
)

type testRegistry struct{ value provider.Provider }

func (r testRegistry) Get(string) (provider.Provider, error) { return r.value, nil }

type testProvider struct {
	identityQuery string
	filter        provider.WorkItemFilter
	items         []domain.WorkItem
	item          domain.WorkItem
}

func (p *testProvider) ID() string                   { return "azure-work" }
func (p *testProvider) Type() string                 { return "azure-devops" }
func (p *testProvider) DefaultIdentityQuery() string { return "user@example.com" }
func (p *testProvider) ResolveIdentity(_ context.Context, query string) (domain.Identity, error) {
	p.identityQuery = query
	return domain.Identity{ID: "identity-id", DisplayName: "A User", UniqueName: "user@example.com"}, nil
}
func (p *testProvider) ListWorkItems(_ context.Context, filter provider.WorkItemFilter) ([]domain.WorkItem, error) {
	p.filter = filter
	return p.items, nil
}
func (p *testProvider) GetWorkItem(_ context.Context, _ string) (domain.WorkItem, error) {
	return p.item, nil
}

func TestListResolvesConfiguredIdentityAndForwardsCompletionFilter(t *testing.T) {
	configured := &testProvider{items: []domain.WorkItem{{Title: "Assigned"}}}
	service := NewService(testRegistry{value: configured})
	items, err := service.List(context.Background(), "azure-work", ListQuery{IncludeComplete: true, Types: []string{"Task"}, States: []string{"Closed"}})
	if err != nil {
		t.Fatalf("List() error = %v", err)
	}
	if len(items) != 1 || configured.identityQuery != "user@example.com" {
		t.Fatalf("items=%#v identity=%q", items, configured.identityQuery)
	}
	if configured.filter.AssignedTo != "A User <user@example.com>" || !configured.filter.IncludeComplete || len(configured.filter.Types) != 1 || configured.filter.Types[0] != "Task" || len(configured.filter.States) != 1 || configured.filter.States[0] != "Closed" {
		t.Fatalf("filter = %#v", configured.filter)
	}
}

func TestGetAddsParsedReferenceToResult(t *testing.T) {
	configured := &testProvider{item: domain.WorkItem{Title: "Detail"}}
	service := NewService(testRegistry{value: configured})
	item, err := service.Get(context.Background(), domain.WorkItemRef{Provider: "azure-work", ID: "42"})
	if err != nil {
		t.Fatalf("Get() error = %v", err)
	}
	if item.Ref.Provider != "azure-work" || item.Ref.ID != "42" {
		t.Fatalf("item ref = %#v", item.Ref)
	}
}
