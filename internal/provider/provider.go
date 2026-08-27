// Package provider declares the capabilities exposed by remote providers.
package provider

// Provider identifies one configured provider instance.
type Provider interface {
	ID() string
	Type() string
}
