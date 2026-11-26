package domain

import (
	"fmt"
	"strings"
	"time"
)

// WorkItemRef identifies a work item exposed by a provider.
type WorkItemRef struct {
	Provider string
	ID       string
}

// ParseWorkItemRef parses the stable provider:id form used by the CLI.
func ParseWorkItemRef(value string) (WorkItemRef, error) {
	provider, id, found := strings.Cut(strings.TrimSpace(value), ":")
	if !found || strings.TrimSpace(provider) == "" || strings.TrimSpace(id) == "" {
		return WorkItemRef{}, fmt.Errorf("work item reference must be provider:id")
	}
	return WorkItemRef{Provider: strings.TrimSpace(provider), ID: strings.TrimSpace(id)}, nil
}

// WorkItem is a provider-agnostic representation of an assigned work item.
// Optional fields may be absent depending on the work item type and process.
type WorkItem struct {
	Ref           WorkItemRef
	Title         string
	Type          string
	State         string
	Assignee      Identity
	Description   string
	Project       string
	AreaPath      string
	IterationPath string
	Tags          []string
	Priority      *int
	DueDate       *time.Time
	CreatedAt     *time.Time
	UpdatedAt     *time.Time
	URL           string
}
