package cli

import (
	"bytes"
	"strings"
	"testing"
)

func execute(t *testing.T, args ...string) (string, string, error) {
	t.Helper()

	cmd := NewRootCmd("test-version")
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

func TestPullRequestReportIsExplicitlyNotImplemented(t *testing.T) {
	_, _, err := execute(t, "report", "pr")
	if err == nil {
		t.Fatal("Execute() error = nil, want not implemented error")
	}

	if !strings.Contains(err.Error(), "ainda não implementado") {
		t.Fatalf("Execute() error = %q", err)
	}
}

func TestUnknownFlagReturnsUsageError(t *testing.T) {
	_, _, err := execute(t, "report", "pr", "--from", "2026-06-22")
	if err == nil {
		t.Fatal("Execute() error = nil, want unknown flag error")
	}

	if !strings.Contains(err.Error(), "unknown flag") {
		t.Fatalf("Execute() error = %q, want unknown flag", err)
	}
}
