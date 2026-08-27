package azuredevops

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
)

func TestResolveIdentityMatchesExactValuesWithoutCaseSensitivity(t *testing.T) {
	tests := map[string]string{
		"unique name":  "ANA@EXAMPLE.COM",
		"ID":           "USER-1",
		"display name": "ana silva",
	}
	for name, query := range tests {
		t.Run(name, func(t *testing.T) {
			provider, server := newResolverProvider(t, "identities_match.json")
			defer server.Close()

			identity, err := provider.ResolveIdentity(context.Background(), query)
			if err != nil {
				t.Fatalf("ResolveIdentity() error = %v", err)
			}
			if identity.ID != "user-1" || identity.UniqueName != "ana@example.com" {
				t.Fatalf("ResolveIdentity() = %#v", identity)
			}
		})
	}
}

func TestResolveIdentityReturnsExplicitResolutionErrors(t *testing.T) {
	tests := map[string]struct {
		fixture string
		kind    ResolutionKind
	}{
		"not found": {fixture: "identities_no_match.json", kind: ResolutionNotFound},
		"ambiguous": {fixture: "identities_ambiguous.json", kind: ResolutionAmbiguous},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			provider, server := newResolverProvider(t, tt.fixture)
			defer server.Close()

			_, err := provider.ResolveIdentity(context.Background(), "Ana Silva")
			var resolutionError *ResolutionError
			if !errors.As(err, &resolutionError) || resolutionError.Kind != tt.kind {
				t.Fatalf("ResolveIdentity() error = %T %v", err, err)
			}
		})
	}
}

func TestResolveRepository(t *testing.T) {
	provider, server := newResolverProvider(t, "repositories_match.json")
	defer server.Close()

	repository, err := provider.ResolveRepository(context.Background(), "BACKEND")
	if err != nil {
		t.Fatalf("ResolveRepository() error = %v", err)
	}
	if repository == nil || repository.ID != "repo-1" || repository.Provider != "azure-work" {
		t.Fatalf("ResolveRepository() = %#v", repository)
	}
}

func TestResolveRepositoryReturnsExplicitResolutionErrors(t *testing.T) {
	tests := map[string]struct {
		fixture string
		kind    ResolutionKind
	}{
		"not found": {fixture: "repositories_no_match.json", kind: ResolutionNotFound},
		"ambiguous": {fixture: "repositories_ambiguous.json", kind: ResolutionAmbiguous},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			provider, server := newResolverProvider(t, tt.fixture)
			defer server.Close()

			_, err := provider.ResolveRepository(context.Background(), "backend")
			var resolutionError *ResolutionError
			if !errors.As(err, &resolutionError) || resolutionError.Kind != tt.kind {
				t.Fatalf("ResolveRepository() error = %T %v", err, err)
			}
		})
	}
}

func TestResolveRepositorySkipsHTTPWithoutFilter(t *testing.T) {
	called := false
	server := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {
		called = true
	}))
	defer server.Close()
	provider := newResolverProviderWithServer(t, server)

	repository, err := provider.ResolveRepository(context.Background(), "")
	if err != nil {
		t.Fatalf("ResolveRepository() error = %v", err)
	}
	if repository != nil || called {
		t.Fatalf("ResolveRepository() repository=%#v called=%t", repository, called)
	}
}

func newResolverProvider(t *testing.T, fixture string) (*Provider, *httptest.Server) {
	t.Helper()
	body, err := os.ReadFile(filepath.Join("testdata", fixture))
	if err != nil {
		t.Fatalf("ReadFile() error = %v", err)
	}
	server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		switch request.URL.Path {
		case "/company/_apis/identities":
			if request.URL.Query().Get("searchFilter") != "General" || request.URL.Query().Get("filterValue") == "" {
				t.Fatalf("identity query = %q", request.URL.RawQuery)
			}
		case "/company/backend/_apis/git/repositories":
		default:
			t.Fatalf("unexpected path %q", request.URL.Path)
		}
		_, _ = writer.Write(body)
	}))
	return newResolverProviderWithServer(t, server), server
}

func newResolverProviderWithServer(t *testing.T, server *httptest.Server) *Provider {
	t.Helper()
	client, err := NewClient(ClientConfig{ProviderID: "azure-work", BaseURL: server.URL, Token: "secret-token", HTTPClient: server.Client()})
	if err != nil {
		t.Fatalf("NewClient() error = %v", err)
	}
	identityClient, err := NewClient(ClientConfig{ProviderID: "azure-work", BaseURL: server.URL, Token: "secret-token", HTTPClient: server.Client()})
	if err != nil {
		t.Fatalf("NewClient() error = %v", err)
	}
	return &Provider{id: "azure-work", organization: "company", project: "backend", client: client, identityClient: identityClient}
}
