package app

import (
	"strings"
	"testing"

	"github.com/viniolvs/wrks/internal/config"
)

func TestProviderRegistryResolvesAzureProviderLazily(t *testing.T) {
	t.Setenv("WRKS_TEST_PAT", "secret-token")
	registry := NewProviderRegistry(config.Config{Providers: []config.ProviderConfig{{
		ID:           "azure-work",
		Type:         config.ProviderTypeAzureDevOps,
		Organization: "company",
		Project:      "backend",
		User:         "user@example.com",
		Auth:         config.AuthConfig{TokenEnv: "WRKS_TEST_PAT"},
	}}})

	configured, err := registry.Get("azure-work")
	if err != nil {
		t.Fatalf("Get() error = %v", err)
	}
	if configured.ID() != "azure-work" || configured.Type() != config.ProviderTypeAzureDevOps {
		t.Fatalf("provider = %T, id=%q, type=%q", configured, configured.ID(), configured.Type())
	}
}

func TestProviderRegistryDoesNotExposeMissingCredentialValue(t *testing.T) {
	registry := NewProviderRegistry(config.Config{Providers: []config.ProviderConfig{{
		ID:           "azure-work",
		Type:         config.ProviderTypeAzureDevOps,
		Organization: "company",
		Project:      "backend",
		User:         "user@example.com",
		Auth:         config.AuthConfig{TokenEnv: "WRKS_TEST_MISSING_PAT"},
	}}})

	_, err := registry.Get("azure-work")
	if err == nil {
		t.Fatal("Get() error = nil")
	}
	if strings.Contains(err.Error(), "secret-token") {
		t.Fatalf("Get() error exposed token: %q", err)
	}
}
