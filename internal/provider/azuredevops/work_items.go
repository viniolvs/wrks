package azuredevops

import (
	"context"
	"encoding/json"
	"fmt"
	"net/url"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/viniolvs/wrks/internal/domain"
	workprovider "github.com/viniolvs/wrks/internal/provider"
)

const workItemsBatchLimit = 200

var _ workprovider.WorkItemReader = (*Provider)(nil)

type wiqlRequest struct {
	Query string `json:"query"`
}

type wiqlResponse struct {
	WorkItems []struct {
		ID int64 `json:"id"`
	} `json:"workItems"`
}

type workItemsBatchRequest struct {
	IDs    []int64  `json:"ids"`
	Fields []string `json:"fields"`
}

type workItemsResponse struct {
	Value []workItemDTO `json:"value"`
}

type workItemDTO struct {
	ID     int64                      `json:"id"`
	Fields map[string]json.RawMessage `json:"fields"`
	Links  struct {
		HTML struct {
			Href string `json:"href"`
		} `json:"html"`
	} `json:"_links"`
}

var workItemFields = []string{
	"System.Id", "System.Title", "System.WorkItemType", "System.State", "System.AssignedTo",
	"System.Description", "System.TeamProject", "System.AreaPath", "System.IterationPath", "System.Tags",
	"Microsoft.VSTS.Common.Priority", "Microsoft.VSTS.Scheduling.DueDate", "System.CreatedDate", "System.ChangedDate",
}

// ListWorkItems returns work items assigned to the given Azure identity.
func (p *Provider) ListWorkItems(ctx context.Context, filter workprovider.WorkItemFilter) ([]domain.WorkItem, error) {
	if strings.TrimSpace(filter.AssignedTo) == "" {
		return nil, fmt.Errorf("assigned identity is required to list work items")
	}
	query, err := workItemsWIQL(filter)
	if err != nil {
		return nil, err
	}
	var queryResult wiqlResponse
	_, err = p.client.PostJSON(ctx, "query work items", fmt.Sprintf("/%s/%s/_apis/wit/wiql", p.organization, p.project), nil, wiqlRequest{Query: query}, &queryResult)
	if err != nil {
		return nil, err
	}

	ids := make([]int64, 0, len(queryResult.WorkItems))
	for _, item := range queryResult.WorkItems {
		if item.ID > 0 {
			ids = append(ids, item.ID)
		}
	}
	items := make([]domain.WorkItem, 0, len(ids))
	for start := 0; start < len(ids); start += workItemsBatchLimit {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		end := start + workItemsBatchLimit
		if end > len(ids) {
			end = len(ids)
		}
		var response workItemsResponse
		_, err := p.client.PostJSON(ctx, "get work items", fmt.Sprintf("/%s/%s/_apis/wit/workitemsbatch", p.organization, p.project), url.Values{"$expand": {"fields"}}, workItemsBatchRequest{IDs: ids[start:end], Fields: workItemFields}, &response)
		if err != nil {
			return nil, err
		}
		for _, dto := range response.Value {
			item, err := p.mapWorkItem(dto)
			if err != nil {
				return nil, err
			}
			if filter.IncludeComplete || len(filter.States) > 0 || !isCompleteWorkItemState(item.State) {
				items = append(items, item)
			}
		}
	}
	sort.SliceStable(items, func(i, j int) bool {
		if items[i].UpdatedAt == nil || items[j].UpdatedAt == nil {
			return items[i].UpdatedAt != nil
		}
		return items[i].UpdatedAt.After(*items[j].UpdatedAt)
	})
	return items, nil
}

func workItemsWIQL(filter workprovider.WorkItemFilter) (string, error) {
	identity := strings.ReplaceAll(strings.TrimSpace(filter.AssignedTo), "'", "''")
	clauses := []string{
		"[System.TeamProject] = @project",
		"([System.AssignedTo] = @Me OR [System.AssignedTo] = '" + identity + "')",
	}
	for _, field := range []struct {
		name   string
		values []string
	}{{"[System.WorkItemType]", filter.Types}, {"[System.State]", filter.States}} {
		if len(field.values) == 0 {
			continue
		}
		literals := make([]string, 0, len(field.values))
		for _, value := range field.values {
			value = strings.TrimSpace(value)
			if value == "" {
				return "", fmt.Errorf("work item filter for %s cannot contain an empty value", field.name)
			}
			literals = append(literals, "'"+strings.ReplaceAll(value, "'", "''")+"'")
		}
		clauses = append(clauses, field.name+" IN ("+strings.Join(literals, ", ")+")")
	}
	return "SELECT [System.Id] FROM WorkItems WHERE " + strings.Join(clauses, " AND ") + " ORDER BY [System.ChangedDate] DESC", nil
}

