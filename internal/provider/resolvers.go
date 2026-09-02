package provider

import (
	"context"

	"github.com/viniolvs/wrks/internal/domain"
)

// IdentityResolver resolves a provider identity from a user-supplied query.
type IdentityResolver interface {
	ResolveIdentity(ctx context.Context, query string) (domain.Identity, error)
}

// DefaultIdentityQuery provides the configured identity query for a provider.
type DefaultIdentityQuery interface {
	DefaultIdentityQuery() string
}

// RepositoryResolver resolves an optional repository name. An empty name means
// no repository filter and returns nil without remote work.
type RepositoryResolver interface {
	ResolveRepository(ctx context.Context, name string) (*domain.RepositoryRef, error)
}
