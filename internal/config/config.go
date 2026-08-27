// Package config loads the local wrks configuration.
package config

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"gopkg.in/yaml.v3"
)

const CurrentVersion = 1

const ProviderTypeAzureDevOps = "azure-devops"

// Config is the versioned local configuration file.
type Config struct {
	Version   int              `yaml:"version"`
	Providers []ProviderConfig `yaml:"providers"`
}

// ProviderConfig configures one remote provider instance.
type ProviderConfig struct {
	ID           string     `yaml:"id"`
	Type         string     `yaml:"type"`
	Organization string     `yaml:"organization"`
	Project      string     `yaml:"project"`
	User         string     `yaml:"user"`
	Auth         AuthConfig `yaml:"auth"`
}

// AuthConfig references the environment variable that contains a provider token.
type AuthConfig struct {
	TokenEnv string `yaml:"token_env"`
}

// DefaultPath returns the standard location for config.yaml.
func DefaultPath() (string, error) {
	if configHome := os.Getenv("XDG_CONFIG_HOME"); configHome != "" {
		return filepath.Join(configHome, "wrks", "config.yaml"), nil
	}

	home, err := os.UserHomeDir()
	if err != nil {
		return "", fmt.Errorf("resolve home directory: %w", err)
	}
	return filepath.Join(home, ".config", "wrks", "config.yaml"), nil
}

// LoadDefault loads config.yaml from its standard location.
func LoadDefault() (Config, error) {
	path, err := DefaultPath()
	if err != nil {
		return Config{}, err
	}

	config, err := Load(path)
	if errors.Is(err, fs.ErrNotExist) {
		return Config{}, fmt.Errorf("configuração não encontrada em %q; crie um config.yaml com ao menos um provider: %w", path, err)
	}
	return config, err
}

// Load decodes and validates a configuration file at path.
func Load(path string) (Config, error) {
	file, err := os.Open(path)
	if err != nil {
		return Config{}, fmt.Errorf("abrir configuração %q: %w", path, err)
	}
	defer file.Close()

	decoder := yaml.NewDecoder(file)
	decoder.KnownFields(true)

	var config Config
	if err := decoder.Decode(&config); err != nil {
		return Config{}, fmt.Errorf("ler configuração %q: %w", path, err)
	}
	if err := config.Validate(); err != nil {
		return Config{}, err
	}
	return config, nil
}

// Validate checks the configuration supported by the first wrks milestone.
func (c Config) Validate() error {
	if c.Version != CurrentVersion {
		return fmt.Errorf("versão de configuração %d não suportada; esperado %d", c.Version, CurrentVersion)
	}

	ids := make(map[string]struct{}, len(c.Providers))
	for index, provider := range c.Providers {
		prefix := fmt.Sprintf("providers[%d]", index)
		if err := requireValue(prefix+".id", provider.ID); err != nil {
			return err
		}
		if _, exists := ids[provider.ID]; exists {
			return fmt.Errorf("%s.id %q está duplicado", prefix, provider.ID)
		}
		ids[provider.ID] = struct{}{}

		if provider.Type != ProviderTypeAzureDevOps {
			return fmt.Errorf("%s.type %q não é suportado", prefix, provider.Type)
		}
		for field, value := range map[string]string{
			"organization":   provider.Organization,
			"project":        provider.Project,
			"user":           provider.User,
			"auth.token_env": provider.Auth.TokenEnv,
		} {
			if err := requireValue(prefix+"."+field, value); err != nil {
				return err
			}
		}
	}

	return nil
}

func requireValue(field, value string) error {
	if strings.TrimSpace(value) == "" {
		return fmt.Errorf("%s é obrigatório", field)
	}
	return nil
}
