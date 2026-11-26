package provider

import (
	"context"

	"github.com/viniolvs/wrks/internal/domain"
)

// WorkItemFilter constrains a normalized work item query.
type WorkItemFilter struct {
	AssignedTo      string
	IncludeComplete bool
	Types           []string
	States          []string
}

// WorkItemReader is implemented by providers that can read work items.
type WorkItemReader interface {
	ListWorkItems(context.Context, WorkItemFilter) ([]domain.WorkItem, error)
	GetWorkItem(context.Context, string) (domain.WorkItem, error)
}
