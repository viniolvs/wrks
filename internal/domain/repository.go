package domain

// RepositoryRef identifies a repository exposed by a provider.
type RepositoryRef struct {
	Provider string
	ID       string
	Name     string
}
