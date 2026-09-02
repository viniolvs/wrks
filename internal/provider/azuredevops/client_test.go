package azuredevops

import (
	"bytes"
	"context"
	"encoding/base64"
	"errors"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/viniolvs/wrks/internal/diagnostic"
)

func TestClientGetJSONSendsAzureHeadersAndAuthentication(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		if request.URL.Path != "/org/project/_apis/example" {
			t.Fatalf("path = %q", request.URL.Path)
		}
		if request.URL.Query().Get("api-version") != APIVersion {
			t.Fatalf("api-version = %q", request.URL.Query().Get("api-version"))
		}
		if request.URL.Query().Get("filter") != "value" {
			t.Fatalf("filter = %q", request.URL.Query().Get("filter"))
		}
		if request.Header.Get("Accept") != "application/json" || request.Header.Get("User-Agent") != defaultUserAgent {
			t.Fatalf("headers = %#v", request.Header)
		}
		if want := "Basic " + base64.StdEncoding.EncodeToString([]byte(":secret-token")); request.Header.Get("Authorization") != want {
			t.Fatal("request did not send expected basic authentication")
		}
		writer.Header().Set(continuationHeader, "next-token")
		_, _ = writer.Write([]byte(`{"value":"ok"}`))
	}))
	defer server.Close()

	client := newTestClient(t, server.URL, server.Client())
	var destination struct {
		Value string `json:"value"`
	}
	response, err := client.GetJSON(context.Background(), "get example", "/org/project/_apis/example", url.Values{"filter": {"value"}}, &destination)
	if err != nil {
		t.Fatalf("GetJSON() error = %v", err)
	}
	if destination.Value != "ok" || response.ContinuationToken != "next-token" {
		t.Fatalf("GetJSON() destination=%#v response=%#v", destination, response)
	}
}

func TestClientClassifiesHTTPFailuresWithoutLeakingToken(t *testing.T) {
	tests := map[int]ErrorKind{
		http.StatusUnauthorized:        ErrorAuthentication,
		http.StatusForbidden:           ErrorAuthentication,
		http.StatusNotFound:            ErrorNotFound,
		http.StatusTooManyRequests:     ErrorRateLimited,
		http.StatusInternalServerError: ErrorUnavailable,
	}
	for status, wantKind := range tests {
		t.Run(http.StatusText(status), func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, _ *http.Request) {
				writer.WriteHeader(status)
			}))
			defer server.Close()

			client := newTestClient(t, server.URL, server.Client())
			var destination any
			_, err := client.GetJSON(context.Background(), "list pull requests", "/_apis/git/pullrequests", nil, &destination)
			var requestError *RequestError
			if !errors.As(err, &requestError) {
				t.Fatalf("GetJSON() error = %T %v", err, err)
			}
			if requestError.Kind != wantKind || requestError.StatusCode != status {
				t.Fatalf("request error = %#v", requestError)
			}
			if strings.Contains(err.Error(), "secret-token") {
				t.Fatalf("error exposes token: %q", err)
			}
		})
	}
}

func TestClientClassifiesInvalidJSON(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, _ *http.Request) {
		_, _ = writer.Write([]byte("not json"))
	}))
	defer server.Close()

	client := newTestClient(t, server.URL, server.Client())
	var destination any
	_, err := client.GetJSON(context.Background(), "decode response", "/_apis/example", nil, &destination)
	var requestError *RequestError
	if !errors.As(err, &requestError) || requestError.Kind != ErrorInvalidResponse {
		t.Fatalf("GetJSON() error = %T %v", err, err)
	}
}

func TestClientPreservesCancellation(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		<-request.Context().Done()
	}))
	defer server.Close()

	client := newTestClient(t, server.URL, server.Client())
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	var destination any
	_, err := client.GetJSON(ctx, "cancel request", "/_apis/example", nil, &destination)
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("GetJSON() error = %v, want context canceled", err)
	}
}

func TestClientUsesConfiguredTimeout(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, _ *http.Request) {
		time.Sleep(50 * time.Millisecond)
	}))
	defer server.Close()

	client, err := NewClient(ClientConfig{
		ProviderID: "azure-work",
		BaseURL:    server.URL,
		Token:      "secret-token",
		Timeout:    time.Millisecond,
	})
	if err != nil {
		t.Fatalf("NewClient() error = %v", err)
	}
	var destination any
	_, err = client.GetJSON(context.Background(), "timeout request", "/_apis/example", nil, &destination)
	var requestError *RequestError
	if !errors.As(err, &requestError) || requestError.Kind != ErrorUnavailable {
		t.Fatalf("GetJSON() error = %T %v", err, err)
	}
}

func TestClientUsesDefaultTimeout(t *testing.T) {
	client, err := NewClient(ClientConfig{ProviderID: "azure-work", Token: "secret-token"})
	if err != nil {
		t.Fatalf("NewClient() error = %v", err)
	}
	if client.httpClient.Timeout != DefaultHTTPTimeout {
		t.Fatalf("client timeout = %s, want %s", client.httpClient.Timeout, DefaultHTTPTimeout)
	}
}

func TestClientDiagnosticsExcludeCredentialsAndQueryValues(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, _ *http.Request) {
		_, _ = writer.Write([]byte(`{"value":"ok"}`))
	}))
	defer server.Close()

	var output bytes.Buffer
	ctx := diagnostic.WithLogger(context.Background(), &output, diagnostic.Debug)
	var destination struct {
		Value string `json:"value"`
	}
	_, err := newTestClient(t, server.URL, server.Client()).GetJSON(ctx, "resolve identity", "/org/_apis/identities", url.Values{"filterValue": {"user@example.com"}}, &destination)
	if err != nil {
		t.Fatalf("GetJSON() error = %v", err)
	}
	logs := output.String()
	if !strings.Contains(logs, "resolve identity") || !strings.Contains(logs, "GET /org/_apis/identities status=200") {
		t.Fatalf("diagnostics = %q", logs)
	}
	for _, secret := range []string{"secret-token", "Authorization", "user@example.com", "filterValue"} {
		if strings.Contains(logs, secret) {
			t.Fatalf("diagnostics expose %q: %q", secret, logs)
		}
	}
}

func newTestClient(t *testing.T, baseURL string, httpClient *http.Client) *Client {
	t.Helper()
	client, err := NewClient(ClientConfig{
		ProviderID: "azure-work",
		BaseURL:    baseURL,
		Token:      "secret-token",
		HTTPClient: httpClient,
	})
	if err != nil {
		t.Fatalf("NewClient() error = %v", err)
	}
	return client
}
