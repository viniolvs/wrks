// Package azuredevops contains the Azure DevOps provider adapter.
package azuredevops

// Provider is an Azure DevOps provider instance. HTTP capabilities are added
// by the next story.
type Provider struct {
	id           string
	organization string
	project      string
	user         string
	token        string
}

// New creates an Azure DevOps provider instance with an already resolved PAT.
func New(id, organization, project, user, token string) *Provider {
	return &Provider{
		id:           id,
		organization: organization,
		project:      project,
		user:         user,
		token:        token,
	}
}

// ID returns the configured provider ID.
func (p *Provider) ID() string { return p.id }

// Type returns the provider implementation type.
func (p *Provider) Type() string { return "azure-devops" }
