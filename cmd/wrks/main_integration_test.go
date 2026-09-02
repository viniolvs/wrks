//go:build integration

package main

import (
	"context"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/viniolvs/wrks/internal/app"
	"github.com/viniolvs/wrks/internal/config"
	"github.com/viniolvs/wrks/internal/report"
)

func TestAzureDevOpsPullRequestReportIntegration(t *testing.T) {
	pat := requiredIntegrationEnv(t, "AZURE_DEVOPS_PAT")
	organization := requiredIntegrationEnv(t, "WRKS_TEST_AZURE_ORG")
	project := requiredIntegrationEnv(t, "WRKS_TEST_AZURE_PROJECT")
	user := requiredIntegrationEnv(t, "WRKS_TEST_AZURE_USER")
	if pat == "" || organization == "" || project == "" || user == "" {
		t.Skip("set AZURE_DEVOPS_PAT, WRKS_TEST_AZURE_ORG, WRKS_TEST_AZURE_PROJECT and WRKS_TEST_AZURE_USER to run Azure DevOps integration tests")
	}

	cfg := config.Config{Version: config.CurrentVersion, Providers: []config.ProviderConfig{{
		ID:           "integration-azure",
		Type:         config.ProviderTypeAzureDevOps,
		Organization: organization,
		Project:      project,
		User:         user,
		Auth:         config.AuthConfig{TokenEnv: "AZURE_DEVOPS_PAT"},
	}}}
	service := report.NewPullRequestReportService(app.NewProviderRegistry(cfg), nil)
	now := time.Now()
	from := time.Date(now.Year(), now.Month(), now.Day()-7, 0, 0, 0, 0, time.Local)
	to := time.Date(now.Year(), now.Month(), now.Day(), 23, 59, 59, int(time.Second-time.Nanosecond), time.Local)

	value, err := service.Build(context.Background(), report.PullRequestReportQuery{
		ProviderID: "integration-azure",
		From:       from,
		To:         &to,
		Location:   time.Local,
	})
	if err != nil {
		t.Fatalf("build Azure DevOps report: %v", err)
	}
	if value.ProviderID != "integration-azure" || value.Subject.ID == "" {
		t.Fatalf("unexpected integration report identity: provider=%q subject=%q", value.ProviderID, value.Subject.ID)
	}
}

func requiredIntegrationEnv(t *testing.T, name string) string {
	t.Helper()
	return strings.TrimSpace(os.Getenv(name))
}
