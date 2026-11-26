// Package workitems coordinates read-only work item use cases.
package workitems

import (
	"context"
	"fmt"
	"strings"

	"github.com/viniolvs/wrks/internal/domain"
	"github.com/viniolvs/wrks/internal/provider"
)

// Registry resolves configured providers for work item requests.
type Registry interface {
	Get(string) (provider.Provider, error)
}

// Service builds work item queries without depending on a CLI or transport.
type Service struct{ providers Registry }

// ListQuery contains filters for an assigned work item list.
type ListQuery struct {
	IncludeComplete bool
	Types           []string
	States          []string
}

// NewService creates a work item service.
func NewService(providers Registry) *Service { return &Service{providers: providers} }

// List returns the configured user's assigned work items.
func (s *Service) List(ctx context.Context, providerID string, query ListQuery) ([]domain.WorkItem, error) {
	configured, reader, err := s.resolveReader(providerID)
	if err != nil {
		return nil, err
	}
	identityResolver, ok := configured.(provider.IdentityResolver)
	if !ok {
		return nil, fmt.Errorf("provider %q does not support identity resolution", providerID)
	}
	defaultIdentity, ok := configured.(provider.DefaultIdentityQuery)
	if !ok || strings.TrimSpace(defaultIdentity.DefaultIdentityQuery()) == "" {
		return nil, fmt.Errorf("provider %q has no configured default user", providerID)
	}
	identity, err := identityResolver.ResolveIdentity(ctx, defaultIdentity.DefaultIdentityQuery())
	if err != nil {
		return nil, fmt.Errorf("resolve configured work item user: %w", err)
	}
	assignedTo := identity.UniqueName
	if identity.DisplayName != "" && identity.UniqueName != "" {
		assignedTo = fmt.Sprintf("%s <%s>", identity.DisplayName, identity.UniqueName)
	}
	if assignedTo == "" {
		assignedTo = identity.DisplayName
	}
	if assignedTo == "" {
		assignedTo = identity.ID
	}
	items, err := reader.ListWorkItems(ctx, provider.WorkItemFilter{
		AssignedTo:      assignedTo,
		IncludeComplete: query.IncludeComplete || len(query.States) > 0,
		Types:           query.Types,
		States:          query.States,
	})
	if err != nil {
		return nil, fmt.Errorf("list work items for provider %q: %w", providerID, err)
	}
	return items, nil
}

// Get returns one work item from the selected provider.
func (s *Service) Get(ctx context.Context, ref domain.WorkItemRef) (domain.WorkItem, error) {
	if strings.TrimSpace(ref.Provider) == "" || strings.TrimSpace(ref.ID) == "" {
		return domain.WorkItem{}, fmt.Errorf("work item reference must be provider:id")
	}
	_, reader, err := s.resolveReader(ref.Provider)
	if err != nil {
		return domain.WorkItem{}, err
	}
	item, err := reader.GetWorkItem(ctx, ref.ID)
	if err != nil {
		return domain.WorkItem{}, fmt.Errorf("get work item %s:%s: %w", ref.Provider, ref.ID, err)
	}
	item.Ref = ref
	return item, nil
}

func (s *Service) resolveReader(providerID string) (provider.Provider, provider.WorkItemReader, error) {
	configured, err := s.providers.Get(providerID)
	if err != nil {
		return nil, nil, fmt.Errorf("resolve work item provider %q: %w", providerID, err)
	}
	reader, ok := configured.(provider.WorkItemReader)
	if !ok {
		return nil, nil, fmt.Errorf("provider %q does not support work items", providerID)
	}
	return configured, reader, nil
}
