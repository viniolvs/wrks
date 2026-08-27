// Package app coordinates application-level construction and use cases.
package app

import (
	"fmt"

	"github.com/viniolvs/wrks/internal/auth"
	"github.com/viniolvs/wrks/internal/config"
	"github.com/viniolvs/wrks/internal/provider"
	"github.com/viniolvs/wrks/internal/provider/azuredevops"
)

// NewProviderRegistry creates lazy factories for the configured providers.
func NewProviderRegistry(cfg config.Config) provider.Registry {
	factories := make(map[string]provider.Factory, len(cfg.Providers))
	for _, providerConfig := range cfg.Providers {
		providerConfig := providerConfig
		factories[providerConfig.ID] = func() (provider.Provider, error) {
			token, err := auth.TokenFromEnv(providerConfig.Auth.TokenEnv)
			if err != nil {
				return nil, err
			}

			switch providerConfig.Type {
			case config.ProviderTypeAzureDevOps:
				azureProvider, err := azuredevops.New(
					providerConfig.ID,
					providerConfig.Organization,
					providerConfig.Project,
					providerConfig.User,
					token,
				)
				if err != nil {
					return nil, err
				}
				return azureProvider, nil
			default:
				return nil, fmt.Errorf("tipo de provider %q não suportado", providerConfig.Type)
			}
		}
	}

	return provider.NewFactoryRegistry(factories)
}
