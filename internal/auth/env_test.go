package auth

import (
	"strings"
	"testing"
)

func TestTokenFromEnv(t *testing.T) {
	t.Setenv("WRKS_TEST_PAT", "secret-token")

	token, err := TokenFromEnv("WRKS_TEST_PAT")
	if err != nil {
		t.Fatalf("TokenFromEnv() error = %v", err)
	}
	if token != "secret-token" {
		t.Fatalf("TokenFromEnv() = %q", token)
	}
}

func TestTokenFromEnvDoesNotExposeMissingTokenValue(t *testing.T) {
	t.Setenv("WRKS_TEST_EMPTY_PAT", "")
	_, err := TokenFromEnv("WRKS_TEST_EMPTY_PAT")
	if err == nil {
		t.Fatal("TokenFromEnv() error = nil")
	}
	if strings.Contains(err.Error(), "secret-token") {
		t.Fatalf("TokenFromEnv() exposed a token: %q", err)
	}
}
