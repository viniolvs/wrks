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
