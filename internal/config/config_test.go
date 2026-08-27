package config

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestLoadValidConfig(t *testing.T) {
	config, err := Load(filepath.Join("testdata", "valid.yaml"))
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}

	if config.Version != CurrentVersion || len(config.Providers) != 1 {
		t.Fatalf("Load() config = %#v", config)
	}
	if config.Providers[0].Auth.TokenEnv != "AZURE_DEVOPS_PAT" {
		t.Fatalf("token env = %q", config.Providers[0].Auth.TokenEnv)
	}
}

func TestLoadRejectsInvalidFixtures(t *testing.T) {
	tests := []string{"duplicate_id.yaml", "invalid.yaml", "literal_token.yaml"}
	for _, fixture := range tests {
		t.Run(fixture, func(t *testing.T) {
			_, err := Load(filepath.Join("testdata", fixture))
			if err == nil {
				t.Fatal("Load() error = nil")
			}
		})
	}
}

func TestLoadMissingFilePreservesNotExist(t *testing.T) {
	_, err := Load(filepath.Join(t.TempDir(), "missing.yaml"))
	if !errors.Is(err, fs.ErrNotExist) {
		t.Fatalf("Load() error = %v, want not exist", err)
	}
}

func TestDefaultPathPrefersXDGConfigHome(t *testing.T) {
	configHome := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", configHome)

	path, err := DefaultPath()
	if err != nil {
		t.Fatalf("DefaultPath() error = %v", err)
	}
	if want := filepath.Join(configHome, "wrks", "config.yaml"); path != want {
		t.Fatalf("DefaultPath() = %q, want %q", path, want)
	}
}

func TestDefaultPathFallsBackToHomeConfigDirectory(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", "")
	home, err := os.UserHomeDir()
	if err != nil {
		t.Fatalf("UserHomeDir() error = %v", err)
	}

	path, err := DefaultPath()
	if err != nil {
		t.Fatalf("DefaultPath() error = %v", err)
	}
	if want := filepath.Join(home, ".config", "wrks", "config.yaml"); path != want {
		t.Fatalf("DefaultPath() = %q, want %q", path, want)
	}
}

func TestLoadDefaultDescribesMissingConfigPath(t *testing.T) {
	configHome := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", configHome)

	_, err := LoadDefault()
	if err == nil {
		t.Fatal("LoadDefault() error = nil")
	}
	if !strings.Contains(err.Error(), filepath.Join(configHome, "wrks", "config.yaml")) {
		t.Fatalf("LoadDefault() error = %q, want config path", err)
	}
}
