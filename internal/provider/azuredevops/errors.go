package azuredevops

import "fmt"

// ErrorKind classifies Azure DevOps request failures for callers.
type ErrorKind string

const (
	ErrorAuthentication   ErrorKind = "authentication"
	ErrorNotFound         ErrorKind = "not_found"
	ErrorRateLimited      ErrorKind = "rate_limited"
	ErrorUnavailable      ErrorKind = "unavailable"
	ErrorInvalidResponse  ErrorKind = "invalid_response"
	ErrorUnexpectedStatus ErrorKind = "unexpected_status"
)

// RequestError adds provider and operation context without exposing secrets.
type RequestError struct {
	ProviderID string
	Operation  string
	Kind       ErrorKind
	StatusCode int
	Cause      error
}

func (e *RequestError) Error() string {
	if e.StatusCode != 0 {
		return fmt.Sprintf("%s: %s: %s (HTTP %d)", e.ProviderID, e.Operation, e.Kind, e.StatusCode)
	}
	return fmt.Sprintf("%s: %s: %s", e.ProviderID, e.Operation, e.Kind)
}

// Unwrap preserves transport, timeout, cancellation, and decode causes.
func (e *RequestError) Unwrap() error { return e.Cause }

// ExitCode exposes the CLI status appropriate for this request failure.
func (e *RequestError) ExitCode() int {
	switch e.Kind {
	case ErrorAuthentication:
		return 4
	case ErrorNotFound:
		return 3
	case ErrorRateLimited, ErrorUnavailable:
		return 5
	default:
		return 1
	}
}

func errorKindForStatus(statusCode int) ErrorKind {
	switch {
	case statusCode == 401 || statusCode == 403:
		return ErrorAuthentication
	case statusCode == 404:
		return ErrorNotFound
	case statusCode == 429:
		return ErrorRateLimited
	case statusCode >= 500 && statusCode <= 599:
		return ErrorUnavailable
	default:
		return ErrorUnexpectedStatus
	}
}