// GetWorkItem returns a single work item by Azure DevOps numeric ID.
func (p *Provider) GetWorkItem(ctx context.Context, id string) (domain.WorkItem, error) {
	parsedID, err := strconv.ParseInt(id, 10, 64)
	if err != nil || parsedID < 1 {
		return domain.WorkItem{}, fmt.Errorf("invalid Azure DevOps work item ID %q", id)
	}
	query := url.Values{"fields": {strings.Join(workItemFields, ",")}}
	var response workItemDTO
	_, err = p.client.GetJSON(ctx, "get work item", fmt.Sprintf("/%s/%s/_apis/wit/workitems/%d", p.organization, p.project, parsedID), query, &response)
	if err != nil {
		return domain.WorkItem{}, err
	}
	return p.mapWorkItem(response)
}

func (p *Provider) mapWorkItem(dto workItemDTO) (domain.WorkItem, error) {
	id := dto.ID
	if id == 0 {
		if value := workItemString(dto.Fields, "System.Id"); value != "" {
			id, _ = strconv.ParseInt(value, 10, 64)
		}
	}
	if id < 1 {
		return domain.WorkItem{}, fmt.Errorf("map work item: response has invalid ID")
	}
	workItemURL := strings.TrimSpace(dto.Links.HTML.Href)
	if workItemURL == "" {
		workItemURL = fmt.Sprintf("https://dev.azure.com/%s/%s/_workitems/edit/%d", url.PathEscape(p.organization), url.PathEscape(p.project), id)
	}
	assignee := workItemIdentity(dto.Fields["System.AssignedTo"])
	item := domain.WorkItem{
		Ref:           domain.WorkItemRef{Provider: p.id, ID: strconv.FormatInt(id, 10)},
		Title:         workItemString(dto.Fields, "System.Title"),
		Type:          workItemString(dto.Fields, "System.WorkItemType"),
		State:         workItemString(dto.Fields, "System.State"),
		Assignee:      assignee,
		Description:   workItemString(dto.Fields, "System.Description"),
		Project:       workItemString(dto.Fields, "System.TeamProject"),
		AreaPath:      workItemString(dto.Fields, "System.AreaPath"),
		IterationPath: workItemString(dto.Fields, "System.IterationPath"),
		Tags:          splitWorkItemTags(workItemString(dto.Fields, "System.Tags")),
		Priority:      workItemInt(dto.Fields, "Microsoft.VSTS.Common.Priority"),
		DueDate:       workItemTime(dto.Fields, "Microsoft.VSTS.Scheduling.DueDate"),
		CreatedAt:     workItemTime(dto.Fields, "System.CreatedDate"),
		UpdatedAt:     workItemTime(dto.Fields, "System.ChangedDate"),
		URL:           workItemURL,
	}
	return item, nil
}

func workItemString(fields map[string]json.RawMessage, name string) string {
	var value string
	if err := json.Unmarshal(fields[name], &value); err == nil {
		return value
	}
	return ""
}

func workItemInt(fields map[string]json.RawMessage, name string) *int {
	var value int
	if err := json.Unmarshal(fields[name], &value); err != nil {
		return nil
	}
	return &value
}

func workItemTime(fields map[string]json.RawMessage, name string) *time.Time {
	var value string
	if err := json.Unmarshal(fields[name], &value); err != nil || value == "" {
		return nil
	}
	parsed, err := time.Parse(time.RFC3339Nano, value)
	if err != nil {
		return nil
	}
	return &parsed
}

func workItemIdentity(raw json.RawMessage) domain.Identity {
	var value struct {
		ID          string `json:"id"`
		DisplayName string `json:"displayName"`
		UniqueName  string `json:"uniqueName"`
	}
	if err := json.Unmarshal(raw, &value); err == nil {
		return domain.Identity{ID: value.ID, DisplayName: value.DisplayName, UniqueName: value.UniqueName}
	}
	var name string
	if json.Unmarshal(raw, &name) == nil {
		return domain.Identity{DisplayName: name}
	}
	return domain.Identity{}
}

func splitWorkItemTags(value string) []string {
	if strings.TrimSpace(value) == "" {
		return nil
	}
	parts := strings.Split(value, ";")
	tags := make([]string, 0, len(parts))
	for _, part := range parts {
		if tag := strings.TrimSpace(part); tag != "" {
			tags = append(tags, tag)
		}
	}
	return tags
}

func isCompleteWorkItemState(state string) bool {
	switch strings.ToLower(strings.TrimSpace(state)) {
	case "closed", "done", "completed", "removed":
		return true
	default:
		return false
	}
}
