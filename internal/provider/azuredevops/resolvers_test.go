package azuredevops

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"slices"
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

func TestResolveIdentityUsesExactLookupForEmailAndID(t *testing.T) {
	tests := map[string]struct {
		query     string
		wantQuery url.Values
	}{
		"email": {
			query:     "vinicius.oliveira@aliare.co",
			wantQuery: url.Values{"searchFilter": {"MailAddress"}, "filterValue": {"vinicius.oliveira@aliare.co"}},
		},
		"ID": {
			query:     "a832bf0f-9ab7-611d-949b-2f70763a3055",
			wantQuery: url.Values{"identityIds": {"a832bf0f-9ab7-611d-949b-2f70763a3055"}},
		},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			body := readFixture(t, "identities_email_only.json")
			server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
				query := request.URL.Query()
				for key, want := range tt.wantQuery {
					if got := query[key]; !slices.Equal(got, want) {
						t.Fatalf("query[%q] = %q, want %q", key, got, want)
					}
				}
				if query.Get("api-version") != APIVersion || len(query) != len(tt.wantQuery)+1 {
					t.Fatalf("query = %q", request.URL.RawQuery)
				}
				_, _ = writer.Write(body)
			}))
			defer server.Close()

			identity, err := newResolverProviderWithServer(t, server).ResolveIdentity(context.Background(), tt.query)
			if err != nil {
				t.Fatalf("ResolveIdentity() error = %v", err)
			}
			if identity.ID != "a832bf0f-9ab7-611d-949b-2f70763a3055" || identity.DisplayName != "Vinicius de Oliveira Silva" {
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
