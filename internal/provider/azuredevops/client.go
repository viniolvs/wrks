package azuredevops

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/viniolvs/wrks/internal/diagnostic"
)

const (
	APIVersion         = "7.1"
	DefaultBaseURL     = "https://dev.azure.com"
	DefaultIdentityURL = "https://vssps.dev.azure.com"
	DefaultHTTPTimeout = 30 * time.Second
	defaultUserAgent   = "wrks"
	continuationHeader = "x-ms-continuationtoken"
)

// ClientConfig configures a client for one Azure DevOps provider instance.
type ClientConfig struct {
	ProviderID string
	BaseURL    string
	Token      string
	HTTPClient *http.Client
	Timeout    time.Duration
	UserAgent  string
}

// Response contains non-body metadata returned by Azure DevOps.
type Response struct {
	ContinuationToken string
}

// Client performs authenticated Azure DevOps JSON requests.
type Client struct {
	providerID string
	baseURL    *url.URL
	token      string
	httpClient *http.Client
	userAgent  string
}

// NewClient creates a client with defaults suitable for the terminal CLI.
func NewClient(config ClientConfig) (*Client, error) {
	baseURL := config.BaseURL
	if baseURL == "" {
		baseURL = DefaultBaseURL
	}
	parsedBaseURL, err := url.Parse(baseURL)
	if err != nil || parsedBaseURL.Scheme == "" || parsedBaseURL.Host == "" {
		return nil, fmt.Errorf("invalid Azure DevOps base URL %q", baseURL)
	}

	httpClient := config.HTTPClient
	if httpClient == nil {
		timeout := config.Timeout
		if timeout == 0 {
			timeout = DefaultHTTPTimeout
		}
		httpClient = &http.Client{Timeout: timeout}
	}

	userAgent := config.UserAgent
	if userAgent == "" {
		userAgent = defaultUserAgent
	}

	return &Client{
		providerID: config.ProviderID,
		baseURL:    parsedBaseURL,
		token:      config.Token,
		httpClient: httpClient,
		userAgent:  userAgent,
	}, nil
}

// GetJSON performs a GET request and decodes its JSON body into destination.
func (c *Client) GetJSON(ctx context.Context, operation, endpoint string, query url.Values, destination any) (Response, error) {
	return c.requestJSON(ctx, http.MethodGet, operation, c.baseURL, endpoint, query, nil, destination)
}

// PostJSON performs an authenticated JSON POST and decodes its JSON response.
func (c *Client) PostJSON(ctx context.Context, operation, endpoint string, query url.Values, body, destination any) (Response, error) {
	encoded, err := json.Marshal(body)
	if err != nil {
		return Response{}, &RequestError{ProviderID: c.providerID, Operation: operation, Kind: ErrorInvalidResponse, Cause: err}
	}
	return c.requestJSON(ctx, http.MethodPost, operation, c.baseURL, endpoint, query, encoded, destination)
}

// GetJSONAt performs a GET request against another Azure DevOps service base
// while retaining the client's authentication and transport configuration.
func (c *Client) GetJSONAt(ctx context.Context, operation, baseURL, endpoint string, query url.Values, destination any) (Response, error) {
	parsedBaseURL, err := url.Parse(baseURL)
	if err != nil || parsedBaseURL.Scheme == "" || parsedBaseURL.Host == "" {
		return Response{}, &RequestError{
			ProviderID: c.providerID,
			Operation:  operation,
			Kind:       ErrorInvalidResponse,
			Cause:      fmt.Errorf("invalid Azure DevOps base URL %q", baseURL),
		}
	}
	return c.requestJSON(ctx, http.MethodGet, operation, parsedBaseURL, endpoint, query, nil, destination)
}

func (c *Client) requestJSON(ctx context.Context, method, operation string, baseURL *url.URL, endpoint string, query url.Values, body []byte, destination any) (Response, error) {
	diagnostic.Verbosef(ctx, "azure-devops: %s", operation)
	started := time.Now()
	requestURL, err := resolveURL(baseURL, endpoint, query)
	if err != nil {
		return Response{}, &RequestError{
			ProviderID: c.providerID,
			Operation:  operation,
			Kind:       ErrorInvalidResponse,
			Cause:      err,
		}
	}

	request, err := http.NewRequestWithContext(ctx, method, requestURL.String(), bytes.NewReader(body))
	if err != nil {
		return Response{}, &RequestError{
			ProviderID: c.providerID,
			Operation:  operation,
			Kind:       ErrorUnavailable,
			Cause:      err,
		}
	}
	request.Header.Set("Accept", "application/json")
	request.Header.Set("User-Agent", c.userAgent)
	if method == http.MethodPost {
		request.Header.Set("Content-Type", "application/json")
	}
	request.SetBasicAuth("", c.token)

	response, err := c.httpClient.Do(request)
	if err != nil {
		diagnostic.Debugf(ctx, "azure-devops: %s %s failed after %s (%T)", method, request.URL.EscapedPath(), time.Since(started).Round(time.Millisecond), err)
		return Response{}, &RequestError{
			ProviderID: c.providerID,
			Operation:  operation,
			Kind:       ErrorUnavailable,
			Cause:      err,
		}
	}
	defer response.Body.Close()
	diagnostic.Debugf(ctx, "azure-devops: %s %s status=%d duration=%s", method, request.URL.EscapedPath(), response.StatusCode, time.Since(started).Round(time.Millisecond))

	if response.StatusCode < http.StatusOK || response.StatusCode >= http.StatusMultipleChoices {
		return Response{}, &RequestError{
			ProviderID: c.providerID,
			Operation:  operation,
			Kind:       errorKindForStatus(response.StatusCode),
			StatusCode: response.StatusCode,
		}
	}

	if err := json.NewDecoder(response.Body).Decode(destination); err != nil {
		return Response{}, &RequestError{
			ProviderID: c.providerID,
			Operation:  operation,
			Kind:       ErrorInvalidResponse,
			StatusCode: response.StatusCode,
			Cause:      err,
		}
	}

	return Response{ContinuationToken: response.Header.Get(continuationHeader)}, nil
}

func resolveURL(baseURL *url.URL, endpoint string, query url.Values) (*url.URL, error) {
	if !strings.HasPrefix(endpoint, "/") {
		return nil, fmt.Errorf("endpoint must start with '/': %q", endpoint)
	}

	resolved := baseURL.ResolveReference(&url.URL{Path: endpoint})
	values := make(url.Values, len(query)+1)
	for key, items := range query {
		values[key] = append([]string(nil), items...)
	}
	values.Set("api-version", APIVersion)
	resolved.RawQuery = values.Encode()
	return resolved, nil
}
