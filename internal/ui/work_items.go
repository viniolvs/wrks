package ui

import (
	"encoding/json"
	"fmt"
	"html"
	"regexp"
	"strings"
	"text/tabwriter"
	"time"

	"github.com/viniolvs/wrks/internal/domain"
)

var htmlTagPattern = regexp.MustCompile(`<[^>]*>`)

type workItemJSON struct {
	Ref           string   `json:"ref"`
	Title         string   `json:"title"`
	Type          string   `json:"type,omitempty"`
	State         string   `json:"state,omitempty"`
	Assignee      string   `json:"assignee,omitempty"`
	Description   string   `json:"description,omitempty"`
	Project       string   `json:"project,omitempty"`
	AreaPath      string   `json:"area_path,omitempty"`
	IterationPath string   `json:"iteration_path,omitempty"`
	Tags          []string `json:"tags,omitempty"`
	Priority      *int     `json:"priority,omitempty"`
	DueDate       *string  `json:"due_date,omitempty"`
	CreatedAt     *string  `json:"created_at,omitempty"`
	UpdatedAt     *string  `json:"updated_at,omitempty"`
	URL           string   `json:"url,omitempty"`
}

// RenderWorkItemsText renders a compact table suitable for terminal use.
func RenderWorkItemsText(items []domain.WorkItem) []byte {
	var output strings.Builder
	if len(items) == 0 {
		output.WriteString("Nenhum work item atribuído encontrado.\n")
		return []byte(output.String())
	}
	writer := tabwriter.NewWriter(&output, 0, 0, 2, ' ', 0)
	fmt.Fprintln(writer, "REF\tTYPE\tSTATE\tITERATION\tTITLE")
	for _, item := range items {
		fmt.Fprintf(writer, "%s:%s\t%s\t%s\t%s\t%s\n", item.Ref.Provider, item.Ref.ID, item.Type, item.State, item.IterationPath, item.Title)
	}
	_ = writer.Flush()
	return []byte(output.String())
}

// RenderWorkItemsJSON renders a versioned machine-readable list.
func RenderWorkItemsJSON(items []domain.WorkItem) ([]byte, error) {
	encoded, err := json.MarshalIndent(struct {
		SchemaVersion int            `json:"schema_version"`
		Items         []workItemJSON `json:"items"`
	}{SchemaVersion: 1, Items: workItemsToJSON(items)}, "", "  ")
	if err != nil {
		return nil, fmt.Errorf("encode work items: %w", err)
	}
	return append(encoded, '\n'), nil
}

// RenderWorkItemText renders one work item's details.
func RenderWorkItemText(item domain.WorkItem) []byte {
	var output strings.Builder
	fmt.Fprintf(&output, "%s:%s · %s\n", item.Ref.Provider, item.Ref.ID, item.Title)
	writeDetail(&output, "Tipo", item.Type)
	writeDetail(&output, "Estado", item.State)
	writeDetail(&output, "Atribuído a", identityName(item.Assignee))
	writeDetail(&output, "Projeto", item.Project)
	writeDetail(&output, "Área", item.AreaPath)
	writeDetail(&output, "Iteração", item.IterationPath)
	if item.Priority != nil {
		writeDetail(&output, "Prioridade", fmt.Sprint(*item.Priority))
	}
	if item.DueDate != nil {
		writeDetail(&output, "Vencimento", item.DueDate.Format("2006-01-02"))
	}
	if item.CreatedAt != nil {
		writeDetail(&output, "Criado", item.CreatedAt.Format("2006-01-02 15:04 MST"))
	}
	if item.UpdatedAt != nil {
		writeDetail(&output, "Atualizado", item.UpdatedAt.Format("2006-01-02 15:04 MST"))
	}
	if len(item.Tags) > 0 {
		writeDetail(&output, "Tags", strings.Join(item.Tags, ", "))
	}
	if description := plainDescription(item.Description); description != "" {
		fmt.Fprintf(&output, "\nDescrição\n%s\n", description)
	}
	writeDetail(&output, "URL", item.URL)
	return []byte(output.String())
}

// RenderWorkItemJSON renders one work item as a versioned JSON document.
func RenderWorkItemJSON(item domain.WorkItem) ([]byte, error) {
	encoded, err := json.MarshalIndent(struct {
		SchemaVersion int          `json:"schema_version"`
		Item          workItemJSON `json:"item"`
	}{SchemaVersion: 1, Item: workItemToJSON(item)}, "", "  ")
	if err != nil {
		return nil, fmt.Errorf("encode work item: %w", err)
	}
	return append(encoded, '\n'), nil
}

func workItemsToJSON(items []domain.WorkItem) []workItemJSON {
	result := make([]workItemJSON, 0, len(items))
	for _, item := range items {
		result = append(result, workItemToJSON(item))
	}
	return result
}

func workItemToJSON(item domain.WorkItem) workItemJSON {
	return workItemJSON{
		Ref: fmt.Sprintf("%s:%s", item.Ref.Provider, item.Ref.ID), Title: item.Title, Type: item.Type,
		State: item.State, Assignee: identityName(item.Assignee), Description: plainDescription(item.Description),
		Project: item.Project, AreaPath: item.AreaPath, IterationPath: item.IterationPath, Tags: item.Tags,
		Priority: item.Priority, DueDate: formatWorkItemTime(item.DueDate, "2006-01-02"),
		CreatedAt: formatWorkItemTime(item.CreatedAt, time.RFC3339),
		UpdatedAt: formatWorkItemTime(item.UpdatedAt, time.RFC3339), URL: item.URL,
	}
}

func formatWorkItemTime(value *time.Time, layout string) *string {
	if value == nil {
		return nil
	}
	formatted := value.Format(layout)
	return &formatted
}

func identityName(identity domain.Identity) string {
	if identity.DisplayName != "" {
		return identity.DisplayName
	}
	return identity.UniqueName
}

func writeDetail(output *strings.Builder, label, value string) {
	if value != "" {
		fmt.Fprintf(output, "%s\t%s\n", label, value)
	}
}

func plainDescription(value string) string {
	value = strings.ReplaceAll(value, "<br>", "\n")
	value = strings.ReplaceAll(value, "<br/>", "\n")
	value = strings.ReplaceAll(value, "<br />", "\n")
	value = strings.ReplaceAll(value, "</p>", "\n")
	value = htmlTagPattern.ReplaceAllString(value, "")
	return strings.TrimSpace(html.UnescapeString(value))
}
