// Package auth resolves local credentials.
package auth

import (
	"fmt"
	"os"
)

// CredentialError identifies a missing or unusable local credential.
type CredentialError struct {
	Variable string
}

func (e *CredentialError) Error() string {
	return fmt.Sprintf("credencial não encontrada na variável de ambiente %q", e.Variable)
}

// ExitCode identifies authentication failures for the CLI.
func (e *CredentialError) ExitCode() int { return 4 }

// TokenFromEnv returns a token referenced by environment variable name.
// It never includes the token value in an error.
func TokenFromEnv(name string) (string, error) {
	token, ok := os.LookupEnv(name)
	if !ok || token == "" {
		return "", &CredentialError{Variable: name}
	}
	return token, nil
}
