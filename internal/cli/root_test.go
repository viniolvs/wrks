package cli

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/viniolvs/wrks/internal/diagnostic"
	"github.com/viniolvs/wrks/internal/domain"
	"github.com/viniolvs/wrks/internal/report"
)

type fakeReportRunner struct {
	query report.PullRequestReportQuery
	err   error
	value report.PullRequestReport
}

func (r *fakeReportRunner) Build(_ context.Context, query report.PullRequestReportQuery) (report.PullRequestReport, error) {
	r.query = query
	return r.value, r.err
}

type fakeProviderLister struct {
	providers []ProviderInfo
	err       error
}

func (l fakeProviderLister) ListProviders() ([]ProviderInfo, error) {
	return l.providers, l.err
}

func execute(t *testing.T, args ...string) (string, string, error) {
	t.Helper()

	cmd := NewRootCmd("test-version", fakeProviderLister{}, nil, nil, nil)
	stdout := new(bytes.Buffer)
	stderr := new(bytes.Buffer)
	cmd.SetOut(stdout)
	cmd.SetErr(stderr)
	cmd.SetArgs(args)

	err := cmd.Execute()
	return stdout.String(), stderr.String(), err
}

func executeWithProviderLister(t *testing.T, lister ProviderLister, args ...string) (string, string, error) {
	t.Helper()

	cmd := NewRootCmd("test-version", lister, nil, nil, nil)
	stdout := new(bytes.Buffer)
	stderr := new(bytes.Buffer)
	cmd.SetOut(stdout)
	cmd.SetErr(stderr)
	cmd.SetArgs(args)

	err := cmd.Execute()
	return stdout.String(), stderr.String(), err
}

func TestRootHelpListsReport(t *testing.T) {
	stdout, _, err := execute(t, "--help")
	if err != nil {
		t.Fatalf("Execute() error = %v", err)
	}

	if !strings.Contains(stdout, "report") {
		t.Fatalf("root help does not list report command:\n%s", stdout)
	}
}

func TestReportHelpListsPullRequestReport(t *testing.T) {
	stdout, _, err := execute(t, "report", "--help")
	if err != nil {
		t.Fatalf("Execute() error = %v", err)
	}

	if !strings.Contains(stdout, "pr") {
		t.Fatalf("report help does not list pr command:\n%s", stdout)
	}
}

func TestPullRequestReportHelp(t *testing.T) {
	stdout, _, err := execute(t, "report", "pr", "--help")
	if err != nil {
		t.Fatalf("Execute() error = %v", err)
	}

	if !strings.Contains(stdout, "Pull Requests") {
		t.Fatalf("pr help does not describe Pull Requests:\n%s", stdout)
	}
}

func TestVersionUsesProvidedBuildVersion(t *testing.T) {
	stdout, _, err := execute(t, "--version")
	if err != nil {
		t.Fatalf("Execute() error = %v", err)
	}

	if !strings.Contains(stdout, "test-version") {
		t.Fatalf("version output = %q, want it to contain test-version", stdout)
	}
}

func TestPullRequestReportRequiresProviderAndFrom(t *testing.T) {
	_, _, err := execute(t, "report", "pr")
	if err == nil {
		t.Fatal("Execute() error = nil")
	}

	if ExitCode(err) != 2 || !strings.Contains(err.Error(), "--provider") {
		t.Fatalf("Execute() error = %q", err)
	}
}

func TestUnknownFlagReturnsUsageError(t *testing.T) {
	_, _, err := execute(t, "report", "pr", "--unknown")
	if err == nil {
		t.Fatal("Execute() error = nil, want unknown flag error")
	}

	if ExitCode(err) != 2 || !strings.Contains(err.Error(), "unknown flag") {
		t.Fatalf("Execute() error = %q, want unknown flag", err)
	}
}

func TestPullRequestReportWritesJSONOnlyToOutputFile(t *testing.T) {
	runner := &fakeReportRunner{value: report.PullRequestReport{
		ProviderID: "azure-work",
		Subject:    domain.Identity{ID: "user-1", UniqueName: "user@example.com"},
		Period:     report.ReportPeriod{From: time.Date(2026, time.June, 22, 0, 0, 0, 0, time.Local), To: time.Date(2026, time.June, 22, 23, 59, 59, 0, time.Local), Timezone: time.Local.String()},
	}}
	path := filepath.Join(t.TempDir(), "report.json")
	cmd := NewRootCmd("test-version", fakeProviderLister{}, runner, nil, nil)
	stdout := new(bytes.Buffer)
	cmd.SetOut(stdout)
	cmd.SetArgs([]string{"report", "pr", "--provider", "azure-work", "--from", "2026-06-22", "--json", "--output", path})
	if err := cmd.Execute(); err != nil {
		t.Fatalf("Execute() error = %v", err)
	}
	if stdout.Len() != 0 {
		t.Fatalf("stdout = %q, want empty", stdout.String())
	}
	content, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("ReadFile() error = %v", err)
	}
	if !strings.Contains(string(content), `"schema_version": 1`) {
		t.Fatalf("output file = %s", content)
	}
}

