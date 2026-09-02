package azuredevops

type listResponse[T any] struct {
	Value []T `json:"value"`
}

type identityDTO struct {
	ID                  string `json:"id"`
	DisplayName         string `json:"displayName"`
	UniqueName          string `json:"uniqueName"`
	ProviderDisplayName string `json:"providerDisplayName"`
}

type repositoryDTO struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

type pullRequestDTO struct {
	ID           int64         `json:"pullRequestId"`
	Title        string        `json:"title"`
	Status       string        `json:"status"`
	URL          string        `json:"url"`
	CreationDate string        `json:"creationDate"`
	ClosedDate   *string       `json:"closedDate"`
	CreatedBy    identityDTO   `json:"createdBy"`
	Repository   repositoryDTO `json:"repository"`
}
