package azuredevops

import (
	"context"
	"fmt"
	"net/url"
	"strings"

	"github.com/viniolvs/wrks/internal/domain"
	"github.com/viniolvs/wrks/internal/provider"
)

var (
	_ provider.IdentityResolver     = (*Provider)(nil)
	_ provider.RepositoryResolver   = (*Provider)(nil)
	_ provider.DefaultIdentityQuery = (*Provider)(nil)
)

// DefaultIdentityQuery returns the user configured for this provider.
func (p *Provider) DefaultIdentityQuery() string { return p.user }

// ResolveIdentity resolves an Azure identity by exact ID, unique name, or
// display name without considering letter case.
func (p *Provider) ResolveIdentity(ctx context.Context, query string) (domain.Identity, error) {
	query = strings.TrimSpace(query)
	var response listResponse[identityDTO]
	identityQuery, exact := identityLookupQuery(query)
	_, err := p.identityClient.GetJSON(
		ctx,
		"resolve identity",
		fmt.Sprintf("/%s/_apis/identities", p.organization),
		identityQuery,
		&response,
	)
	if err != nil {
		return domain.Identity{}, err
	}

	matches := make([]domain.Identity, 0, len(response.Value))
	for _, candidate := range response.Value {
		if candidate.ID == "" || (!exact && !identityMatches(candidate, query)) {
			continue
		}
		matches = append(matches, normalizedIdentity(candidate))
	}

	switch len(matches) {
	case 0:
		return domain.Identity{}, &ResolutionError{Resource: "identity", Query: query, Kind: ResolutionNotFound}
	case 1:
		return matches[0], nil
	default:
		return domain.Identity{}, &ResolutionError{Resource: "identity", Query: query, Kind: ResolutionAmbiguous}
	}
}

func identityLookupQuery(query string) (url.Values, bool) {
	switch {
	case strings.Contains(query, "@"):
		return url.Values{"searchFilter": {"MailAddress"}, "filterValue": {query}}, true
	case isUUID(query):
		return url.Values{"identityIds": {query}}, true
	case strings.ContainsAny(query, " \t"):
		return url.Values{"searchFilter": {"DisplayName"}, "filterValue": {query}}, false
	default:
		return url.Values{"searchFilter": {"General"}, "filterValue": {query}}, false
	}
}

func isUUID(value string) bool {
	if len(value) != 36 {
		return false
	}
	for index, character := range value {
		if index == 8 || index == 13 || index == 18 || index == 23 {
			if character != '-' {
				return false
			}
			continue
		}
		if !(character >= '0' && character <= '9') && !(character >= 'a' && character <= 'f') && !(character >= 'A' && character <= 'F') {
			return false
		}
	}
	return true
}

func normalizedIdentity(candidate identityDTO) domain.Identity {
	displayName := candidate.DisplayName
	if displayName == "" {
		displayName = candidate.ProviderDisplayName
	}
	return domain.Identity{ID: candidate.ID, DisplayName: displayName, UniqueName: candidate.UniqueName}
}

// ResolveRepository resolves an optional repository name without considering
// letter case. An empty name intentionally avoids a remote request.
func (p *Provider) ResolveRepository(ctx context.Context, name string) (*domain.RepositoryRef, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		return nil, nil
	}

	var response listResponse[repositoryDTO]
	_, err := p.client.GetJSON(
		ctx,
		"resolve repository",
		fmt.Sprintf("/%s/%s/_apis/git/repositories", p.organization, p.project),
		nil,
		&response,
	)
	if err != nil {
		return nil, err
	}

	matches := make([]domain.RepositoryRef, 0, len(response.Value))
	for _, candidate := range response.Value {
		if strings.EqualFold(candidate.Name, name) {
			matches = append(matches, domain.RepositoryRef{
				Provider: p.id,
				ID:       candidate.ID,
				Name:     candidate.Name,
			})
		}
	}

	switch len(matches) {
	case 0:
		return nil, &ResolutionError{Resource: "repository", Query: name, Kind: ResolutionNotFound}
	case 1:
		return &matches[0], nil
	default:
		return nil, &ResolutionError{Resource: "repository", Query: name, Kind: ResolutionAmbiguous}
	}
}

func identityMatches(candidate identityDTO, query string) bool {
	return strings.EqualFold(candidate.ID, query) ||
		strings.EqualFold(candidate.UniqueName, query) ||
		strings.EqualFold(candidate.DisplayName, query) ||
		strings.EqualFold(candidate.ProviderDisplayName, query)
}
