package provider

import "fmt"

var ErrNotFound = fmt.Errorf("provider not found")

// Factory creates one configured provider on demand.
type Factory func() (Provider, error)

// Registry resolves configured providers by their stable ID.
type Registry interface {
	Get(id string) (Provider, error)
}

// FactoryRegistry is an in-memory registry that creates providers lazily.
type FactoryRegistry struct {
	factories map[string]Factory
}

// NewFactoryRegistry creates a registry from provider factories.
func NewFactoryRegistry(factories map[string]Factory) *FactoryRegistry {
	copyOfFactories := make(map[string]Factory, len(factories))
	for id, factory := range factories {
		copyOfFactories[id] = factory
	}
	return &FactoryRegistry{factories: copyOfFactories}
}

// Get resolves a provider by ID.
func (r *FactoryRegistry) Get(id string) (Provider, error) {
	factory, ok := r.factories[id]
	if !ok {
		return nil, fmt.Errorf("%w: provider %q", ErrNotFound, id)
	}
	provider, err := factory()
	if err != nil {
		return nil, fmt.Errorf("resolver provider %q: %w", id, err)
	}
	return provider, nil
}
