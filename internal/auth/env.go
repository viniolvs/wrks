// Package auth resolves local credentials.
package auth

import (
	"fmt"
	"os"
)

// TokenFromEnv returns a token referenced by environment variable name.
// It never includes the token value in an error.
func TokenFromEnv(name string) (string, error) {
	token, ok := os.LookupEnv(name)
	if !ok || token == "" {
		return "", fmt.Errorf("credencial não encontrada na variável de ambiente %q", name)
	}
	return token, nil
}