func TestProviderListDoesNotRenderCredentials(t *testing.T) {
	stdout, _, err := executeWithProviderLister(t, fakeProviderLister{providers: []ProviderInfo{{
		ID:           "azure-work",
		Type:         "azure-devops",
		Organization: "company",
		Project:      "backend",
		User:         "user@example.com",
	}}}, "provider", "list")
	if err != nil {
		t.Fatalf("Execute() error = %v", err)
	}

	if !strings.Contains(stdout, "azure-work") || !strings.Contains(stdout, "user@example.com") {
		t.Fatalf("provider list output = %q", stdout)
	}
	if strings.Contains(strings.ToLower(stdout), "token") || strings.Contains(strings.ToLower(stdout), "auth") {
		t.Fatalf("provider list exposes credential data: %q", stdout)
	}
}

func TestPullRequestReportBuildsQueryAndWritesJSON(t *testing.T) {
	runner := &fakeReportRunner{value: report.PullRequestReport{
		ProviderID: "azure-work",
		Subject:    domain.Identity{ID: "user-1", UniqueName: "user@example.com"},
		Period:     report.ReportPeriod{From: time.Date(2026, time.June, 22, 0, 0, 0, 0, time.Local), To: time.Date(2026, time.June, 22, 23, 59, 59, 0, time.Local), Timezone: time.Local.String()},
	}}
	cmd := NewRootCmd("test-version", fakeProviderLister{}, runner, nil, nil)
	stdout := new(bytes.Buffer)
	cmd.SetOut(stdout)
	cmd.SetArgs([]string{"report", "pr", "--provider", "azure-work", "--from", "2026-06-22", "--json"})
	if err := cmd.Execute(); err != nil {
		t.Fatalf("Execute() error = %v", err)
	}
	if !strings.Contains(stdout.String(), `"schema_version": 1`) || runner.query.ProviderID != "azure-work" || runner.query.To != nil {
		t.Fatalf("stdout=%q query=%#v", stdout.String(), runner.query)
	}
}

func TestPullRequestReportAcceptsShortProviderFlag(t *testing.T) {
	runner := &fakeReportRunner{}
	cmd := NewRootCmd("test-version", fakeProviderLister{}, runner, nil, nil)
	stdout := new(bytes.Buffer)
	cmd.SetOut(stdout)
	cmd.SetErr(new(bytes.Buffer))
	cmd.SetArgs([]string{"report", "pr", "-p", "azure-work", "--from", "2026-06-22", "--json"})
	if err := cmd.Execute(); err != nil {
		t.Fatalf("Execute() error = %v", err)
	}
	if runner.query.ProviderID != "azure-work" || !strings.Contains(stdout.String(), `"schema_version": 1`) {
		t.Fatalf("query=%#v output=%q", runner.query, stdout.String())
	}
}

type diagnosticReportRunner struct{}

func (diagnosticReportRunner) Build(ctx context.Context, _ report.PullRequestReportQuery) (report.PullRequestReport, error) {
	diagnostic.Verbosef(ctx, "operational detail")
	diagnostic.Debugf(ctx, "debug detail")
	return report.PullRequestReport{}, nil
}

func TestPullRequestReportDiagnosticsUseStderrAndPreserveJSON(t *testing.T) {
	cmd := NewRootCmd("test-version", fakeProviderLister{}, diagnosticReportRunner{}, nil, nil)
	stdout := new(bytes.Buffer)
	stderr := new(bytes.Buffer)
	cmd.SetOut(stdout)
	cmd.SetErr(stderr)
	cmd.SetArgs([]string{"report", "pr", "--provider", "azure-work", "--from", "2026-06-22", "--json", "--debug"})
	if err := cmd.Execute(); err != nil {
		t.Fatalf("Execute() error = %v", err)
	}
	if !strings.Contains(stdout.String(), `"schema_version": 1`) || strings.Contains(stdout.String(), "debug detail") {
		t.Fatalf("stdout = %q", stdout.String())
	}
	if !strings.Contains(stderr.String(), "operational detail") || !strings.Contains(stderr.String(), "debug detail") {
		t.Fatalf("stderr = %q", stderr.String())
	}
}
