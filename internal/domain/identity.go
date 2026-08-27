// Package domain defines provider-agnostic work concepts.
package domain

// Identity identifies a person exposed by a provider.
type Identity struct {
	ID          string
	DisplayName string
	UniqueName  string
}
