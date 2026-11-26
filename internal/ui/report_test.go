package ui

import (
	"encoding/json"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/viniolvs/wrks/internal/domain"
	"github.com/viniolvs/wrks/internal/metrics"
	"github.com/viniolvs/wrks/internal/report"
)

func TestRenderPullRequestTextShowsMissingCycleTime(t *testing.T) {
	output := string(RenderPullRequestText(testReport(nil)))
	if !strings.Contains(output, "RELATÓRIO DE PULL REQUESTS") || !strings.Contains(output, "Sem dados de Pull Requests concluídos") {
		t.Fatalf("text output = %q", output)
	}
}

func TestRenderPullRequestJSONUsesStableFieldsAndOmitsMissingCycleTime(t *testing.T) {
	output, err := RenderPullRequestJSON(testReport(nil))
	if err != nil {
		t.Fatalf("RenderPullRequestJSON() error = %v", err)
	}
	var decoded map[string]any
	if err := json.Unmarshal(output, &decoded); err != nil {
		t.Fatalf("JSON output invalid: %v", err)
	}
	if decoded["schema_version"] != float64(1) || decoded["report"] != "pull_requests" {
		t.Fatalf("JSON = %#v", decoded)
	}
	if _, exists := decoded["cycle_time"]; exists {
		t.Fatalf("JSON includes absent cycle time: %s", output)
	}
}

func TestRenderPullRequestJSONSerializesDurationSeconds(t *testing.T) {
	stats := &metrics.DurationStats{Count: 1, Mean: 48 * time.Hour, Median: 48 * time.Hour, P75: 48 * time.Hour, P90: 48 * time.Hour}
	output, err := RenderPullRequestJSON(testReport(stats))
	if err != nil {
		t.Fatalf("RenderPullRequestJSON() error = %v", err)
	}
	if !strings.Contains(string(output), `"mean_seconds": 172800`) {
		t.Fatalf("JSON output = %s", output)
	}
}

func TestWriteFileAtomically(t *testing.T) {
	path := t.TempDir() + "/report.json"
	if err := WriteFileAtomically(path, []byte("new content")); err != nil {
		t.Fatalf("WriteFileAtomically() error = %v", err)
	}

	// A second write verifies replacement rather than append behavior.
	if err := WriteFileAtomically(path, []byte("replacement")); err != nil {
		t.Fatalf("WriteFileAtomically() error = %v", err)
	}
	content, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("ReadFile() error = %v", err)
	}
	if string(content) != "replacement" {
		t.Fatalf("file content = %q", content)
	}
}

func TestRenderWorkItemTextStripsDescriptionMarkupAndShowsLink(t *testing.T) {
	item := domain.WorkItem{
		Ref:   domain.WorkItemRef{Provider: "azure-work", ID: "42"},
		Title: "Fix bug", Type: "Bug", State: "Active",
		Description: "<p>Fix &amp; verify</p><p>Second line</p>", URL: "https://example.test/item/42",
	}
	output := string(RenderWorkItemText(item))
	for _, expected := range []string{"azure-work:42", "Fix bug", "Fix & verify", "Second line", "https://example.test/item/42"} {
		if !strings.Contains(output, expected) {
			t.Fatalf("text output missing %q: %q", expected, output)
		}
	}
	if strings.Contains(output, "<p>") {
		t.Fatalf("text output contains HTML: %q", output)
	}
}

func TestRenderWorkItemsJSONIsVersionedAndKeepsReferences(t *testing.T) {
	output, err := RenderWorkItemsJSON([]domain.WorkItem{{
		Ref: domain.WorkItemRef{Provider: "azure-work", ID: "42"}, Title: "Fix bug", Type: "Bug", State: "Active",
	}})
	if err != nil {
		t.Fatalf("RenderWorkItemsJSON() error = %v", err)
	}
	var decoded struct {
		SchemaVersion int `json:"schema_version"`
		Items         []struct {
			Ref   string `json:"ref"`
			Title string `json:"title"`
		} `json:"items"`
	}
	if err := json.Unmarshal(output, &decoded); err != nil {
		t.Fatalf("JSON output invalid: %v", err)
	}
	if decoded.SchemaVersion != 1 || len(decoded.Items) != 1 || decoded.Items[0].Ref != "azure-work:42" || decoded.Items[0].Title != "Fix bug" {
		t.Fatalf("JSON output = %s", output)
	}
}

func TestRenderWorkItemsTextShowsIterationPathAndAllowsMissingPath(t *testing.T) {
	output := string(RenderWorkItemsText([]domain.WorkItem{
		{
			Ref: domain.WorkItemRef{Provider: "azure-work", ID: "42"}, Title: "In current sprint",
			Type: "Task", State: "Active", IterationPath: "Project\\Team\\Sprint 4",
		},
		{
			Ref: domain.WorkItemRef{Provider: "azure-work", ID: "43"}, Title: "No sprint assigned",
			Type: "Bug", State: "New",
		},
	}))
	for _, expected := range []string{"ITERATION", "Project\\Team\\Sprint 4", "In current sprint", "No sprint assigned"} {
		if !strings.Contains(output, expected) {
			t.Fatalf("work item list missing %q: %q", expected, output)
		}
	}
}

func testReport(cycleTime *metrics.DurationStats) report.PullRequestReport {
	location := time.UTC
	return report.PullRequestReport{
		ProviderID: "azure-work",
		Subject:    domain.Identity{ID: "user-1", DisplayName: "User", UniqueName: "user@example.com"},
		Period:     report.ReportPeriod{From: time.Date(2026, time.June, 22, 0, 0, 0, 0, location), To: time.Date(2026, time.June, 28, 23, 59, 59, 0, location), Timezone: "UTC"},
		Summary:    metrics.PullRequestSummary{CreatedInPeriod: 1},
		CycleTime:  cycleTime,
	}
}
