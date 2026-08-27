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
