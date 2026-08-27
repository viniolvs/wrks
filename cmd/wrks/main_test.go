package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestConfiguredProvidersLoadsDefaultConfigWithoutCredential(t *testing.T) {
	configHome := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", configHome)
	configDir := filepath.Join(configHome, "wrks")
	if err := os.MkdirAll(configDir, 0o755); err != nil {
		t.Fatalf("MkdirAll() error = %v", err)
	}

	config := []byte(`version: 1
providers:
  - id: azure-work
    type: azure-devops
    organization: company
    project: backend
    user: user@example.com
    auth:
      token_env: AZURE_DEVOPS_PAT
`)
	if err := os.WriteFile(filepath.Join(configDir, "config.yaml"), config, 0o600); err != nil {
		t.Fatalf("WriteFile() error = %v", err)
	}

	providers, err := (configuredProviders{}).ListProviders()
	if err != nil {
		t.Fatalf("ListProviders() error = %v", err)
	}
	if len(providers) != 1 || providers[0].ID != "azure-work" || providers[0].User != "user@example.com" {
		t.Fatalf("ListProviders() = %#v", providers)
	}
}
