package main

import (
	"context"
	"fmt"
	"os"

	"github.com/viniolvs/wrks/internal/app"
	"github.com/viniolvs/wrks/internal/cli"
	"github.com/viniolvs/wrks/internal/config"
	"github.com/viniolvs/wrks/internal/report"
)

// version is overridden at build time with -ldflags.
var version = "dev"

func main() {
	cmd := cli.NewRootCmd(version, configuredProviders{}, configuredReportRunner{})
	if err := cmd.Execute(); err != nil {
		fmt.Fprintln(cmd.ErrOrStderr(), err)
		os.Exit(cli.ExitCode(err))
	}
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
