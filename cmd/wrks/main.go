package main

import (
	"context"
	"fmt"
	"os"

	"github.com/viniolvs/wrks/internal/app"
	"github.com/viniolvs/wrks/internal/cli"
	"github.com/viniolvs/wrks/internal/config"
	"github.com/viniolvs/wrks/internal/domain"
	"github.com/viniolvs/wrks/internal/report"
	"github.com/viniolvs/wrks/internal/workitems"
)

// version is overridden at build time with -ldflags.
var version = "dev"

func main() {
	cmd := cli.NewRootCmd(version, configuredProviders{}, configuredReportRunner{}, configuredWorkItemRunner{}, cli.SystemLinkOpener{})
	if err := cmd.Execute(); err != nil {
		fmt.Fprintln(cmd.ErrOrStderr(), err)
		os.Exit(cli.ExitCode(err))
	}
}

type configuredWorkItemRunner struct{}

func (configuredWorkItemRunner) List(ctx context.Context, providerID string, query workitems.ListQuery) ([]domain.WorkItem, error) {
	configured, err := config.LoadDefault()
	if err != nil {
		return nil, err
	}
	service := workitems.NewService(app.NewProviderRegistry(configured))
	return service.List(ctx, providerID, query)
}

func (configuredWorkItemRunner) Get(ctx context.Context, ref domain.WorkItemRef) (domain.WorkItem, error) {
	configured, err := config.LoadDefault()
	if err != nil {
		return domain.WorkItem{}, err
	}
	service := workitems.NewService(app.NewProviderRegistry(configured))
	return service.Get(ctx, ref)
}

type configuredReportRunner struct{}

func (configuredReportRunner) Build(ctx context.Context, query report.PullRequestReportQuery) (report.PullRequestReport, error) {
	configured, err := config.LoadDefault()
	if err != nil {
		return report.PullRequestReport{}, err
	}
	service := report.NewPullRequestReportService(app.NewProviderRegistry(configured), nil)
	return service.Build(ctx, query)
}

type configuredProviders struct{}

func (configuredProviders) ListProviders() ([]cli.ProviderInfo, error) {
	configured, err := config.LoadDefault()
	if err != nil {
		return nil, err
	}

	providers := make([]cli.ProviderInfo, 0, len(configured.Providers))
	for _, configuredProvider := range configured.Providers {
		providers = append(providers, cli.ProviderInfo{
			ID:           configuredProvider.ID,
			Type:         configuredProvider.Type,
			Organization: configuredProvider.Organization,
			Project:      configuredProvider.Project,
			User:         configuredProvider.User,
		})
	}
	return providers, nil
}
