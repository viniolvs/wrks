package main

import (
	"fmt"
	"os"

	"github.com/viniolvs/wrks/internal/cli"
	"github.com/viniolvs/wrks/internal/config"
)

// version is overridden at build time with -ldflags.
var version = "dev"

func main() {
	cmd := cli.NewRootCmd(version, configuredProviders{})
	if err := cmd.Execute(); err != nil {
		fmt.Fprintln(cmd.ErrOrStderr(), err)
		os.Exit(1)
	}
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
