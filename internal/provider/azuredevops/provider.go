// Package azuredevops contains the Azure DevOps provider adapter.
package azuredevops

// Provider is an Azure DevOps provider instance.
type Provider struct {
	id             string
	organization   string
	project        string
	user           string
	token          string
	client         *Client
	identityClient *Client
}

// New creates an Azure DevOps provider instance with an already resolved PAT.
func New(id, organization, project, user, token string) (*Provider, error) {
	client, err := NewClient(ClientConfig{ProviderID: id, Token: token})
	if err != nil {
		return nil, err
	}
	identityClient, err := NewClient(ClientConfig{ProviderID: id, BaseURL: DefaultIdentityURL, Token: token})
	if err != nil {
		return nil, err
	}

	return &Provider{
		id:             id,
		organization:   organization,
		project:        project,
		user:           user,
		token:          token,
		client:         client,
		identityClient: identityClient,
	}, nil
}

// ID returns the configured provider ID.
func (p *Provider) ID() string { return p.id }

// Type returns the provider implementation type.
func (p *Provider) Type() string { return "azure-devops" }
